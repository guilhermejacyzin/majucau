package dashboard

import (
	"encoding/json"
	"strings"
	"testing"

	"majucau.local/financial-intelligence/internal/application"
)

func TestGroupCashFlowReportWeeksUsesBlingWeekBoundariesAndExactValues(t *testing.T) {
	days := []application.DashboardCashFlowDay{
		{Date: "2026-11-03", Inflows: dashboardFlowMetric("10.1000", false), Outflows: dashboardFlowMetric("-2.0000", false)},
		{Date: "2026-11-04", Inflows: dashboardFlowMetric("0.0000", false), Outflows: dashboardFlowMetric("-3.2500", false)},
		{Date: "2026-11-05", Inflows: dashboardFlowMetric("0.0000", false), Outflows: dashboardFlowMetric("0.0000", false)},
		{Date: "2026-11-06", Inflows: dashboardFlowMetric("0.0000", false), Outflows: dashboardFlowMetric("0.0000", false)},
		{Date: "2026-11-07", Inflows: dashboardFlowMetric("0.0000", false), Outflows: dashboardFlowMetric("0.0000", false)},
		{Date: "2026-11-08", Inflows: dashboardFlowMetric("0.2000", false), Outflows: dashboardFlowMetric("-1.0000", false)},
		{Date: "2026-11-09", Inflows: dashboardFlowMetric("0.0000", false), Outflows: dashboardFlowMetric("0.0000", false)},
	}
	periods, err := groupCashFlowReportWeeks(days, false)
	if err != nil {
		t.Fatalf("groupCashFlowReportWeeks() error = %v", err)
	}
	if len(periods) != 2 {
		t.Fatalf("got %d periods, want 2: %+v", len(periods), periods)
	}
	if periods[0].From != "2026-11-03" || periods[0].Through != "2026-11-07" || periods[0].Inflows.Value != "10.1000" || periods[0].Outflows.Value != "-5.2500" {
		t.Fatalf("first report bucket mismatch: %+v", periods[0])
	}
	if periods[1].From != "2026-11-08" || periods[1].Through != "2026-11-09" || periods[1].Inflows.Value != "0.2000" || periods[1].Outflows.Value != "-1.0000" {
		t.Fatalf("second report bucket mismatch: %+v", periods[1])
	}
	for _, period := range periods {
		if period.Inflows.State != "CONFIRMED" || period.Outflows.State != "CONFIRMED" {
			t.Fatalf("confirmed source totals must not be labeled partial: %+v", period)
		}
	}
}

func TestCashFlowPeriodOmitsUnconfirmedClosingBalance(t *testing.T) {
	period := application.DashboardCashFlowPeriod{
		From:     "2026-11-01",
		Through:  "2026-11-07",
		Inflows:  dashboardFlowMetric("1250.0000", true),
		Outflows: dashboardFlowMetric("-800.0000", true),
	}
	encoded, err := json.Marshal(period)
	if err != nil {
		t.Fatalf("marshal cash-flow period: %v", err)
	}
	if strings.Contains(string(encoded), `"closing_balance"`) {
		t.Fatalf("unconfirmed closing balance must be omitted, got %s", encoded)
	}
}

func TestCashFlowWeekPreservesPerSourcePartialState(t *testing.T) {
	days := []application.DashboardCashFlowDay{
		{
			Date:     "2026-11-16",
			Inflows:  dashboardFlowMetric("125.00", true),
			Outflows: dashboardFlowMetric("-80.00", false),
		},
		{
			Date:     "2026-11-17",
			Inflows:  dashboardFlowMetric("25.00", false),
			Outflows: dashboardFlowMetric("-20.00", false),
		},
	}
	periods, err := groupCashFlowReportWeeks(days, false)
	if err != nil {
		t.Fatalf("groupCashFlowReportWeeks() error = %v", err)
	}
	if len(periods) != 1 {
		t.Fatalf("got %d periods, want 1", len(periods))
	}
	if periods[0].Inflows.Value != "150.0000" || periods[0].Inflows.State != "PARTIAL" {
		t.Fatalf("weekly receipts must sum values and retain their source state: %+v", periods[0].Inflows)
	}
	if periods[0].Outflows.Value != "-100.0000" || periods[0].Outflows.State != "CONFIRMED" {
		t.Fatalf("weekly payables must retain their independent source state: %+v", periods[0].Outflows)
	}
}

