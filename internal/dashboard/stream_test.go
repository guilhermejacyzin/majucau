package dashboard

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"majucau.local/financial-intelligence/internal/application"
	"majucau.local/financial-intelligence/internal/domain"
	"majucau.local/financial-intelligence/internal/scheduler"
)

type scriptedDashboardDB struct {
	tx      pgx.Tx
	options pgx.TxOptions
}

func (db *scriptedDashboardDB) BeginTx(_ context.Context, options pgx.TxOptions) (pgx.Tx, error) {
	db.options = options
	return db.tx, nil
}

type scriptedDashboardTx struct {
	pgx.Tx
	summary      pgx.Row
	distribution pgx.Row
	summaryArgs  []any
	queryArgs    [][]any
	queryRows    []pgx.Rows
	committed    bool
}

func (tx *scriptedDashboardTx) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	if query == dashboardReceivablesReceivedSummarySQL {
		return scriptedDashboardSummaryRow{values: []any{"0.0000", int64(0), int64(0), false}}
	}
	if query == dashboardReceivablesByMethodSQL {
		if tx.distribution != nil {
			return tx.distribution
		}
		return scriptedDashboardSummaryRow{values: []any{"0.0000", int64(0), "0.0000", int64(0), "0.0000", int64(0), "0.0000", int64(0), "0.0000", int64(0), "0.0000", int64(0), false}}
	}
	if strings.Contains(query, "SELECT checkpoint.connection_id::text") {
		// Most scripted dashboard cases do not seed an approved opening-balance
		// checkpoint. Exercise the production no-checkpoint path without treating
		// the query as the dashboard summary row.
		return scriptedDashboardErrorRow{err: pgx.ErrNoRows}
	}
	if strings.Contains(query, "HAVING COUNT(DISTINCT b.resource) = 3") {
		asOf, ok := args[0].(time.Time)
		if !ok {
			return scriptedDashboardSummaryRow{values: []any{nil}}
		}
		correlationID, err := dailyBlingCorrelationID(asOf)
		if err != nil {
			return scriptedDashboardSummaryRow{values: []any{nil}}
		}
		return scriptedDashboardSummaryRow{values: []any{correlationID}}
	}
	tx.summaryArgs = append([]any(nil), args...)
	return tx.summary
}

type scriptedDashboardErrorRow struct{ err error }

func (row scriptedDashboardErrorRow) Scan(...any) error { return row.err }

func (tx *scriptedDashboardTx) Query(_ context.Context, query string, args ...any) (pgx.Rows, error) {
	if query == dashboardReceivableReceiptRowsSQL {
		return &emptyDashboardRows{}, nil
	}
	if query == dashboardReceivableRowsSQL || query == dashboardPayableRowsSQL {
		tx.queryArgs = append(tx.queryArgs, append([]any(nil), args...))
		if len(tx.queryRows) == 0 {
			return nil, pgx.ErrNoRows
		}
		rows := tx.queryRows[0]
		tx.queryRows = tx.queryRows[1:]
		return rows, nil
	}
	if query == dashboardCashMovementRowsSQL {
		tx.queryArgs = append(tx.queryArgs, append([]any(nil), args...))
		if len(tx.queryRows) == 0 {
			return &emptyDashboardRows{}, nil
		}
		rows := tx.queryRows[0]
		tx.queryRows = tx.queryRows[1:]
		return rows, nil
	}
	if strings.Contains(query, "WITH daily AS (") || strings.Contains(query, "SELECT kind, flow_date, direction, amount") {
		// T02 reads forecast rows directly from the normalized receivable/payable
		// snapshots. Keep the scripted fixture empty unless a test supplies rows.
		return &emptyDashboardRows{}, nil
	}
	if strings.Contains(query, "bling_financial_account_identities") || strings.Contains(query, "SELECT DISTINCT m.account_source_id, m.account_name") {
		// The first streaming query resolves the two configured Bling bank
		// identities. The fixture has no accounts, so the flow is unavailable.
		return &emptyDashboardRows{}, nil
	}
	tx.queryArgs = append(tx.queryArgs, append([]any(nil), args...))
	if len(tx.queryRows) == 0 {
		return nil, pgx.ErrNoRows
	}
	rows := tx.queryRows[0]
	tx.queryRows = tx.queryRows[1:]
	return rows, nil
}

