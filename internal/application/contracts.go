package application

import (
	"context"
	"io"
	"time"

	"majucau.local/financial-intelligence/internal/domain"
)

type HealthState string

const (
	HealthOK          HealthState = "OK"
	HealthDegraded    HealthState = "DEGRADED"
	HealthUnavailable HealthState = "UNAVAILABLE"
)

type HealthResponse struct {
	Service      string             `json:"service"`
	Version      string             `json:"version"`
	State        HealthState        `json:"state"`
	CheckedAt    time.Time          `json:"checked_at"`
	Dependencies []DependencyHealth `json:"dependencies,omitempty"`
}
type DependencyHealth struct {
	Name   string      `json:"name"`
	State  HealthState `json:"state"`
	Detail string      `json:"detail,omitempty"`
}
type IntegrationStatus struct {
	Provider      domain.Origin            `json:"provider"`
	Status        domain.IntegrationStatus `json:"status"`
	LastSuccessAt *time.Time               `json:"last_success_at,omitempty"`
	LastAttemptAt *time.Time               `json:"last_attempt_at,omitempty"`
	ErrorCode     string                   `json:"error_code,omitempty"`
}

type BlingReceiptImportFile struct {
	Name         string `json:"name"`
	SHA256       string `json:"sha256"`
	ReceiptCount int    `json:"receipt_count"`
	ErrorCount   int    `json:"error_count"`
}

type BlingReceiptImportIssue struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// BlingReceiptImportPreview is deliberately summary-only: customer names,
// histories and financial rows never cross the worker/UI boundary in preview.
type BlingReceiptImportPreview struct {
	Files        []BlingReceiptImportFile  `json:"files"`
	FileCount    int                       `json:"file_count"`
	ReceiptCount int                       `json:"receipt_count"`
	ErrorCount   int                       `json:"error_count"`
	IgnoredCount int                       `json:"ignored_count"`
	Issues       []BlingReceiptImportIssue `json:"issues,omitempty"`
	ErrorCode    string                    `json:"error_code,omitempty"`
	Message      string                    `json:"message,omitempty"`
}

type BlingReceiptImportResult struct {
	BatchID        string `json:"batch_id,omitempty"`
	Status         string `json:"status,omitempty"`
	RecordsRead    int    `json:"records_read"`
	RecordsCreated int    `json:"records_created"`
	RecordsUpdated int    `json:"records_updated"`
	RecordsFailed  int    `json:"records_failed"`
	IgnoredCount   int    `json:"ignored_count"`
	ErrorCode      string `json:"error_code,omitempty"`
	Message        string `json:"message,omitempty"`
}

type NuvemPagoFutureImportFile struct {
	Name             string `json:"name"`
	SHA256           string `json:"sha256"`
	ReceivableCount  int    `json:"receivable_count"`
	RejectedRowCount int    `json:"rejected_row_count"`
}

type NuvemPagoFutureImportIssue struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// NuvemPagoFutureImportPreview is summary-only. Customer names and financial
// rows remain in the worker and are never returned to the frontend preview.
type NuvemPagoFutureImportPreview struct {
	Files           []NuvemPagoFutureImportFile  `json:"files"`
	FileCount       int                          `json:"file_count"`
	ReceivableCount int                          `json:"receivable_count"`
	ErrorCount      int                          `json:"error_count"`
	IgnoredCount    int                          `json:"ignored_count"`
	Issues          []NuvemPagoFutureImportIssue `json:"issues,omitempty"`
	ErrorCode       string                       `json:"error_code,omitempty"`
	Message         string                       `json:"message,omitempty"`
}

type NuvemPagoFutureImportResult struct {
	BatchID        string `json:"batch_id,omitempty"`
	Status         string `json:"status,omitempty"`
	RecordsRead    int    `json:"records_read"`
	RecordsCreated int    `json:"records_created"`
	RecordsUpdated int    `json:"records_updated"`
	RecordsFailed  int    `json:"records_failed"`
	IgnoredCount   int    `json:"ignored_count"`
	ErrorCode      string `json:"error_code,omitempty"`
	Message        string `json:"message,omitempty"`
}

