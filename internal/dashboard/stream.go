package dashboard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"majucau.local/financial-intelligence/internal/application"
	"majucau.local/financial-intelligence/internal/dbtx"
	"majucau.local/financial-intelligence/internal/domain"
	"majucau.local/financial-intelligence/internal/scheduler"
)

const (
	// Detail lists return up to 10,000 rows, with field, record, and overall
	// snapshot limits bounding the data retained by the desktop client.
	dashboardFieldMaxBytes  = 4 << 10
	dashboardRecordMaxBytes = 16 << 10
	dashboardDetailRowLimit = 10000
)

var (
	ErrDatabaseUnavailable    = errors.New("dashboard database is unavailable")
	ErrSnapshotRecordTooLarge = errors.New("dashboard snapshot record exceeds the configured limit")
)

type dashboardStreamDB interface {
	BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
}

type Reader struct {
	db  dashboardStreamDB
	now func() time.Time
}

func NewReader(pool *pgxpool.Pool) *Reader {
	if pool == nil {
		return &Reader{}
	}
	return &Reader{db: pool, now: func() time.Time { return time.Now().UTC() }}
}

// WriteDashboardSnapshot emits the same dashboard data as a JSON document but
// reads and writes detail rows one at a time. The read-only repeatable-read
// transaction keeps summary metrics and detail lists on the same database view.
func (r *Reader) WriteDashboardSnapshot(ctx context.Context, dst io.Writer) (returnErr error) {
	if r == nil || r.db == nil {
		return ErrDatabaseUnavailable
	}
	if dst == nil {
		return errors.New("dashboard snapshot output is unavailable")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	now := time.Now().UTC()
	if r.now != nil {
		now = r.now().UTC()
	}
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer func() {
		if err := dbtx.Rollback(ctx, tx); err != nil {
			returnErr = errors.Join(returnErr, err)
		}
	}()

	snapshot, correlationID, err := readStreamSummaryWithCorrelation(ctx, tx, now)
	if err != nil {
		return fmt.Errorf("read dashboard summary: %w", err)
	}
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		return fmt.Errorf("encode dashboard summary: %w", err)
	}
	if len(encoded) == 0 || encoded[len(encoded)-1] != '}' {
		return errors.New("dashboard snapshot could not be encoded")
	}
	if err := writeAll(dst, encoded[:len(encoded)-1]); err != nil {
		return err
	}
	if err := writeAll(dst, []byte(`,"receivable_rows":[`)); err != nil {
		return err
	}
	if err := flushDashboardOutput(dst); err != nil {
		return err
	}
	if snapshot.Receivables.State != "UNAVAILABLE" {
		if err := streamReceivableRowsForDate(ctx, tx, dst, domain.BusinessDate(now).Format("2006-01-02")); err != nil {
			return fmt.Errorf("read dashboard receivable details: %w", err)
		}
	}
	if err := writeAll(dst, []byte(`],"payable_rows":[`)); err != nil {
		return err
	}
	if snapshot.Payables.State != "UNAVAILABLE" {
		if err := streamPayableRows(ctx, tx, dst); err != nil {
			return fmt.Errorf("read dashboard payable details: %w", err)
		}
	}
	if err := writeAll(dst, []byte(`],"cash_movement_rows":[`)); err != nil {
		return err
	}
	if snapshot.ReceiptsMonth.State != "UNAVAILABLE" {
		if err := streamCashMovementRows(ctx, tx, dst, snapshot.AsOf, correlationID); err != nil {
			return fmt.Errorf("read dashboard cash movement details: %w", err)
		}
	}
	if err := writeAll(dst, []byte(`],"receipt_rows":[`)); err != nil {
		return err
	}
	if snapshot.ReceivablesReceived.State != "UNAVAILABLE" {
		if err := streamReceiptRows(ctx, tx, dst); err != nil {
			return fmt.Errorf("read dashboard receivable receipt details: %w", err)
		}
	}
	if err := writeAll(dst, []byte(`]}`)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit dashboard snapshot: %w", err)
	}
	return nil
}

func readStreamSummary(ctx context.Context, tx pgx.Tx, asOf time.Time) (application.DashboardSnapshot, error) {
	snapshot, _, err := readStreamSummaryWithCorrelation(ctx, tx, asOf)
	return snapshot, err
}

