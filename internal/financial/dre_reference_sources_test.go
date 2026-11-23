package financial

import (
	"errors"
	"testing"
	"time"

	"majucau.local/financial-intelligence/internal/domain"
)

func TestAggregateDREReferenceSourcesUsesManualCategoryAndCompetence(t *testing.T) {
	period := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)
	date := time.Date(2026, time.September, 18, 0, 0, 0, 0, time.UTC)
	facts := []DREReferenceSourceFact{
		dreReferenceFact(t, "receivable-1", "12805089610", DRECategoryReceivableTitle, "100.00", date),
		dreReferenceFact(t, "payable-1", "14712313565", DRECategoryPayableTitle, "25.00", date),
		dreReferenceFact(t, "outside-period", "12805089610", DRECategoryReceivableTitle, "50.00", time.Date(2026, time.August, 31, 0, 0, 0, 0, time.UTC)),
	}
	result, err := AggregateDREReferenceSources(period, period.AddDate(0, 1, -1), facts, dreCompleteSourceCoverage())
	if err != nil {
		t.Fatalf("AggregateDREReferenceSources() error = %v", err)
	}
	assertDRESourceLine(t, result, "RECEITA_OPERACIONAL_BRUTA", "100.0000", true)
	assertDRESourceLine(t, result, "GNRE", "25.0000", true)
	if len(result.Contributions) != 2 {
		t.Fatalf("contributions = %d, want only the two records in September", len(result.Contributions))
	}
}

func TestAggregateDREReferenceSourcesExcludesParentAndSettlement(t *testing.T) {
	period := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)
	date := time.Date(2026, time.September, 20, 0, 0, 0, 0, time.UTC)
	parent := dreReferenceFact(t, "parent", "14710985091", DRECategoryPayableTitle, "900.00", date)
	settlement := dreReferenceFact(t, "settlement", "14662426036", DRECategoryCashMovement, "40.00", date)
	settlement.CashDirection = DRECashDebitDirection
	settlement.TransactionType = DRECashSettlementType
	result, err := AggregateDREReferenceSources(period, period.AddDate(0, 1, -1), []DREReferenceSourceFact{parent, settlement}, dreCompleteSourceCoverage())
	if err != nil {
		t.Fatalf("AggregateDREReferenceSources() error = %v", err)
	}
	assertDRESourceLine(t, result, "MAO_DE_OBRA_ADMINISTRATIVO", "0.0000", true)
	if len(result.Contributions) != 2 || result.Contributions[0].Included || result.Contributions[0].InclusionRule != "EXCLUDED_PARENT_SUBTOTAL" || result.Contributions[1].Included || result.Contributions[1].InclusionRule != "EXCLUDED_CASH_SETTLEMENT" {
		t.Fatalf("exclusion lineage = %#v", result.Contributions)
	}
}

func TestAggregateDREReferenceSourcesMissingCoverageIsUnavailableNotZero(t *testing.T) {
	period := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)
	coverage := DREReferenceSourceCoverage{DRECategoryReceivableTitle: true, DRECategoryPayableTitle: true}
	result, err := AggregateDREReferenceSources(period, period.AddDate(0, 1, -1), nil, coverage)
	if err != nil {
		t.Fatalf("AggregateDREReferenceSources() error = %v", err)
	}
	assertDRESourceLine(t, result, "RECEITA_OPERACIONAL_BRUTA", "0.0000", false)
	assertDRESourceLine(t, result, "GNRE", "0.0000", false)
}

func TestAggregateDREReferenceSourcesUnmappedCategoryBlocksSourceLines(t *testing.T) {
	period := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)
	date := time.Date(2026, time.September, 12, 0, 0, 0, 0, time.UTC)
	unknown := dreReferenceFact(t, "unknown", "99999999999", DRECategoryReceivableTitle, "5.00", date)
	result, err := AggregateDREReferenceSources(period, period.AddDate(0, 1, -1), []DREReferenceSourceFact{unknown}, dreCompleteSourceCoverage())
	if err != nil {
		t.Fatalf("AggregateDREReferenceSources() error = %v", err)
	}
	assertDRESourceLine(t, result, "RECEITA_OPERACIONAL_BRUTA", "0.0000", false)
	if len(result.Issues) != 1 {
		t.Fatalf("issues = %#v, want one unmapped-category issue", result.Issues)
	}
}

