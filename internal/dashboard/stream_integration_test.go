package dashboard

import (
	"bytes"
	"context"
	"encoding/json"
	"math/big"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"majucau.local/financial-intelligence/internal/application"
	"majucau.local/financial-intelligence/internal/scheduler"
)

func TestReadStreamSummaryPostgresRequiresNormalizedDailyStages(t *testing.T) {
	dsn := os.Getenv("MAJUCAU_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set MAJUCAU_TEST_DATABASE_URL to run the PostgreSQL dashboard query test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("create PostgreSQL pool: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping PostgreSQL: %v", err)
	}
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead})
	if err != nil {
		t.Fatalf("begin PostgreSQL transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	asOf := time.Date(2026, 10, 19, 15, 0, 0, 0, time.UTC)
	schedule, err := scheduler.NewSaoPaulo0930()
	if err != nil {
		t.Fatal(err)
	}
	scheduledAt, err := schedule.LatestRunAtOrBefore(asOf)
	if err != nil {
		t.Fatal(err)
	}
	correlationID := scheduler.DailyRunCorrelationID(scheduler.BlingDailyRunScope, scheduledAt)
	for _, statement := range []string{
		`CREATE TEMP TABLE integration_connections (id uuid, provider text) ON COMMIT DROP`,
		`CREATE TEMP TABLE integration_sync_batches (id uuid DEFAULT gen_random_uuid(), connection_id uuid, resource text, started_at timestamptz, finished_at timestamptz, status text, correlation_id uuid, data_stage text) ON COMMIT DROP`,
		`CREATE TEMP TABLE contacts (id uuid, name text) ON COMMIT DROP`,
		`CREATE TEMP TABLE raw_records (id uuid, payload jsonb) ON COMMIT DROP`,
		`CREATE TEMP TABLE receivables (id uuid, connection_id uuid, source_system text, source_entity text, source_id text, business_type text, customer_id uuid, raw_record_id uuid, status text, payment_method text, open_balance numeric, net_amount numeric, gross_amount numeric, due_date date, expected_receipt_date date, source_payment_method_id bigint, source_financial_account_id bigint) ON COMMIT DROP`,
		`CREATE TEMP TABLE receivable_sync_snapshot_rows (sync_batch_id uuid, receivable_id uuid) ON COMMIT DROP`,
		`CREATE TEMP TABLE receipts (id uuid, connection_id uuid, source_system text, source_entity text, source_id text, raw_record_id uuid, status text, receipt_date date, amount numeric) ON COMMIT DROP`,
		`CREATE TEMP TABLE payables (id uuid, connection_id uuid, source_system text, source_entity text, source_id text, source_payment_method_id bigint, source_financial_account_id bigint, open_balance numeric, due_date date, status text) ON COMMIT DROP`,
		`CREATE TEMP TABLE payable_sync_snapshot_rows (sync_batch_id uuid, payable_id uuid) ON COMMIT DROP`,
		`CREATE TEMP TABLE payments (id uuid, source_system text, payment_date date, amount numeric) ON COMMIT DROP`,
		`CREATE TEMP TABLE bling_cash_movements (id uuid, sync_batch_id uuid, source_id text, account_source_id text, account_name text, direction text, source_status text, movement_date date, amount numeric, origin_type text) ON COMMIT DROP`,
		`CREATE TEMP TABLE bling_cash_balance_checkpoints (id uuid DEFAULT gen_random_uuid(), connection_id uuid, account_source_id text, reference_date date, reconciled_amount numeric, source text, created_at timestamptz DEFAULT clock_timestamp()) ON COMMIT DROP`,
		`CREATE TEMP TABLE bling_cash_movement_reconciled_snapshot_rows (sync_batch_id uuid, connection_id uuid, source_id text) ON COMMIT DROP`,
		`CREATE TEMP TABLE bling_financial_account_identities (sync_batch_id uuid, source_id text, description text) ON COMMIT DROP`,
		`CREATE TEMP TABLE bling_payment_method_terms (connection_id uuid, sync_batch_id uuid, raw_record_id uuid, source_id text, destination smallint, fee_rate numeric, fee_rate_known boolean, fixed_fee numeric, fixed_fee_known boolean, settlement_days integer, settlement_known boolean, use_business_days boolean, business_days_known boolean) ON COMMIT DROP`,
	} {
		if _, err := tx.Exec(ctx, statement); err != nil {
			t.Fatalf("create isolated dashboard fixture table: %v", err)
		}
	}
	connectionID := "00000000-0000-4000-8000-000000000001"
	if _, err := tx.Exec(ctx, `INSERT INTO integration_connections (id, provider) VALUES ($1::uuid, 'BLING')`, connectionID); err != nil {
		t.Fatalf("seed isolated Bling connection: %v", err)
	}
	var receivableBatchID, payableBatchID, cashBatchID, reconciledCashBatchID, accountsBatchID, paymentMethodsBatchID string
	for _, resource := range []string{"contas.receber", "contas.pagar", "caixas", "caixas.conciliadas", "contas-contabeis", "formas-pagamentos"} {
		if _, err := tx.Exec(ctx, `
			INSERT INTO integration_sync_batches (connection_id, resource, started_at, finished_at, status, correlation_id, data_stage)
			VALUES ($1::uuid, $2, $3, $4, 'SUCCESS', $5, 'RAW_ONLY')`, connectionID, resource, asOf.Add(-time.Hour), asOf, correlationID); err != nil {
			t.Fatalf("seed successful RAW-only %s batch: %v", resource, err)
		}
		if resource == "contas.pagar" {
			if err := tx.QueryRow(ctx, `SELECT id::text FROM integration_sync_batches WHERE connection_id = $1::uuid AND resource = $2 AND correlation_id = $3`, connectionID, resource, correlationID).Scan(&payableBatchID); err != nil {
				t.Fatalf("read seeded payable batch ID: %v", err)
			}
		}
		if resource == "contas.receber" {
			if err := tx.QueryRow(ctx, `SELECT id::text FROM integration_sync_batches WHERE connection_id = $1::uuid AND resource = $2 AND correlation_id = $3`, connectionID, resource, correlationID).Scan(&receivableBatchID); err != nil {
				t.Fatalf("read seeded receivable batch ID: %v", err)
			}
		}
		if resource == "caixas" {
			if err := tx.QueryRow(ctx, `SELECT id::text FROM integration_sync_batches WHERE connection_id = $1::uuid AND resource = $2 AND correlation_id = $3`, connectionID, resource, correlationID).Scan(&cashBatchID); err != nil {
				t.Fatalf("read seeded cash movement batch ID: %v", err)
			}
		}
		if resource == "caixas.conciliadas" {
			if err := tx.QueryRow(ctx, `SELECT id::text FROM integration_sync_batches WHERE connection_id = $1::uuid AND resource = $2 AND correlation_id = $3`, connectionID, resource, correlationID).Scan(&reconciledCashBatchID); err != nil {
				t.Fatalf("read seeded reconciled cash movement batch ID: %v", err)
			}
		}
		if resource == "contas-contabeis" {
			if err := tx.QueryRow(ctx, `SELECT id::text FROM integration_sync_batches WHERE connection_id = $1::uuid AND resource = $2 AND correlation_id = $3`, connectionID, resource, correlationID).Scan(&accountsBatchID); err != nil {
				t.Fatalf("read seeded financial-account batch ID: %v", err)
			}
		}
		if resource == "formas-pagamentos" {
			if err := tx.QueryRow(ctx, `SELECT id::text FROM integration_sync_batches WHERE connection_id = $1::uuid AND resource = $2 AND correlation_id = $3`, connectionID, resource, correlationID).Scan(&paymentMethodsBatchID); err != nil {
				t.Fatalf("read seeded payment-method batch ID: %v", err)
			}
		}
	}
	snapshot, err := readStreamSummary(ctx, tx, asOf)
	if err != nil {
		t.Fatalf("readStreamSummary() failed against PostgreSQL with RAW-only batches: %v", err)
	}
	if snapshot.LastBlingSyncAt == nil {
		t.Fatal("last RAW sync time is missing")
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
			t.Errorf("%s after successful RAW-only sync = %+v, want unavailable", item.name, item.metric)
		}
	}
	nuvemConnectionID := "00000000-0000-4000-8000-000000000046"
	nuvemRawID := "00000000-0000-4000-8000-000000000042"
	nuvemReceivableID := "00000000-0000-4000-8000-000000000044"
	if _, err := tx.Exec(ctx, `INSERT INTO integration_connections (id, provider) VALUES ($1::uuid, 'NUVEM_PAGO')`, nuvemConnectionID); err != nil {
		t.Fatalf("seed isolated Nuvem Pago connection: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO integration_sync_batches (connection_id, resource, started_at, finished_at, status, data_stage) VALUES ($1::uuid, 'nuvem_pago_recebimentos_futuros_csv_v1', $2, $2, 'SUCCESS', 'NORMALIZED')`, nuvemConnectionID, asOf); err != nil {
		t.Fatalf("seed same-day successful Nuvem Pago load: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO raw_records (id, payload) VALUES ($1::uuid, '{"customer_name":" jose   cliente "}'::jsonb)`, nuvemRawID); err != nil {
		t.Fatalf("seed Nuvem customer name in RAW fixture: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO receivables (id, source_system, source_entity, source_id, business_type, customer_id, raw_record_id, status, payment_method, open_balance, net_amount, gross_amount, due_date, expected_receipt_date)
		VALUES ($1::uuid, 'NUVEM_PAGO', 'nuvem_pago_recebimentos_futuros_csv_v1', 'nuvem-1', 'B2C', NULL, $2::uuid, 'PROJECTED', 'Cartão de crédito', NULL, 97, 100, NULL, $3::date + 20)`, nuvemReceivableID, nuvemRawID, asOf.Format("2006-01-02")); err != nil {
		t.Fatalf("seed current Nuvem future receivable: %v", err)
	}
	snapshot, err = readStreamSummary(ctx, tx, asOf)
	if err != nil {
		t.Fatalf("read summary with current Nuvem and no normalized Bling: %v", err)
	}
	if snapshot.Receivables.State != "PARTIAL" || snapshot.Receivables.Value != "97" || snapshot.Receivables.Count != 1 || snapshot.ReceivablesDueNext90Days.State != "PARTIAL" || snapshot.ReceivablesDueNext90Days.Value != "97" || snapshot.ReceivablesDueNext90Days.Count != 1 || snapshot.ReceivablesDueNext30Days.State != "PARTIAL" || snapshot.ReceivablesDueNext30Days.Value != "97" || snapshot.ReceivablesDueNext30Days.Count != 1 {
		t.Fatalf("current Nuvem subtotal must be visible as partial until Bling completes: total=%+v due90=%+v due30=%+v", snapshot.Receivables, snapshot.ReceivablesDueNext90Days, snapshot.ReceivablesDueNext30Days)
	}
	for _, resource := range []string{"contas.receber", "contas.pagar"} {
		if _, err := tx.Exec(ctx, `UPDATE integration_sync_batches SET data_stage = 'NORMALIZED' WHERE connection_id = $1::uuid AND resource = $2 AND correlation_id = $3`, connectionID, resource, correlationID); err != nil {
			t.Fatalf("mark %s normalized: %v", resource, err)
		}
	}
	// Payment-method fees are stable configuration and may have completed in
	// the last successful sync even when a newer, slow payable sync times out.
	// The dashboard must keep using the most recent successful terms.
	if _, err := tx.Exec(ctx, `UPDATE integration_sync_batches SET correlation_id = '00000000-0000-4000-8000-000000000099' WHERE id = $1::uuid`, paymentMethodsBatchID); err != nil {
		t.Fatalf("separate last successful payment-method batch from current receivables run: %v", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE integration_sync_batches SET data_stage = 'NORMALIZED' WHERE id = $1::uuid`, paymentMethodsBatchID); err != nil {
		t.Fatalf("normalize payment-method batch for liquid receivable fixture: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO raw_records (id, payload) VALUES
		('00000000-0000-4000-8000-000000000050'::uuid, '{"list":{"descricao":"PIX"}}'::jsonb),
		('00000000-0000-4000-8000-000000000051'::uuid, '{"list":{"descricao":"Cartão de crédito"}}'::jsonb)`); err != nil {
		t.Fatalf("seed payment-method names for receivable summary: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO bling_payment_method_terms (connection_id, sync_batch_id, raw_record_id, source_id, destination, fee_rate, fee_rate_known, fixed_fee, fixed_fee_known, settlement_days, settlement_known, use_business_days, business_days_known) VALUES
		($1::uuid, $2::uuid, '00000000-0000-4000-8000-000000000050'::uuid, '9', 1, 0, true, 0, true, 0, true, false, true),
		($1::uuid, $2::uuid, '00000000-0000-4000-8000-000000000051'::uuid, '10', 1, 2.59, true, 0.35, true, 0, true, false, true)`, connectionID, paymentMethodsBatchID); err != nil {
		t.Fatalf("seed Bling payment-method net values: %v", err)
	}
	blingCustomerID := "00000000-0000-4000-8000-000000000041"
	blingReceivableID := "00000000-0000-4000-8000-000000000043"
	independentReceivableID := "00000000-0000-4000-8000-000000000045"
	if _, err := tx.Exec(ctx, `INSERT INTO contacts (id, name) VALUES ($1::uuid, 'José Cliente')`, blingCustomerID); err != nil {
		t.Fatalf("seed normalized Bling customer name: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO receivables (id, source_system, source_entity, source_id, business_type, customer_id, raw_record_id, status, open_balance, net_amount, gross_amount, due_date, expected_receipt_date) VALUES
		  ($1::uuid, 'BLING', 'bling.conta_receber', 'bling-1', 'B2C', $2::uuid, NULL, 'OPEN', 100, NULL, 100, $3::date + 25, NULL),
		  ($4::uuid, 'BLING', 'bling.conta_receber', 'bling-2', 'B2C', $2::uuid, NULL, 'OPEN', 50, NULL, 50, $3::date + 10, NULL)`,
		blingReceivableID, blingCustomerID, asOf.Format("2006-01-02"), independentReceivableID); err != nil {
		t.Fatalf("seed cross-source matching and separate receivables: %v", err)
	}
	for _, receivableID := range []string{blingReceivableID, independentReceivableID} {
		if _, err := tx.Exec(ctx, `INSERT INTO receivable_sync_snapshot_rows (sync_batch_id, receivable_id) VALUES ($1::uuid, $2::uuid)`, receivableBatchID, receivableID); err != nil {
			t.Fatalf("seed current receivable snapshot membership: %v", err)
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE receivables SET connection_id = $1::uuid, source_payment_method_id = CASE WHEN source_id = 'bling-2' THEN 10 ELSE 9 END WHERE source_system = 'BLING' AND source_id IN ('bling-1', 'bling-2')`, connectionID); err != nil {
		t.Fatalf("attach payment methods to receivable fixture: %v", err)
	}
	snapshot, err = readStreamSummary(ctx, tx, asOf)
	if err != nil {
		t.Fatalf("readStreamSummary() failed against PostgreSQL with normalized account batches: %v", err)
	}
	if snapshot.Receivables.State != "CONFIRMED" || snapshot.Payables.State != "CONFIRMED" {
		t.Fatalf("current Bling and Nuvem sources should confirm receivables: receivables=%+v payables=%+v", snapshot.Receivables, snapshot.Payables)
	}
	if snapshot.ReceiptsMonth.State != "UNAVAILABLE" || snapshot.PaymentsMonth.State != "UNAVAILABLE" {
		t.Fatalf("cash movement metrics should remain unavailable until caixas is normalized: receipts=%+v payments=%+v", snapshot.ReceiptsMonth, snapshot.PaymentsMonth)
	}
	if snapshot.ReceivablesDueNext90Days.Value != "145.35" || snapshot.ReceivablesDueNext90Days.Count != 2 {
		t.Fatalf("next 90 day receivables should pair one Bling/Nuvem match and calculate the other Bling title's liquid value: %+v", snapshot.ReceivablesDueNext90Days)
	}
	if snapshot.ReceivablesDueNext30Days.Value != "145.35" || snapshot.ReceivablesDueNext30Days.Count != 2 {
		t.Fatalf("next 30 day receivables should use the same approved one-to-one cross-source matching: %+v", snapshot.ReceivablesDueNext30Days)
	}
	if snapshot.ReceivablesByMethod == nil || snapshot.ReceivablesByMethod.Pix.Value != "0" || snapshot.ReceivablesByMethod.Card.Value != "145.35" || snapshot.ReceivablesByMethod.Unclassified.Value != "0" {
		t.Fatalf("payment-method totals should use the deduplicated liquid amounts and Nuvem Pago method: %+v", snapshot.ReceivablesByMethod)
	}
	methodTotal := new(big.Rat)
	for _, metric := range []application.DashboardMetric{snapshot.ReceivablesByMethod.Pix, snapshot.ReceivablesByMethod.Boleto, snapshot.ReceivablesByMethod.Card, snapshot.ReceivablesByMethod.BankDeposit, snapshot.ReceivablesByMethod.DigitalWallet, snapshot.ReceivablesByMethod.Unclassified} {
		value, ok := new(big.Rat).SetString(metric.Value)
		if !ok {
			t.Fatalf("payment-method value %q is not a decimal", metric.Value)
		}
		methodTotal.Add(methodTotal, value)
	}
	receivablesTotal, ok := new(big.Rat).SetString(snapshot.Receivables.Value)
	if !ok || methodTotal.Cmp(receivablesTotal) != 0 {
		t.Fatalf("payment-method categories do not reconcile to total receivables: methods=%s receivables=%s", methodTotal.RatString(), snapshot.Receivables.Value)
	}
	if _, err := tx.Exec(ctx, `UPDATE integration_sync_batches SET status = 'PARTIAL' WHERE connection_id = $1::uuid AND resource = 'nuvem_pago_recebimentos_futuros_csv_v1'`, nuvemConnectionID); err != nil {
		t.Fatalf("mark Nuvem Pago source stale for single-source reconciliation: %v", err)
	}
	singleSourceSnapshot, err := readStreamSummary(ctx, tx, asOf)
	if err != nil {
		t.Fatalf("read summary with current Bling and stale Nuvem Pago sources: %v", err)
	}
	singleSourceMethodTotal := new(big.Rat)
	for _, metric := range []application.DashboardMetric{singleSourceSnapshot.ReceivablesByMethod.Pix, singleSourceSnapshot.ReceivablesByMethod.Boleto, singleSourceSnapshot.ReceivablesByMethod.Card, singleSourceSnapshot.ReceivablesByMethod.BankDeposit, singleSourceSnapshot.ReceivablesByMethod.DigitalWallet, singleSourceSnapshot.ReceivablesByMethod.Unclassified} {
		value, ok := new(big.Rat).SetString(metric.Value)
		if !ok {
			t.Fatalf("single-source payment-method value %q is not a decimal", metric.Value)
		}
		singleSourceMethodTotal.Add(singleSourceMethodTotal, value)
	}
	singleSourceReceivables, ok := new(big.Rat).SetString(singleSourceSnapshot.Receivables.Value)
	if !ok || singleSourceMethodTotal.Cmp(singleSourceReceivables) != 0 {
		t.Fatalf("single-source method categories must match the same current Bling report without deduplicating against stale Nuvem Pago: methods=%s receivables=%s", singleSourceMethodTotal.RatString(), singleSourceSnapshot.Receivables.Value)
	}
	if _, err := tx.Exec(ctx, `UPDATE integration_sync_batches SET status = 'SUCCESS' WHERE connection_id = $1::uuid AND resource = 'nuvem_pago_recebimentos_futuros_csv_v1'`, nuvemConnectionID); err != nil {
		t.Fatalf("restore Nuvem Pago source status: %v", err)
	}
	snapshot, err = readStreamSummary(ctx, tx, asOf)
	if err != nil || snapshot.Receivables.State != "CONFIRMED" || snapshot.ReceivablesDueNext90Days.State != "CONFIRMED" {
		t.Fatalf("same-day successful Bling and Nuvem sources should confirm receivables, snapshot=%+v err=%v", snapshot, err)
	}
	if _, err := tx.Exec(ctx, `UPDATE integration_sync_batches SET data_stage = 'NORMALIZED' WHERE connection_id = $1::uuid AND resource = 'caixas' AND correlation_id = $2`, connectionID, correlationID); err != nil {
		t.Fatalf("mark cash movement batch normalized: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO bling_cash_movements (id, sync_batch_id, source_id, account_source_id, account_name, direction, source_status, movement_date, amount) VALUES
		('00000000-0000-4000-8000-000000000031', $1::uuid, '31', '1', 'Itaú', 'INFLOW', 'R', '2026-10-10', 100.00),
		('00000000-0000-4000-8000-000000000032', $1::uuid, '32', '1', 'Itaú', 'OUTFLOW', 'R', '2026-10-11', 25.00),
		('00000000-0000-4000-8000-000000000033', $1::uuid, '33', '2', 'Mercado Pago', 'INFLOW', '', '2026-10-12', 20.00),
		('00000000-0000-4000-8000-000000000034', $1::uuid, '34', '2', 'Mercado Pago', 'OUTFLOW', '', '2026-10-13', 5.00),
		('00000000-0000-4000-8000-000000000035', $1::uuid, '35', '1', 'Itaú', 'INFLOW', 'R', $2::date + 31, 40.00),
		('00000000-0000-4000-8000-000000000036', $1::uuid, '36', '1', 'Itaú', 'OUTFLOW', 'R', $2::date + 31, 30.00),
		('00000000-0000-4000-8000-000000000037', $1::uuid, '37', '1', 'Itaú', 'INFLOW', 'R', $2::date + 59, 70.00),
		('00000000-0000-4000-8000-000000000038', $1::uuid, '38', '1', 'Itaú', 'OUTFLOW', 'R', $2::date + 59, 20.00),
		('00000000-0000-4000-8000-000000000039', $1::uuid, '39', '1', 'Itaú', 'INFLOW', 'R', $2::date + 60, 90.00)`, cashBatchID, asOf.Format("2006-01-02")); err != nil {
		t.Fatalf("seed cash movements including entries with missing source status: %v", err)
	}
	snapshot, err = readStreamSummary(ctx, tx, asOf)
	if err != nil {
		t.Fatalf("readStreamSummary() failed against PostgreSQL with normalized cash batch: %v", err)
	}
	if snapshot.ReceiptsMonth.State != "UNAVAILABLE" || snapshot.PaymentsMonth.State != "UNAVAILABLE" {
		t.Fatalf("cash movement metrics require the official reconciliation snapshot: receipts=%+v payments=%+v", snapshot.ReceiptsMonth, snapshot.PaymentsMonth)
	}
	if snapshot.ReceiptsMonth.Value != "" || snapshot.PaymentsMonth.Value != "" {
		t.Fatalf("unreconciled movements must not produce a received/paid total: receipts=%+v payments=%+v", snapshot.ReceiptsMonth, snapshot.PaymentsMonth)
	}
	if snapshot.CashBalance.State != "UNAVAILABLE" || snapshot.CashBalance.Value != "" {
		t.Fatalf("current Itaú balance must stay unavailable without a verified opening balance; movement net must not be mislabeled as an account balance: %+v", snapshot.CashBalance)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO bling_cash_balance_checkpoints (connection_id, account_source_id, reference_date, reconciled_amount, source) VALUES ($1::uuid, '1', '2026-10-10', 1000, 'USER_APPROVED_BLING_SCREENSHOT'), ($1::uuid, '1', '2026-10-18', 1200, 'USER_APPROVED_BLING_SCREENSHOT')`, connectionID); err != nil {
		t.Fatalf("seed approved Itaú balance checkpoint: %v", err)
	}
	snapshot, err = readStreamSummary(ctx, tx, asOf)
	if err != nil {
		t.Fatalf("read summary with approved checkpoint and no newer reconciliation: %v", err)
	}
	if snapshot.CashFlow.MinimumBalance30Days == nil || snapshot.CashFlow.MinimumBalance30Days.Balance.State != "PROJECTED" || snapshot.CashFlow.MinimumBalance60Days == nil || snapshot.CashFlow.MinimumBalance60Days.Balance.State != "PROJECTED" {
		t.Fatalf("approved Itaú checkpoint must seed 30/60-day minimum balance before a newer reconciliation exists: %+v", snapshot.CashFlow)
	}
	if _, err := tx.Exec(ctx, `UPDATE integration_sync_batches SET data_stage = 'NORMALIZED' WHERE id = $1::uuid`, reconciledCashBatchID); err != nil {
		t.Fatalf("normalize empty reconciled cash snapshot: %v", err)
	}
	snapshot, err = readStreamSummary(ctx, tx, asOf)
	if err != nil {
		t.Fatalf("read summary with approved checkpoint and complete empty reconciliation: %v", err)
	}
	if snapshot.CashBalance.State != "CONFIRMED" || snapshot.CashBalance.Value != "1200.0000" {
		t.Fatalf("saldo atual must show the latest dated Itaú balance record, not derive a balance from movements: %+v", snapshot.CashBalance)
	}
	if snapshot.ReceiptsMonth.State != "CONFIRMED" || snapshot.ReceiptsMonth.Value != "0" || snapshot.PaymentsMonth.State != "CONFIRMED" || snapshot.PaymentsMonth.Value != "0" {
		t.Fatalf("a complete empty reconciliation snapshot should confirm zero movements: receipts=%+v payments=%+v", snapshot.ReceiptsMonth, snapshot.PaymentsMonth)
	}
	if len(snapshot.CashFlow.Periods) == 0 || snapshot.CashFlow.Periods[0].ClosingBalance == nil {
		t.Fatalf("a complete reconciled snapshot should enable the projected weekly closing balance: %+v", snapshot.CashFlow)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO bling_cash_movement_reconciled_snapshot_rows (sync_batch_id, connection_id, source_id) VALUES ($1::uuid, $2::uuid, '31'), ($1::uuid, $2::uuid, '32'), ($1::uuid, $2::uuid, '33'), ($1::uuid, $2::uuid, '34')`, reconciledCashBatchID, connectionID); err != nil {
		t.Fatalf("seed reconciled Itaú movement membership: %v", err)
	}
	snapshot, err = readStreamSummary(ctx, tx, asOf)
	if err != nil {
		t.Fatalf("read summary with a newly reconciled Itaú movement: %v", err)
	}
	if snapshot.CashBalance.State != "CONFIRMED" || snapshot.CashBalance.Value != "1200.0000" {
		t.Fatalf("newly reconciled cash movements must not change the daily balance record shown by the card: %+v", snapshot.CashBalance)
	}
	if snapshot.ReceiptsMonth.Value != "120.00" || snapshot.PaymentsMonth.Value != "-30.00" {
		t.Fatalf("monthly totals must follow official reconciliation membership even when optional situation is empty: receipts=%+v payments=%+v", snapshot.ReceiptsMonth, snapshot.PaymentsMonth)
	}
	var detailOutput bytes.Buffer
	if err := streamCashMovementRows(ctx, tx, &detailOutput, asOf, correlationID.String()); err != nil {
		t.Fatalf("stream reconciled receipt details: %v", err)
	}
	var receiptDetails []application.DashboardCashMovementRow
	if err := json.Unmarshal([]byte("["+detailOutput.String()+"]"), &receiptDetails); err != nil {
		t.Fatalf("decode reconciled receipt details: %v", err)
	}
	if len(receiptDetails) != 2 || receiptDetails[0].Date != "2026-10-10" || receiptDetails[0].Value != "100.00" || receiptDetails[1].Date != "2026-10-12" || receiptDetails[1].Value != "20.00" {
		t.Fatalf("receipt detail must show the exact same reconciled inflows, including the row with optional situation empty: %v", receiptDetails)
	}
	receiptBatchID := "00000000-0000-4000-8000-000000000041"
	receiptRawID := "00000000-0000-4000-8000-000000000042"
	if _, err := tx.Exec(ctx, `INSERT INTO integration_sync_batches (id, connection_id, resource, started_at, finished_at, status, correlation_id, data_stage) VALUES ($1::uuid, $2::uuid, 'bling_contas_recebidas_report_v1', $3, $3, 'SUCCESS', $4::uuid, 'NORMALIZED')`, receiptBatchID, connectionID, asOf, correlationID); err != nil {
		t.Fatalf("seed normalized Contas a Receber report batch: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO raw_records (id, payload) VALUES ($1::uuid, '{"customer_name":"Cliente recebido","external_document":"NF-9","payment_method":"PIX"}')`, receiptRawID); err != nil {
		t.Fatalf("seed normalized liquid receipt evidence: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO receipts (id, connection_id, source_system, source_entity, source_id, raw_record_id, status, receipt_date, amount) VALUES ('00000000-0000-4000-8000-000000000043', $1::uuid, 'BLING', 'bling_contas_recebidas_report_v1', 'NF-9', $2::uuid, 'CONFIRMED', '2026-10-12', 122.45)`, connectionID, receiptRawID); err != nil {
		t.Fatalf("seed received amount from Contas a Receber: %v", err)
	}
	received, err := readReceivablesReceived(ctx, tx, time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC))
	if err != nil || received.State != "CONFIRMED" || received.Value != "122.45" || received.Count != 1 {
		t.Fatalf("T03 received total must use liquid Contas a Receber amount, got %+v err=%v", received, err)
	}
	var reportDetails bytes.Buffer
	if err := streamReceiptRows(ctx, tx, &reportDetails); err != nil {
		t.Fatalf("stream T03 Contas a Receber details: %v", err)
	}
	var importedReceiptDetails []application.DashboardReceiptRow
	if err := json.Unmarshal([]byte("["+reportDetails.String()+"]"), &importedReceiptDetails); err != nil {
		t.Fatalf("decode T03 Contas a Receber details: %v", err)
	}
	if len(importedReceiptDetails) != 1 || importedReceiptDetails[0].Date != "2026-10-12" || importedReceiptDetails[0].Customer != "Cliente recebido" || importedReceiptDetails[0].Value != "122.45" {
		t.Fatalf("T03 detail must explain the same report value as its card: %+v", importedReceiptDetails)
	}
	currentPayableID := "00000000-0000-4000-8000-000000000011"
	stalePayableID := "00000000-0000-4000-8000-000000000012"
	legacyPayableID := "00000000-0000-4000-8000-000000000013"
	dayOnePayableID := "00000000-0000-4000-8000-000000000014"
	daySevenPayableID := "00000000-0000-4000-8000-000000000015"
	dayEightPayableID := "00000000-0000-4000-8000-000000000016"
	cancelledPayableID := "00000000-0000-4000-8000-000000000017"
	canceledPayableID := "00000000-0000-4000-8000-000000000018"
	refundedPayableID := "00000000-0000-4000-8000-000000000019"
	reversedPayableID := "00000000-0000-4000-8000-000000000020"
	estornadoPayableID := "00000000-0000-4000-8000-000000000021"
	businessDate := asOf.Format("2006-01-02")
	if _, err := tx.Exec(ctx, `
		INSERT INTO payables (id, source_entity, open_balance, due_date, status) VALUES
		($1::uuid, 'bling.conta_pagar', -200, $12::date, 'OPEN'),
		($2::uuid, 'bling.conta_pagar', -900, $12::date, 'OPEN'),
		($3::uuid, 'legacy.report', -20, $12::date, 'OPEN'),
		($4::uuid, 'bling.conta_pagar', -10, $12::date + 1, 'OPEN'),
		($5::uuid, 'bling.conta_pagar', -30, $12::date + 7, 'OPEN'),
		($6::uuid, 'bling.conta_pagar', -50, $12::date + 8, 'OPEN'),
		($7::uuid, 'bling.conta_pagar', -60, $12::date, 'CANCELLED'),
		($8::uuid, 'bling.conta_pagar', -70, $12::date - 1, 'CANCELED'),
		($9::uuid, 'bling.conta_pagar', -80, $12::date + 2, 'REFUNDED'),
		($10::uuid, 'bling.conta_pagar', -90, $12::date + 2, 'REVERSED'),
		($11::uuid, 'bling.conta_pagar', -100, $12::date + 2, 'ESTORNADO')`,
		currentPayableID, stalePayableID, legacyPayableID, dayOnePayableID, daySevenPayableID, dayEightPayableID,
		cancelledPayableID, canceledPayableID, refundedPayableID, reversedPayableID, estornadoPayableID, businessDate); err != nil {
		t.Fatalf("seed current, stale, legacy, boundary, and canceled payable rows: %v", err)
	}
	for _, payableID := range []string{currentPayableID, dayOnePayableID, daySevenPayableID, dayEightPayableID, cancelledPayableID, canceledPayableID, refundedPayableID, reversedPayableID, estornadoPayableID} {
		if _, err := tx.Exec(ctx, `INSERT INTO payable_sync_snapshot_rows (sync_batch_id, payable_id) VALUES ($1::uuid, $2::uuid)`, payableBatchID, payableID); err != nil {
			t.Fatalf("seed current payable snapshot membership: %v", err)
		}
	}
	paidCodeTwoID := "00000000-0000-4000-8000-000000000050"
	if _, err := tx.Exec(ctx, `INSERT INTO payables (id, source_entity, open_balance, due_date, status) VALUES ($1::uuid, 'bling.conta_pagar', -999, $2::date - 1, '2')`, paidCodeTwoID, businessDate); err != nil {
		t.Fatalf("seed paid numeric payable with a stale nonzero balance: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO payable_sync_snapshot_rows (sync_batch_id, payable_id) VALUES ($1::uuid, $2::uuid)`, payableBatchID, paidCodeTwoID); err != nil {
		t.Fatalf("seed paid payable snapshot membership: %v", err)
	}
	snapshot, err = readStreamSummary(ctx, tx, asOf)
	if err != nil {
		t.Fatalf("read summary with daily payable membership: %v", err)
	}
	if snapshot.Payables.Value != "-710" || snapshot.Payables.Count != 10 {
		t.Fatalf("payable total must exclude paid numeric status 2 even when its stored balance is stale: %+v, want -R$ 710 from 10 rows", snapshot.Payables)
	}
	if snapshot.PayablesDueNext7Days.State != "CONFIRMED" || snapshot.PayablesDueNext7Days.Value != "-40" || snapshot.PayablesDueNext7Days.Count != 2 {
		t.Fatalf("upcoming payables should include only open outflows due on days 1–7 from the current snapshot: %+v, want -R$ 40 from 2 rows", snapshot.PayablesDueNext7Days)
	}
	if snapshot.PayablesDueNext90Days.State != "CONFIRMED" || snapshot.PayablesDueNext90Days.Value != "-310" || snapshot.PayablesDueNext90Days.Count != 5 {
		t.Fatalf("next 90 day payables = %+v, want -R$ 310 across five open titles including today", snapshot.PayablesDueNext90Days)
	}
	if snapshot.PayablesDueNext30Days.State != "CONFIRMED" || snapshot.PayablesDueNext30Days.Value != "-310" || snapshot.PayablesDueNext30Days.Count != 5 {
		t.Fatalf("next 30 day payables = %+v, want -R$ 310 across five open titles including today", snapshot.PayablesDueNext30Days)
	}
	if snapshot.PayablesDueToday.State != "CONFIRMED" || snapshot.PayablesDueToday.Value != "-220" || snapshot.PayablesDueToday.Count != 2 {
		t.Fatalf("today's aging should ignore canceled titles and retain current and legacy outflows: %+v, want -R$ 220 from 2 rows", snapshot.PayablesDueToday)
	}
	if snapshot.PayablesOverdue.State != "CONFIRMED" || snapshot.PayablesOverdue.Value != "0" || snapshot.PayablesOverdue.Count != 0 {
		t.Fatalf("overdue aging should exclude a canceled title: %+v, want confirmed zero", snapshot.PayablesOverdue)
	}
	if _, err := tx.Exec(ctx, `UPDATE integration_sync_batches SET data_stage = 'NORMALIZED' WHERE connection_id = $1::uuid AND resource IN ('contas-contabeis', 'formas-pagamentos') AND correlation_id = $2`, connectionID, correlationID); err != nil {
		t.Fatalf("normalize cash-flow account and payment-method batches: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO bling_financial_account_identities (sync_batch_id, source_id, description) VALUES ($1::uuid, '1', 'Itaú'), ($1::uuid, '2', 'Nuvem Pago')`, accountsBatchID); err != nil {
		t.Fatalf("seed selected Bling cash-flow accounts: %v", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE receivables SET connection_id = $1::uuid, source_payment_method_id = 9, source_financial_account_id = 1, status = CASE WHEN source_id = 'bling-2' THEN 'PARTIALLY_PAID' ELSE 'OPEN' END WHERE source_system = 'BLING' AND source_id IN ('bling-1', 'bling-2')`, connectionID); err != nil {
		t.Fatalf("link receivable flow candidates to selected bank account: %v", err)
	}
	nuvemFlowReceivableID := "00000000-0000-4000-8000-000000000047"
	if _, err := tx.Exec(ctx, `
		INSERT INTO receivables (id, connection_id, source_system, source_entity, source_id, source_payment_method_id, source_financial_account_id, status, open_balance, gross_amount, due_date)
		VALUES ($1::uuid, $2::uuid, 'BLING', 'bling.conta_receber', 'bling-nuvem-flow', 9, 2, 'OPEN', 60, 60, $3::date + 15)`, nuvemFlowReceivableID, connectionID, businessDate); err != nil {
		t.Fatalf("seed Bling receivable assigned to Nuvem Pago: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO receivable_sync_snapshot_rows (sync_batch_id, receivable_id) VALUES ($1::uuid, $2::uuid)`, receivableBatchID, nuvemFlowReceivableID); err != nil {
		t.Fatalf("add Nuvem Pago receivable to current snapshot: %v", err)
	}
	otherAccountReceivableID := "00000000-0000-4000-8000-000000000048"
	if _, err := tx.Exec(ctx, `
		INSERT INTO receivables (id, connection_id, source_system, source_entity, source_id, source_payment_method_id, source_financial_account_id, status, open_balance, gross_amount, due_date)
		VALUES ($1::uuid, $2::uuid, 'BLING', 'bling.conta_receber', 'bling-other-account-flow', 9, 3, 'OPEN', 40, 40, $3::date + 20)`, otherAccountReceivableID, connectionID, businessDate); err != nil {
		t.Fatalf("seed Bling receivable assigned to an account outside the report selection: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO receivable_sync_snapshot_rows (sync_batch_id, receivable_id) VALUES ($1::uuid, $2::uuid)`, receivableBatchID, otherAccountReceivableID); err != nil {
		t.Fatalf("add other-account receivable to current snapshot: %v", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE payables SET connection_id = $1::uuid, source_system = 'BLING', source_id = id::text, source_payment_method_id = 9, source_financial_account_id = 1 WHERE source_entity = 'bling.conta_pagar' AND status = 'OPEN'`, connectionID); err != nil {
		t.Fatalf("link payable flow candidates to selected bank account: %v", err)
	}
	otherAccountPayableID := "00000000-0000-4000-8000-000000000049"
	if _, err := tx.Exec(ctx, `
		INSERT INTO payables (id, connection_id, source_system, source_entity, source_id, source_payment_method_id, source_financial_account_id, open_balance, due_date, status)
		VALUES ($1::uuid, $2::uuid, 'BLING', 'bling.conta_pagar', 'bling-other-account-flow', 9, 3, -70, $3::date + 20, 'OPEN')`, otherAccountPayableID, connectionID, businessDate); err != nil {
		t.Fatalf("seed Bling payable assigned to an account outside the report selection: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO payable_sync_snapshot_rows (sync_batch_id, payable_id) VALUES ($1::uuid, $2::uuid)`, payableBatchID, otherAccountPayableID); err != nil {
		t.Fatalf("add other-account payable to current snapshot: %v", err)
	}
	cancelledCodeFiveID := "00000000-0000-4000-8000-000000000022"
	if _, err := tx.Exec(ctx, `
		INSERT INTO payables (id, connection_id, source_system, source_entity, source_id, source_payment_method_id, source_financial_account_id, open_balance, due_date, status)
		VALUES ($1::uuid, $2::uuid, 'BLING', 'bling.conta_pagar', 'cancelled-code-5', 9, 1, -1794.15, $3::date + 20, '5')`, cancelledCodeFiveID, connectionID, businessDate); err != nil {
		t.Fatalf("seed canceled Bling payable with numeric status: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO payable_sync_snapshot_rows (sync_batch_id, payable_id) VALUES ($1::uuid, $2::uuid)`, payableBatchID, cancelledCodeFiveID); err != nil {
		t.Fatalf("add canceled payable to current snapshot: %v", err)
	}
	pastDuePayableID := "00000000-0000-4000-8000-000000000023"
	if _, err := tx.Exec(ctx, `
		INSERT INTO payables (id, connection_id, source_system, source_entity, source_id, source_payment_method_id, source_financial_account_id, open_balance, due_date, status)
		VALUES ($1::uuid, $2::uuid, 'BLING', 'bling.conta_pagar', 'past-due-before-window', 9, 1, -25.00, $3::date - 1, 'OPEN')`, pastDuePayableID, connectionID, businessDate); err != nil {
		t.Fatalf("seed open payable from before the selected cash-flow period: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO payable_sync_snapshot_rows (sync_batch_id, payable_id) VALUES ($1::uuid, $2::uuid)`, payableBatchID, pastDuePayableID); err != nil {
		t.Fatalf("add past-due payable to current snapshot: %v", err)
	}
	snapshot, err = readStreamSummary(ctx, tx, asOf)
	if err != nil {
		t.Fatalf("read summary with normalized cash-flow sources: %v", err)
	}
	if snapshot.PayablesDueNext90Days.Value != "-380" || snapshot.PayablesDueNext90Days.Count != 6 {
		t.Fatalf("90-day payables must include the open title assigned to another bank and exclude numeric status 5: %+v", snapshot.PayablesDueNext90Days)
	}
	if snapshot.PayablesDueNext30Days.Value != "-380" || snapshot.PayablesDueNext30Days.Count != 6 {
		t.Fatalf("30-day payables must include the open title assigned to another bank and exclude numeric status 5: %+v", snapshot.PayablesDueNext30Days)
	}
	if snapshot.CashFlow == nil || snapshot.CashFlow.InflowsNext30Days.State != "CONFIRMED" || snapshot.CashFlow.InflowsNext30Days.Value != "250.0000" || snapshot.CashFlow.OutflowsNext30Days.State != "CONFIRMED" || snapshot.CashFlow.OutflowsNext30Days.Value != "-360.0000" || len(snapshot.CashFlow.Days) != 61 || snapshot.CashFlow.Days[0].Date != "2026-10-19" {
		t.Fatalf("cash-flow series should start on the Sao Paulo business date, use current liquid amounts directly from Bling Contas a Receber, include all accounts, and preserve AP totals across 61 bounded dates: %+v", snapshot.CashFlow)
	}
	if snapshot.CashFlow.InflowsNext60Days.State != "CONFIRMED" || snapshot.CashFlow.InflowsNext60Days.Value != "250.0000" || snapshot.CashFlow.OutflowsNext60Days.State != "CONFIRMED" || snapshot.CashFlow.OutflowsNext60Days.Value != "-360.0000" {
		t.Fatalf("60-day cash-flow totals should use the same Sao Paulo start date, preserve signs, and exclude day 60: %+v", snapshot.CashFlow)
	}
	if _, err := tx.Exec(ctx, `UPDATE integration_sync_batches SET status = 'PARTIAL' WHERE id IN ($1::uuid, $2::uuid)`, receivableBatchID, payableBatchID); err != nil {
		t.Fatalf("mark the receivable and payable source batches partial: %v", err)
	}
	snapshot, err = readStreamSummary(ctx, tx, asOf)
	if err != nil {
		t.Fatalf("read summary with partial receivable and payable source batches: %v", err)
	}
	if snapshot.CashFlow == nil || snapshot.CashFlow.InflowsNext30Days.State != "PARTIAL" || snapshot.CashFlow.InflowsNext30Days.Value != "250.0000" || snapshot.CashFlow.OutflowsNext30Days.State != "PARTIAL" || snapshot.CashFlow.OutflowsNext30Days.Value != "-360.0000" {
		t.Fatalf("cash-flow cards must retain values while preserving incomplete source status: %+v", snapshot.CashFlow)
	}
	if len(snapshot.CashFlow.Days) == 0 || snapshot.CashFlow.Days[0].Inflows.State != "PARTIAL" || snapshot.CashFlow.Days[0].Outflows.State != "PARTIAL" || len(snapshot.CashFlow.Periods) == 0 || snapshot.CashFlow.Periods[0].Inflows.State != "PARTIAL" || snapshot.CashFlow.Periods[0].Outflows.State != "PARTIAL" || snapshot.CashFlow.Periods[0].ClosingBalance == nil || snapshot.CashFlow.Periods[0].ClosingBalance.State != "PARTIAL" {
		t.Fatalf("daily, weekly, and closing-balance states must reflect incomplete sources: %+v", snapshot.CashFlow)
	}
	if snapshot.CashFlow.MinimumBalance30Days == nil || snapshot.CashFlow.MinimumBalance30Days.Balance.State != "PARTIAL" || snapshot.CashFlow.MinimumBalance60Days == nil || snapshot.CashFlow.MinimumBalance60Days.Balance.State != "PARTIAL" {
		t.Fatalf("minimum balance projections must preserve incomplete source status: %+v", snapshot.CashFlow)
	}
	if _, err := tx.Exec(ctx, `UPDATE integration_sync_batches SET status = 'SUCCESS' WHERE id IN ($1::uuid, $2::uuid)`, receivableBatchID, payableBatchID); err != nil {
		t.Fatalf("restore successful source batches for subsequent checks: %v", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM bling_financial_account_identities WHERE sync_batch_id = $1::uuid AND source_id = '1'`, accountsBatchID); err != nil {
		t.Fatalf("simulate an incomplete account catalog without Itaú: %v", err)
	}
	snapshot, err = readStreamSummary(ctx, tx, asOf)
	if err != nil {
		t.Fatalf("read summary with incomplete account catalog and complete movement identities: %v", err)
	}
	if snapshot.CashFlow == nil || len(snapshot.CashFlow.Periods) == 0 || snapshot.CashFlow.InflowsNext30Days.Value != "250.0000" || snapshot.CashFlow.OutflowsNext30Days.Value != "-360.0000" || snapshot.CashFlow.Days[0].Date != "2026-10-19" {
		t.Fatalf("cash-flow graph should retain all AR/AP titles when the account catalog is incomplete: %+v", snapshot.CashFlow)
	}
}
