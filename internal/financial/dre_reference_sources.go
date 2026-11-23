package financial

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"majucau.local/financial-intelligence/internal/domain"
)

var ErrInvalidDREReferenceSources = errors.New("invalid DRE reference source facts")

const (
	DRECashCreditDirection = "C"
	DRECashDebitDirection  = "D"
	DRECashSettlementType  = "2"
)

// DREReferenceSourceFact is one immutable source record already translated
// from a Bling RAW record. Amount is a non-negative source magnitude. The
// adapter must preserve the original category, competence and source identity;
// it must not infer a missing category or competence from text or due date.
type DREReferenceSourceFact struct {
	SourceRecordID  string
	SourceItemKey   string
	CategoryID      string
	Source          DRECategorySource
	CompetenceDate  *time.Time
	Amount          domain.Money
	CashDirection   string
	TransactionType string
	Eligible        bool
	ExclusionReason string
}

// DREReferenceSourceCoverage is set by the importer only after it validates
// the source batch, pagination and normalization for the selected period.
// Missing map entries are incomplete, never a confirmed zero.
type DREReferenceSourceCoverage map[DRECategorySource]bool

type DREReferenceContribution struct {
	SourceRecordID  string
	SourceItemKey   string
	CategoryID      string
	LineCode        DRELineCode
	Source          DRECategorySource
	CompetenceDate  *time.Time
	SourceAmount    domain.Money
	Included        bool
	InclusionRule   string
	ExclusionReason string
}

type DREReferenceSourceAggregation struct {
	SourceLines   map[DRELineCode]DREAmount
	Contributions []DREReferenceContribution
	Issues        []string
}

// AggregateDREReferenceSources maps source category IDs through the approved
// manual, applies its competence, source, parent-category and Caixa/Bancos
// settlement rules, and returns line magnitudes for CalculateDREReference.
// It preserves exclusions for the later persisted audit trail. It does not
// classify by free text, replace missing values with zero, or claim that a
// technically complete source has been reconciled to the accounting reference.
func AggregateDREReferenceSources(periodStart, periodEnd time.Time, facts []DREReferenceSourceFact, coverage DREReferenceSourceCoverage) (DREReferenceSourceAggregation, error) {
	start, end := dateOnly(periodStart), dateOnly(periodEnd)
	if periodStart.IsZero() || periodEnd.IsZero() || start.After(end) || start.Day() != 1 || start.Year() != end.Year() || start.Month() != end.Month() || end.Day() != start.AddDate(0, 1, -1).Day() {
		return DREReferenceSourceAggregation{}, ErrInvalidDREInput
	}
	rules, err := AllDRECategoryRules()
	if err != nil {
		return DREReferenceSourceAggregation{}, err
	}
	rulesByID := make(map[string]DRECategoryRule, len(rules))
	lineSources := make(map[DRELineCode]map[DRECategorySource]struct{})
	lineTotals := make(map[DRELineCode]domain.Money)
	for _, rule := range rules {
		rulesByID[rule.ID] = rule
		line := DRELineCode(rule.LineCode)
		if lineSources[line] == nil {
			lineSources[line] = make(map[DRECategorySource]struct{})
		}
		for _, source := range rule.AllowedSources {
			lineSources[line][source] = struct{}{}
		}
	}

	result := DREReferenceSourceAggregation{
		SourceLines:   make(map[DRELineCode]DREAmount, len(lineSources)+2),
		Contributions: make([]DREReferenceContribution, 0, len(facts)),
		Issues:        make([]string, 0),
	}
	for line := range lineSources {
		lineTotals[line] = domain.ZeroMoney()
	}
	lineTotals[DREReferenceMerchandiseSourceCode] = domain.ZeroMoney()
	lineTotals[DREReferenceShippingSourceCode] = domain.ZeroMoney()
	lineSources[DREReferenceMerchandiseSourceCode] = map[DRECategorySource]struct{}{DRECategoryPayableTitle: {}}
	lineSources[DREReferenceShippingSourceCode] = map[DRECategorySource]struct{}{DRECategoryPayableTitle: {}}
	lineComplete := make(map[DRELineCode]bool, len(lineSources))
	for line, sources := range lineSources {
		lineComplete[line] = len(sources) > 0
		for source := range sources {
			if !dreSourceCovered(source, coverage) {
				lineComplete[line] = false
				break
			}
		}
	}
	markSourceIncomplete := func(source DRECategorySource, reason string) {
		for line, sources := range lineSources {
			for required := range sources {
				if dreCoverageSource(required) == dreCoverageSource(source) {
					lineComplete[line] = false
					break
				}
			}
		}
		if reason != "" {
			result.Issues = append(result.Issues, reason)
		}
	}

	for _, fact := range facts {
		if err := validateDREReferenceSourceFact(fact); err != nil {
			return DREReferenceSourceAggregation{}, fmt.Errorf("validate DRE source record %q: %w", fact.SourceRecordID, err)
		}
		if !fact.Eligible {
			result.Contributions = append(result.Contributions, DREReferenceContribution{
				SourceRecordID: fact.SourceRecordID, SourceItemKey: fact.SourceItemKey,
				CategoryID: fact.CategoryID, Source: fact.Source,
				CompetenceDate: copyDREDate(fact.CompetenceDate), SourceAmount: fact.Amount,
				Included: false, InclusionRule: "EXCLUDED_BY_SOURCE_ELIGIBILITY",
				ExclusionReason: strings.TrimSpace(fact.ExclusionReason),
			})
			continue
		}
		if fact.CompetenceDate == nil {
			markSourceIncomplete(fact.Source, "Competência ausente em registro de origem: "+fact.SourceRecordID)
			continue
		}
		competenceDate := dateOnly(*fact.CompetenceDate)
		if competenceDate.Before(start) || competenceDate.After(end) {
			continue
		}
		if dreCoverageSource(fact.Source) == DRECategoryCashMovement && fact.TransactionType == DRECashSettlementType {
			result.Contributions = append(result.Contributions, DREReferenceContribution{
				SourceRecordID: fact.SourceRecordID, SourceItemKey: fact.SourceItemKey,
				CategoryID: fact.CategoryID, Source: fact.Source, CompetenceDate: copyDREDate(&competenceDate),
				SourceAmount: fact.Amount, Included: false, InclusionRule: "EXCLUDED_CASH_SETTLEMENT",
				ExclusionReason: "Baixa de título (tipo de lançamento 2) já representada em Contas a Receber ou Contas a Pagar.",
			})
			continue
		}
		rule, ok := rulesByID[fact.CategoryID]
		if !ok {
			markSourceIncomplete(fact.Source, "Categoria sem regra aprovada: "+fact.CategoryID)
			continue
		}
		line := DRELineCode(rule.LineCode)
		if rule.ParentSubtotal {
			result.Contributions = append(result.Contributions, DREReferenceContribution{
				SourceRecordID: fact.SourceRecordID, SourceItemKey: fact.SourceItemKey,
				CategoryID: fact.CategoryID, LineCode: line, Source: fact.Source,
				CompetenceDate: copyDREDate(&competenceDate), SourceAmount: fact.Amount,
				Included: false, InclusionRule: "EXCLUDED_PARENT_SUBTOTAL",
				ExclusionReason: "Categoria pai é subtotal; somar somente as categorias filhas.",
			})
			continue
		}
		effectiveSource, err := dreEffectiveCategorySource(fact)
		if err != nil {
			markSourceIncomplete(fact.Source, "Direção do movimento de Caixa e Bancos ausente ou inválida: "+fact.SourceRecordID)
			continue
		}
		if !rule.AllowsSource(effectiveSource) || !dreCashDirectionMatchesLine(effectiveSource, line) {
			markSourceIncomplete(fact.Source, "Origem ou direção não permitida pela categoria: "+fact.SourceRecordID)
			continue
		}
		updated, err := lineTotals[line].Add(fact.Amount)
		if err != nil {
			return DREReferenceSourceAggregation{}, fmt.Errorf("aggregate DRE source line %s: %w", line, err)
		}
		lineTotals[line] = updated
		result.Contributions = append(result.Contributions, DREReferenceContribution{
			SourceRecordID: fact.SourceRecordID, SourceItemKey: fact.SourceItemKey,
			CategoryID: fact.CategoryID, LineCode: line, Source: effectiveSource,
			CompetenceDate: copyDREDate(&competenceDate), SourceAmount: fact.Amount,
			Included: true, InclusionRule: "CATEGORY_ID_AND_COMPETENCE_FROM_MANUAL",
		})
	}

	for line, total := range lineTotals {
		result.SourceLines[line] = DREAmount{Amount: total, Available: lineComplete[line]}
	}
	return result, nil
}