func readStreamSummaryWithCorrelation(ctx context.Context, tx pgx.Tx, asOf time.Time) (application.DashboardSnapshot, string, error) {
	businessDate := domain.BusinessDate(asOf)
	monthStart := time.Date(businessDate.Year(), businessDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	monthEnd := monthStart.AddDate(0, 1, 0)
	var (
		receivablesValue, futureValue, receiptsMonthValue, receivablesOverdueValue, receivablesDueNext90DaysValue, receivablesDueNext30DaysValue                                                                                          string
		payablesValue, payablesTodayValue, payablesOverdueValue, payablesDueNext7DaysValue, payablesDueNext90DaysValue, payablesDueNext30DaysValue, paymentsMonthValue                                                                    string
		receivablesCount, futureCount, receiptsTotalCount, receiptsMonthCount                                                                                                                                                             int64
		receivablesOverdueCount, receivablesDueNext90DaysCount, receivablesDueNext30DaysCount, payablesCount, payablesTodayCount, payablesOverdueCount, payablesDueNext7DaysCount, payablesDueNext90DaysCount, payablesDueNext30DaysCount int64
		blingReceivablesCount, blingReceivablesOverdueCount, due90BlingCount, due90NuvemCount, due30BlingCount, due30NuvemCount                                                                                                           int64
		paymentsTotalCount, paymentsMonthCount                                                                                                                                                                                            int64
		blingReceivablesValue, blingReceivablesOverdueValue, due90BlingValue, due90NuvemValue, due30BlingValue, due30NuvemValue                                                                                                           string
		lastBlingSyncAt, dailyReceivablesSyncAt, dailyPayablesSyncAt, dailyCashMovementsSyncAt, dailyReconciledCashMovementsSyncAt                                                                                                        pgtype.Timestamptz
		dailyReceivablesPartial, dailyPayablesPartial, dailyCashMovementsPartial, dailyReconciledCashMovementsPartial, dailyNuvemFuturePartial                                                                                            bool
	)
	dailyCorrelationID, err := latestPublishedBlingCorrelationID(ctx, tx, asOf)
	if err != nil {
		return application.DashboardSnapshot{}, "", fmt.Errorf("load latest Bling snapshot: %w", err)
	}
	err = tx.QueryRow(ctx, dashboardStreamSummarySQL,
		businessDate.Format("2006-01-02"),
		monthStart.Format("2006-01-02"),
		monthEnd.Format("2006-01-02"),
		dailyCorrelationID,
	).Scan(
		&receivablesValue, &receivablesCount,
		&futureValue, &futureCount,
		&receiptsMonthValue, &receiptsMonthCount, &receiptsTotalCount,
		&receivablesOverdueValue, &receivablesOverdueCount,
		&payablesValue, &payablesCount,
		&payablesTodayValue, &payablesTodayCount,
		&payablesOverdueValue, &payablesOverdueCount,
		&paymentsMonthValue, &paymentsMonthCount, &paymentsTotalCount,
		&lastBlingSyncAt,
		&dailyReceivablesSyncAt,
		&dailyPayablesSyncAt,
		&dailyPayablesPartial,
		&dailyCashMovementsSyncAt,
		&dailyCashMovementsPartial,
		&payablesDueNext7DaysValue,
		&payablesDueNext7DaysCount,
		&receivablesDueNext90DaysValue,
		&receivablesDueNext90DaysCount,
		&receivablesDueNext30DaysValue,
		&receivablesDueNext30DaysCount,
		&payablesDueNext90DaysValue,
		&payablesDueNext90DaysCount,
		&payablesDueNext30DaysValue,
		&payablesDueNext30DaysCount,
		&dailyNuvemFuturePartial,
		&blingReceivablesValue,
		&blingReceivablesCount,
		&blingReceivablesOverdueValue,
		&blingReceivablesOverdueCount,
		&due90BlingValue,
		&due90BlingCount,
		&due90NuvemValue,
		&due90NuvemCount,
		&due30BlingValue,
		&due30BlingCount,
		&due30NuvemValue,
		&due30NuvemCount,
		&dailyReceivablesPartial,
		&dailyReconciledCashMovementsSyncAt,
		&dailyReconciledCashMovementsPartial,
	)
	if err != nil {
		return application.DashboardSnapshot{}, "", fmt.Errorf("aggregate dashboard summary: %w", err)
	}
	receivablesReceived, err := readReceivablesReceived(ctx, tx, monthStart, monthEnd)
	if err != nil {
		return application.DashboardSnapshot{}, "", fmt.Errorf("aggregate received receivables: %w", err)
	}
	receivablesFresh := completedBy(dailyReceivablesSyncAt, asOf)
	nuvemFutureFresh := !dailyNuvemFuturePartial
	receivablesByMethod, err := readReceivablesByMethod(ctx, tx, receivablesFresh, nuvemFutureFresh)
	if err != nil {
		return application.DashboardSnapshot{}, "", fmt.Errorf("aggregate receivables by payment method: %w", err)
	}
	payablesFresh := completedBy(dailyPayablesSyncAt, asOf)
	cashMovementsFresh := completedBy(dailyCashMovementsSyncAt, asOf) &&
		completedBy(dailyReconciledCashMovementsSyncAt, asOf) && !dailyReconciledCashMovementsPartial
	cashBalance, err := readLatestItauBalance(ctx, tx, businessDate)
	if err != nil {
		return application.DashboardSnapshot{}, "", fmt.Errorf("read Itaú balance: %w", err)
	}
	cashFlow, err := readBlingCashFlow(ctx, tx, businessDate, dailyCorrelationID, cashBalance, dailyReceivablesPartial, dailyPayablesPartial)
	if err != nil {
		return application.DashboardSnapshot{}, "", fmt.Errorf("read cash-flow projection: %w", err)
	}
	state := "UNAVAILABLE"
	if futureCount > 0 || receivablesFresh || payablesFresh || cashMovementsFresh {
		state = "PARTIAL"
	}
	var lastBlingSyncTime *time.Time
	if lastBlingSyncAt.Valid {
		value := lastBlingSyncAt.Time.UTC()
		lastBlingSyncTime = &value
	}
	return application.DashboardSnapshot{
		AsOf:                     asOf,
		LastBlingSyncAt:          lastBlingSyncTime,
		DataState:                state,
		Receivables:              combinedReceivableMetric(receivablesValue, receivablesCount, blingReceivablesValue, blingReceivablesCount, futureValue, futureCount, receivablesFresh, dailyReceivablesPartial, nuvemFutureFresh),
		ReceivablesByMethod:      &receivablesByMethod,
		FutureB2C:                metric(futureValue, futureCount, projectedState(futureCount), "NUVEM_PAGO"),
		ReceiptsMonth:            metricForSourceRun(receiptsMonthValue, receiptsMonthCount, receiptsTotalCount, cashMovementsFresh, "BLING"),
		ReceivablesReceived:      receivablesReceived,
		ReceivablesOverdue:       combinedReceivableMetric(receivablesOverdueValue, receivablesOverdueCount, blingReceivablesOverdueValue, blingReceivablesOverdueCount, "0.0000", 0, receivablesFresh, dailyReceivablesPartial, nuvemFutureFresh),
		ReceivablesDueNext90Days: combinedReceivableMetric(receivablesDueNext90DaysValue, receivablesDueNext90DaysCount, due90BlingValue, due90BlingCount, due90NuvemValue, due90NuvemCount, receivablesFresh, dailyReceivablesPartial, nuvemFutureFresh),
		ReceivablesDueNext30Days: combinedReceivableMetric(receivablesDueNext30DaysValue, receivablesDueNext30DaysCount, due30BlingValue, due30BlingCount, due30NuvemValue, due30NuvemCount, receivablesFresh, dailyReceivablesPartial, nuvemFutureFresh),
		Payables:                 metricForSourceRun(payablesValue, payablesCount, payablesCount, payablesFresh, "BLING", dailyPayablesPartial),
		PayablesDueToday:         metricForSourceRun(payablesTodayValue, payablesTodayCount, payablesCount, payablesFresh, "BLING", dailyPayablesPartial),
		PayablesOverdue:          metricForSourceRun(payablesOverdueValue, payablesOverdueCount, payablesCount, payablesFresh, "BLING", dailyPayablesPartial),
		PayablesDueNext7Days:     metricForSourceRun(payablesDueNext7DaysValue, payablesDueNext7DaysCount, payablesCount, payablesFresh, "BLING", dailyPayablesPartial),
		PayablesDueNext90Days:    metricForSourceRun(payablesDueNext90DaysValue, payablesDueNext90DaysCount, payablesCount, payablesFresh, "BLING", dailyPayablesPartial),
		PayablesDueNext30Days:    metricForSourceRun(payablesDueNext30DaysValue, payablesDueNext30DaysCount, payablesCount, payablesFresh, "BLING", dailyPayablesPartial),
		CashBalance:              cashBalance.Metric,
		CashFlow:                 cashFlow,
		PaymentsMonth:            metricForSourceRun(paymentsMonthValue, paymentsMonthCount, paymentsTotalCount, cashMovementsFresh, "BLING"),
	}, dailyCorrelationID, nil
}

// readReceivablesReceived reads the exact net amount imported from the Bling
// Contas a Receber report's "Recebido" column. A successful normalized report
// import is the only condition that makes an empty result a confirmed zero.
func readReceivablesReceived(ctx context.Context, tx pgx.Tx, monthStart, monthEnd time.Time) (application.DashboardMetric, error) {
	var value string
	var count, total int64
	var hasSuccessfulImport bool
	err := tx.QueryRow(ctx, dashboardReceivablesReceivedSummarySQL,
		monthStart.Format("2006-01-02"), monthEnd.Format("2006-01-02"),
	).Scan(&value, &count, &total, &hasSuccessfulImport)
	if err != nil {
		return application.DashboardMetric{}, err
	}
	state := "UNAVAILABLE"
	if hasSuccessfulImport {
		state = "CONFIRMED"
	}
	return metric(value, count, state, "BLING CONTAS A RECEBER"), nil
}

func streamReceiptRows(ctx context.Context, tx pgx.Tx, dst io.Writer) error {
	rows, err := tx.Query(ctx, dashboardReceivableReceiptRowsSQL, dashboardDetailRowLimit, dashboardFieldMaxBytes, dashboardRecordMaxBytes)
	if err != nil {
		return err
	}
	defer rows.Close()
	first := true
	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return err
		}
		var row application.DashboardReceiptRow
		var oversized bool
		if err := rows.Scan(&row.Date, &row.Customer, &row.Document, &row.Method, &row.Value, &oversized); err != nil {
			return err
		}
		if oversized {
			return ErrSnapshotRecordTooLarge
		}
		if !first {
			if err := writeAll(dst, []byte{','}); err != nil {
				return err
			}
		}
		encoded, err := json.Marshal(row)
		if err != nil {
			return err
		}
		if err := writeAll(dst, encoded); err != nil {
			return err
		}
		if err := flushDashboardOutput(dst); err != nil {
			return err
		}
		first = false
	}
	return rows.Err()
}

const latestPublishedBlingCorrelationSQL = `
SELECT b.correlation_id::text
  FROM integration_sync_batches b
  JOIN integration_connections c ON c.id = b.connection_id
 WHERE c.provider = 'BLING'
   AND b.resource IN ('caixas', 'contas.pagar', 'contas.receber')
   AND b.correlation_id IS NOT NULL
   AND b.status IN ('SUCCESS', 'PARTIAL')
   AND b.data_stage = 'NORMALIZED'
   AND b.finished_at <= $1
 GROUP BY b.correlation_id
HAVING COUNT(DISTINCT b.resource) = 3
 ORDER BY MAX(b.finished_at) DESC, b.correlation_id DESC
 LIMIT 1
`