type emptyDashboardRows struct{ pgx.Rows }

func (*emptyDashboardRows) Close()            {}
func (*emptyDashboardRows) Err() error        { return nil }
func (*emptyDashboardRows) Next() bool        { return false }
func (*emptyDashboardRows) Scan(...any) error { return pgx.ErrNoRows }

func (tx *scriptedDashboardTx) Commit(context.Context) error {
	tx.committed = true
	return nil
}

func (*scriptedDashboardTx) Rollback(context.Context) error { return nil }

type scriptedDashboardSummaryRow struct{ values []any }

func (row scriptedDashboardSummaryRow) Scan(dest ...any) error {
	if len(dest) != len(row.values) {
		return fmt.Errorf("scripted summary has %d columns, scan expects %d", len(row.values), len(dest))
	}
	for index, value := range row.values {
		switch target := dest[index].(type) {
		case *string:
			converted, ok := value.(string)
			if !ok {
				return fmt.Errorf("scripted summary column %d has type %T, want string", index, value)
			}
			*target = converted
		case *int64:
			converted, ok := value.(int64)
			if !ok {
				return fmt.Errorf("scripted summary column %d has type %T, want int64", index, value)
			}
			*target = converted
		case *bool:
			converted, ok := value.(bool)
			if !ok {
				return fmt.Errorf("scripted summary column %d has type %T, want bool", index, value)
			}
			*target = converted
		case *pgtype.Timestamptz:
			if value == nil {
				*target = pgtype.Timestamptz{}
				continue
			}
			converted, ok := value.(time.Time)
			if !ok {
				return fmt.Errorf("scripted summary column %d has type %T, want time.Time", index, value)
			}
			*target = pgtype.Timestamptz{Time: converted, Valid: true}
		default:
			return fmt.Errorf("scripted summary column %d has unsupported target %T", index, dest[index])
		}
	}
	return nil
}

type dashboardRowValues struct {
	fields    []string
	oversized bool
}

type scriptedDashboardRows struct {
	pgx.Rows
	values []dashboardRowValues
	index  int
}

func (rows *scriptedDashboardRows) Next() bool {
	if rows.index >= len(rows.values) {
		return false
	}
	rows.index++
	return true
}

func (rows *scriptedDashboardRows) Scan(dest ...any) error {
	if rows.index == 0 || rows.index > len(rows.values) || len(dest) < 2 || len(dest) > 10 {
		return pgx.ErrNoRows
	}
	value := rows.values[rows.index-1]
	if oversized, ok := dest[len(dest)-1].(*bool); ok && value.oversized {
		*oversized = true
		return nil
	}
	stringCount := len(dest) - 1
	if len(value.fields) != stringCount {
		return pgx.ErrNoRows
	}
	for index := 0; index < stringCount; index++ {
		target, ok := dest[index].(*string)
		if !ok {
			return pgx.ErrNoRows
		}
		*target = value.fields[index]
	}
	oversized, ok := dest[len(dest)-1].(*bool)
	if !ok {
		return pgx.ErrNoRows
	}
	*oversized = value.oversized
	return nil
}

func (*scriptedDashboardRows) Close()     {}
func (*scriptedDashboardRows) Err() error { return nil }

func TestReadReceivablesByMethodKeepsLastNormalizedReportValues(t *testing.T) {
	tx := &scriptedDashboardTx{distribution: scriptedDashboardSummaryRow{values: []any{
		"100.00", int64(2), "0.00", int64(0), "250.00", int64(3), "0.00", int64(0), "0.00", int64(0), "50.00", int64(1), true,
	}}}
	got, err := readReceivablesByMethod(context.Background(), tx, true, true)
	if err != nil {
		t.Fatalf("readReceivablesByMethod() error = %v", err)
	}
	if got.Pix.Value != "100.00" || got.Pix.Count != 2 || got.Card.Value != "250.00" || got.Unclassified.Value != "50.00" {
		t.Fatalf("payment-method totals = %+v, want liquid amounts from the complete selected snapshot", got)
	}
	if got.Pix.State != "CONFIRMED" || got.Pix.SourceSystem != "BLING + NUVEM_PAGO" {
		t.Fatalf("normalized report values should stay visible even if the daily refresh is stale, got %+v", got.Pix)
	}
	unavailableTx := &scriptedDashboardTx{distribution: scriptedDashboardSummaryRow{values: []any{
		"0.00", int64(0), "0.00", int64(0), "0.00", int64(0), "0.00", int64(0), "0.00", int64(0), "0.00", int64(0), false,
	}}}
	unavailable, err := readReceivablesByMethod(context.Background(), unavailableTx, false, false)
	if err != nil || unavailable.Pix.State != "UNAVAILABLE" || unavailable.Pix.Value != "" {
		t.Fatalf("stale sources must not be presented as current payment-method totals, metric=%+v err=%v", unavailable.Pix, err)
	}
}