// BlingConfigRequest crosses the authenticated local pipe only. The worker
// consumes ClientSecret immediately and never echoes it back.
type BlingConfigRequest struct {
	ClientID     string `json:"client_id"`
	RedirectURI  string `json:"redirect_uri"`
	ClientSecret string `json:"client_secret"`
}

type BlingConfigResponse struct {
	ClientID         string `json:"client_id,omitempty"`
	RedirectURI      string `json:"redirect_uri,omitempty"`
	SecretConfigured bool   `json:"secret_configured"`
	Status           string `json:"status,omitempty"`
	ErrorCode        string `json:"error_code,omitempty"`
	Message          string `json:"message,omitempty"`
}

// NuvemshopConfigRequest carries the editable app metadata and transient
// client secret to the worker. The secret is never echoed or persisted here.
type NuvemshopConfigRequest struct {
	AppID        string `json:"app_id"`
	RedirectURI  string `json:"redirect_uri"`
	ClientSecret string `json:"client_secret"`
}

type NuvemshopConfigResponse struct {
	AppID            string `json:"app_id,omitempty"`
	RedirectURI      string `json:"redirect_uri,omitempty"`
	SecretConfigured bool   `json:"secret_configured"`
	Status           string `json:"status,omitempty"`
	ErrorCode        string `json:"error_code,omitempty"`
	Message          string `json:"message,omitempty"`
}

type BlingOAuthStartResponse struct {
	SessionID        string `json:"session_id,omitempty"`
	AuthorizationURL string `json:"authorization_url,omitempty"`
	Status           string `json:"status,omitempty"`
	ErrorCode        string `json:"error_code,omitempty"`
	Message          string `json:"message,omitempty"`
}

type BlingOAuthStatusRequest struct {
	SessionID string `json:"session_id"`
}

type BlingOAuthStatusResponse struct {
	SessionID string `json:"session_id,omitempty"`
	Status    string `json:"status,omitempty"`
	ErrorCode string `json:"error_code,omitempty"`
	Message   string `json:"message,omitempty"`
}

type BlingOAuthTestResponse struct {
	Status          string `json:"status,omitempty"`
	PageRecordCount int    `json:"page_record_count"`
	ErrorCode       string `json:"error_code,omitempty"`
	Message         string `json:"message,omitempty"`
}

type BlingOAuthDisconnectResponse struct {
	Status    string `json:"status,omitempty"`
	ErrorCode string `json:"error_code,omitempty"`
	Message   string `json:"message,omitempty"`
}

type BlingSyncRequest struct {
	FullRefresh        bool   `json:"full_refresh,omitempty"`
	ReceivablesRefresh bool   `json:"receivables_refresh,omitempty"`
	Page               int    `json:"page,omitempty"`
	Limit              int    `json:"limit,omitempty"`
	DueDateFrom        string `json:"due_date_from,omitempty"`
	DueDateTo          string `json:"due_date_to,omitempty"`
	ReceivedDateFrom   string `json:"received_date_from,omitempty"`
	ReceivedDateTo     string `json:"received_date_to,omitempty"`
	PaymentDateFrom    string `json:"payment_date_from,omitempty"`
	PaymentDateTo      string `json:"payment_date_to,omitempty"`
	Status             string `json:"status,omitempty"`
}

type BlingSyncResourceResult struct {
	Status      string `json:"status,omitempty"`
	BatchID     string `json:"batch_id,omitempty"`
	PagesRead   int    `json:"pages_read"`
	RecordsRead int    `json:"records_read"`
}

type BlingSyncResponse struct {
	Status      string                  `json:"status,omitempty"`
	Receivables BlingSyncResourceResult `json:"receivables"`
	Payables    BlingSyncResourceResult `json:"payables"`
	ErrorCode   string                  `json:"error_code,omitempty"`
	Message     string                  `json:"message,omitempty"`
}

// DashboardMetric is a fail-closed, read-only projection of one normalized
// ledger metric. Value is serialized as text so the worker/UI boundary never
// rounds PostgreSQL numeric values through a binary floating-point type.
type DashboardMetric struct {
	Value        string `json:"value,omitempty"`
	Count        int64  `json:"count,omitempty"`
	State        string `json:"state"`
	SourceSystem string `json:"source_system,omitempty"`
}