// The screen uses the newest fully published daily snapshot, including a
// manually rerun snapshot created before the next 09:30 slot. During an
// incomplete run, it continues using the previous complete set rather than
// combining sources from different runs. If no complete snapshot exists yet,
// use the scheduled slot so existing freshness handling remains fail-closed.
func latestPublishedBlingCorrelationID(ctx context.Context, tx pgx.Tx, asOf time.Time) (string, error) {
	var correlationID string
	err := tx.QueryRow(ctx, latestPublishedBlingCorrelationSQL, asOf.UTC()).Scan(&correlationID)
	if err == nil {
		return correlationID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	return dailyBlingCorrelationID(asOf)
}

func dailyBlingCorrelationID(asOf time.Time) (string, error) {
	schedule, err := scheduler.NewSaoPaulo0930()
	if err != nil {
		return "", err
	}
	runAt, err := schedule.LatestRunAtOrBefore(asOf)
	if err != nil {
		return "", err
	}
	return scheduler.DailyRunCorrelationID(scheduler.BlingDailyRunScope, runAt).String(), nil
}

func completedBy(syncAt pgtype.Timestamptz, asOf time.Time) bool {
	return syncAt.Valid && !syncAt.Time.After(asOf)
}

func metricForSourceRun(value string, count, sourceCount int64, fresh bool, source string, partial ...bool) application.DashboardMetric {
	if !fresh {
		return application.DashboardMetric{State: "UNAVAILABLE", SourceSystem: source}
	}
	state := stateForCount(sourceCount)
	if len(partial) > 0 && partial[0] {
		state = "PARTIAL"
	}
	if state == "UNAVAILABLE" {
		// A successful daily load with no matching records confirms a zero; it
		// is different from a source that has not completed its current load.
		state = "CONFIRMED"
	}
	return metric(value, count, state, source)
}

// combinedReceivableMetric only includes sources that completed the current
// daily import. It never mixes a current source with a stale subtotal; the
// approved customer-name + gross-value de-duplication is used when both are current.
func combinedReceivableMetric(combinedValue string, combinedCount int64, blingValue string, blingCount int64, nuvemValue string, nuvemCount int64, blingFresh, blingPartial, nuvemFresh bool) application.DashboardMetric {
	const source = "BLING + NUVEM_PAGO"
	if !blingFresh && !nuvemFresh {
		return application.DashboardMetric{State: "UNAVAILABLE", SourceSystem: source}
	}
	if blingFresh && nuvemFresh {
		state := "CONFIRMED"
		if blingPartial {
			state = "PARTIAL"
		}
		return metric(combinedValue, combinedCount, state, source)
	}
	if blingFresh {
		return metric(blingValue, blingCount, "PARTIAL", source)
	}
	return metric(nuvemValue, nuvemCount, "PARTIAL", source)
}

func metric(value string, count int64, state, source string) application.DashboardMetric {
	if state == "UNAVAILABLE" {
		return application.DashboardMetric{State: "UNAVAILABLE", SourceSystem: source}
	}
	return application.DashboardMetric{Value: value, Count: count, State: state, SourceSystem: source}
}

func stateForCount(count int64) string {
	if count == 0 {
		return "UNAVAILABLE"
	}
	return "CONFIRMED"
}

func projectedState(count int64) string {
	if count == 0 {
		return "UNAVAILABLE"
	}
	return "PROJECTED"
}

func streamReceivableRows(ctx context.Context, tx pgx.Tx, dst io.Writer) error {
	return streamReceivableRowsForDate(ctx, tx, dst, domain.BusinessDate(time.Now().UTC()).Format("2006-01-02"))
}

func streamReceivableRowsForDate(ctx context.Context, tx pgx.Tx, dst io.Writer, asOfDate string) error {
	rows, err := tx.Query(ctx, dashboardReceivableRowsSQL, asOfDate, dashboardFieldMaxBytes, dashboardRecordMaxBytes, dashboardDetailRowLimit)
	if err != nil {
		return err
	}
	defer rows.Close()
	first := true
	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return err
		}
		var row application.DashboardReceivableRow
		var oversized bool
		if err := rows.Scan(&row.Customer, &row.Origin, &row.PaymentMethod, &row.PaymentGroup, &row.DueDate, &row.GrossValue, &row.NetValue, &row.OpenBalance, &row.Status, &oversized); err != nil {
			return err
		}
		if oversized {
			return ErrSnapshotRecordTooLarge
		}
		if !first {
			if err := writeAll(dst, []byte{','}); err != nil {
				return err
			}
		}
		encoded, err := json.Marshal(row)
		if err != nil {
			return err
		}
		if err := writeAll(dst, encoded); err != nil {
			return err
		}
		if err := flushDashboardOutput(dst); err != nil {
			return err
		}
		first = false
	}
	return rows.Err()
}

func streamPayableRows(ctx context.Context, tx pgx.Tx, dst io.Writer) error {
	rows, err := tx.Query(ctx, dashboardPayableRowsSQL, dashboardFieldMaxBytes, dashboardRecordMaxBytes, dashboardDetailRowLimit)
	if err != nil {
		return err
	}
	defer rows.Close()
	first := true
	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return err
		}
		var row application.DashboardPayableRow
		var oversized bool
		if err := rows.Scan(&row.Supplier, &row.Document, &row.DueDate, &row.Value, &row.Category, &row.Status, &oversized); err != nil {
			return err
		}
		if oversized {
			return ErrSnapshotRecordTooLarge
		}
		if !first {
			if err := writeAll(dst, []byte{','}); err != nil {
				return err
			}
		}
		encoded, err := json.Marshal(row)
		if err != nil {
			return err
		}
		if err := writeAll(dst, encoded); err != nil {
			return err
		}
		if err := flushDashboardOutput(dst); err != nil {
			return err
		}
		first = false
	}
	return rows.Err()
}

func streamCashMovementRows(ctx context.Context, tx pgx.Tx, dst io.Writer, asOf time.Time, correlationID string) error {
	businessDate := domain.BusinessDate(asOf)
	monthStart := time.Date(businessDate.Year(), businessDate.Month(), 1, 0, 0, 0, 0, time.UTC)
	monthEnd := monthStart.AddDate(0, 1, 0)
	rows, err := tx.Query(ctx, dashboardCashMovementRowsSQL,
		correlationID, monthStart.Format("2006-01-02"), monthEnd.Format("2006-01-02"),
		dashboardDetailRowLimit, dashboardFieldMaxBytes, dashboardRecordMaxBytes,
	)
	if err != nil {
		return err
	}
	defer rows.Close()
	first := true
	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return err
		}
		var row application.DashboardCashMovementRow
		var oversized bool
		if err := rows.Scan(&row.Date, &row.Account, &row.Origin, &row.Value, &oversized); err != nil {
			return err
		}
		if oversized {
			return ErrSnapshotRecordTooLarge
		}
		if !first {
			if err := writeAll(dst, []byte{','}); err != nil {
				return err
			}
		}
		encoded, err := json.Marshal(row)
		if err != nil {
			return err
		}
		if err := writeAll(dst, encoded); err != nil {
			return err
		}
		if err := flushDashboardOutput(dst); err != nil {
			return err
		}
		first = false
	}
	return rows.Err()
}

func writeAll(dst io.Writer, data []byte) error {
	for len(data) > 0 {
		count, err := dst.Write(data)
		if err != nil {
			return err
		}
		if count <= 0 || count > len(data) {
			return io.ErrShortWrite
		}
		data = data[count:]
	}
	return nil
}

func flushDashboardOutput(dst io.Writer) error {
	if flusher, ok := dst.(interface{ Flush() error }); ok {
		return flusher.Flush()
	}
	return nil
}

