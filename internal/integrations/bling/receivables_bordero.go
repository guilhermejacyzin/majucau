package bling

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"majucau.local/financial-intelligence/internal/domain"
)

const receivableBorderoReceiptSourceEntity = "bling_conta_receber_bordero_receipt_v1"

var errBlingReceivableBorderoMismatch = errors.New("Bling receivable bordero does not match its paid account")

type receivableBorderoRecord struct {
	ID            int64                         `json:"id"`
	Date          string                        `json:"data"`
	Portador      *receivableAPISourceReference `json:"portador"`
	PaymentMethod *receivableAPISourceReference `json:"formaPagamento"`
	Payments      []receivableBorderoPayment    `json:"pagamentos"`
}

type receivableBorderoPayment struct {
	Contact  *receivableAPISourceReference `json:"contato"`
	Document *string                       `json:"numeroDocumento"`
	Paid     json.RawMessage               `json:"valorPago"`
	Interest json.RawMessage               `json:"juros"`
	Discount json.RawMessage               `json:"desconto"`
	Addition json.RawMessage               `json:"acrescimo"`
	Fee      json.RawMessage               `json:"tarifa"`
}

type receivableBorderoSource struct {
	ID      int64
	Payload json.RawMessage
}

type receivableBorderoReceipt struct {
	ReceiptDate              time.Time
	Fee                      domain.Money
	Amount                   domain.Money
	Document                 string
	PaymentMethod            string
	FinancialAccountSourceID int64
	Borderos                 []receivableBorderoSource
	Payloads                 []json.RawMessage
}

// parseReceivableBorderoReceipt resolves a paid account to exactly one
// bordero payment by contact and document. It uses the source settlement date,
// paid amount and fee; unresolved or adjusted rows fail closed until their
// amount mapping has been reconciled against Bling's Recebido report.
func parseReceivableBorderoReceipt(payloads []json.RawMessage, detail receivableAPIDetail) (receivableBorderoReceipt, error) {
	if detail.Status != 2 || detail.Contact == nil || detail.Contact.ID <= 0 || detail.Document == nil || strings.TrimSpace(*detail.Document) == "" || len(payloads) == 0 {
		return receivableBorderoReceipt{}, errors.Join(errBlingReceivableBorderoMismatch, receivableSchemaField("BLING_RECEIVABLE_BORDERO_LINK_INVALID"))
	}
	var matched *receivableBorderoReceipt
	for _, payload := range payloads {
		var bordero receivableBorderoRecord
		if len(payload) == 0 || json.Unmarshal(payload, &bordero) != nil || bordero.ID <= 0 || len(bordero.Payments) == 0 {
			return receivableBorderoReceipt{}, errors.Join(errBlingReceivableBorderoMismatch, receivableSchemaField("BLING_RECEIVABLE_BORDERO_RECORD_INVALID"))
		}
		date, err := parseBlingDate(bordero.Date)
		if err != nil {
			return receivableBorderoReceipt{}, errors.Join(errBlingReceivableBorderoMismatch, receivableSchemaField("BLING_RECEIVABLE_BORDERO_DATE_INVALID"))
		}
		if bordero.Portador == nil || bordero.Portador.ID <= 0 {
			return receivableBorderoReceipt{}, errors.Join(errBlingReceivableBorderoMismatch, receivableSchemaField("BLING_RECEIVABLE_BORDERO_FINANCIAL_ACCOUNT_INVALID"))
		}
		matchedInBordero := false
		for _, payment := range bordero.Payments {
			if payment.Contact == nil || payment.Contact.ID != detail.Contact.ID || payment.Document == nil || canonicalBorderoDocument(*payment.Document) != canonicalBorderoDocument(*detail.Document) {
				continue
			}
			if matched != nil {
				return receivableBorderoReceipt{}, errors.Join(errBlingReceivableBorderoMismatch, receivableSchemaField("BLING_RECEIVABLE_BORDERO_PAYMENT_AMBIGUOUS"))
			}
			paid, err := parseBorderoMoney(payment.Paid, false)
			if err != nil || paid.IsNegative() {
				return receivableBorderoReceipt{}, errors.Join(errBlingReceivableBorderoMismatch, receivableSchemaField("BLING_RECEIVABLE_BORDERO_PAID_VALUE_INVALID"))
			}
			fee, err := parseBorderoMoney(payment.Fee, false)
			if err != nil || fee.IsNegative() {
				return receivableBorderoReceipt{}, errors.Join(errBlingReceivableBorderoMismatch, receivableSchemaField("BLING_RECEIVABLE_BORDERO_FEE_INVALID"))
			}
			for _, adjustment := range []json.RawMessage{payment.Interest, payment.Discount, payment.Addition} {
				value, adjustmentErr := parseBorderoMoney(adjustment, true)
				if adjustmentErr != nil || !value.IsZero() {
					return receivableBorderoReceipt{}, errors.Join(errBlingReceivableBorderoMismatch, receivableSchemaField("BLING_RECEIVABLE_BORDERO_ADJUSTMENT_UNHOMOLOGATED"))
				}
			}
			net, err := paid.Sub(fee)
			if err != nil || net.IsNegative() {
				return receivableBorderoReceipt{}, errors.Join(errBlingReceivableBorderoMismatch, receivableSchemaField("BLING_RECEIVABLE_BORDERO_NET_VALUE_INVALID"))
			}
			method := ""
			if bordero.PaymentMethod != nil && bordero.PaymentMethod.ID > 0 {
				method = "ID " + strconv.FormatInt(bordero.PaymentMethod.ID, 10)
			}
			matched = &receivableBorderoReceipt{
				ReceiptDate:              date,
				Fee:                      fee,
				Amount:                   net,
				Document:                 strings.TrimSpace(*detail.Document),
				PaymentMethod:            method,
				FinancialAccountSourceID: bordero.Portador.ID,
			}
			matchedInBordero = true
		}
		if matchedInBordero {
			matched.Borderos = append(matched.Borderos, receivableBorderoSource{ID: bordero.ID, Payload: payload})
			matched.Payloads = append(matched.Payloads, payload)
		}
	}
	if matched == nil {
		return receivableBorderoReceipt{}, errors.Join(errBlingReceivableBorderoMismatch, receivableSchemaField("BLING_RECEIVABLE_BORDERO_PAYMENT_NOT_FOUND"))
	}
	return *matched, nil
}

func canonicalBorderoDocument(value string) string {
	return strings.ToUpper(strings.Join(strings.Fields(strings.TrimSpace(value)), ""))
}

func parseBorderoMoney(raw json.RawMessage, optional bool) (domain.Money, error) {
	if len(raw) == 0 || string(raw) == "null" {
		if optional {
			return domain.ZeroMoney(), nil
		}
		return domain.Money{}, domain.ErrInvalidMoney
	}
	text, err := decodeAPIStringOrNumber(raw)
	if err != nil {
		return domain.Money{}, err
	}
	return domain.ParseMoney(text)
}
