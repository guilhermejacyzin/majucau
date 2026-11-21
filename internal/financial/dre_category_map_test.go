package financial

import (
	"errors"
	"testing"
)

func TestApprovedDRECategoryMapLoadsAllVersionedRules(t *testing.T) {
	rules, err := AllDRECategoryRules()
	if err != nil {
		t.Fatalf("AllDRECategoryRules() error = %v", err)
	}
	if len(rules) != DRECategoryRuleCount {
		t.Fatalf("got %d DRE category rules, want %d", len(rules), DRECategoryRuleCount)
	}
	seen := make(map[string]struct{}, len(rules))
	for _, rule := range rules {
		if _, duplicate := seen[rule.ID]; duplicate {
			t.Fatalf("duplicate DRE category ID %q", rule.ID)
		}
		seen[rule.ID] = struct{}{}
		if rule.ID == DRESyntheticMerchandiseSoldCategoryID || rule.ID == DRESyntheticShippingCostCategoryID {
			t.Fatalf("synthetic category %q must not be classified as a Bling category", rule.ID)
		}
	}
}

func TestDRECategoryRuleMatchesApprovedSourcesAndSubtotalBehavior(t *testing.T) {
	cases := []struct {
		name           string
		id             string
		lineCode       string
		sources        []DRECategorySource
		reject         []DRECategorySource
		parentSubtotal bool
	}{
		{
			name:     "sales category",
			id:       "12805089610",
			lineCode: "RECEITA_OPERACIONAL_BRUTA",
			sources:  []DRECategorySource{DRECategoryReceivableTitle, DRECategoryCashCredit},
			reject:   []DRECategorySource{DRECategoryPayableTitle, DRECategoryCashDebit},
		},
		{
			name:     "cash-only category",
			id:       "12805089632",
			lineCode: "BENEFICIOS_GERAIS",
			sources:  []DRECategorySource{DRECategoryCashCredit, DRECategoryCashDebit},
			reject:   []DRECategorySource{DRECategoryReceivableTitle, DRECategoryPayableTitle},
		},
		{
			name:           "employee benefits parent",
			id:             "12805089690",
			lineCode:       "BENEFICIOS_GERAIS",
			sources:        []DRECategorySource{DRECategoryPayableTitle, DRECategoryCashDebit},
			parentSubtotal: true,
		},
		{
			name:     "customer-paid reshipment freight",
			id:       "14742487763",
			lineCode: "FRETE_PAGO_POR_CLIENTE",
			sources:  []DRECategorySource{DRECategoryReceivableTitle, DRECategoryCashCredit},
			reject:   []DRECategorySource{DRECategoryPayableTitle, DRECategoryCashDebit},
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			rule, err := LookupDRECategoryRule(test.id)
			if err != nil {
				t.Fatalf("LookupDRECategoryRule(%q) error = %v", test.id, err)
			}
			if rule.LineCode != test.lineCode || rule.ParentSubtotal != test.parentSubtotal {
				t.Fatalf("got line=%q parent=%t, want line=%q parent=%t", rule.LineCode, rule.ParentSubtotal, test.lineCode, test.parentSubtotal)
			}
			for _, source := range test.sources {
				if !rule.AllowsSource(source) {
					t.Errorf("category %q should accept source %q", test.id, source)
				}
			}
			for _, source := range test.reject {
				if rule.AllowsSource(source) {
					t.Errorf("category %q should reject source %q", test.id, source)
				}
			}
		})
	}
}

func TestDRECategoryLookupRejectsUnmappedAndNoncanonicalIDs(t *testing.T) {
	for _, id := range []string{"", "unknown", "12805089610.0", "012805089610", "0", DRESyntheticMerchandiseSoldCategoryID, DRESyntheticShippingCostCategoryID} {
		if _, err := LookupDRECategoryRule(id); !errors.Is(err, ErrDRECategoryUnmapped) {
			t.Errorf("LookupDRECategoryRule(%q) error = %v, want ErrDRECategoryUnmapped", id, err)
		}
	}
}

func TestDRECategoryRulesAreReturnedAsCopies(t *testing.T) {
	rules, err := AllDRECategoryRules()
	if err != nil {
		t.Fatalf("AllDRECategoryRules() error = %v", err)
	}
	rules[0].Name = "altered"
	rules[0].AllowedSources[0] = DRECategoryCashDebit

	again, err := LookupDRECategoryRule("12805089610")
	if err != nil {
		t.Fatalf("LookupDRECategoryRule() error = %v", err)
	}
	if again.Name == "altered" || again.AllowedSources[0] == DRECategoryCashDebit {
		t.Fatal("caller mutation changed the embedded DRE category map")
	}
}
