package bling

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestParseReceivableAPIListAndDetailWithoutClassifyingCustomerType(t *testing.T) {
	listPayload := json.RawMessage(`{"id":321,"situacao":3,"vencimento":"2026-11-12","dataEmissao":"2026-10-01","valor":100.25,"contato":{"id":9,"nome":"Cliente Teste","tipo":"F"},"formaPagamento":{"id":11},"contaContabil":{"id":12},"portador":{"id":13}}`)
	list, err := parseReceivableAPIListRecord(listPayload)
	if err != nil {
		t.Fatalf("parse receivable list = %v", err)
	}
	if list.ID != 321 || list.Status != 3 || list.Contact.ID != 9 {
		t.Fatalf("parsed list identity/status/contact = %+v", list)
	}
	listNormalized, err := normalizedReceivableFromList(list, normalizedReceivable{})
	if err != nil || listNormalized.SourcePaymentMethodID == nil || *listNormalized.SourcePaymentMethodID != 11 || listNormalized.SourceAccountingAccountID == nil || *listNormalized.SourceAccountingAccountID != 12 || listNormalized.SourceFinancialAccountID == nil || *listNormalized.SourceFinancialAccountID != 13 {
		t.Fatalf("parsed list source references = %+v, %v", listNormalized, err)
	}
	amount, err := parseRequiredAPIMoney(list.Amount)
	wantAmount := pgtype.Numeric{}
	if scanErr := wantAmount.Scan("100.25"); scanErr != nil {
		t.Fatal(scanErr)
	}
	if err != nil || amount.Int.Cmp(wantAmount.Int) != 0 || amount.Exp != wantAmount.Exp {
		t.Fatalf("parsed receivable amount = %+v, %v", amount, err)
	}

	detailPayload := json.RawMessage(`{"id":321,"situacao":3,"vencimento":"2026-11-12","dataEmissao":"2026-10-01","competencia":"2026-10-01","numeroDocumento":"R-321","valor":100.25,"saldo":40.10,"contato":{"id":9},"formaPagamento":{"id":11},"contaContabil":{"id":12},"portador":{"id":13},"categoria":{"id":14}}`)
	detail, err := parseReceivableAPIDetail(detailPayload, 321)
	if err != nil {
		t.Fatalf("parse receivable detail = %v", err)
	}
	if detail.Status != list.Status || detail.Contact.ID != list.Contact.ID {
		t.Fatalf("detail changed list status/contact: %+v", detail)
	}
	detailNormalized, err := normalizedReceivableFromDetail(detail, normalizedReceivable{})
	if err != nil || detailNormalized.SourcePaymentMethodID == nil || *detailNormalized.SourcePaymentMethodID != 11 || detailNormalized.SourceAccountingAccountID == nil || *detailNormalized.SourceAccountingAccountID != 12 || detailNormalized.SourceFinancialAccountID == nil || *detailNormalized.SourceFinancialAccountID != 13 || detailNormalized.SourceCategoryID == nil || *detailNormalized.SourceCategoryID != "14" {
		t.Fatalf("parsed detail source references = %+v, %v", detailNormalized, err)
	}
	open, err := parseRequiredAPIMoney(detail.OpenAmount)
	wantOpen := pgtype.Numeric{}
	if scanErr := wantOpen.Scan("40.10"); scanErr != nil {
		t.Fatal(scanErr)
	}
	if err != nil || open.Int.Cmp(wantOpen.Int) != 0 || open.Exp != wantOpen.Exp {
		t.Fatalf("parsed outstanding balance = %+v, %v", open, err)
	}
}

func TestReceivableCategoryIDPreservesExactIdentityAndRejectsNegative(t *testing.T) {
	if got, err := receivableCategoryID(&receivableAPISourceReference{ID: 0}); err != nil || got != nil {
		t.Fatalf("zero category should remain unclassified: %v, %v", got, err)
	}
	if _, err := receivableCategoryID(&receivableAPISourceReference{ID: -1}); err == nil || blingAPINormalizationFailureCode(err) != "BLING_RECEIVABLE_CATEGORY_ID_INVALID" {
		t.Fatalf("negative category should fail with a reviewed code: %v", err)
	}
}

