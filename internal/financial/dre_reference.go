package financial

import (
	"fmt"
	"strings"
	"time"

	"majucau.local/financial-intelligence/internal/domain"
)

const (
	DREReferenceVariableExpensesCode  DRELineCode = "VARIABLE_EXPENSES"
	DREReferenceContributionCode      DRELineCode = "CONTRIBUTION_MARGIN"
	DREReferenceFixedExpensesCode     DRELineCode = "FIXED_EXPENSES"
	DREReferenceManagerialEBITDACode  DRELineCode = "MANAGERIAL_EBITDA"
	DREReferenceFinancialIncomeCode   DRELineCode = "FINANCIAL_INCOME"
	DREReferenceFinancialExpenseCode  DRELineCode = "FINANCIAL_EXPENSE"
	DREReferenceOtherIncomeCode       DRELineCode = "OTHER_INCOME"
	DREReferenceCapexCode             DRELineCode = "CAPEX"
	DREReferenceAdjustedNetCode       DRELineCode = "ADJUSTED_NET_INCOME"
	DREReferenceShippingCostCode      DRELineCode = "SHIPPING_COST"
	DREReferenceMerchandiseSoldCode   DRELineCode = "MERCHANDISE_SOLD"
	DREReferenceShippingSourceCode    DRELineCode = "-2"
	DREReferenceMerchandiseSourceCode DRELineCode = "-1"
)

// DREReferenceInput contains non-negative source magnitudes already grouped
// by the exact category line codes in the approved reference manual. The
// source adapter must set Available=false when coverage or classification is
// incomplete; absence is never interpreted as a verified zero here.
type DREReferenceInput struct {
	PeriodStart   time.Time
	PeriodEnd     time.Time
	RuleVersion   string
	SourceLines   map[DRELineCode]DREAmount
	TaxResolution *DRETaxResolution
}

// DREReferenceResult is the mirror-reference waterfall used for review before
// any adjusted managerial view is approved. Expenses and CAPEX are persisted
// as negative effects on result; source magnitudes are expected non-negative.
type DREReferenceResult struct {
	PeriodStart       time.Time
	PeriodEnd         time.Time
	RuleVersion       string
	Status            domain.DataStatus
	Lines             []DRELine
	CalculationMemory []DRECalculationStep
	SourceLines       map[DRELineCode]DREAmount
	TaxValueKind      DRETaxValueKind
	TaxResolution     *DRETaxResolution
}

var dreReferenceDeductions = []DRELineCode{
	"DAS", "GNRE", "ICMS_ST", "DESCONTOS_INCONDICIONAL",
	"DEVOLUCOES_DE_VENDAS", "OUTROS_TRIBUTOS",
}

var dreReferenceVariableExpenses = []DRELineCode{
	"FRETE_PAGO_MAJUCAU", "FRETE_PAGO_POR_CLIENTE", "COMISSOES",
	"MARKETING", "TAXAS_DE_VENDAS", "OUTRAS_DESP_COMERCIAIS",
}

var dreReferenceFixedExpenses = []DRELineCode{
	"MAO_DE_OBRA_PRODUCAO", "OCUPACAO", "MAO_DE_OBRA_ADMINISTRATIVO",
	"BENEFICIOS_GERAIS", "SERVICOS_PROFISSIONAIS", "CONSUMO_E_MANUTENCAO",
	"SOFTWARE", "VIAGENS_E_TRANSPORTE", "PROMOTORIA_DE_VENDAS",
	"PRO_LABORE", "RETIRADA_DE_LUCRO", "OUTRAS_DESPESAS",
}

var dreReferenceCapex = []DRELineCode{
	"EQUIPAMENTOS", "EDIFICIOS_E_CONSTRUCOES", "MAQUINARIO_PRODUTIVO",
	"TECNOLOGIA", "MOVEIS_E_UTENSILIOS",
}