func TestWriteDashboardSnapshotStreamsRowsInReadOnlyTransaction(t *testing.T) {
	asOf := time.Date(2026, 9, 21, 12, 0, 0, 0, time.UTC)
	tx := &scriptedDashboardTx{
		summary: scriptedDashboardSummaryRow{values: dashboardSummaryValues()},
		queryRows: []pgx.Rows{
			&scriptedDashboardRows{values: []dashboardRowValues{{fields: []string{"Cliente", "Nuvem Pago", "", "CARD", "2026-09-22", "40.0000", "39.0000", "", "PROJECTED"}}}},
			&scriptedDashboardRows{values: []dashboardRowValues{{fields: []string{"Fornecedor", "NF-1", "2026-09-23", "-80.0000", "Insumos", "OPEN"}}}},
			&scriptedDashboardRows{values: []dashboardRowValues{{fields: []string{"2026-09-12", "Itaú", "Recebimento", "125.0000"}}}},
		},
	}
	db := &scriptedDashboardDB{tx: tx}
	reader := &Reader{db: db, now: func() time.Time { return asOf }}
	var output bytes.Buffer

	if err := reader.WriteDashboardSnapshot(context.Background(), &output); err != nil {
		t.Fatalf("WriteDashboardSnapshot() error = %v", err)
	}
	var snapshot application.DashboardSnapshot
	if err := json.Unmarshal(output.Bytes(), &snapshot); err != nil {
		t.Fatalf("stream output is not valid snapshot JSON: %v", err)
	}
	wantLastSync := time.Date(2026, 9, 20, 15, 30, 0, 0, time.UTC)
	if !snapshot.AsOf.Equal(asOf) || snapshot.DataState != "PARTIAL" || snapshot.Receivables.Value != "100.0000" || snapshot.ReceivablesDueNext90Days.Value != "40.0000" || snapshot.PayablesDueNext7Days.Value != "-35.0000" || snapshot.PayablesDueNext7Days.Count != 2 || snapshot.PayablesDueNext90Days.Value != "-75.0000" || snapshot.PayablesDueNext90Days.Count != 3 || snapshot.LastBlingSyncAt == nil || !snapshot.LastBlingSyncAt.Equal(wantLastSync) {
		t.Fatalf("unexpected snapshot summary: %+v", snapshot)
	}
	if len(snapshot.ReceivableRows) != 1 || snapshot.ReceivableRows[0].Customer != "Cliente" || len(snapshot.PayableRows) != 1 || snapshot.PayableRows[0].Supplier != "Fornecedor" || len(snapshot.CashMovementRows) != 1 || snapshot.CashMovementRows[0].Value != "125.0000" {
		t.Fatalf("detail rows were not streamed into the snapshot: %+v", snapshot)
	}
	wantOptions := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	if db.options != wantOptions || !tx.committed {
		t.Fatalf("transaction options/commit = %#v/%t, want %#v/true", db.options, tx.committed, wantOptions)
	}
	wantDates := []any{"2026-09-21", "2026-09-01", "2026-10-01", expectedDailyCorrelation(t, asOf)}
	if !reflect.DeepEqual(tx.summaryArgs, wantDates) {
		t.Fatalf("summary date arguments = %#v, want %#v", tx.summaryArgs, wantDates)
	}
	wantLimits := []any{"2026-09-21", dashboardFieldMaxBytes, dashboardRecordMaxBytes, dashboardDetailRowLimit}
	wantPayableLimits := []any{dashboardFieldMaxBytes, dashboardRecordMaxBytes, dashboardDetailRowLimit}
	wantMovementArgs := []any{expectedDailyCorrelation(t, asOf), "2026-09-01", "2026-10-01", dashboardDetailRowLimit, dashboardFieldMaxBytes, dashboardRecordMaxBytes}
	if len(tx.queryArgs) != 3 || !reflect.DeepEqual(tx.queryArgs[0], wantLimits) || !reflect.DeepEqual(tx.queryArgs[1], wantPayableLimits) || !reflect.DeepEqual(tx.queryArgs[2], wantMovementArgs) {
		t.Fatalf("detail query arguments = %#v, want two bounded detail queries and cash movement args %#v", tx.queryArgs, wantMovementArgs)
	}
}

