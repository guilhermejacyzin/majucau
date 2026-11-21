package financial

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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

func TestDRECategoryMapExactlyMatchesApprovedManualSection10(t *testing.T) {
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("locate DRE category map test source")
	}
	manualPath := filepath.Join(filepath.Dir(sourceFile), "..", "..", "docs", "source", "Manual_DRE_Intelligence_Majucau_Dev.md")
	content, err := os.ReadFile(manualPath)
	if err != nil {
		t.Fatalf("read approved DRE manual: %v", err)
	}
	manualRules, err := parseApprovedManualCategoryRules(string(content))
	if err != nil {
		t.Fatalf("parse approved DRE manual: %v", err)
	}
	configuredRules, err := AllDRECategoryRules()
	if err != nil {
		t.Fatalf("AllDRECategoryRules() error = %v", err)
	}
	if len(manualRules) != DRECategoryRuleCount || len(configuredRules) != len(manualRules) {
		t.Fatalf("manual/map rule counts = %d/%d, want %d matching rows", len(manualRules), len(configuredRules), DRECategoryRuleCount)
	}
	configuredByID := make(map[string]DRECategoryRule, len(configuredRules))
	for _, rule := range configuredRules {
		configuredByID[rule.ID] = rule
	}
	for _, expected := range manualRules {
		actual, ok := configuredByID[expected.ID]
		if !ok {
			t.Errorf("manual category ID %s is missing from executable map", expected.ID)
			continue
		}
		if actual.Name != expected.Name || actual.LineCode != expected.LineCode || actual.ParentSubtotal != expected.ParentSubtotal || !sameDRECategorySources(actual.AllowedSources, expected.AllowedSources) {
			t.Errorf("category %s differs from approved manual: got %+v; want %+v", expected.ID, actual, expected)
		}
		delete(configuredByID, expected.ID)
	}
	for id := range configuredByID {
		t.Errorf("executable category ID %s is absent from approved manual section 10", id)
	}
}

type approvedManualDRECategory struct {
	ID             string
	Name           string
	LineCode       string
	AllowedSources []DRECategorySource
	ParentSubtotal bool
}

func parseApprovedManualCategoryRules(manual string) ([]approvedManualDRECategory, error) {
	const heading = "## 10. Matriz de implementação: 76 categorias por ID"
	lineCodes := map[string]string{
		"Benefícios Gerais":          "BENEFICIOS_GERAIS",
		"Comissões":                  "COMISSOES",
		"Consumo e Manutenção":       "CONSUMO_E_MANUTENCAO",
		"DAS":                        "DAS",
		"Descontos Incondicional":    "DESCONTOS_INCONDICIONAL",
		"Despesa Financeira":         "DESPESA_FINANCEIRA",
		"Devoluções de vendas":       "DEVOLUCOES_DE_VENDAS",
		"Edifícios e Construções":    "EDIFICIOS_E_CONSTRUCOES",
		"Equipamentos":               "EQUIPAMENTOS",
		"Frete pago Majucau":         "FRETE_PAGO_MAJUCAU",
		"Frete pago por cliente":     "FRETE_PAGO_POR_CLIENTE",
		"GNRE":                       "GNRE",
		"ICMS-ST":                    "ICMS_ST",
		"Mão de Obra Administrativo": "MAO_DE_OBRA_ADMINISTRATIVO",
		"Mão de Obra Produção":       "MAO_DE_OBRA_PRODUCAO",
		"Maquinário Produtivo":       "MAQUINARIO_PRODUTIVO",
		"Marketing":                  "MARKETING",
		"Móveis e Utensílios":        "MOVEIS_E_UTENSILIOS",
		"Ocupação":                   "OCUPACAO",
		"Outras Desp. Comerciais":    "OUTRAS_DESP_COMERCIAIS",
		"Outras Despesas":            "OUTRAS_DESPESAS",
		"Outras Receitas":            "OUTRAS_RECEITAS",
		"Outros Tributos":            "OUTROS_TRIBUTOS",
		"Pró Labore":                 "PRO_LABORE",
		"Promotoria de Vendas":       "PROMOTORIA_DE_VENDAS",
		"Receita Financeira":         "RECEITA_FINANCEIRA",
		"Receita Operacional Bruta":  "RECEITA_OPERACIONAL_BRUTA",
		"Retirada de Lucro":          "RETIRADA_DE_LUCRO",
		"Serviços Profissionais":     "SERVICOS_PROFISSIONAIS",
		"Software":                   "SOFTWARE",
		"Taxas de Vendas":            "TAXAS_DE_VENDAS",
		"Tecnologia":                 "TECNOLOGIA",
		"Viagens e Transporte":       "VIAGENS_E_TRANSPORTE",
	}
	var rows []approvedManualDRECategory
	inSection, inTable := false, false
	for _, line := range strings.Split(manual, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == heading {
			inSection = true
			continue
		}
		if !inSection {
			continue
		}
		if strings.HasPrefix(trimmed, "## ") {
			break
		}
		if !strings.HasPrefix(trimmed, "|") {
			if inTable {
				break
			}
			continue
		}
		cells := strings.Split(trimmed, "|")
		if len(cells) < 8 || strings.TrimSpace(cells[1]) == "#" || strings.HasPrefix(strings.TrimSpace(cells[1]), "---") {
			continue
		}
		id, name, lineLabel, sourceLabel, parentLabel := strings.TrimSpace(cells[2]), strings.TrimSpace(cells[3]), strings.TrimSpace(cells[4]), strings.TrimSpace(cells[5]), strings.TrimSpace(cells[6])
		lineCode, found := lineCodes[lineLabel]
		if !found {
			return nil, fmt.Errorf("no executable line-code contract for manual label %q", lineLabel)
		}
		var sources []DRECategorySource
		switch sourceLabel {
		case "Pagar + caixa débito":
			sources = []DRECategorySource{DRECategoryPayableTitle, DRECategoryCashDebit}
		case "Receber + caixa crédito":
			sources = []DRECategorySource{DRECategoryReceivableTitle, DRECategoryCashCredit}
		case "Caixa apenas":
			sources = []DRECategorySource{DRECategoryCashMovement}
		default:
			return nil, fmt.Errorf("unrecognized manual source contract %q for category %s", sourceLabel, id)
		}
		if id == "" || name == "" || (parentLabel != "Não" && !strings.HasPrefix(parentLabel, "Sim;")) {
			return nil, fmt.Errorf("incomplete manual category row for ID %q", id)
		}
		rows = append(rows, approvedManualDRECategory{
			ID: id, Name: name, LineCode: lineCode, AllowedSources: sources,
			ParentSubtotal: strings.HasPrefix(parentLabel, "Sim;"),
		})
		inTable = true
	}
	if !inSection {
		return nil, fmt.Errorf("manual section %q not found", heading)
	}
	if !inTable {
		return nil, fmt.Errorf("manual category table in section 10 is empty")
	}
	return rows, nil
}

func sameDRECategorySources(left, right []DRECategorySource) bool {
	if len(left) != len(right) {
		return false
	}
	seen := make(map[DRECategorySource]int, len(left))
	for _, source := range left {
		seen[source]++
	}
	for _, source := range right {
		seen[source]--
	}
	for _, count := range seen {
		if count != 0 {
			return false
		}
	}
	return true
}