// CalculateDREReference applies the order and formulas from section 6.4 of
// Manual_DRE_Intelligence_Majucau_Dev.md. It does not import, classify, or
// reconcile source records; it fails closed when any required source group is
// absent or incomplete.
func CalculateDREReference(in DREReferenceInput) (DREReferenceResult, error) {
	start, end := dateOnly(in.PeriodStart), dateOnly(in.PeriodEnd)
	if strings.TrimSpace(in.RuleVersion) == "" || in.PeriodStart.IsZero() || in.PeriodEnd.IsZero() ||
		start.After(end) || start.Day() != 1 || start.Year() != end.Year() || start.Month() != end.Month() || end.Day() != start.AddDate(0, 1, -1).Day() ||
		in.TaxResolution == nil {
		return DREReferenceResult{}, ErrInvalidDREInput
	}
	competence := start.Format("2006-01")
	if in.TaxResolution.Competence != competence {
		return DREReferenceResult{}, fmt.Errorf("%w: DRE tax competence %q does not match period %q", ErrInvalidDREInput, in.TaxResolution.Competence, competence)
	}
	expected, err := dreReferenceSourceLineCodes()
	if err != nil {
		return DREReferenceResult{}, err
	}
	for code := range in.SourceLines {
		if _, ok := expected[code]; !ok {
			return DREReferenceResult{}, fmt.Errorf("%w: unknown DRE reference source line %q", ErrInvalidDREInput, code)
		}
	}
	sourceLines := make(map[DRELineCode]DREAmount, len(expected))
	for code := range expected {
		value, ok := in.SourceLines[code]
		if !ok {
			value = DREAmount{}
		}
		if value.Available && value.Amount.IsNegative() {
			return DREReferenceResult{}, fmt.Errorf("%w: DRE reference source magnitude %q is negative", ErrInvalidDREInput, code)
		}
		sourceLines[code] = value
	}
	switch in.TaxResolution.Kind {
	case DRETaxValueActual, DRETaxValueEstimated:
		if !in.TaxResolution.Amount.Available || in.TaxResolution.Amount.Amount.IsPositive() {
			return DREReferenceResult{}, fmt.Errorf("%w: resolved DAS must be an available negative DRE effect", ErrInvalidDREInput)
		}
		amount, err := in.TaxResolution.Amount.Amount.Negate()
		if err != nil {
			return DREReferenceResult{}, fmt.Errorf("convert resolved DAS to source magnitude: %w", err)
		}
		sourceLines["DAS"] = DREAmount{Amount: amount, Available: true}
	case DRETaxValueUnavailable:
		if in.TaxResolution.Amount.Available {
			return DREReferenceResult{}, fmt.Errorf("%w: unavailable DAS resolution contains an amount", ErrInvalidDREInput)
		}
		sourceLines["DAS"] = DREAmount{}
	default:
		return DREReferenceResult{}, fmt.Errorf("%w: unknown DRE tax resolution kind %q", ErrInvalidDREInput, in.TaxResolution.Kind)
	}

	positive := func(code DRELineCode) DREAmount { return sourceLines[code] }
	negative := func(code DRELineCode) (DREAmount, error) { return signedReferenceAmount(sourceLines[code], -1) }
	categoryRows := func(codes []DRELineCode, sign int) ([]DRELine, []DRELineCode, []DREAmount, error) {
		lines := make([]DRELine, 0, len(codes))
		values := make([]DREAmount, 0, len(codes))
		for _, code := range codes {
			value, err := signedReferenceAmount(sourceLines[code], sign)
			if err != nil {
				return nil, nil, nil, err
			}
			lines = append(lines, dreLine(code, value))
			values = append(values, value)
		}
		return lines, append([]DRELineCode(nil), codes...), values, nil
	}
	grossRevenue := positive("RECEITA_OPERACIONAL_BRUTA")
	deductionLines, deductionCodes, deductionValues, err := categoryRows(dreReferenceDeductions, -1)
	if err != nil {
		return DREReferenceResult{}, fmt.Errorf("prepare DRE reference deduction lines: %w", err)
	}
	deductions, err := sumDREAmounts(deductionValues...)
	if err != nil {
		return DREReferenceResult{}, fmt.Errorf("calculate DRE reference deductions: %w", err)
	}
	netRevenue, err := sumDREAmounts(grossRevenue, deductions)
	if err != nil {
		return DREReferenceResult{}, fmt.Errorf("calculate DRE reference net revenue: %w", err)
	}
	merchandiseSold, err := negative(DREReferenceMerchandiseSourceCode)
	if err != nil {
		return DREReferenceResult{}, fmt.Errorf("calculate DRE reference merchandise cost: %w", err)
	}
	shippingCost, err := negative(DREReferenceShippingSourceCode)
	if err != nil {
		return DREReferenceResult{}, fmt.Errorf("calculate DRE reference shipping cost: %w", err)
	}
	grossProfit, err := sumDREAmounts(netRevenue, merchandiseSold)
	if err != nil {
		return DREReferenceResult{}, fmt.Errorf("calculate DRE reference gross profit: %w", err)
	}
	variableLines, variableCodes, variableValues, err := categoryRows(dreReferenceVariableExpenses, -1)
	if err != nil {
		return DREReferenceResult{}, fmt.Errorf("prepare DRE reference variable expense lines: %w", err)
	}
	variableExpenses, err := sumDREAmounts(variableValues...)
	if err != nil {
		return DREReferenceResult{}, fmt.Errorf("calculate DRE reference variable expenses: %w", err)
	}
	contributionMargin, err := sumDREAmounts(netRevenue, merchandiseSold, shippingCost, variableExpenses)
	if err != nil {
		return DREReferenceResult{}, fmt.Errorf("calculate DRE reference contribution margin: %w", err)
	}
	fixedLines, fixedCodes, fixedValues, err := categoryRows(dreReferenceFixedExpenses, -1)
	if err != nil {
		return DREReferenceResult{}, fmt.Errorf("prepare DRE reference fixed expense lines: %w", err)
	}
	fixedExpenses, err := sumDREAmounts(fixedValues...)
	if err != nil {
		return DREReferenceResult{}, fmt.Errorf("calculate DRE reference fixed expenses: %w", err)
	}
	managerialEBITDA, err := sumDREAmounts(contributionMargin, fixedExpenses)
	if err != nil {
		return DREReferenceResult{}, fmt.Errorf("calculate DRE reference managerial EBITDA: %w", err)
	}
	financialIncome := positive("RECEITA_FINANCEIRA")
	financialExpense, err := negative("DESPESA_FINANCEIRA")
	if err != nil {
		return DREReferenceResult{}, fmt.Errorf("calculate DRE reference financial expense: %w", err)
	}
	otherIncome := positive("OUTRAS_RECEITAS")
	netIncome, err := sumDREAmounts(managerialEBITDA, financialIncome, financialExpense, otherIncome)
	if err != nil {
		return DREReferenceResult{}, fmt.Errorf("calculate DRE reference net income: %w", err)
	}
	capexLines, capexCodes, capexValues, err := categoryRows(dreReferenceCapex, -1)
	if err != nil {
		return DREReferenceResult{}, fmt.Errorf("prepare DRE reference CAPEX lines: %w", err)
	}
	capex, err := sumDREAmounts(capexValues...)
	if err != nil {
		return DREReferenceResult{}, fmt.Errorf("calculate DRE reference CAPEX: %w", err)
	}
	adjustedNet, err := sumDREAmounts(netIncome, capex)
	if err != nil {
		return DREReferenceResult{}, fmt.Errorf("calculate DRE reference adjusted net income: %w", err)
	}

	lines := []DRELine{
		dreLine(DREGrossRevenueCode, grossRevenue),
	}
	lines = append(lines, deductionLines...)
	lines = append(lines,
		dreLine(DRERevenueDeductionsCode, deductions),
		dreLine(DRENetRevenueCode, netRevenue),
		dreLine(DREReferenceMerchandiseSoldCode, merchandiseSold),
		dreLine(DREReferenceShippingCostCode, shippingCost),
		dreLine(DREGrossProfitCode, grossProfit),
	)
	lines = append(lines, variableLines...)
	lines = append(lines,
		dreLine(DREReferenceVariableExpensesCode, variableExpenses),
		dreLine(DREReferenceContributionCode, contributionMargin),
	)
	lines = append(lines, fixedLines...)
	lines = append(lines,
		dreLine(DREReferenceFixedExpensesCode, fixedExpenses),
		dreLine(DREReferenceManagerialEBITDACode, managerialEBITDA),
		dreLine(DREReferenceFinancialIncomeCode, financialIncome),
		dreLine(DREReferenceFinancialExpenseCode, financialExpense),
		dreLine(DREReferenceOtherIncomeCode, otherIncome),
		dreLine(DRENetIncomeCode, netIncome),
	)
	lines = append(lines, capexLines...)
	lines = append(lines,
		dreLine(DREReferenceCapexCode, capex),
		dreLine(DREReferenceAdjustedNetCode, adjustedNet),
	)
	memory := []DRECalculationStep{
		dreCalculationStep(DRERevenueDeductionsCode, "SUM", deductionCodes, deductionValues, deductions),
		dreCalculationStep(DRENetRevenueCode, "SUM", []DRELineCode{DREGrossRevenueCode, DRERevenueDeductionsCode}, []DREAmount{grossRevenue, deductions}, netRevenue),
		dreCalculationStep(DREReferenceMerchandiseSoldCode, "NEGATIVE_SOURCE_GROUP", []DRELineCode{DREReferenceMerchandiseSourceCode}, []DREAmount{sourceLines[DREReferenceMerchandiseSourceCode]}, merchandiseSold),
		dreCalculationStep(DREReferenceShippingCostCode, "NEGATIVE_SOURCE_GROUP", []DRELineCode{DREReferenceShippingSourceCode}, []DREAmount{sourceLines[DREReferenceShippingSourceCode]}, shippingCost),
		dreCalculationStep(DREGrossProfitCode, "SUM", []DRELineCode{DRENetRevenueCode, DREReferenceMerchandiseSoldCode}, []DREAmount{netRevenue, merchandiseSold}, grossProfit),
		dreCalculationStep(DREReferenceVariableExpensesCode, "SUM", variableCodes, variableValues, variableExpenses),
		dreCalculationStep(DREReferenceContributionCode, "SUM", []DRELineCode{DRENetRevenueCode, DREReferenceMerchandiseSoldCode, DREReferenceShippingCostCode, DREReferenceVariableExpensesCode}, []DREAmount{netRevenue, merchandiseSold, shippingCost, variableExpenses}, contributionMargin),
		dreCalculationStep(DREReferenceFixedExpensesCode, "SUM", fixedCodes, fixedValues, fixedExpenses),
		dreCalculationStep(DREReferenceManagerialEBITDACode, "SUM", []DRELineCode{DREReferenceContributionCode, DREReferenceFixedExpensesCode}, []DREAmount{contributionMargin, fixedExpenses}, managerialEBITDA),
		dreCalculationStep(DREReferenceFinancialExpenseCode, "NEGATIVE_SOURCE_GROUP", []DRELineCode{"DESPESA_FINANCEIRA"}, []DREAmount{sourceLines["DESPESA_FINANCEIRA"]}, financialExpense),
		dreCalculationStep(DRENetIncomeCode, "SUM", []DRELineCode{DREReferenceManagerialEBITDACode, DREReferenceFinancialIncomeCode, DREReferenceFinancialExpenseCode, DREReferenceOtherIncomeCode}, []DREAmount{managerialEBITDA, financialIncome, financialExpense, otherIncome}, netIncome),
		dreCalculationStep(DREReferenceCapexCode, "SUM", capexCodes, capexValues, capex),
		dreCalculationStep(DREReferenceAdjustedNetCode, "SUM", []DRELineCode{DRENetIncomeCode, DREReferenceCapexCode}, []DREAmount{netIncome, capex}, adjustedNet),
	}
	status := domain.StatusProvisional
	for _, value := range sourceLines {
		if !value.Available {
			status = domain.StatusPartiallyConfirmed
			break
		}
	}
	return DREReferenceResult{
		PeriodStart: dateOnly(in.PeriodStart), PeriodEnd: dateOnly(in.PeriodEnd),
		RuleVersion: strings.TrimSpace(in.RuleVersion), Status: status,
		Lines: lines, CalculationMemory: memory, SourceLines: sourceLines,
		TaxValueKind: in.TaxResolution.Kind, TaxResolution: in.TaxResolution,
	}, nil
}

func dreReferenceSourceLineCodes() (map[DRELineCode]struct{}, error) {
	rules, err := AllDRECategoryRules()
	if err != nil {
		return nil, err
	}
	codes := make(map[DRELineCode]struct{}, len(rules)+2)
	for _, rule := range rules {
		codes[DRELineCode(rule.LineCode)] = struct{}{}
	}
	codes[DREReferenceMerchandiseSourceCode] = struct{}{}
	codes[DREReferenceShippingSourceCode] = struct{}{}
	return codes, nil
}

func sourceValues(source map[DRELineCode]DREAmount, codes []DRELineCode) []DREAmount {
	values := make([]DREAmount, len(codes))
	for i, code := range codes {
		values[i] = source[code]
	}
	return values
}

func signedReferenceAmount(value DREAmount, sign int) (DREAmount, error) {
	if !value.Available || sign >= 0 {
		return value, nil
	}
	amount, err := value.Amount.Negate()
	if err != nil {
		return DREAmount{}, err
	}
	return DREAmount{Amount: amount, Available: true}, nil
}