func TestAggregateDREReferenceSourcesRejectsWrongCashDirection(t *testing.T) {
	period := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)
	date := time.Date(2026, time.September, 12, 0, 0, 0, 0, time.UTC)
	fact := dreReferenceFact(t, "wrong-direction", "12805089610", DRECategoryCashMovement, "5.00", date)
	fact.CashDirection = DRECashDebitDirection
	result, err := AggregateDREReferenceSources(period, period.AddDate(0, 1, -1), []DREReferenceSourceFact{fact}, dreCompleteSourceCoverage())
	if err != nil {
		t.Fatalf("AggregateDREReferenceSources() error = %v", err)
	}
	assertDRESourceLine(t, result, "RECEITA_OPERACIONAL_BRUTA", "0.0000", false)
	if len(result.Issues) != 1 {
		t.Fatalf("issues = %#v, want one wrong-direction issue", result.Issues)
	}
}

func TestAggregateDREReferenceSourcesRejectsInvalidRecordsAndPeriods(t *testing.T) {
	period := time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC)
	date := time.Date(2026, time.September, 12, 0, 0, 0, 0, time.UTC)
	fact := dreReferenceFact(t, "missing-competence", "12805089610", DRECategoryReceivableTitle, "5.00", date)
	fact.CompetenceDate = nil
	result, err := AggregateDREReferenceSources(period, period.AddDate(0, 1, -1), []DREReferenceSourceFact{fact}, dreCompleteSourceCoverage())
	if err != nil {
		t.Fatalf("AggregateDREReferenceSources() error = %v", err)
	}
	assertDRESourceLine(t, result, "RECEITA_OPERACIONAL_BRUTA", "0.0000", false)

	negative := dreReferenceFact(t, "negative", "12805089610", DRECategoryReceivableTitle, "1.00", date)
	negative.Amount, _ = domain.ParseMoney("-1.00")
	if _, err := AggregateDREReferenceSources(period, period.AddDate(0, 1, -1), []DREReferenceSourceFact{negative}, dreCompleteSourceCoverage()); !errors.Is(err, ErrInvalidDREReferenceSources) {
		t.Fatalf("negative source amount error = %v, want %v", err, ErrInvalidDREReferenceSources)
	}
	if _, err := AggregateDREReferenceSources(period, period.AddDate(0, 1, -2), nil, dreCompleteSourceCoverage()); !errors.Is(err, ErrInvalidDREInput) {
		t.Fatalf("partial month range error = %v, want %v", err, ErrInvalidDREInput)
	}
}

func dreReferenceFact(t *testing.T, id, category string, source DRECategorySource, amount string, date time.Time) DREReferenceSourceFact {
	t.Helper()
	parsed, err := domain.ParseMoney(amount)
	if err != nil {
		t.Fatal(err)
	}
	date = dateOnly(date)
	return DREReferenceSourceFact{
		SourceRecordID: id, CategoryID: category, Source: source,
		CompetenceDate: &date, Amount: parsed, Eligible: true,
	}
}

func dreCompleteSourceCoverage() DREReferenceSourceCoverage {
	return DREReferenceSourceCoverage{
		DRECategoryReceivableTitle: true,
		DRECategoryPayableTitle:    true,
		DRECategoryCashMovement:    true,
	}
}

func assertDRESourceLine(t *testing.T, result DREReferenceSourceAggregation, code DRELineCode, want string, available bool) {
	t.Helper()
	got, ok := result.SourceLines[code]
	if !ok {
		t.Fatalf("source line %s missing", code)
	}
	if got.Amount.String() != want || got.Available != available {
		t.Fatalf("source line %s = %+v, want amount %s available=%t", code, got, want, available)
	}
}