func TestReceivableStatusesAndDetailsAreConservative(t *testing.T) {
	statuses := map[int64]string{
		1: "OPEN", 2: "PAID", 3: "PARTIALLY_PAID", 4: "RETURNED",
		5: "CANCELLED", 6: "PARTIALLY_RETURNED", 7: "CONFIRMED",
	}
	for code, want := range statuses {
		if got := receivableStatus(code); got != want {
			t.Errorf("status %d = %q, want %q", code, got, want)
		}
	}
	if !receivableNeedsDetail(2) || receivableNeedsDetail(5) {
		t.Fatal("paid accounts need category/competence detail; cancelled accounts do not")
	}
	if receivableNeedsOpenBalance(2) || receivableNeedsOpenBalance(5) {
		t.Fatal("paid/cancelled accounts should not require an outstanding-balance field")
	}
	for _, code := range []int64{1, 3, 4, 6, 7} {
		if !receivableNeedsDetail(code) {
			t.Errorf("status %d may have a balance and must require a detail read", code)
		}
		if !receivableNeedsOpenBalance(code) {
			t.Errorf("status %d may have an outstanding balance and must require it", code)
		}
	}
}

func TestReceivableDetailSeparatesInvalidPayloadFromIDMismatch(t *testing.T) {
	for _, test := range []struct {
		name, payload, wantCode string
	}{
		{name: "invalid JSON", payload: `{`, wantCode: "BLING_RECEIVABLE_DETAIL_JSON_INVALID"},
		{name: "wrong category field type", payload: `{"id":321,"situacao":2,"vencimento":"2026-09-10","valor":100,"contato":{"id":9},"categoria":"14"}`, wantCode: "BLING_RECEIVABLE_DETAIL_JSON_TYPE_CATEGORY"},
		{name: "different account", payload: `{"id":322,"situacao":2,"vencimento":"2026-09-10","valor":100,"contato":{"id":9}}`, wantCode: "BLING_RECEIVABLE_DETAIL_ID_MISMATCH"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := parseReceivableAPIDetail([]byte(test.payload), 321); err == nil || blingAPINormalizationFailureCode(err) != test.wantCode {
				t.Fatalf("parse error = %v, code=%q; want %q", err, blingAPINormalizationFailureCode(err), test.wantCode)
			}
		})
	}
}

func TestReceivableBorderoReferencesAreOptionalOnlyWhenNotUsed(t *testing.T) {
	if references, err := parseReceivableBorderoReferences(nil); err != nil || len(references) != 0 {
		t.Fatalf("missing bordero references = %v, err=%v; want no references without error", references, err)
	}
	references, err := parseReceivableBorderoReferences(json.RawMessage(`[654]`))
	if err != nil || len(references) != 1 || references[0].ID != 654 {
		t.Fatalf("bordero references = %+v, err=%v; want ID 654", references, err)
	}
	if _, err := parseReceivableBorderoReferences(json.RawMessage(`[0]`)); err == nil || blingAPINormalizationFailureCode(err) != "BLING_RECEIVABLE_BORDERO_ID_INVALID" {
		t.Fatalf("non-positive bordero ID should fail with a safe schema code: %v", err)
	}
	if _, err := parseReceivableBorderoReferences(json.RawMessage(`["654"]`)); err == nil || blingAPINormalizationFailureCode(err) != "BLING_RECEIVABLE_BORDERO_REFERENCES_INVALID" {
		t.Fatalf("invalid bordero reference type should fail with a safe schema code: %v", err)
	}
}

func TestPaidReceivableDetailProvidesDREFieldsWithoutPartialBalance(t *testing.T) {
	payload := json.RawMessage(`{"id":321,"situacao":2,"vencimento":"2026-09-10","dataEmissao":"2026-09-01","competencia":"2026-09-01","numeroDocumento":"R-321","valor":100.25,"contato":{"id":9},"categoria":{"id":14}}`)
	detail, err := parseReceivableAPIDetail(payload, 321)
	if err != nil {
		t.Fatalf("paid receivable detail without saldo = %v", err)
	}
	got, err := normalizedReceivableFromDetail(detail, normalizedReceivable{})
	if err != nil {
		t.Fatalf("normalize paid receivable detail = %v", err)
	}
	if !got.CompetenceDate.Valid || got.CompetenceDate.Time.Format("2006-01-02") != "2026-09-01" {
		t.Fatalf("paid receivable competence = %+v, want 2026-09-01", got.CompetenceDate)
	}
	if got.SourceCategoryID == nil || *got.SourceCategoryID != "14" {
		t.Fatalf("paid receivable category = %v, want 14", got.SourceCategoryID)
	}
	if got.OpenBalance.Valid && got.OpenBalance.Int != nil && got.OpenBalance.Int.Sign() != 0 {
		t.Fatalf("paid receivable open balance = %+v, want zero", got.OpenBalance)
	}
}