func TestReadStreamSummaryUsesBusinessDateAtUtcMonthBoundary(t *testing.T) {
	cases := []struct {
		instant   time.Time
		date      string
		monthFrom string
		monthTo   string
	}{
		{instant: time.Date(2026, 3, 1, 2, 59, 0, 0, time.UTC), date: "2026-02-28", monthFrom: "2026-02-01", monthTo: "2026-03-01"},
		{instant: time.Date(2026, 3, 1, 3, 0, 0, 0, time.UTC), date: "2026-03-01", monthFrom: "2026-03-01", monthTo: "2026-04-01"},
	}
	for _, tc := range cases {
		t.Run(tc.date, func(t *testing.T) {
			tx := &scriptedDashboardTx{summary: scriptedDashboardSummaryRow{values: emptyDashboardSummaryValues()}}
			snapshot, err := readStreamSummary(context.Background(), tx, tc.instant)
			if err != nil {
				t.Fatal(err)
			}
			wantDates := []any{tc.date, tc.monthFrom, tc.monthTo, expectedDailyCorrelation(t, tc.instant)}
			if !reflect.DeepEqual(tx.summaryArgs, wantDates) {
				t.Fatalf("date arguments = %#v, want %#v", tx.summaryArgs, wantDates)
			}
			if !snapshot.AsOf.Equal(tc.instant) || snapshot.AsOf.Location() != time.UTC {
				t.Fatalf("as_of = %s (%s), want %s UTC", snapshot.AsOf, snapshot.AsOf.Location(), tc.instant)
			}
		})
	}
}

func TestWriteDashboardSnapshotHidesBlingDataUntilTodaysScheduledLoadCompletes(t *testing.T) {
	asOf := time.Date(2026, 9, 21, 13, 0, 0, 0, time.UTC)
	values := dashboardSummaryValues()
	values[19], values[20], values[22] = nil, nil, nil
	values[34] = true // The same-day Nuvem import is not complete either.
	tx := &scriptedDashboardTx{summary: scriptedDashboardSummaryRow{values: values}}
	reader := &Reader{db: &scriptedDashboardDB{tx: tx}, now: func() time.Time { return asOf }}
	var output bytes.Buffer
	if err := reader.WriteDashboardSnapshot(context.Background(), &output); err != nil {
		t.Fatalf("WriteDashboardSnapshot() error = %v", err)
	}
	var snapshot application.DashboardSnapshot
	if err := json.Unmarshal(output.Bytes(), &snapshot); err != nil {
		t.Fatalf("stream output is not valid snapshot JSON: %v", err)
	}
	if snapshot.Receivables.State != "UNAVAILABLE" || snapshot.Receivables.Value != "" || snapshot.Payables.State != "UNAVAILABLE" || snapshot.Payables.Value != "" {
		t.Fatalf("stale Bling metrics were exposed: receivables=%+v payables=%+v", snapshot.Receivables, snapshot.Payables)
	}
	if snapshot.LastBlingSyncAt == nil || snapshot.LastBlingSyncAt.Equal(asOf) {
		t.Fatalf("last successful synchronization should remain visible as its actual old time: %v", snapshot.LastBlingSyncAt)
	}
	if len(snapshot.ReceivableRows) != 0 || len(snapshot.PayableRows) != 0 || len(tx.queryArgs) != 0 {
		t.Fatalf("stale detail rows were streamed: receivables=%d payables=%d queries=%d", len(snapshot.ReceivableRows), len(snapshot.PayableRows), len(tx.queryArgs))
	}
}