// DashboardReceivablesByMethod summarizes the liquid value of eligible
// receivables by the payment method carried by their source records.
type DashboardReceivablesByMethod struct {
	Pix           DashboardMetric `json:"pix"`
	Boleto        DashboardMetric `json:"boleto"`
	Card          DashboardMetric `json:"card"`
	BankDeposit   DashboardMetric `json:"bank_deposit"`
	DigitalWallet DashboardMetric `json:"digital_wallet"`
	Unclassified  DashboardMetric `json:"unclassified"`
}

// DashboardReceivableRow is a sanitized detail row for the T3 table. It is
// read-only and comes from normalized data; RAW payloads never cross the UI
// boundary through this contract.
type DashboardReceivableRow struct {
	Customer      string `json:"customer,omitempty"`
	Origin        string `json:"origin"`
	PaymentMethod string `json:"payment_method,omitempty"`
	PaymentGroup  string `json:"payment_group,omitempty"`
	DueDate       string `json:"due_date,omitempty"`
	GrossValue    string `json:"gross_value,omitempty"`
	NetValue      string `json:"net_value,omitempty"`
	OpenBalance   string `json:"open_balance,omitempty"`
	Status        string `json:"status"`
}

// DashboardCashMovementRow is a sanitized line from the official Bling cash
// movement report, used to explain the received-in-month total.
type DashboardCashMovementRow struct {
	Date    string `json:"date"`
	Account string `json:"account,omitempty"`
	Origin  string `json:"origin,omitempty"`
	Value   string `json:"value"`
}

// DashboardReceiptRow is a sanitized settled receivable from the Contas a
// Receber report. Value is the report's net "Recebido" amount.
type DashboardReceiptRow struct {
	Date     string `json:"date"`
	Customer string `json:"customer,omitempty"`
	Document string `json:"document,omitempty"`
	Method   string `json:"method,omitempty"`
	Value    string `json:"value"`
}

// DashboardPayableRow is a sanitized detail row for the T4 table.
type DashboardPayableRow struct {
	Supplier string `json:"supplier,omitempty"`
	Document string `json:"document,omitempty"`
	DueDate  string `json:"due_date"`
	Value    string `json:"value"`
	Category string `json:"category,omitempty"`
	Status   string `json:"status"`
}

// DashboardBankBalance is the signed sum of eligible Bling cash/bank entries
// in the latest daily snapshot, grouped by source account.
type DashboardBankBalance struct {
	Account string `json:"account"`
	Value   string `json:"value"`
}

// DashboardCashFlowDay carries the known daily movement components of the
// Bling cash-flow composition. It intentionally does not contain a projected
// closing balance until the opening balance and float behavior are proven.
type DashboardCashFlowDay struct {
	Date     string          `json:"date"`
	Inflows  DashboardMetric `json:"inflows"`
	Outflows DashboardMetric `json:"outflows"`
}

// DashboardMinimumBalance is the lowest daily closing balance within a
// forward-looking horizon, calculated from the latest Itaú balance and the
// API-derived daily inflows/outflows.
type DashboardMinimumBalance struct {
	Balance  DashboardMetric `json:"balance"`
	Date     string          `json:"date,omitempty"`
	Headroom DashboardMetric `json:"headroom"`
}

// DashboardCashFlowPeriod mirrors the weekly buckets used by the Bling
// cash-flow report. ClosingBalance is the accumulated report result, not the
// separate current bank-balance card. It is omitted until its opening balance
// and adjustments are sourced and validated.
type DashboardCashFlowPeriod struct {
	From               string           `json:"from"`
	Through            string           `json:"through"`
	Inflows            DashboardMetric  `json:"inflows"`
	Outflows           DashboardMetric  `json:"outflows"`
	OpeningBalance     *DashboardMetric `json:"opening_balance,omitempty"`
	BalanceAdjustments *DashboardMetric `json:"balance_adjustments,omitempty"`
	ClosingBalance     *DashboardMetric `json:"closing_balance,omitempty"`
}