func TestReceivableBorderoProducesNetReceivedFromPaidValueAndFee(t *testing.T) {
	document := "R-321"
	detail := receivableAPIDetail{Status: 2, Document: &document, Contact: &struct {
		ID int64 `json:"id"`
	}{ID: 9}}
	payload := json.RawMessage(`{"id":654,"data":"2026-09-10","portador":{"id":13},"formaPagamento":{"id":11},"pagamentos":[{"contato":{"id":9},"numeroDocumento":"R-321","valorPago":1078.96,"juros":0,"desconto":0,"acrescimo":0,"tarifa":56.46}]}`)
	got, err := parseReceivableBorderoReceipt([]json.RawMessage{payload}, detail)
	if err != nil {
		t.Fatalf("parseReceivableBorderoReceipt() error = %v", err)
	}
	if got.Amount.String() != "1022.5000" || got.Fee.String() != "56.4600" || got.ReceiptDate.Format("2006-01-02") != "2026-09-10" || got.Document != document || got.PaymentMethod != "ID 11" || got.FinancialAccountSourceID != 13 {
		t.Fatalf("bordero receipt = %+v, want net 1022.5000, fee 56.4600, source date/document/method and portador ID 13", got)
	}
}

func TestReceivableBorderoRejectsUnmatchedOrAdjustedPayment(t *testing.T) {
	document := "R-321"
	detail := receivableAPIDetail{Status: 2, Document: &document, Contact: &struct {
		ID int64 `json:"id"`
	}{ID: 9}}
	for name, payload := range map[string]json.RawMessage{
		"unmatched document":       json.RawMessage(`{"id":654,"data":"2026-09-10","portador":{"id":13},"pagamentos":[{"contato":{"id":9},"numeroDocumento":"OTHER","valorPago":100,"juros":0,"desconto":0,"acrescimo":0,"tarifa":0}]}`),
		"unhomologated adjustment": json.RawMessage(`{"id":654,"data":"2026-09-10","portador":{"id":13},"pagamentos":[{"contato":{"id":9},"numeroDocumento":"R-321","valorPago":100,"juros":1,"desconto":0,"acrescimo":0,"tarifa":0}]}`),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseReceivableBorderoReceipt([]json.RawMessage{payload}, detail); err == nil {
				t.Fatal("expected unmatched or unhomologated bordero to fail closed")
			}
		})
	}
	missingAccount := json.RawMessage(`{"id":654,"data":"2026-09-10","pagamentos":[{"contato":{"id":9},"numeroDocumento":"R-321","valorPago":100,"juros":0,"desconto":0,"acrescimo":0,"tarifa":0}]}`)
	if _, err := parseReceivableBorderoReceipt([]json.RawMessage{missingAccount}, detail); err == nil {
		t.Fatal("borderô without the source financial account must fail closed")
	}
}