func TestReadStreamSummaryKeepsEmptySourcesUnavailableInsteadOfZero(t *testing.T) {
	tx := &scriptedDashboardTx{summary: scriptedDashboardSummaryRow{values: emptyDashboardSummaryValues()}}
	snapshot, err := readStreamSummary(context.Background(), tx, time.Date(2026, 10, 18, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("readStreamSummary() error = %v", err)
	}
	if snapshot.DataState != "UNAVAILABLE" {
		t.Fatalf("data_state = %q, want UNAVAILABLE", snapshot.DataState)
	}
	if snapshot.LastBlingSyncAt != nil {
		t.Fatalf("last_bling_sync_at = %v, want nil when no successful sync exists", snapshot.LastBlingSyncAt)
	}
	metrics := []struct {
		name   string
		metric application.DashboardMetric
	}{
		{name: "receivables", metric: snapshot.Receivables},
		{name: "future B2C", metric: snapshot.FutureB2C},
		{name: "receipts this month", metric: snapshot.ReceiptsMonth},
		{name: "receivables overdue", metric: snapshot.ReceivablesOverdue},
		{name: "receivables due next 90 days", metric: snapshot.ReceivablesDueNext90Days},
		{name: "receivables due next 30 days", metric: snapshot.ReceivablesDueNext30Days},
		{name: "payables", metric: snapshot.Payables},
		{name: "payables due today", metric: snapshot.PayablesDueToday},
		{name: "payables overdue", metric: snapshot.PayablesOverdue},
		{name: "payables due next 7 days", metric: snapshot.PayablesDueNext7Days},
		{name: "payables due next 90 days", metric: snapshot.PayablesDueNext90Days},
		{name: "payables due next 30 days", metric: snapshot.PayablesDueNext30Days},
		{name: "payments this month", metric: snapshot.PaymentsMonth},
	}
	for _, item := range metrics {
		if item.metric.State != "UNAVAILABLE" || item.metric.Value != "" || item.metric.Count != 0 {
			t.Errorf("%s = %+v, want unavailable with no value or count", item.name, item.metric)
		}
	}
}

func TestReadStreamSummaryShowsOnlyFreshNuvemReceivablesAsPartial(t *testing.T) {
	asOf := time.Date(2026, 11, 2, 16, 0, 0, 0, time.UTC)
	values := emptyDashboardSummaryValues()
	// Old blended totals must not leak into the partial cards when Bling has
	// not completed today's normalized import. The current Nuvem import is net.
	values[0], values[1] = "999999.0000", int64(900)   // stale mixed total
	values[2], values[3] = "148970.0400", int64(635)   // current Nuvem future subtotal
	values[26], values[27] = "999999.0000", int64(900) // stale blended 90-day total
	values[28], values[29] = "999999.0000", int64(900) // stale blended 30-day total
	values[34] = false                                 // successful, normalized Nuvem import today
	values[35], values[36] = "900000.0000", int64(200) // stale Bling total, ignored
	values[37], values[38] = "0.0000", int64(0)
	values[39], values[40] = "800000.0000", int64(100) // stale Bling 90-day subtotal, ignored
	values[41], values[42] = "148970.0400", int64(635)
	values[43], values[44] = "700000.0000", int64(100) // stale Bling 30-day subtotal, ignored
	values[45], values[46] = "148970.0400", int64(635)
	tx := &scriptedDashboardTx{summary: scriptedDashboardSummaryRow{values: values}}
	snapshot, err := readStreamSummary(context.Background(), tx, asOf)
	if err != nil {
		t.Fatalf("readStreamSummary() error = %v", err)
	}
	for _, item := range []struct {
		name   string
		metric application.DashboardMetric
	}{
		{name: "receivables", metric: snapshot.Receivables},
		{name: "receivables due next 90 days", metric: snapshot.ReceivablesDueNext90Days},
		{name: "receivables due next 30 days", metric: snapshot.ReceivablesDueNext30Days},
	} {
		if item.metric.State != "PARTIAL" || item.metric.Value != "148970.0400" || item.metric.Count != 635 {
			t.Errorf("%s = %+v, want only the current Nuvem subtotal marked partial", item.name, item.metric)
		}
	}
}

func TestReadStreamSummaryConfirmsZeroAfterSuccessfulNormalizedBlingAndNuvemLoad(t *testing.T) {
	finishedAt := time.Date(2026, 10, 19, 13, 15, 0, 0, time.UTC)
	asOf := time.Date(2026, 10, 19, 16, 0, 0, 0, time.UTC)
	values := emptyDashboardSummaryValues()
	values[18], values[19], values[20], values[22] = finishedAt, finishedAt, finishedAt, finishedAt
	values[len(values)-2] = finishedAt // Same-day reconciled-cash snapshot completed too.
	values[34] = false                 // Same-day Nuvem import completed successfully.
	values[len(values)-1] = false      // Bling receivables import is not partial.
	tx := &scriptedDashboardTx{summary: scriptedDashboardSummaryRow{values: values}}
	snapshot, err := readStreamSummary(context.Background(), tx, asOf)
	if err != nil {
		t.Fatalf("readStreamSummary() error = %v", err)
	}
	if snapshot.DataState != "PARTIAL" {
		t.Fatalf("data_state = %q, want PARTIAL after a successful empty source load", snapshot.DataState)
	}
	for _, item := range []struct {
		name   string
		metric application.DashboardMetric
	}{
		{name: "receivables", metric: snapshot.Receivables},
		{name: "receivables due next 90 days", metric: snapshot.ReceivablesDueNext90Days},
		{name: "receivables due next 30 days", metric: snapshot.ReceivablesDueNext30Days},
		{name: "receipts this month", metric: snapshot.ReceiptsMonth},
		{name: "payables", metric: snapshot.Payables},
		{name: "payables due next 90 days", metric: snapshot.PayablesDueNext90Days},
		{name: "payables due next 30 days", metric: snapshot.PayablesDueNext30Days},
		{name: "payables due today", metric: snapshot.PayablesDueToday},
		{name: "payables overdue", metric: snapshot.PayablesOverdue},
		{name: "payables due next 7 days", metric: snapshot.PayablesDueNext7Days},
		{name: "payments this month", metric: snapshot.PaymentsMonth},
	} {
		if item.metric.State != "CONFIRMED" || item.metric.Value != "0.0000" || item.metric.Count != 0 {
			t.Errorf("%s = %+v, want confirmed zero after successful daily load", item.name, item.metric)
		}
	}
	if snapshot.FutureB2C.State != "UNAVAILABLE" || snapshot.FutureB2C.Value != "" {
		t.Fatalf("Nuvem Pago future source should retain its independent availability: %+v", snapshot.FutureB2C)
	}
}

func TestReadStreamSummaryDoesNotTreatRawOnlyBlingPagesAsConfirmedZero(t *testing.T) {
	finishedAt := time.Date(2026, 10, 19, 13, 15, 0, 0, time.UTC)
	asOf := time.Date(2026, 10, 19, 16, 0, 0, 0, time.UTC)
	values := emptyDashboardSummaryValues()
	values[18] = finishedAt // The RAW sync itself completed successfully.
	tx := &scriptedDashboardTx{summary: scriptedDashboardSummaryRow{values: values}}
	snapshot, err := readStreamSummary(context.Background(), tx, asOf)
	if err != nil {
		t.Fatalf("readStreamSummary() error = %v", err)
	}
	if snapshot.LastBlingSyncAt == nil || !snapshot.LastBlingSyncAt.Equal(finishedAt) {
		t.Fatalf("last RAW sync time = %v, want %s", snapshot.LastBlingSyncAt, finishedAt)
	}
	for _, item := range []struct {
		name   string
		metric application.DashboardMetric
	}{
		{name: "receivables", metric: snapshot.Receivables},
		{name: "receipts this month", metric: snapshot.ReceiptsMonth},
		{name: "payables", metric: snapshot.Payables},
		{name: "payments this month", metric: snapshot.PaymentsMonth},
	} {
		if item.metric.State != "UNAVAILABLE" || item.metric.Value != "" {
			t.Errorf("%s = %+v, want unavailable until RAW pages are normalized", item.name, item.metric)
		}
	}
}

func TestReadStreamSummaryUsesCashMovementSyncForReceiptAndPaymentMetrics(t *testing.T) {
	finishedAt := time.Date(2026, 10, 19, 13, 15, 0, 0, time.UTC)
	asOf := time.Date(2026, 10, 19, 16, 0, 0, 0, time.UTC)
	values := emptyDashboardSummaryValues()
	values[18], values[19], values[20] = finishedAt, finishedAt, finishedAt
	tx := &scriptedDashboardTx{summary: scriptedDashboardSummaryRow{values: values}}
	snapshot, err := readStreamSummary(context.Background(), tx, asOf)
	if err != nil {
		t.Fatalf("readStreamSummary() error = %v", err)
	}
	if snapshot.Receivables.State != "PARTIAL" || snapshot.Payables.State != "CONFIRMED" {
		t.Fatalf("receivables should stay partial until the same-day Nuvem source succeeds, while payables follow Bling: %+v / %+v", snapshot.Receivables, snapshot.Payables)
	}
	if snapshot.ReceiptsMonth.State != "UNAVAILABLE" || snapshot.PaymentsMonth.State != "UNAVAILABLE" {
		t.Fatalf("cash movement metrics must stay unavailable without a normalized caixas load: %+v / %+v", snapshot.ReceiptsMonth, snapshot.PaymentsMonth)
	}
}

func TestReadStreamSummaryMarksCashFlowOutflowsNegativeAndUsesReconciledTotals(t *testing.T) {
	finishedAt := time.Date(2026, 11, 2, 13, 0, 0, 0, time.UTC)
	asOf := time.Date(2026, 11, 2, 16, 0, 0, 0, time.UTC)
	values := dashboardSummaryValues()
	values[15], values[16], values[17] = "-125.5000", int64(1), int64(1)
	values[22], values[23] = finishedAt, true
	tx := &scriptedDashboardTx{summary: scriptedDashboardSummaryRow{values: values}}
	snapshot, err := readStreamSummary(context.Background(), tx, asOf)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.PaymentsMonth.State != "CONFIRMED" || snapshot.PaymentsMonth.Value != "-125.5000" || snapshot.PaymentsMonth.Count != 1 {
		t.Fatalf("payments month = %+v, want one confirmed reconciled outflow of -125.5000", snapshot.PaymentsMonth)
	}
	if snapshot.ReceiptsMonth.State != "CONFIRMED" {
		t.Fatalf("receipts month = %+v, want same confirmed reconciled cash source", snapshot.ReceiptsMonth)
	}
}

func TestReadStreamSummaryShowsNormalizedPayablesWithCategoryGapAsPartial(t *testing.T) {
	finishedAt := time.Date(2026, 11, 2, 13, 0, 0, 0, time.UTC)
	values := dashboardSummaryValues()
	values[20], values[21] = finishedAt, true
	tx := &scriptedDashboardTx{summary: scriptedDashboardSummaryRow{values: values}}
	snapshot, err := readStreamSummary(context.Background(), tx, time.Date(2026, 11, 2, 16, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("readStreamSummary() error = %v", err)
	}
	if snapshot.Payables.State != "PARTIAL" || snapshot.Payables.Value != "-80.0000" || snapshot.Payables.Count != 2 {
		t.Fatalf("payables = %+v, want visible negative outflow marked PARTIAL", snapshot.Payables)
	}
	if snapshot.PayablesDueNext7Days.State != "PARTIAL" {
		t.Fatalf("payables due in seven days = %+v, want PARTIAL", snapshot.PayablesDueNext7Days)
	}
}

func TestDashboardDetailStreamsUseExplicitBounds(t *testing.T) {
	cases := []struct {
		name       string
		stream     func(context.Context, pgx.Tx, io.Writer) error
		fields     []string
		firstKey   string
		firstValue string
	}{
		{name: "receivables", stream: streamReceivableRows, fields: []string{"Cliente", "Bling", "Cartão", "CARD", "2026-10-04", "100.00", "100.00", "75.00", "OPEN"}, firstKey: "customer", firstValue: "Cliente"},
		{name: "payables", stream: streamPayableRows, fields: []string{"Fornecedor", "NF-1", "2026-10-04", "-100.00", "Insumos", "OPEN"}, firstKey: "supplier", firstValue: "Fornecedor"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rows := &scriptedDashboardRows{values: []dashboardRowValues{{fields: tc.fields}}}
			tx := &scriptedDashboardTx{queryRows: []pgx.Rows{rows}}
			var output bytes.Buffer
			if err := tc.stream(context.Background(), tx, &output); err != nil {
				t.Fatalf("stream() error = %v", err)
			}
			wantLimits := []any{dashboardFieldMaxBytes, dashboardRecordMaxBytes, dashboardDetailRowLimit}
			if tc.name == "receivables" {
				wantLimits = []any{domain.BusinessDate(time.Now().UTC()).Format("2006-01-02"), dashboardFieldMaxBytes, dashboardRecordMaxBytes, dashboardDetailRowLimit}
			}
			if len(tx.queryArgs) != 1 || !reflect.DeepEqual(tx.queryArgs[0], wantLimits) {
				t.Fatalf("query limits = %#v, want %#v", tx.queryArgs, wantLimits)
			}
			var records []map[string]string
			if err := json.Unmarshal([]byte("["+output.String()+"]"), &records); err != nil {
				t.Fatalf("stream output is not valid JSON: %v", err)
			}
			if len(records) != 1 || records[0][tc.firstKey] != tc.firstValue {
				t.Fatalf("unexpected streamed records: %#v", records)
			}
			if tc.name == "receivables" && records[0]["open_balance"] != "75.00" {
				t.Fatalf("receivable open balance = %q, want exact remaining balance 75.00", records[0]["open_balance"])
			}
		})
	}
}

func TestDashboardDetailStreamsRejectOversizedRecordsBeforeWritingThem(t *testing.T) {
	for _, tc := range []struct {
		name   string
		stream func(context.Context, pgx.Tx, io.Writer) error
	}{
		{name: "receivables", stream: streamReceivableRows},
		{name: "payables", stream: streamPayableRows},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := &scriptedDashboardRows{values: []dashboardRowValues{{oversized: true}}}
			tx := &scriptedDashboardTx{queryRows: []pgx.Rows{rows}}
			var output bytes.Buffer
			err := tc.stream(context.Background(), tx, &output)
			if err != ErrSnapshotRecordTooLarge {
				t.Fatalf("stream() error = %v, want %v", err, ErrSnapshotRecordTooLarge)
			}
			if output.Len() != 0 {
				t.Fatalf("oversized row was written: %q", output.String())
			}
		})
	}
}