// Cross-source receivable matches use the approved customer-name + gross-value
// rule. Dates are intentionally excluded. Pair equal occurrences one-to-one so
// repeated sales within either source remain separate; when sources disagree
// on multiplicity, the larger source count is retained. Nuvem Pago is the
// representative row for matched pairs because it carries the projected
// settlement value/date; the Bling row is not added a second time.
const dashboardEligibleReceivablesCTE = `
latest_daily_receivable_snapshot AS (
  SELECT b.id AS sync_batch_id, b.connection_id, b.correlation_id
    FROM integration_sync_batches b
    JOIN integration_connections c ON c.id = b.connection_id
   WHERE c.provider = 'BLING'
     AND b.resource = 'contas.receber'
     AND b.correlation_id IS NOT NULL
     AND b.status IN ('SUCCESS', 'PARTIAL')
     AND b.data_stage = 'NORMALIZED'
   ORDER BY b.finished_at DESC, b.id DESC
   LIMIT 1
), latest_payment_method_snapshot AS (
  SELECT b.id AS sync_batch_id, b.connection_id
    FROM integration_sync_batches b
    JOIN integration_connections c ON c.id = b.connection_id
   WHERE c.provider = 'BLING'
     AND b.resource = 'formas-pagamentos'
     AND b.connection_id = (SELECT connection_id FROM latest_daily_receivable_snapshot)
     AND b.status = 'SUCCESS'
     AND b.data_stage = 'NORMALIZED'
   ORDER BY b.finished_at DESC, b.id DESC
   LIMIT 1
), eligible_receivables AS (
  SELECT r.*,
         COALESCE(payment_method_record.payload->'list'->>'descricao', payment_method_record.payload->'detail'->>'descricao', '') AS mapped_payment_method,
		CASE
		  WHEN payment_method_record.payload->'detail'->>'tipoPagamento' IN ('17', '20') THEN 'PIX'
		  WHEN payment_method_record.payload->'detail'->>'tipoPagamento' = '15' THEN 'BOLETO'
		  WHEN payment_method_record.payload->'detail'->>'tipoPagamento' IN ('3', '4') OR payment_method_record.payload->'detail' ? 'dadosCartao' THEN 'CARD'
		  WHEN payment_method_record.payload->'detail'->>'tipoPagamento' = '16' THEN 'BANK_DEPOSIT'
		  WHEN payment_method_record.payload->'detail'->>'tipoPagamento' = '18' THEN 'DIGITAL_WALLET'
		  WHEN LOWER(COALESCE(NULLIF(r.payment_method, ''), '')) LIKE '%pix%' THEN 'PIX'
		  WHEN LOWER(COALESCE(NULLIF(r.payment_method, ''), '')) LIKE '%boleto%' THEN 'BOLETO'
		  WHEN LOWER(COALESCE(NULLIF(r.payment_method, ''), '')) LIKE '%cart%'
		    OR LOWER(COALESCE(NULLIF(r.payment_method, ''), '')) LIKE '%credit%'
		    OR LOWER(COALESCE(NULLIF(r.payment_method, ''), '')) LIKE '%debit%' THEN 'CARD'
		  ELSE 'UNCLASSIFIED'
		END AS mapped_payment_group,
         CASE
           WHEN r.source_system = 'NUVEM_PAGO' THEN r.net_amount
           WHEN r.source_system = 'BLING'
            AND terms.fee_rate_known
            AND terms.fixed_fee_known
            AND r.gross_amount IS NOT NULL
            AND COALESCE(r.open_balance, r.gross_amount) >= 0
           THEN GREATEST(
             COALESCE(r.open_balance, r.gross_amount)
             - ROUND(
                 COALESCE(r.open_balance, r.gross_amount) * terms.fee_rate / 100
                 + terms.fixed_fee, 2
               ),
             0
           )
           ELSE NULL
         END AS liquid_amount,
         COALESCE(NULLIF(regexp_replace(translate(lower(btrim(c.name)), 'áàâãäéèêëíìîïóòõôöúùûüçñ', 'aaaaaeeeeiiiiooooouuuucn'), '[[:space:]]+', ' ', 'g'), ''),
                  NULLIF(regexp_replace(translate(lower(btrim(rr.payload->>'customer_name')), 'áàâãäéèêëíìîïóòõôöúùûüçñ', 'aaaaaeeeeiiiiooooouuuucn'), '[[:space:]]+', ' ', 'g'), '')) AS customer_match_name,
         COALESCE(r.due_date, r.expected_receipt_date) AS effective_due_date
    FROM receivables r
    LEFT JOIN latest_payment_method_snapshot payment_batch
      ON payment_batch.connection_id = r.connection_id
    LEFT JOIN bling_payment_method_terms terms
      ON terms.connection_id = r.connection_id
     AND terms.source_id = r.source_payment_method_id::text
     AND terms.sync_batch_id = payment_batch.sync_batch_id
		LEFT JOIN raw_records payment_method_record ON payment_method_record.id = terms.raw_record_id
    LEFT JOIN contacts c ON c.id = r.customer_id
    LEFT JOIN raw_records rr ON rr.id = r.raw_record_id
   WHERE (r.source_system = 'NUVEM_PAGO' AND r.business_type = 'B2C' AND r.status = 'PROJECTED')
      OR (r.source_system = 'BLING'
          AND r.status IN ('OPEN', 'PARTIALLY_PAID')
          AND COALESCE(r.open_balance, r.gross_amount, 0) > 0
          AND (r.source_entity <> 'bling.conta_receber' OR EXISTS (
            SELECT 1
              FROM latest_daily_receivable_snapshot latest
              JOIN receivable_sync_snapshot_rows membership ON membership.sync_batch_id = latest.sync_batch_id
             WHERE membership.receivable_id = r.id
          )))
), ranked_receivables AS (
  SELECT er.*,
         row_number() OVER (
           PARTITION BY customer_match_name, gross_amount, source_system
           ORDER BY source_entity, source_id, id
         ) AS source_match_ordinal
    FROM eligible_receivables er
), deduplicated_receivables AS (
  SELECT bling.*
    FROM ranked_receivables bling
   WHERE bling.source_system = 'BLING'
     AND (bling.customer_match_name IS NULL OR NOT EXISTS (
       SELECT 1
         FROM ranked_receivables nuvem
        WHERE nuvem.source_system = 'NUVEM_PAGO'
          AND nuvem.customer_match_name = bling.customer_match_name
          AND nuvem.gross_amount = bling.gross_amount
          AND nuvem.source_match_ordinal = bling.source_match_ordinal
     ))
  UNION ALL
  SELECT nuvem.*
    FROM ranked_receivables nuvem
   WHERE nuvem.source_system = 'NUVEM_PAGO'
)
`

const dashboardReceivablesByMethodSQL = `WITH ` + dashboardEligibleReceivablesCTE + `, scoped_receivables AS (
  SELECT *
    FROM eligible_receivables
   WHERE ($1::boolean AND source_system = 'BLING')
      OR ($2::boolean AND source_system = 'NUVEM_PAGO')
), scoped_ranked_receivables AS (
  SELECT er.*,
         row_number() OVER (
           PARTITION BY customer_match_name, gross_amount, source_system
           ORDER BY source_entity, source_id, id
         ) AS source_match_ordinal
    FROM scoped_receivables er
), scoped_deduplicated_receivables AS (
  SELECT bling.*
    FROM scoped_ranked_receivables bling
   WHERE bling.source_system = 'BLING'
     AND (bling.customer_match_name IS NULL OR NOT EXISTS (
       SELECT 1
         FROM scoped_ranked_receivables nuvem
        WHERE nuvem.source_system = 'NUVEM_PAGO'
          AND nuvem.customer_match_name = bling.customer_match_name
          AND nuvem.gross_amount = bling.gross_amount
          AND nuvem.source_match_ordinal = bling.source_match_ordinal
     ))
  UNION ALL
  SELECT nuvem.*
    FROM scoped_ranked_receivables nuvem
   WHERE nuvem.source_system = 'NUVEM_PAGO'
), classified AS (
  SELECT id, source_system, liquid_amount,
         CASE WHEN source_system = 'BLING' THEN mapped_payment_group ELSE
           CASE
             WHEN LOWER(COALESCE(NULLIF(payment_method, ''), '')) LIKE '%pix%' THEN 'PIX'
             WHEN LOWER(COALESCE(NULLIF(payment_method, ''), '')) LIKE '%boleto%' THEN 'BOLETO'
             WHEN LOWER(COALESCE(NULLIF(payment_method, ''), '')) LIKE '%cart%'
               OR LOWER(COALESCE(NULLIF(payment_method, ''), '')) LIKE '%credit%'
               OR LOWER(COALESCE(NULLIF(payment_method, ''), '')) LIKE '%debit%' THEN 'CARD'
             ELSE 'UNCLASSIFIED'
           END
         END AS payment_group
    FROM scoped_deduplicated_receivables
)
SELECT
  COALESCE(SUM(liquid_amount) FILTER (WHERE payment_group = 'PIX'), 0)::text, COUNT(id) FILTER (WHERE payment_group = 'PIX'),
  COALESCE(SUM(liquid_amount) FILTER (WHERE payment_group = 'BOLETO'), 0)::text, COUNT(id) FILTER (WHERE payment_group = 'BOLETO'),
  COALESCE(SUM(liquid_amount) FILTER (WHERE payment_group = 'CARD'), 0)::text, COUNT(id) FILTER (WHERE payment_group = 'CARD'),
  COALESCE(SUM(liquid_amount) FILTER (WHERE payment_group = 'BANK_DEPOSIT'), 0)::text, COUNT(id) FILTER (WHERE payment_group = 'BANK_DEPOSIT'),
  COALESCE(SUM(liquid_amount) FILTER (WHERE payment_group = 'DIGITAL_WALLET'), 0)::text, COUNT(id) FILTER (WHERE payment_group = 'DIGITAL_WALLET'),
  COALESCE(SUM(liquid_amount) FILTER (WHERE payment_group = 'UNCLASSIFIED'), 0)::text, COUNT(id) FILTER (WHERE payment_group = 'UNCLASSIFIED'),
  (($1::boolean AND EXISTS (SELECT 1 FROM latest_daily_receivable_snapshot))
   OR EXISTS (
     SELECT 1
       FROM integration_sync_batches b
       JOIN integration_connections c ON c.id = b.connection_id
      WHERE c.provider = 'NUVEM_PAGO'
        AND b.resource = 'nuvem_pago_recebimentos_futuros_csv_v1'
        AND b.status IN ('SUCCESS', 'PARTIAL')
        AND b.data_stage = 'NORMALIZED'
   ) AND $2::boolean) AS has_normalized_source
FROM classified
`