func TestPrepareReceivablesFetchesPaidDetailForDREClassification(t *testing.T) {
	const sourceID = int64(321)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/Api/v3/contas/receber/321":
			_, _ = w.Write([]byte(`{"data":{"id":321,"situacao":2,"vencimento":"2026-09-10","competencia":"2026-09-01","numeroDocumento":"R-321","valor":100.25,"contato":{"id":9},"categoria":{"id":14},"borderos":[654]}}`))
		case "/Api/v3/borderos/654":
			_, _ = w.Write([]byte(`{"data":{"id":654,"data":"2026-09-10","portador":{"id":13},"pagamentos":[{"contato":{"id":9},"numeroDocumento":"R-321","valorPago":100.25,"juros":0,"desconto":0,"acrescimo":0,"tarifa":3.25}]}}`))
		default:
			t.Errorf("request = %s %s, want receivable detail or its bordero", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client, err := NewBlingAPIClient(server.Client(), server.URL+"/Api/v3", "token")
	if err != nil {
		t.Fatal(err)
	}
	prepare, _, _ := normalizeReceivablesAPISnapshotPage(client)
	batchID := pgtype.UUID{Bytes: [16]byte{1}, Valid: true}
	prepared, err := prepare(context.Background(), batchID, []json.RawMessage{
		[]byte(`{"id":321,"situacao":2,"vencimento":"2026-09-10","valor":100.25,"contato":{"id":9,"nome":"Cliente"}}`),
	})
	if err != nil {
		t.Fatalf("prepare paid receivable page: %v", err)
	}
	if len(prepared) != 1 {
		t.Fatalf("prepared rows = %d, want 1", len(prepared))
	}
	var record preparedReceivableAPISnapshotRecord
	if err := json.Unmarshal(prepared[0], &record); err != nil {
		t.Fatal(err)
	}
	if len(record.Borderos) != 1 || !strings.Contains(string(record.Borderos[0]), `"id":654`) {
		t.Fatalf("prepared paid bordero sources = %q, want bordero 654", record.Borderos)
	}
	detail, err := parseReceivableAPIDetail(record.Detail, sourceID)
	if err != nil {
		t.Fatalf("parse preserved paid detail: %v", err)
	}
	if _, err := normalizedReceivableFromDetail(detail, normalizedReceivable{}); err != nil {
		t.Fatalf("normalize preserved paid detail: %v", err)
	}
}

func TestPrepareReceivablesUsesLatestDetailStatusWhenListChangesDuringRefresh(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/Api/v3/contas/receber/321":
			// The list was read first and said OPEN; the detail now says PAID.
			_, _ = w.Write([]byte(`{"data":{"id":321,"situacao":2,"vencimento":"2026-09-10","competencia":"2026-09-01","numeroDocumento":"R-321","valor":100.25,"contato":{"id":9},"categoria":{"id":14},"borderos":[654]}}`))
		case "/Api/v3/borderos/654":
			_, _ = w.Write([]byte(`{"data":{"id":654,"data":"2026-09-10","pagamentos":[{"contato":{"id":9},"numeroDocumento":"R-321","valorPago":100.25,"juros":0,"desconto":0,"acrescimo":0,"tarifa":3.25}]}}`))
		default:
			t.Errorf("request = %s %s, want receivable detail or its bordero", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client, err := NewBlingAPIClient(server.Client(), server.URL+"/Api/v3", "token")
	if err != nil {
		t.Fatal(err)
	}
	prepare, _, _ := normalizeReceivablesAPISnapshotPage(client)
	prepared, err := prepare(context.Background(), pgtype.UUID{Bytes: [16]byte{2}, Valid: true}, []json.RawMessage{
		[]byte(`{"id":321,"situacao":1,"vencimento":"2026-09-10","valor":100.25,"saldo":100.25,"contato":{"id":9,"nome":"Cliente"}}`),
	})
	if err != nil {
		t.Fatalf("prepare receivable whose status changed during the API reads: %v", err)
	}
	var record preparedReceivableAPISnapshotRecord
	if err := json.Unmarshal(prepared[0], &record); err != nil {
		t.Fatal(err)
	}
	detail, err := parseReceivableAPIDetail(record.Detail, 321)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Status != 2 || len(record.Borderos) != 1 {
		t.Fatalf("prepared latest status = %d with %d bordero(s), want PAID with one bordero", detail.Status, len(record.Borderos))
	}
	got, err := normalizedReceivableFromDetail(detail, normalizedReceivable{})
	if err != nil || got.Status != "PAID" {
		t.Fatalf("normalized current status = %q, err=%v; want PAID", got.Status, err)
	}
}

func TestReceivableContactMatchingNameIsRequiredButPersonTypeIsIgnored(t *testing.T) {
	payload := json.RawMessage(`{"id":9,"nome":"Cliente Teste","tipo":"F"}`)
	name, err := parseReceivableContactDetail(payload, 9)
	if err != nil || name != "Cliente Teste" {
		t.Fatalf("contact name = %q, err = %v", name, err)
	}
	if _, err := parseReceivableContactDetail(payload, 10); err == nil {
		t.Fatal("mismatched contact ID must fail closed")
	}
}