func TestWriteDashboardSnapshotFailsClosedWithoutDatabase(t *testing.T) {
	if err := NewReader(nil).WriteDashboardSnapshot(context.Background(), io.Discard); err != ErrDatabaseUnavailable {
		t.Fatalf("WriteDashboardSnapshot() error = %v, want %v", err, ErrDatabaseUnavailable)
	}
}

func dashboardSummaryValues() []any {
	return []any{
		"100.0000", int64(2), "40.0000", int64(1),
		"25.0000", int64(1), int64(3), "5.0000", int64(1),
		"-80.0000", int64(2), "-10.0000", int64(1), "-4.0000", int64(1),
		"30.0000", int64(1), int64(2), time.Date(2026, 9, 20, 15, 30, 0, 0, time.UTC),
		time.Date(2026, 9, 20, 15, 30, 0, 0, time.UTC), time.Date(2026, 9, 20, 15, 30, 0, 0, time.UTC), false, time.Date(2026, 9, 20, 15, 30, 0, 0, time.UTC), false,
		"-35.0000", int64(2), "40.0000", int64(1), "40.0000", int64(1), "-75.0000", int64(3), "-40.0000", int64(2), false,
		"100.0000", int64(2), "5.0000", int64(1), "40.0000", int64(1), "40.0000", int64(1), "5.0000", int64(1), "40.0000", int64(1), false,
		time.Date(2026, 9, 20, 15, 30, 0, 0, time.UTC), false,
	}
}

func emptyDashboardSummaryValues() []any {
	return []any{
		"0.0000", int64(0), "0.0000", int64(0),
		"0.0000", int64(0), int64(0), "0.0000", int64(0),
		"0.0000", int64(0), "0.0000", int64(0), "0.0000", int64(0),
		"0.0000", int64(0), int64(0), nil, nil, nil, false, nil, false,
		"0.0000", int64(0), "0.0000", int64(0), "0.0000", int64(0), "0.0000", int64(0), "0.0000", int64(0), true,
		"0.0000", int64(0), "0.0000", int64(0), "0.0000", int64(0), "0.0000", int64(0), "0.0000", int64(0), "0.0000", int64(0), false,
		nil, false,
	}
}

func expectedDailyCorrelation(t *testing.T, asOf time.Time) any {
	t.Helper()
	schedule, err := scheduler.NewSaoPaulo0930()
	if err != nil {
		t.Fatal(err)
	}
	scheduledAt, err := schedule.LatestRunAtOrBefore(asOf)
	if err != nil {
		t.Fatal(err)
	}
	return scheduler.DailyRunCorrelationID(scheduler.BlingDailyRunScope, scheduledAt).String()
}