func TestT02ReceivablesUseLiquidAmountsAndOfficialPaymentMethodTerms(t *testing.T) {
	for _, fragment := range []string{
		"latest_payment_method_snapshot AS",
		"terms.fee_rate_known",
		"terms.fixed_fee_known",
		"ROUND(",
		"AS liquid_amount",
	} {
		if !strings.Contains(dashboardEligibleReceivablesCTE, fragment) {
			t.Fatalf("shared receivables query is missing liquid-value rule %q", fragment)
		}
	}
	if !strings.Contains(cashFlowCandidatesSQL, "r.liquid_amount") {
		t.Fatal("T02 weekly receipts must consume the shared liquid amount")
	}
	if strings.Contains(dashboardEligibleReceivablesCTE, "b.correlation_id = (SELECT correlation_id FROM latest_daily_receivable_snapshot)") {
		t.Fatal("liquid amounts must retain the latest successful payment-method terms even if payable hydration times out before the same-run terms batch")
	}
	if !strings.Contains(cashFlowCandidatesSQL, "FROM eligible_receivables r") || !strings.Contains(cashFlowCandidatesSQL, "r.source_system = 'BLING'") || !strings.Contains(cashFlowCandidatesSQL, "r.source_entity = 'bling.conta_receber'") {
		t.Fatal("T02 receipts must come directly from the current Bling Contas a Receber snapshot")
	}
	if strings.Contains(cashFlowCandidatesSQL, "FROM deduplicated_receivables r") || strings.Contains(cashFlowCandidatesSQL, "OR (r.source_system = 'NUVEM_PAGO'") {
		t.Fatal("T02 must not drop Bling report rows through cross-source matching or add the external Nuvem file a second time")
	}
	if strings.Contains(cashFlowCandidatesSQL, "COALESCE(r.open_balance, r.net_amount, r.gross_amount") || strings.Contains(cashFlowCandidatesSQL, "COALESCE(r.net_amount, r.gross_amount)") {
		t.Fatal("T02 weekly receipts must not substitute gross/open balance for the liquid value")
	}
}

func TestCashFlowCompletenessUsesLatestNormalizedBatchForEachSource(t *testing.T) {
	for _, fragment := range []string{
		"current_daily_bling_batches AS (",
		"SELECT DISTINCT ON (b.resource)",
		"b.correlation_id = $4",
		"b.resource IN ('contas.receber', 'contas.pagar', 'caixas', 'caixas.conciliadas')",
		"b.data_stage = 'NORMALIZED'",
		"ORDER BY b.resource, b.finished_at DESC NULLS LAST, b.id DESC",
		"LEFT JOIN current_daily_bling_batches b ON true",
	} {
		if !strings.Contains(dashboardStreamSummarySQL, fragment) {
			t.Fatalf("daily source completeness query is missing latest-batch rule %q", fragment)
		}
	}
}

func TestOpenAndOverdueViewsExcludePaidPayableAndReceivableStatuses(t *testing.T) {
	for name, query := range map[string]string{
		"receivables": dashboardEligibleReceivablesCTE,
		"payable cards": dashboardStreamSummarySQL,
		"payable details": dashboardPayableRowsSQL,
		"cash flow": cashFlowCandidatesSQL,
	} {
		if !strings.Contains(query, "'OPEN', 'PARTIALLY_PAID'") && !strings.Contains(query, "'1', '3', 'OPEN', 'PARTIALLY_PAID'") {
			t.Errorf("%s query does not restrict financial values to open or partially paid titles", name)
		}
	}
}

