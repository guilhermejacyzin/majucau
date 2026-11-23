package drememory

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"majucau.local/financial-intelligence/internal/financial"
)

func TestFormulaExpressionUsesRecordedOperationsAndOperands(t *testing.T) {
	tests := []struct {
		name string
		step financial.DRECalculationStep
		want string
	}{
		{name: "sum", step: financial.DRECalculationStep{Operation: "SUM", OperandCodes: []financial.DRELineCode{financial.DREGrossRevenueCode, financial.DRERevenueDeductionsCode}, OperandValues: []financial.DREAmount{{Available: true}, {Available: true}}}, want: "GROSS_REVENUE + REVENUE_DEDUCTIONS"},
		{name: "identity", step: financial.DRECalculationStep{Operation: "IDENTITY", OperandCodes: []financial.DRELineCode{financial.DREOperatingResultCode}, OperandValues: []financial.DREAmount{{Available: true}}}, want: "OPERATING_RESULT"},
		{name: "signed expense subtraction", step: financial.DRECalculationStep{Operation: "SUBTRACT_SIGNED_EXPENSE", OperandCodes: []financial.DRELineCode{financial.DREOperatingResultCode, financial.DREDepreciationAmortizationCode}, OperandValues: []financial.DREAmount{{Available: true}, {Available: true}}}, want: "OPERATING_RESULT - (DEPRECIATION_AND_AMORTIZATION)"},
		{name: "negative source group", step: financial.DRECalculationStep{Operation: "SUM_NEGATIVE_SOURCE_GROUP", OperandCodes: []financial.DRELineCode{"DAS", "GNRE"}, OperandValues: []financial.DREAmount{{Available: true}, {Available: true}}}, want: "-(DAS + GNRE)"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := formulaExpression(test.step)
			if err != nil || got != test.want {
				t.Fatalf("formulaExpression() = %q, want %q", got, test.want)
			}
		})
	}
	if _, err := formulaExpression(financial.DRECalculationStep{Operation: "UNMAPPED", OperandCodes: []financial.DRELineCode{financial.DREGrossRevenueCode}, OperandValues: []financial.DREAmount{{Available: true}}}); err == nil {
		t.Fatal("unknown operation was accepted as a formula")
	}
}

func TestRepositoryAllowsTaxResolutionAndReportsMissingDatabase(t *testing.T) {
	repository := NewRepository(nil)
	_, err := repository.Execute(context.Background(), uuid.New(), strings.Repeat("a", 64), financial.DREInput{
		PeriodStart: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
		PeriodEnd:   time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC),
		TaxResolution: &financial.DRETaxResolution{
			Competence: "2026-11", Kind: financial.DRETaxValueEstimated,
			Amount: financial.DREAmount{Available: true},
		},
	})
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("Execute() error = %v, want ErrUnavailable after accepting tax resolution", err)
	}
}

func TestDRELabelsAndInputHashValidation(t *testing.T) {
	if got := lineLabel(financial.DREIncomeTaxesCode); got != "Tributos sobre o lucro" {
		t.Fatalf("lineLabel(taxes) = %q", got)
	}
	if !isHex("0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef") {
		t.Fatal("valid SHA-256 hash was rejected")
	}
	if isHex("0123456789ABCDEF") || isHex("not-a-hash") {
		t.Fatal("invalid hash was accepted")
	}
}