func readReceivablesByMethod(ctx context.Context, tx pgx.Tx, blingFresh, nuvemFutureFresh bool) (application.DashboardReceivablesByMethod, error) {
	var values [6]string
	var counts [6]int64
	var hasNormalizedSource bool
	err := tx.QueryRow(ctx, dashboardReceivablesByMethodSQL, blingFresh, nuvemFutureFresh).Scan(
		&values[0], &counts[0], &values[1], &counts[1], &values[2], &counts[2],
		&values[3], &counts[3], &values[4], &counts[4], &values[5], &counts[5], &hasNormalizedSource,
	)
	if err != nil {
		return application.DashboardReceivablesByMethod{}, err
	}
	state := "UNAVAILABLE"
	source := "BLING + NUVEM_PAGO"
	if hasNormalizedSource {
		// Keep showing the latest normalized report totals when today's sync
		// fails; the page already displays the last sync time. Never replace
		// known report amounts with dashes or a fabricated zero.
		state = "CONFIRMED"
	}
	return application.DashboardReceivablesByMethod{
		Pix:           metric(values[0], counts[0], state, source),
		Boleto:        metric(values[1], counts[1], state, source),
		Card:          metric(values[2], counts[2], state, source),
		BankDeposit:   metric(values[3], counts[3], state, source),
		DigitalWallet: metric(values[4], counts[4], state, source),
		Unclassified:  metric(values[5], counts[5], state, source),
	}, nil
}

const dashboardSelectedItauReceiptCTE = `WITH latest_api_receivable_batch AS (
  SELECT batch.status AS batch_status, batch.data_stage AS batch_data_stage
    FROM integration_sync_batches batch
    JOIN integration_connections connection ON connection.id = batch.connection_id
   WHERE connection.provider = 'BLING'
     AND batch.resource = 'contas.receber'
     AND batch.finished_at IS NOT NULL
   ORDER BY batch.finished_at DESC, batch.id DESC
   LIMIT 1
), latest_financial_accounts_batch AS (
  SELECT batch.id, batch.status AS batch_status, batch.data_stage AS batch_data_stage
    FROM integration_sync_batches batch
    JOIN integration_connections connection ON connection.id = batch.connection_id
   WHERE connection.provider = 'BLING'
     AND batch.resource = 'contas-contabeis'
     AND batch.finished_at IS NOT NULL
   ORDER BY batch.finished_at DESC, batch.id DESC
   LIMIT 1
), selected_itau_account AS (
  SELECT CASE WHEN COUNT(*) = 1 THEN MIN(identity.source_id) ELSE '' END AS source_id
    FROM bling_financial_account_identities identity
   WHERE identity.sync_batch_id = (
     SELECT id FROM latest_financial_accounts_batch
      WHERE batch_status = 'SUCCESS' AND batch_data_stage = 'NORMALIZED'
   )
     AND (LOWER(identity.description) LIKE '%itau%' OR LOWER(identity.description) LIKE '%itaú%')
)
`

const dashboardReceivablesReceivedSummarySQL = dashboardSelectedItauReceiptCTE + `, selected_source AS (
  SELECT CASE
           WHEN EXISTS (SELECT 1 FROM latest_api_receivable_batch WHERE batch_status = 'SUCCESS' AND batch_data_stage = 'NORMALIZED')
            AND (SELECT source_id <> '' FROM selected_itau_account) THEN 'bling_conta_receber_bordero_receipt_v1'
           ELSE ''
         END AS source_entity
)
SELECT COALESCE(SUM(receipt.amount) FILTER (
         WHERE receipt.receipt_date >= $1::date AND receipt.receipt_date < $2::date
       ), 0)::text,
       COUNT(receipt.id) FILTER (
         WHERE receipt.receipt_date >= $1::date AND receipt.receipt_date < $2::date
       ),
       COUNT(receipt.id),
       (SELECT source_entity <> '' FROM selected_source)
  FROM receipts receipt
  JOIN raw_records source ON source.id = receipt.raw_record_id
 CROSS JOIN selected_source
 CROSS JOIN selected_itau_account
 WHERE receipt.source_system = 'BLING'
   AND receipt.source_entity = selected_source.source_entity
   AND receipt.status = 'CONFIRMED'
   AND source.payload->>'financial_account_source_id' = selected_itau_account.source_id
`

const dashboardReceivableReceiptRowsSQL = dashboardSelectedItauReceiptCTE + `, selected_source AS (
  SELECT CASE
           WHEN EXISTS (SELECT 1 FROM latest_api_receivable_batch WHERE batch_status = 'SUCCESS' AND batch_data_stage = 'NORMALIZED')
            AND (SELECT source_id <> '' FROM selected_itau_account) THEN 'bling_conta_receber_bordero_receipt_v1'
           ELSE ''
         END AS source_entity
)
SELECT COALESCE(to_char(receipt.receipt_date, 'YYYY-MM-DD'), ''),
       COALESCE(raw.payload->>'customer_name', ''),
       COALESCE(raw.payload->>'external_document', receipt.source_id),
       COALESCE(raw.payload->>'payment_method', ''),
       receipt.amount::text,
       octet_length(COALESCE(raw.payload->>'customer_name', ''))::bigint > $2 OR
       octet_length(COALESCE(raw.payload->>'external_document', receipt.source_id))::bigint > $2 OR
       octet_length(COALESCE(raw.payload->>'payment_method', ''))::bigint > $2 OR
       octet_length(receipt.amount::text)::bigint > $2 OR
       octet_length(COALESCE(raw.payload->>'customer_name', ''))::bigint +
       octet_length(COALESCE(raw.payload->>'external_document', receipt.source_id))::bigint +
       octet_length(COALESCE(raw.payload->>'payment_method', ''))::bigint +
       octet_length(receipt.amount::text)::bigint > $3
  FROM receipts receipt
  JOIN raw_records raw ON raw.id = receipt.raw_record_id
 CROSS JOIN selected_source
 CROSS JOIN selected_itau_account
 WHERE receipt.source_system = 'BLING'
   AND receipt.source_entity = selected_source.source_entity
   AND receipt.status = 'CONFIRMED'
   AND raw.payload->>'financial_account_source_id' = selected_itau_account.source_id
 ORDER BY receipt.receipt_date DESC, receipt.source_id
 LIMIT $1
`