func TestWeeklyBalanceCarriesReconciledOpeningThroughSelectedPeriod(t *testing.T) {
	periods := []application.DashboardCashFlowPeriod{
		{From: "2026-11-08", Through: "2026-11-14", Inflows: dashboardFlowMetric("200.00", true), Outflows: dashboardFlowMetric("-50.00", true)},
		{From: "2026-11-15", Through: "2026-11-21", Inflows: dashboardFlowMetric("30.00", true), Outflows: dashboardFlowMetric("-80.00", true)},
		{From: "2026-11-22", Through: "2026-11-28", Inflows: dashboardFlowMetric("100.00", true), Outflows: dashboardFlowMetric("-60.00", true)},
		{From: "2026-11-29", Through: "2026-11-30", Inflows: dashboardFlowMetric("5.00", true), Outflows: dashboardFlowMetric("-45.00", true)},
	}
	if err := applyWeeklyCashBalances(periods, dashboardFlowMetric("1000.00", true), true); err != nil {
		t.Fatalf("apply weekly cash balances: %v", err)
	}
	if periods[0].OpeningBalance == nil || periods[0].OpeningBalance.Value != "1000.0000" || periods[0].ClosingBalance == nil || periods[0].ClosingBalance.Value != "1150.0000" {
		t.Fatalf("first week opening/closing = %+v/%+v, want 1000/1150", periods[0].OpeningBalance, periods[0].ClosingBalance)
	}
	if periods[0].ClosingBalance.State != "PARTIAL" {
		t.Fatalf("weekly closing balance must preserve incomplete source status, got %+v", periods[0].ClosingBalance)
	}
	if periods[1].OpeningBalance == nil || periods[1].OpeningBalance.Value != periods[0].ClosingBalance.Value {
		t.Fatalf("second week opening = %+v, want prior closing %s", periods[1].OpeningBalance, periods[0].ClosingBalance.Value)
	}
	if periods[3].OpeningBalance == nil || periods[3].OpeningBalance.Value != "1140.0000" || periods[3].ClosingBalance == nil || periods[3].ClosingBalance.Value != "1100.0000" {
		t.Fatalf("last week opening/closing = %+v/%+v, want 1140/1100", periods[3].OpeningBalance, periods[3].ClosingBalance)
	}
}

func TestGroupCashFlowReportWeeksRejectsInvalidMoney(t *testing.T) {
	days := []application.DashboardCashFlowDay{{
		Date: "2026-11-03", Inflows: dashboardFlowMetric("not-money", true), Outflows: dashboardFlowMetric("0.0000", true),
	}}
	if _, err := groupCashFlowReportWeeks(days, true); err == nil {
		t.Fatal("invalid API amount must not be published in a report bucket")
	}
}

func TestSelectCriticalCashFlowWeekUsesLargestOutflowAndPreservesPartialState(t *testing.T) {
	periods := []application.DashboardCashFlowPeriod{
		{From: "2026-11-03", Through: "2026-11-07", Inflows: dashboardFlowMetric("1250.00", true), Outflows: dashboardFlowMetric("-800.00", true)},
		{From: "2026-11-08", Through: "2026-11-14", Inflows: dashboardFlowMetric("900.00", true), Outflows: dashboardFlowMetric("-152735.18", true)},
		{From: "2026-11-15", Through: "2026-11-21", Inflows: application.DashboardMetric{State: "UNAVAILABLE"}, Outflows: application.DashboardMetric{State: "UNAVAILABLE"}},
	}
	got, err := selectCriticalCashFlowWeek(periods)
	if err != nil {
		t.Fatalf("selectCriticalCashFlowWeek() error = %v", err)
	}
	if got == nil || got.From != "2026-11-08" || got.Through != "2026-11-14" || got.Outflows.Value != "-152735.18" || got.Outflows.State != "PARTIAL" || got.Inflows.Value != "900.00" {
		t.Fatalf("critical week = %+v, want largest partial outflow week", got)
	}
}

func TestSelectCriticalCashFlowWeekKeepsFirstWeekOnTieAndRejectsInvalidValue(t *testing.T) {
	periods := []application.DashboardCashFlowPeriod{
		{From: "2026-11-03", Through: "2026-11-07", Outflows: dashboardFlowMetric("-20.00", true)},
		{From: "2026-11-08", Through: "2026-11-14", Outflows: dashboardFlowMetric("20.00", true)},
	}
	got, err := selectCriticalCashFlowWeek(periods)
	if err != nil || got == nil || got.From != "2026-11-03" {
		t.Fatalf("critical week tie = %+v, %v; want first period", got, err)
	}
	if _, err := selectCriticalCashFlowWeek([]application.DashboardCashFlowPeriod{{Outflows: dashboardFlowMetric("bad", true)}}); err == nil {
		t.Fatal("invalid weekly outflow must not be published as the critical week")
	}
}
