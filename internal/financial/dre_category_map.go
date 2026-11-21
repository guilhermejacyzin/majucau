package financial

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

//go:embed dre_category_rules.json
var dreCategoryRulesFile embed.FS

const (
	DRECategoryMapVersion = 1
	DRECategoryRuleCount  = 76

	// These two negative category IDs are reference-engine sentinels with
	// dedicated calculation engines, not Bling financial categories.
	DRESyntheticMerchandiseSoldCategoryID = "-1"
	DRESyntheticShippingCostCategoryID    = "-2"
)

var (
	ErrDRECategoryMapInvalid = errors.New("DRE category map is invalid")
	ErrDRECategoryUnmapped   = errors.New("DRE category is not mapped")
	dreCategoryMapOnce       sync.Once
	dreCategoryMap           map[string]DRECategoryRule
	dreCategoryMapOrdered    []DRECategoryRule
	dreCategoryMapErr        error
)

type DRECategorySource string

const (
	DRECategoryReceivableTitle DRECategorySource = "RECEIVABLE_TITLE"
	DRECategoryPayableTitle    DRECategorySource = "PAYABLE_TITLE"
	DRECategoryCashCredit      DRECategorySource = "CASH_CREDIT"
	DRECategoryCashDebit       DRECategorySource = "CASH_DEBIT"
	DRECategoryCashMovement    DRECategorySource = "CASH_MOVEMENT"
)

// DRECategoryRule is a versioned mapping transcribed from section 10 of the
// approved DRE manual. It classifies categories only; it does not select a
// record, decide competence, apply signs, or make a missing source equivalent
// to zero.
type DRECategoryRule struct {
	ID             string              `json:"id"`
	Name           string              `json:"name"`
	LineCode       string              `json:"line_code"`
	AllowedSources []DRECategorySource `json:"allowed_sources"`
	ParentSubtotal bool                `json:"parent_subtotal"`
}

type dreCategoryMapDocument struct {
	Version int               `json:"version"`
	Source  string            `json:"source"`
	Rules   []DRECategoryRule `json:"rules"`
}

var dreCategoryLineCodePattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)

// LookupDRECategoryRule returns the approved mapping for a canonical Bling
// category ID. Unknown or malformed IDs fail closed so a new category cannot
// silently enter a DRE line.
func LookupDRECategoryRule(id string) (DRECategoryRule, error) {
	if err := loadDRECategoryMap(); err != nil {
		return DRECategoryRule{}, err
	}
	if !isCanonicalDRECategoryID(id) {
		return DRECategoryRule{}, ErrDRECategoryUnmapped
	}
	rule, ok := dreCategoryMap[id]
	if !ok {
		return DRECategoryRule{}, ErrDRECategoryUnmapped
	}
	return cloneDRECategoryRule(rule), nil
}

// AllDRECategoryRules returns the approved mapping in manual order. Callers
// receive copies so runtime code cannot mutate the embedded rule set.
func AllDRECategoryRules() ([]DRECategoryRule, error) {
	if err := loadDRECategoryMap(); err != nil {
		return nil, err
	}
	rules := make([]DRECategoryRule, len(dreCategoryMapOrdered))
	for i, rule := range dreCategoryMapOrdered {
		rules[i] = cloneDRECategoryRule(rule)
	}
	return rules, nil
}

// AllowsSource checks the source contract from the approved manual. A broad
// CASH_MOVEMENT rule (currently only Alimentação) accepts either cash
// direction; the caller must still select and sign the record by its direction.
func (rule DRECategoryRule) AllowsSource(source DRECategorySource) bool {
	for _, allowed := range rule.AllowedSources {
		if allowed == source {
			return true
		}
		if allowed == DRECategoryCashMovement && (source == DRECategoryCashCredit || source == DRECategoryCashDebit) {
			return true
		}
	}
	return false
}

func loadDRECategoryMap() error {
	dreCategoryMapOnce.Do(func() {
		content, err := dreCategoryRulesFile.ReadFile("dre_category_rules.json")
		if err != nil {
			dreCategoryMapErr = fmt.Errorf("read embedded DRE category map: %w", ErrDRECategoryMapInvalid)
			return
		}
		decoder := json.NewDecoder(bytes.NewReader(content))
		decoder.DisallowUnknownFields()
		var document dreCategoryMapDocument
		if err := decoder.Decode(&document); err != nil {
			dreCategoryMapErr = fmt.Errorf("decode embedded DRE category map: %w", ErrDRECategoryMapInvalid)
			return
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			dreCategoryMapErr = fmt.Errorf("embedded DRE category map has trailing data: %w", ErrDRECategoryMapInvalid)
			return
		}
		if err := validateDRECategoryMap(document); err != nil {
			dreCategoryMapErr = err
			return
		}
		dreCategoryMap = make(map[string]DRECategoryRule, len(document.Rules))
		dreCategoryMapOrdered = make([]DRECategoryRule, len(document.Rules))
		for i, rule := range document.Rules {
			rule = cloneDRECategoryRule(rule)
			dreCategoryMap[rule.ID] = rule
			dreCategoryMapOrdered[i] = rule
		}
	})
	return dreCategoryMapErr
}

func validateDRECategoryMap(document dreCategoryMapDocument) error {
	if document.Version != DRECategoryMapVersion || strings.TrimSpace(document.Source) == "" || len(document.Rules) != DRECategoryRuleCount {
		return ErrDRECategoryMapInvalid
	}
	seen := make(map[string]struct{}, len(document.Rules))
	validSources := map[DRECategorySource]struct{}{
		DRECategoryReceivableTitle: {},
		DRECategoryPayableTitle:    {},
		DRECategoryCashCredit:      {},
		DRECategoryCashDebit:       {},
		DRECategoryCashMovement:    {},
	}
	for _, rule := range document.Rules {
		if !isCanonicalDRECategoryID(rule.ID) || strings.TrimSpace(rule.Name) == "" || !dreCategoryLineCodePattern.MatchString(rule.LineCode) || len(rule.AllowedSources) == 0 {
			return ErrDRECategoryMapInvalid
		}
		if _, duplicate := seen[rule.ID]; duplicate {
			return ErrDRECategoryMapInvalid
		}
		seen[rule.ID] = struct{}{}
		allowed := make(map[DRECategorySource]struct{}, len(rule.AllowedSources))
		for _, source := range rule.AllowedSources {
			if _, ok := validSources[source]; !ok {
				return ErrDRECategoryMapInvalid
			}
			if _, duplicate := allowed[source]; duplicate {
				return ErrDRECategoryMapInvalid
			}
			allowed[source] = struct{}{}
		}
	}
	return nil
}

func isCanonicalDRECategoryID(id string) bool {
	parsed, err := strconv.ParseUint(id, 10, 64)
	return err == nil && parsed > 0 && strconv.FormatUint(parsed, 10) == id
}

func cloneDRECategoryRule(rule DRECategoryRule) DRECategoryRule {
	rule.AllowedSources = append([]DRECategorySource(nil), rule.AllowedSources...)
	return rule
}