const dashboardStreamSummarySQL = `WITH ` + dashboardEligibleReceivablesCTE + `, r AS (
  SELECT
    COALESCE(SUM(liquid_amount), 0)::text AS total_value,
    COUNT(id) AS total_count,
    COALESCE((SELECT SUM(liquid_amount) FROM eligible_receivables WHERE source_system = 'BLING'), 0)::text AS bling_value,
    (SELECT COUNT(id) FROM eligible_receivables WHERE source_system = 'BLING') AS bling_count,
    COALESCE(SUM(liquid_amount) FILTER (
      WHERE source_system = 'NUVEM_PAGO' AND business_type = 'B2C' AND status = 'PROJECTED'
    ), 0)::text AS future_value,
    COUNT(id) FILTER (
      WHERE source_system = 'NUVEM_PAGO' AND business_type = 'B2C' AND status = 'PROJECTED'
    ) AS future_count,
    COALESCE(SUM(liquid_amount) FILTER (
      WHERE COALESCE(open_balance, gross_amount) > 0 AND effective_due_date < $1::date
    ), 0)::text AS overdue_value,
    COUNT(id) FILTER (
      WHERE COALESCE(open_balance, gross_amount) > 0 AND effective_due_date < $1::date
    ) AS overdue_count
    ,COALESCE((SELECT SUM(liquid_amount) FROM eligible_receivables
      WHERE source_system = 'BLING' AND COALESCE(open_balance, gross_amount) > 0 AND effective_due_date < $1::date
    ), 0)::text AS bling_overdue_value,
    (SELECT COUNT(id) FROM eligible_receivables
      WHERE source_system = 'BLING' AND COALESCE(open_balance, gross_amount) > 0 AND effective_due_date < $1::date
    ) AS bling_overdue_count
  FROM deduplicated_receivables
), due90_candidates AS (
  SELECT *
    FROM eligible_receivables
   WHERE COALESCE(open_balance, liquid_amount) > 0
     AND effective_due_date >= $1::date AND effective_due_date < ($1::date + 90)
     AND UPPER(status) IN ('OPEN', 'PARTIALLY_PAID')
), due90_ranked AS (
  SELECT candidate.*,
         row_number() OVER (
           PARTITION BY customer_match_name, gross_amount, source_system
           ORDER BY source_entity, source_id, id
         ) AS source_match_ordinal
    FROM due90_candidates candidate
), due90_deduplicated AS (
  SELECT bling.*
    FROM due90_ranked bling
   WHERE bling.source_system = 'BLING'
     AND (bling.customer_match_name IS NULL OR NOT EXISTS (
       SELECT 1 FROM due90_ranked nuvem
        WHERE nuvem.source_system = 'NUVEM_PAGO'
          AND nuvem.customer_match_name = bling.customer_match_name
          AND nuvem.gross_amount = bling.gross_amount
          AND nuvem.source_match_ordinal = bling.source_match_ordinal
     ))
  UNION ALL
  SELECT nuvem.*
    FROM due90_ranked nuvem
   WHERE nuvem.source_system = 'NUVEM_PAGO'
), due90 AS (
  SELECT COALESCE(SUM(liquid_amount), 0)::text AS value,
         COUNT(id) AS count,
         COALESCE(SUM(liquid_amount) FILTER (WHERE source_system = 'BLING'), 0)::text AS bling_value,
         COUNT(id) FILTER (WHERE source_system = 'BLING') AS bling_count,
         COALESCE(SUM(liquid_amount) FILTER (WHERE source_system = 'NUVEM_PAGO'), 0)::text AS nuvem_value,
         COUNT(id) FILTER (WHERE source_system = 'NUVEM_PAGO') AS nuvem_count,
         COALESCE(SUM(liquid_amount) FILTER (WHERE effective_due_date < ($1::date + 30)), 0)::text AS due30_value,
         COUNT(id) FILTER (WHERE effective_due_date < ($1::date + 30)) AS due30_count,
         COALESCE(SUM(liquid_amount) FILTER (WHERE source_system = 'BLING' AND effective_due_date < ($1::date + 30)), 0)::text AS due30_bling_value,
         COUNT(id) FILTER (WHERE source_system = 'BLING' AND effective_due_date < ($1::date + 30)) AS due30_bling_count,
         COALESCE(SUM(liquid_amount) FILTER (WHERE source_system = 'NUVEM_PAGO' AND effective_due_date < ($1::date + 30)), 0)::text AS due30_nuvem_value,
         COUNT(id) FILTER (WHERE source_system = 'NUVEM_PAGO' AND effective_due_date < ($1::date + 30)) AS due30_nuvem_count
    FROM due90_deduplicated
), cash_snapshot AS (
  SELECT b.id AS sync_batch_id, b.connection_id, b.status
    FROM integration_sync_batches b
    JOIN integration_connections c ON c.id = b.connection_id
   WHERE c.provider = 'BLING'
     AND b.resource = 'caixas'
     AND b.correlation_id = $4
     AND b.status IN ('SUCCESS', 'PARTIAL')
     AND b.data_stage = 'NORMALIZED'
   ORDER BY b.finished_at DESC, b.id DESC
   LIMIT 1
), reconciled_cash_snapshot AS (
  SELECT b.id AS sync_batch_id, b.connection_id
    FROM integration_sync_batches b
   WHERE b.resource = 'caixas.conciliadas'
     AND b.correlation_id = $4
     AND b.status = 'SUCCESS'
     AND b.data_stage = 'NORMALIZED'
   ORDER BY b.finished_at DESC, b.id DESC
   LIMIT 1
), rc AS (
  SELECT
    COALESCE(SUM(amount) FILTER (
      WHERE direction = 'INFLOW'
        AND movement_date >= $2::date AND movement_date < $3::date
    ), 0)::text AS month_value,
    COUNT(id) FILTER (
      WHERE direction = 'INFLOW'
        AND movement_date >= $2::date AND movement_date < $3::date
    ) AS month_count,
    COUNT(id) FILTER (WHERE direction = 'INFLOW') AS total_count
  FROM (SELECT 1) seed
  LEFT JOIN cash_snapshot cash ON true
  LEFT JOIN reconciled_cash_snapshot reconciled ON reconciled.connection_id = cash.connection_id
  LEFT JOIN bling_cash_movement_reconciled_snapshot_rows membership
    ON membership.sync_batch_id = reconciled.sync_batch_id
   AND membership.connection_id = cash.connection_id
  LEFT JOIN bling_cash_movements movement
    ON movement.sync_batch_id = cash.sync_batch_id
   AND movement.source_id = membership.source_id
), latest_daily_payable_snapshot AS (
  SELECT b.id AS sync_batch_id
    FROM integration_sync_batches b
    JOIN integration_connections c ON c.id = b.connection_id
   WHERE c.provider = 'BLING'
     AND b.resource = 'contas.pagar'
     AND b.correlation_id IS NOT NULL
     AND b.status IN ('SUCCESS', 'PARTIAL')
     AND b.data_stage = 'NORMALIZED'
   ORDER BY b.finished_at DESC, b.id DESC
   LIMIT 1
), p AS (
  SELECT
    COALESCE(SUM(open_balance), 0)::text AS total_value,
    COUNT(id) AS total_count,
    COALESCE(SUM(open_balance) FILTER (
      WHERE due_date = $1::date
        AND UPPER(status) IN ('1', '3', 'OPEN', 'PARTIALLY_PAID')
    ), 0)::text AS today_value,
    COUNT(id) FILTER (
      WHERE due_date = $1::date
        AND UPPER(status) IN ('1', '3', 'OPEN', 'PARTIALLY_PAID')
    ) AS today_count,
    COALESCE(SUM(open_balance) FILTER (
      WHERE open_balance <> 0 AND due_date < $1::date
        AND UPPER(status) IN ('1', '3', 'OPEN', 'PARTIALLY_PAID')
    ), 0)::text AS overdue_value,
    COUNT(id) FILTER (
      WHERE open_balance <> 0 AND due_date < $1::date
        AND UPPER(status) IN ('1', '3', 'OPEN', 'PARTIALLY_PAID')
    ) AS overdue_count,
    COALESCE(SUM(open_balance) FILTER (
      WHERE due_date > $1::date AND due_date < ($1::date + 8)
        AND UPPER(status) IN ('1', '3', 'OPEN', 'PARTIALLY_PAID')
    ), 0)::text AS due_next_7_days_value,
    COUNT(id) FILTER (
      WHERE due_date > $1::date AND due_date < ($1::date + 8)
        AND UPPER(status) IN ('1', '3', 'OPEN', 'PARTIALLY_PAID')
    ) AS due_next_7_days_count
    ,COALESCE(SUM(open_balance) FILTER (
      WHERE due_date >= $1::date AND due_date < ($1::date + 90)
        AND UPPER(status) IN ('1', '3', 'OPEN', 'PARTIALLY_PAID')
    ), 0)::text AS due_next_90_days_value,
    COUNT(id) FILTER (
      WHERE due_date >= $1::date AND due_date < ($1::date + 90)
        AND UPPER(status) IN ('1', '3', 'OPEN', 'PARTIALLY_PAID')
    ) AS due_next_90_days_count,
    COALESCE(SUM(open_balance) FILTER (
      WHERE due_date >= $1::date AND due_date < ($1::date + 30)
        AND UPPER(status) IN ('1', '3', 'OPEN', 'PARTIALLY_PAID')
    ), 0)::text AS due_next_30_days_value,
    COUNT(id) FILTER (
      WHERE due_date >= $1::date AND due_date < ($1::date + 30)
        AND UPPER(status) IN ('1', '3', 'OPEN', 'PARTIALLY_PAID')
    ) AS due_next_30_days_count
  FROM payables pw
  WHERE pw.open_balance <> 0
    AND UPPER(pw.status) IN ('1', '3', 'OPEN', 'PARTIALLY_PAID')
    AND (pw.source_entity <> 'bling.conta_pagar' OR EXISTS (
      SELECT 1
        FROM latest_daily_payable_snapshot latest
        JOIN payable_sync_snapshot_rows membership ON membership.sync_batch_id = latest.sync_batch_id
       WHERE membership.payable_id = pw.id
    ))
), pm AS (
  SELECT
    COALESCE(SUM(-amount) FILTER (
      WHERE direction = 'OUTFLOW'
        AND movement_date >= $2::date AND movement_date < $3::date
    ), 0)::text AS month_value,
    COUNT(id) FILTER (
      WHERE direction = 'OUTFLOW'
        AND movement_date >= $2::date AND movement_date < $3::date
    ) AS month_count,
    COUNT(id) FILTER (WHERE direction = 'OUTFLOW') AS total_count
  FROM (SELECT 1) seed
  LEFT JOIN cash_snapshot cash ON true
  LEFT JOIN reconciled_cash_snapshot reconciled ON reconciled.connection_id = cash.connection_id
  LEFT JOIN bling_cash_movement_reconciled_snapshot_rows membership
    ON membership.sync_batch_id = reconciled.sync_batch_id
   AND membership.connection_id = cash.connection_id
  LEFT JOIN bling_cash_movements movement
    ON movement.sync_batch_id = cash.sync_batch_id
   AND movement.source_id = membership.source_id
), last_bling_sync AS (
  SELECT MAX(b.finished_at) AS finished_at
    FROM integration_sync_batches b
    JOIN integration_connections c ON c.id = b.connection_id
   WHERE c.provider = 'BLING'
     AND b.status IN ('SUCCESS', 'PARTIAL')
), current_daily_bling_batches AS (
  SELECT DISTINCT ON (b.resource) b.resource, b.finished_at, b.status
    FROM integration_sync_batches b
    JOIN integration_connections c ON c.id = b.connection_id
   WHERE c.provider = 'BLING'
     AND b.correlation_id = $4
     AND b.resource IN ('contas.receber', 'contas.pagar', 'caixas', 'caixas.conciliadas')
     AND b.status IN ('SUCCESS', 'PARTIAL')
     AND b.data_stage = 'NORMALIZED'
   ORDER BY b.resource, b.finished_at DESC NULLS LAST, b.id DESC
), current_daily_bling_sync AS (
  SELECT
    MAX(b.finished_at) FILTER (WHERE b.resource = 'contas.receber') AS receivables_finished_at,
    COALESCE(BOOL_OR(b.status = 'PARTIAL') FILTER (WHERE b.resource = 'contas.receber'), false) AS receivables_partial,
    MAX(b.finished_at) FILTER (WHERE b.resource = 'contas.pagar') AS payables_finished_at,
    COALESCE(BOOL_OR(b.status = 'PARTIAL') FILTER (WHERE b.resource = 'contas.pagar'), false) AS payables_partial,
    MAX(b.finished_at) FILTER (WHERE b.resource = 'caixas') AS cash_movements_finished_at,
    COALESCE(BOOL_OR(b.status = 'PARTIAL') FILTER (WHERE b.resource = 'caixas'), false) AS cash_movements_partial,
    MAX(b.finished_at) FILTER (WHERE b.resource = 'caixas.conciliadas') AS reconciled_cash_movements_finished_at,
    COALESCE(BOOL_OR(b.status = 'PARTIAL') FILTER (WHERE b.resource = 'caixas.conciliadas'), false) AS reconciled_cash_movements_partial
    ,NOT EXISTS (
      SELECT 1
        FROM integration_sync_batches nuvem
        JOIN integration_connections nuvem_connection ON nuvem_connection.id = nuvem.connection_id
       WHERE nuvem_connection.provider = 'NUVEM_PAGO'
         AND nuvem.resource = 'nuvem_pago_recebimentos_futuros_csv_v1'
         AND nuvem.started_at >= ($1::date::timestamp AT TIME ZONE 'America/Sao_Paulo')
         AND nuvem.status = 'SUCCESS'
         AND nuvem.data_stage = 'NORMALIZED'
    ) AS nuvem_future_partial
    FROM (SELECT 1) seed
    LEFT JOIN current_daily_bling_batches b ON true
)
SELECT r.total_value, r.total_count, r.future_value, r.future_count,
       rc.month_value, rc.month_count, rc.total_count,
       r.overdue_value, r.overdue_count,
       p.total_value, p.total_count, p.today_value, p.today_count,
       p.overdue_value, p.overdue_count,
       pm.month_value, pm.month_count, pm.total_count,
       last_bling_sync.finished_at,
       current_daily_bling_sync.receivables_finished_at,
       current_daily_bling_sync.payables_finished_at,
       current_daily_bling_sync.payables_partial,
       current_daily_bling_sync.cash_movements_finished_at,
       current_daily_bling_sync.cash_movements_partial,
       p.due_next_7_days_value, p.due_next_7_days_count,
       due90.value, due90.count,
       due90.due30_value, due90.due30_count,
       p.due_next_90_days_value, p.due_next_90_days_count,
       p.due_next_30_days_value, p.due_next_30_days_count,
       current_daily_bling_sync.nuvem_future_partial,
       r.bling_value, r.bling_count, r.bling_overdue_value, r.bling_overdue_count,
       due90.bling_value, due90.bling_count, due90.nuvem_value, due90.nuvem_count,
       due90.due30_bling_value, due90.due30_bling_count, due90.due30_nuvem_value, due90.due30_nuvem_count,
       current_daily_bling_sync.receivables_partial,
       current_daily_bling_sync.reconciled_cash_movements_finished_at,
       current_daily_bling_sync.reconciled_cash_movements_partial
FROM r CROSS JOIN due90 CROSS JOIN rc CROSS JOIN p CROSS JOIN pm CROSS JOIN last_bling_sync CROSS JOIN current_daily_bling_sync
`

