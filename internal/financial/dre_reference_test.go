package financial

import (
	"testing"
	"time"

	"majucau.local/financial-intelligence/internal/domain"
)

func TestCalculateDREReferenceAppliesManualWaterfall(t *testing.T) {
	rules, err := AllDRECategoryRules()
	if err != nil {
		t.Fatal(err)
	}
	sources := make(map[DRELineCode]DREAmount, len(rules)+2)
	for _, rule := range rules {
		sources[DRELineCode(rule.LineCode)] = availableDREReferenceAmount(t, "0")
	}
	sources[DREReferenceMerchandiseSourceCode] = availableDREReferenceAmount(t, "20")
	sources[DREReferenceShippingSourceCode] = availableDREReferenceAmount(t, "0")
	set := func(code DRELineCode, amount string) { sources[code] = availableDREReferenceAmount(t, amount) }
	set("RECEITA_OPERACIONAL_BRUTA", "100")
	set("DAS", "999") // Ignored when the approved tax resolver supplies the current competence.
	set("MARKETING", "10")
	set("OCUPACAO", "15")
	set("RECEITA_FINANCEIRA", "0")
	set("DESPESA_FINANCEIRA", "2")
	set("OUTRAS_RECEITAS", "0")

	result, err := CalculateDREReference(DREReferenceInput{
		PeriodStart:   time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC),
		PeriodEnd:     time.Date(2026, time.September, 30, 0, 0, 0, 0, time.UTC),
		RuleVersion:   "manual-6.4-v1",
		SourceLines:   sources,
		TaxResolution: &DRETaxResolution{Competence: "2026-09", Kind: DRETaxValueEstimated, Amount: availableDREReferenceAmount(t, "-10"), RuleVersion: DRETaxRateRuleVersion},
	})
	if err != nil {
		t.Fatal(err)
	}
	for code, want := range map[DRELineCode]string{
		DRERevenueDeductionsCode:         "-10.0000",
		DRENetRevenueCode:                "90.0000",
		DREReferenceMerchandiseSoldCode:  "-20.0000",
		DREReferenceShippingCostCode:     "0.0000",
		DREGrossProfitCode:               "70.0000",
		DREReferenceVariableExpensesCode: "-10.0000",
		DREReferenceContributionCode:     "60.0000",
		DREReferenceFixedExpensesCode:    "-15.0000",
		DREReferenceManagerialEBITDACode: "45.0000",
		DREReferenceFinancialExpenseCode: "-2.0000",
		DRENetIncomeCode:                 "43.0000",
		DREReferenceCapexCode:            "0.0000",
		DREReferenceAdjustedNetCode:      "43.0000",
	} {
		if got := findDREReferenceLine(t, result, code).Amount.String(); got != want {
			t.Errorf("line %s = %s, want %s", code, got, want)
		}
	}
}

func TestCalculateDREReferenceDoesNotTreatMissingSourcesAsZero(t *testing.T) {
	result, err := CalculateDREReference(DREReferenceInput{
		PeriodStart: time.Date(2026, time.September, 1, 0, 0, 0, 0, time.UTC),
		PeriodEnd:   time.Date(2026, time.September, 30, 0, 0, 0, 0, time.UTC),
		RuleVersion: "manual-6.4-v1",
		SourceLines: map[DRELineCode]DREAmount{
			"RECEITA_OPERACIONAL_BRUTA": availableDREReferenceAmount(t, "100"),
			"DAS":                       availableDREReferenceAmount(t, "0"),
		},
		TaxResolution: &DRETaxResolution{Competence: "2026-09", Kind: DRETaxValueUnavailable, RuleVersion: DRETaxRateRuleVersion},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := findDREReferenceLine(t, result, DRENetRevenueCode); got.Available {
		t.Fatalf("net revenue unexpectedly available with missing deduction sources: %+v", got)
	}
	if result.Status != domain.StatusPartiallyConfirmed {
		t.Fatalf("result status = %s, want %s", result.Status, domain.StatusPartiallyConfirmed)
	}
}

func availableDREReferenceAmount(t *testing.T, value string) DREAmount {
	t.Helper()
	amount, err := domain.ParseMoney(value)
	if err != nil {
		t.Fatal(err)
	}
	return DREAmount{Amount: amount, Available: true}
}

func findDREReferenceLine(t *testing.T, result DREReferenceResult, code DRELineCode) DRELine {
	t.Helper()
	for _, line := range result.Lines {
		if line.Code == code {
			return line
		}
	}
	t.Fatalf("line %s not found", code)
	return DRELine{}
}