type DashboardCashFlow struct {
	InflowsNext30Days    DashboardMetric           `json:"inflows_next_30_days"`
	OutflowsNext30Days   DashboardMetric           `json:"outflows_next_30_days"`
	InflowsNext60Days    DashboardMetric           `json:"inflows_next_60_days"`
	OutflowsNext60Days   DashboardMetric           `json:"outflows_next_60_days"`
	Days                 []DashboardCashFlowDay    `json:"days,omitempty"`
	Periods              []DashboardCashFlowPeriod `json:"periods,omitempty"`
	CriticalWeek         *DashboardCashFlowPeriod  `json:"critical_week,omitempty"`
	MinimumBalance30Days *DashboardMinimumBalance  `json:"minimum_balance_30_days,omitempty"`
	MinimumBalance60Days *DashboardMinimumBalance  `json:"minimum_balance_60_days,omitempty"`
}

// DashboardSnapshot contains only metrics that are already normalized in the
// local ledger. It deliberately does not manufacture cash balances, DRE,
// inventory or forecast values from RAW payloads.
type DashboardSnapshot struct {
	AsOf                     time.Time                     `json:"as_of"`
	LastBlingSyncAt          *time.Time                    `json:"last_bling_sync_at,omitempty"`
	DataState                string                        `json:"data_state"`
	Receivables              DashboardMetric               `json:"receivables"`
	ReceivablesByMethod      *DashboardReceivablesByMethod `json:"receivables_by_method,omitempty"`
	FutureB2C                DashboardMetric               `json:"future_b2c"`
	ReceiptsMonth            DashboardMetric               `json:"receipts_month"`
	ReceivablesReceived      DashboardMetric               `json:"receivables_received"`
	ReceivablesOverdue       DashboardMetric               `json:"receivables_overdue"`
	ReceivablesDueNext90Days DashboardMetric               `json:"receivables_due_next_90_days"`
	ReceivablesDueNext30Days DashboardMetric               `json:"receivables_due_next_30_days"`
	Payables                 DashboardMetric               `json:"payables"`
	PayablesDueToday         DashboardMetric               `json:"payables_due_today"`
	PayablesOverdue          DashboardMetric               `json:"payables_overdue"`
	PayablesDueNext7Days     DashboardMetric               `json:"payables_due_next_7_days"`
	PayablesDueNext90Days    DashboardMetric               `json:"payables_due_next_90_days"`
	PayablesDueNext30Days    DashboardMetric               `json:"payables_due_next_30_days"`
	CashBalance              DashboardMetric               `json:"cash_balance"`
	CashFlow                 *DashboardCashFlow            `json:"cash_flow,omitempty"`
	BankBalances             []DashboardBankBalance        `json:"bank_balances,omitempty"`
	PaymentsMonth            DashboardMetric               `json:"payments_month"`
	CapexPaidMonth           *DashboardMetric              `json:"capex_paid_month,omitempty"`
	CapexAccumulated         *DashboardMetric              `json:"capex_accumulated,omitempty"`
	ReceivableRows           []DashboardReceivableRow      `json:"receivable_rows,omitempty"`
	ReceiptRows              []DashboardReceiptRow         `json:"receipt_rows,omitempty"`
	CashMovementRows         []DashboardCashMovementRow    `json:"cash_movement_rows,omitempty"`
	PayableRows              []DashboardPayableRow         `json:"payable_rows,omitempty"`
	ErrorCode                string                        `json:"error_code,omitempty"`
	Message                  string                        `json:"message,omitempty"`
}

type DashboardSnapshotStreamer interface {
	WriteDashboardSnapshot(context.Context, io.Writer) error
}
type HealthChecker interface {
	CheckHealth(context.Context) HealthResponse
}
type IntegrationStatusReader interface {
	IntegrationStatuses(context.Context) ([]IntegrationStatus, error)
}

type StaticHealth struct {
	Service, Version string
	Dependencies     []DependencyHealth
}

func (h StaticHealth) CheckHealth(_ context.Context) HealthResponse {
	state := HealthOK
	for _, d := range h.Dependencies {
		if d.State == HealthUnavailable {
			state = HealthUnavailable
			break
		}
		if d.State == HealthDegraded {
			state = HealthDegraded
		}
	}
	return HealthResponse{Service: h.Service, Version: h.Version, State: state, CheckedAt: time.Now().UTC(), Dependencies: append([]DependencyHealth(nil), h.Dependencies...)}
}