const dashboardReceivableRowsSQL = `
WITH ` + dashboardEligibleReceivablesCTE + `
SELECT CASE WHEN limits.exceeds_limit THEN '' ELSE row_data.customer END,
       CASE WHEN limits.exceeds_limit THEN '' ELSE row_data.origin END,
       CASE WHEN limits.exceeds_limit THEN '' ELSE row_data.payment_method END,
       CASE WHEN limits.exceeds_limit THEN '' ELSE row_data.payment_group END,
       CASE WHEN limits.exceeds_limit THEN '' ELSE row_data.due_date END,
       CASE WHEN limits.exceeds_limit THEN '' ELSE row_data.gross_value END,
       CASE WHEN limits.exceeds_limit THEN '' ELSE row_data.net_value END,
       CASE WHEN limits.exceeds_limit THEN '' ELSE row_data.open_balance END,
       CASE WHEN limits.exceeds_limit THEN '' ELSE row_data.status END,
       limits.exceeds_limit
  FROM (SELECT * FROM eligible_receivables
         WHERE source_system = 'BLING'
           AND source_entity = 'bling.conta_receber'
           AND COALESCE(open_balance, gross_amount, 0) > 0
           AND liquid_amount > 0
           AND status IN ('OPEN', 'PARTIALLY_PAID')
         ORDER BY CASE WHEN effective_due_date >= $1::date THEN 0 ELSE 1 END,
                  CASE WHEN effective_due_date >= $1::date THEN effective_due_date END ASC NULLS LAST,
                  effective_due_date DESC NULLS LAST,
                  source_id
         LIMIT $4) er
  LEFT JOIN contacts c ON c.id = er.customer_id
  LEFT JOIN raw_records rr ON rr.id = er.raw_record_id
 CROSS JOIN LATERAL (
   SELECT COALESCE(c.name, rr.payload->>'customer_name', '') AS customer,
          CASE er.source_system WHEN 'NUVEM_PAGO' THEN 'Nuvem Pago' WHEN 'BLING' THEN 'Bling' ELSE er.source_system END AS origin,
          COALESCE(NULLIF(er.payment_method, ''), NULLIF(er.mapped_payment_method, ''), '') AS payment_method,
          COALESCE(er.mapped_payment_group, 'UNCLASSIFIED') AS payment_group,
          COALESCE(to_char(er.effective_due_date, 'YYYY-MM-DD'), '') AS due_date,
          COALESCE(er.gross_amount::text, '') AS gross_value,
          COALESCE(er.liquid_amount::text, '') AS net_value,
          COALESCE(er.open_balance::text, '') AS open_balance,
          COALESCE(er.status, '') AS status
 ) AS row_data
 CROSS JOIN LATERAL (
   SELECT
     octet_length(row_data.customer)::bigint > $2 OR
     octet_length(row_data.origin)::bigint > $2 OR
     octet_length(row_data.payment_method)::bigint > $2 OR
     octet_length(row_data.payment_group)::bigint > $2 OR
     octet_length(row_data.due_date)::bigint > $2 OR
     octet_length(row_data.gross_value)::bigint > $2 OR
     octet_length(row_data.net_value)::bigint > $2 OR
     octet_length(row_data.open_balance)::bigint > $2 OR
     octet_length(row_data.status)::bigint > $2 OR
     octet_length(row_data.customer)::bigint + octet_length(row_data.origin)::bigint +
     octet_length(row_data.payment_method)::bigint +
     octet_length(row_data.payment_group)::bigint +
     octet_length(row_data.due_date)::bigint + octet_length(row_data.gross_value)::bigint +
     octet_length(row_data.net_value)::bigint + octet_length(row_data.open_balance)::bigint +
     octet_length(row_data.status)::bigint > $3 AS exceeds_limit
 ) AS limits
`