func validateDREReferenceSourceFact(fact DREReferenceSourceFact) error {
	if strings.TrimSpace(fact.SourceRecordID) == "" || len(fact.SourceRecordID) > 256 || len(fact.SourceItemKey) > 256 || len(fact.CategoryID) > 64 || fact.Amount.IsNegative() {
		return ErrInvalidDREReferenceSources
	}
	switch fact.Source {
	case DRECategoryReceivableTitle, DRECategoryPayableTitle, DRECategoryCashCredit, DRECategoryCashDebit, DRECategoryCashMovement:
	default:
		return ErrInvalidDREReferenceSources
	}
	if !fact.Eligible && strings.TrimSpace(fact.ExclusionReason) == "" {
		return ErrInvalidDREReferenceSources
	}
	return nil
}

func dreEffectiveCategorySource(fact DREReferenceSourceFact) (DRECategorySource, error) {
	if fact.Source != DRECategoryCashMovement {
		return fact.Source, nil
	}
	switch fact.CashDirection {
	case DRECashCreditDirection:
		return DRECategoryCashCredit, nil
	case DRECashDebitDirection:
		return DRECategoryCashDebit, nil
	default:
		return "", ErrInvalidDREReferenceSources
	}
}

func dreCashDirectionMatchesLine(source DRECategorySource, line DRELineCode) bool {
	if source != DRECategoryCashCredit && source != DRECategoryCashDebit {
		return true
	}
	isIncome := line == "RECEITA_OPERACIONAL_BRUTA" || line == "RECEITA_FINANCEIRA" || line == "OUTRAS_RECEITAS"
	if isIncome {
		return source == DRECategoryCashCredit
	}
	return source == DRECategoryCashDebit
}

func dreCoverageSource(source DRECategorySource) DRECategorySource {
	if source == DRECategoryCashCredit || source == DRECategoryCashDebit {
		return DRECategoryCashMovement
	}
	return source
}

func dreSourceCovered(source DRECategorySource, coverage DREReferenceSourceCoverage) bool {
	return coverage[dreCoverageSource(source)]
}

func copyDREDate(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	copy := dateOnly(*value)
	return &copy
}