const dashboardPayableRowsSQL = `
WITH latest_daily_payable_snapshot AS (
  SELECT b.id AS sync_batch_id
    FROM integration_sync_batches b
    JOIN integration_connections c ON c.id = b.connection_id
   WHERE c.provider = 'BLING'
     AND b.resource = 'contas.pagar'
     AND b.correlation_id IS NOT NULL
     AND b.status IN ('SUCCESS', 'PARTIAL')
     AND b.data_stage = 'NORMALIZED'
   ORDER BY b.finished_at DESC, b.id DESC
   LIMIT 1
)
SELECT CASE WHEN limits.exceeds_limit THEN '' ELSE row_data.supplier END,
       CASE WHEN limits.exceeds_limit THEN '' ELSE row_data.document END,
       CASE WHEN limits.exceeds_limit THEN '' ELSE row_data.due_date END,
       CASE WHEN limits.exceeds_limit THEN '' ELSE row_data.value END,
       CASE WHEN limits.exceeds_limit THEN '' ELSE row_data.category END,
       CASE WHEN limits.exceeds_limit THEN '' ELSE row_data.status END,
       limits.exceeds_limit
  FROM (SELECT * FROM payables pw
         WHERE pw.open_balance <> 0
           AND pw.source_system = 'BLING'
           AND pw.source_entity = 'bling.conta_pagar'
           AND UPPER(pw.status) IN ('1', '3', 'OPEN', 'PARTIALLY_PAID')
           AND EXISTS (
             SELECT 1
               FROM latest_daily_payable_snapshot latest
               JOIN payable_sync_snapshot_rows membership ON membership.sync_batch_id = latest.sync_batch_id
              WHERE membership.payable_id = pw.id
           )
           -- The desktop snapshot is intentionally bounded. Prioritize titles
           -- due today or later so old open records cannot consume the 10,000
           -- row window and hide the period selected in T04. Keep the most
           -- recent overdue rows after current/future titles.
           ORDER BY CASE
                      WHEN pw.due_date >= (now() AT TIME ZONE 'America/Sao_Paulo')::date THEN 0
                      ELSE 1
                    END,
                    CASE
                      WHEN pw.due_date >= (now() AT TIME ZONE 'America/Sao_Paulo')::date THEN pw.due_date
                    END ASC NULLS LAST,
                    pw.due_date DESC NULLS LAST,
                    pw.source_id
           LIMIT $3) pw
  LEFT JOIN contacts c ON c.id = pw.supplier_id
 CROSS JOIN LATERAL (
   SELECT COALESCE(c.name, '') AS supplier,
          COALESCE(pw.document, '') AS document,
          COALESCE(to_char(pw.due_date, 'YYYY-MM-DD'), '') AS due_date,
          COALESCE(pw.open_balance::text, '') AS value,
          COALESCE(pw.category, '') AS category,
          COALESCE(pw.status, '') AS status
 ) AS row_data
 CROSS JOIN LATERAL (
   SELECT
     octet_length(row_data.supplier)::bigint > $1 OR
     octet_length(row_data.document)::bigint > $1 OR
     octet_length(row_data.due_date)::bigint > $1 OR
     octet_length(row_data.value)::bigint > $1 OR
     octet_length(row_data.category)::bigint > $1 OR
     octet_length(row_data.status)::bigint > $1 OR
     octet_length(row_data.supplier)::bigint + octet_length(row_data.document)::bigint +
     octet_length(row_data.due_date)::bigint + octet_length(row_data.value)::bigint +
     octet_length(row_data.category)::bigint + octet_length(row_data.status)::bigint > $2 AS exceeds_limit
 ) AS limits
`

const dashboardCashMovementRowsSQL = `
WITH daily_snapshot AS (
  SELECT b.id AS sync_batch_id, b.connection_id
    FROM integration_sync_batches b
    JOIN integration_connections c ON c.id = b.connection_id
   WHERE c.provider = 'BLING'
     AND b.resource = 'caixas'
     AND b.correlation_id = $1
     AND b.status IN ('SUCCESS', 'PARTIAL')
     AND b.data_stage = 'NORMALIZED'
   ORDER BY b.finished_at DESC, b.id DESC
   LIMIT 1
), reconciled_snapshot AS (
  SELECT b.id AS sync_batch_id, b.connection_id
    FROM integration_sync_batches b
   WHERE b.resource = 'caixas.conciliadas'
     AND b.correlation_id = $1
     AND b.status = 'SUCCESS'
     AND b.data_stage = 'NORMALIZED'
   ORDER BY b.finished_at DESC, b.id DESC
   LIMIT 1
), movement_rows AS (
  SELECT movement.movement_date::text AS movement_date,
         COALESCE(movement.account_name, '') AS account_name,
         COALESCE(movement.origin_type, '') AS origin_type,
         movement.amount::text AS amount
    FROM bling_cash_movements movement
    JOIN daily_snapshot snapshot
      ON snapshot.sync_batch_id = movement.sync_batch_id
    JOIN reconciled_snapshot reconciled
      ON reconciled.connection_id = snapshot.connection_id
    JOIN bling_cash_movement_reconciled_snapshot_rows membership
      ON membership.sync_batch_id = reconciled.sync_batch_id
     AND membership.connection_id = reconciled.connection_id
     AND membership.source_id = movement.source_id
   WHERE movement.direction = 'INFLOW'
     AND movement.movement_date >= $2::date
     AND movement.movement_date < $3::date
   ORDER BY movement.movement_date, movement.source_id
   LIMIT $4
)
SELECT CASE WHEN bounds.exceeds_limit THEN '' ELSE movement_rows.movement_date END,
       CASE WHEN bounds.exceeds_limit THEN '' ELSE movement_rows.account_name END,
       CASE WHEN bounds.exceeds_limit THEN '' ELSE movement_rows.origin_type END,
       CASE WHEN bounds.exceeds_limit THEN '' ELSE movement_rows.amount END,
       bounds.exceeds_limit
  FROM movement_rows
 CROSS JOIN LATERAL (
   SELECT octet_length(movement_rows.movement_date)::bigint > $5 OR
          octet_length(movement_rows.account_name)::bigint > $5 OR
          octet_length(movement_rows.origin_type)::bigint > $5 OR
          octet_length(movement_rows.amount)::bigint > $5 OR
          octet_length(movement_rows.movement_date)::bigint +
          octet_length(movement_rows.account_name)::bigint +
          octet_length(movement_rows.origin_type)::bigint +
          octet_length(movement_rows.amount)::bigint > $6 AS exceeds_limit
 ) AS bounds
`
