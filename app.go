package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"majucau.local/financial-intelligence/internal/application"
	"majucau.local/financial-intelligence/internal/domain"
	"majucau.local/financial-intelligence/internal/drememory"
	"majucau.local/financial-intelligence/internal/ipc"
)

const appVersion = "0.1.0-g1"

// The worker streams at most 50 rows per detail table and limits each row to
// 16 KiB before JSON escaping. Sixfold escaping plus the fixed summary fits
// below this cap, which also bounds memory at the Wails process boundary.
const maxDashboardSnapshotBytes int64 = 16 << 20

// App is the deliberately small Wails boundary. It never receives or stores
// provider secrets; privileged actions belong to the worker.
type App struct {
	ctx           context.Context
	clientFactory func() (ipc.Client, error)
}

// Wails DTOs keep timestamps as ISO strings at the UI boundary. Internal
// application contracts retain time.Time for parsing and persistence.
type WailsHealthResponse struct {
	Service      string                         `json:"service"`
	Version      string                         `json:"version"`
	State        application.HealthState        `json:"state"`
	CheckedAt    string                         `json:"checked_at"`
	Dependencies []application.DependencyHealth `json:"dependencies,omitempty"`
}

type WailsIntegrationStatus struct {
	Provider      domain.Origin            `json:"provider"`
	Status        domain.IntegrationStatus `json:"status"`
	LastSuccessAt *string                  `json:"last_success_at,omitempty"`
	LastAttemptAt *string                  `json:"last_attempt_at,omitempty"`
	ErrorCode     string                   `json:"error_code,omitempty"`
}

type WailsDashboardSnapshot struct {
	AsOf                     string                                    `json:"as_of"`
	LastBlingSyncAt          *string                                   `json:"last_bling_sync_at,omitempty"`
	DataState                string                                    `json:"data_state"`
	Receivables              application.DashboardMetric               `json:"receivables"`
	ReceivablesByMethod      *application.DashboardReceivablesByMethod `json:"receivables_by_method,omitempty"`
	FutureB2C                application.DashboardMetric               `json:"future_b2c"`
	ReceiptsMonth            application.DashboardMetric               `json:"receipts_month"`
	ReceivablesReceived      application.DashboardMetric               `json:"receivables_received"`
	ReceivablesOverdue       application.DashboardMetric               `json:"receivables_overdue"`
	ReceivablesDueNext90Days application.DashboardMetric               `json:"receivables_due_next_90_days"`
	ReceivablesDueNext30Days application.DashboardMetric               `json:"receivables_due_next_30_days"`
	Payables                 application.DashboardMetric               `json:"payables"`
	PayablesDueToday         application.DashboardMetric               `json:"payables_due_today"`
	PayablesOverdue          application.DashboardMetric               `json:"payables_overdue"`
	PayablesDueNext7Days     application.DashboardMetric               `json:"payables_due_next_7_days"`
	PayablesDueNext90Days    application.DashboardMetric               `json:"payables_due_next_90_days"`
	PayablesDueNext30Days    application.DashboardMetric               `json:"payables_due_next_30_days"`
	CashBalance              application.DashboardMetric               `json:"cash_balance"`
	CashFlow                 *application.DashboardCashFlow            `json:"cash_flow,omitempty"`
	BankBalances             []application.DashboardBankBalance        `json:"bank_balances,omitempty"`
	PaymentsMonth            application.DashboardMetric               `json:"payments_month"`
	CapexPaidMonth           *application.DashboardMetric              `json:"capex_paid_month,omitempty"`
	CapexAccumulated         *application.DashboardMetric              `json:"capex_accumulated,omitempty"`
	ReceivableRows           []application.DashboardReceivableRow      `json:"receivable_rows,omitempty"`
	ReceiptRows              []application.DashboardReceiptRow         `json:"receipt_rows,omitempty"`
	PayableRows              []application.DashboardPayableRow         `json:"payable_rows,omitempty"`
	ErrorCode                string                                    `json:"error_code,omitempty"`
	Message                  string                                    `json:"message,omitempty"`
}

type WailsDRECalculationMemory struct {
	Snapshot  *drememory.Snapshot `json:"snapshot,omitempty"`
	ErrorCode string              `json:"error_code,omitempty"`
	Message   string              `json:"message,omitempty"`
}

type BootstrapState struct {
	AppVersion   string                   `json:"app_version"`
	Worker       WailsHealthResponse      `json:"worker"`
	Integrations []WailsIntegrationStatus `json:"integrations"`
	ErrorCode    string                   `json:"error_code,omitempty"`
	Message      string                   `json:"message,omitempty"`
	CheckedAt    string                   `json:"checked_at"`
}

func wailsTimestamp(value time.Time) string {
	return value.Format(time.RFC3339Nano)
}

func wailsOptionalTimestamp(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := wailsTimestamp(*value)
	return &formatted
}

func wailsHealthResponse(value application.HealthResponse) WailsHealthResponse {
	return WailsHealthResponse{
		Service:      value.Service,
		Version:      value.Version,
		State:        value.State,
		CheckedAt:    wailsTimestamp(value.CheckedAt),
		Dependencies: value.Dependencies,
	}
}

func wailsIntegrationStatuses(values []application.IntegrationStatus) []WailsIntegrationStatus {
	if values == nil {
		return nil
	}
	result := make([]WailsIntegrationStatus, 0, len(values))
	for _, value := range values {
		result = append(result, WailsIntegrationStatus{
			Provider:      value.Provider,
			Status:        value.Status,
			LastSuccessAt: wailsOptionalTimestamp(value.LastSuccessAt),
			LastAttemptAt: wailsOptionalTimestamp(value.LastAttemptAt),
			ErrorCode:     value.ErrorCode,
		})
	}
	return result
}

func wailsDashboardSnapshot(value application.DashboardSnapshot) WailsDashboardSnapshot {
	return WailsDashboardSnapshot{
		AsOf:                     wailsTimestamp(value.AsOf),
		LastBlingSyncAt:          wailsOptionalTimestamp(value.LastBlingSyncAt),
		DataState:                value.DataState,
		Receivables:              value.Receivables,
		ReceivablesByMethod:      value.ReceivablesByMethod,
		FutureB2C:                value.FutureB2C,
		ReceiptsMonth:            value.ReceiptsMonth,
		ReceivablesReceived:      value.ReceivablesReceived,
		ReceivablesOverdue:       value.ReceivablesOverdue,
		ReceivablesDueNext90Days: value.ReceivablesDueNext90Days,
		ReceivablesDueNext30Days: value.ReceivablesDueNext30Days,
		Payables:                 value.Payables,
		PayablesDueToday:         value.PayablesDueToday,
		PayablesOverdue:          value.PayablesOverdue,
		PayablesDueNext7Days:     value.PayablesDueNext7Days,
		PayablesDueNext90Days:    value.PayablesDueNext90Days,
		PayablesDueNext30Days:    value.PayablesDueNext30Days,
		CashBalance:              value.CashBalance,
		CashFlow:                 value.CashFlow,
		BankBalances:             value.BankBalances,
		PaymentsMonth:            value.PaymentsMonth,
		CapexPaidMonth:           value.CapexPaidMonth,
		CapexAccumulated:         value.CapexAccumulated,
		ReceivableRows:           value.ReceivableRows,
		ReceiptRows:              value.ReceiptRows,
		PayableRows:              value.PayableRows,
		ErrorCode:                value.ErrorCode,
		Message:                  value.Message,
	}
}

func NewApp() *App {
	return &App{clientFactory: func() (ipc.Client, error) {
		return ipc.NewNamedPipeClient(ipc.DefaultNamedPipeConfig())
	}}
}

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

// GetBootstrapState asks the local worker for live health and integration
// status. Failure is explicit and does not synthesize financial values.
func (a *App) GetBootstrapState() BootstrapState {
	checkedAt := time.Now().UTC()
	unavailable := BootstrapState{
		AppVersion: appVersion,
		Worker: wailsHealthResponse(application.HealthResponse{
			Service:   "majucau-worker",
			Version:   "unknown",
			State:     application.HealthUnavailable,
			CheckedAt: checkedAt,
		}),
		Integrations: wailsIntegrationStatuses(unavailableIntegrations()),
		ErrorCode:    "WORKER_UNAVAILABLE",
		Message:      "O serviço local ainda não está disponível.",
		CheckedAt:    wailsTimestamp(checkedAt),
	}

	client, err := a.clientFactory()
	if err != nil {
		return unavailable
	}
	defer client.Close()

	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()

	healthResponse, err := client.Call(ctx, ipc.Request{
		Version:   ipc.ProtocolVersion,
		RequestID: requestID("health"),
		Method:    ipc.MethodHealth,
	})
	if err != nil || !healthResponse.OK {
		if healthResponse.RequestID != "" {
			unavailable.Message = diagnosticMessage(unavailable.ErrorCode, unavailable.Message, healthResponse.RequestID)
		}
		return unavailable
	}
	var health application.HealthResponse
	if err := json.Unmarshal(healthResponse.Payload, &health); err != nil {
		unavailable.ErrorCode = "WORKER_INVALID_RESPONSE"
		unavailable.Message = diagnosticMessage(unavailable.ErrorCode, "O serviço local respondeu em formato inválido.", healthResponse.RequestID)
		return unavailable
	}

	integrationResponse, err := client.Call(ctx, ipc.Request{
		Version:   ipc.ProtocolVersion,
		RequestID: requestID("integrations"),
		Method:    ipc.MethodIntegrationStatus,
	})
	if err != nil || !integrationResponse.OK {
		message := "O status das integrações não pôde ser consultado."
		if integrationResponse.RequestID != "" {
			message = diagnosticMessage("INTEGRATION_STATUS_UNAVAILABLE", message, integrationResponse.RequestID)
		}
		return BootstrapState{
			AppVersion:   appVersion,
			Worker:       wailsHealthResponse(health),
			Integrations: wailsIntegrationStatuses(unavailableIntegrations()),
			ErrorCode:    "INTEGRATION_STATUS_UNAVAILABLE",
			Message:      message,
			CheckedAt:    wailsTimestamp(checkedAt),
		}
	}
	var integrations []application.IntegrationStatus
	if err := json.Unmarshal(integrationResponse.Payload, &integrations); err != nil {
		message := diagnosticMessage("WORKER_INVALID_RESPONSE", "O serviço local respondeu em formato inválido.", integrationResponse.RequestID)
		return BootstrapState{
			AppVersion:   appVersion,
			Worker:       wailsHealthResponse(health),
			Integrations: wailsIntegrationStatuses(unavailableIntegrations()),
			ErrorCode:    "WORKER_INVALID_RESPONSE",
			Message:      message,
			CheckedAt:    wailsTimestamp(checkedAt),
		}
	}
	return BootstrapState{
		AppVersion:   appVersion,
		Worker:       wailsHealthResponse(health),
		Integrations: wailsIntegrationStatuses(integrations),
		CheckedAt:    wailsTimestamp(checkedAt),
	}
}

// GetDashboardSnapshot asks the worker for normalized financial metrics. The
// worker is the only component allowed to query PostgreSQL; failures remain
// explicit so the frontend cannot turn missing data into zeros.
func (a *App) GetDashboardSnapshot() WailsDashboardSnapshot {
	fallback := wailsDashboardSnapshot(application.DashboardSnapshot{
		AsOf:      time.Now().UTC(),
		DataState: "UNAVAILABLE",
		ErrorCode: "WORKER_UNAVAILABLE",
		Message:   "O serviço local ainda não está disponível.",
	})
	client, err := a.clientFactory()
	if err != nil {
		return fallback
	}
	defer client.Close()
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	request := ipc.Request{Version: ipc.ProtocolVersion, RequestID: requestID("dashboard-snapshot"), Method: ipc.MethodDashboardSnapshot, Payload: json.RawMessage(`{}`)}
	streamClient, ok := client.(ipc.StreamClient)
	if !ok {
		fallback.ErrorCode = "WORKER_STREAM_UNAVAILABLE"
		fallback.Message = "O serviço local não oferece transmissão de dados em blocos."
		return fallback
	}
	reader, writer := io.Pipe()
	type decodeResult struct {
		snapshot application.DashboardSnapshot
		err      error
		tooLarge bool
	}
	decoded := make(chan decodeResult, 1)
	go func() {
		snapshot, tooLarge, decodeErr := decodeDashboardSnapshot(reader, maxDashboardSnapshotBytes)
		_ = reader.Close()
		decoded <- decodeResult{snapshot: snapshot, err: decodeErr, tooLarge: tooLarge}
	}()
	response, err := streamClient.CallStream(ctx, request, writer)
	if err != nil {
		_ = writer.CloseWithError(err)
	} else {
		_ = writer.Close()
	}
	result := <-decoded
	if result.tooLarge {
		fallback.ErrorCode = "WORKER_INVALID_RESPONSE"
		fallback.Message = diagnosticMessage(fallback.ErrorCode, "O serviço local respondeu em formato inválido.", response.RequestID)
		return fallback
	}
	if err != nil {
		return fallback
	}
	if !response.OK {
		fallback.ErrorCode = workerErrorCode(response)
		fallback.Message = workerErrorMessage(response)
		return fallback
	}
	if result.err != nil {
		fallback.ErrorCode = "WORKER_INVALID_RESPONSE"
		fallback.Message = diagnosticMessage(fallback.ErrorCode, "O serviço local respondeu em formato inválido.", response.RequestID)
		return fallback
	}
	if result.snapshot.ErrorCode != "" {
		result.snapshot.Message = diagnosticMessage(result.snapshot.ErrorCode, result.snapshot.Message, response.RequestID)
	}
	return wailsDashboardSnapshot(result.snapshot)
}

// GetDRECalculationMemory asks the worker for the immutable calculation trace
// of the selected monthly competence. It never substitutes a different month.
func (a *App) GetDRECalculationMemory(competence string) WailsDRECalculationMemory {
	fallback := WailsDRECalculationMemory{ErrorCode: "DRE_MEMORY_UNAVAILABLE", Message: "A memória desta competência ainda não está disponível."}
	client, err := a.clientFactory()
	if err != nil {
		return fallback
	}
	defer client.Close()
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	payload, err := json.Marshal(struct {
		Competence string `json:"competence"`
	}{Competence: competence})
	if err != nil {
		return fallback
	}
	streamClient, ok := client.(ipc.StreamClient)
	if !ok {
		fallback.ErrorCode = "WORKER_STREAM_UNAVAILABLE"
		fallback.Message = "O serviço local não oferece a consulta da memória da DRE."
		return fallback
	}
	reader, writer := io.Pipe()
	type decodeResult struct {
		snapshot drememory.Snapshot
		err      error
	}
	decoded := make(chan decodeResult, 1)
	go func() {
		var snapshot drememory.Snapshot
		err := json.NewDecoder(io.LimitReader(reader, maxDashboardSnapshotBytes)).Decode(&snapshot)
		_ = reader.Close()
		decoded <- decodeResult{snapshot: snapshot, err: err}
	}()
	response, err := streamClient.CallStream(ctx, ipc.Request{Version: ipc.ProtocolVersion, RequestID: requestID("dre-memory"), Method: ipc.MethodDRECalculationMemory, Payload: payload}, writer)
	if err != nil {
		_ = writer.CloseWithError(err)
	} else {
		_ = writer.Close()
	}
	result := <-decoded
	if !response.OK {
		fallback.ErrorCode = workerErrorCode(response)
		fallback.Message = workerErrorMessage(response)
		return fallback
	}
	if err != nil || result.err != nil {
		return fallback
	}
	return WailsDRECalculationMemory{Snapshot: &result.snapshot}
}

func decodeDashboardSnapshot(reader io.Reader, maxBytes int64) (application.DashboardSnapshot, bool, error) {
	if maxBytes <= 0 || maxBytes == int64(^uint64(0)>>1) {
		return application.DashboardSnapshot{}, false, fmt.Errorf("invalid dashboard snapshot size limit")
	}
	limited := &io.LimitedReader{R: reader, N: maxBytes + 1}
	decoder := json.NewDecoder(limited)
	var snapshot application.DashboardSnapshot
	if err := decoder.Decode(&snapshot); err != nil {
		return application.DashboardSnapshot{}, limited.N == 0, err
	}
	var trailing json.RawMessage
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			err = fmt.Errorf("dashboard snapshot contains trailing JSON")
		}
		return application.DashboardSnapshot{}, limited.N == 0, err
	}
	return snapshot, limited.N == 0, nil
}

// GetBlingConfig returns only public Bling metadata and a secret-presence flag.
// Secret bytes remain in the worker vault and never cross into the Wails UI.
func (a *App) GetBlingConfig() application.BlingConfigResponse {
	fallback := application.BlingConfigResponse{ErrorCode: "WORKER_UNAVAILABLE", Message: "O serviço local ainda não está disponível."}
	client, err := a.clientFactory()
	if err != nil {
		return fallback
	}
	defer client.Close()
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	response, err := client.Call(ctx, ipc.Request{Version: ipc.ProtocolVersion, RequestID: requestID("bling-config-read"), Method: ipc.MethodBlingConfigRead, Payload: json.RawMessage(`{}`)})
	if err != nil {
		return fallback
	}
	if !response.OK {
		return application.BlingConfigResponse{ErrorCode: workerErrorCode(response), Message: workerErrorMessage(response)}
	}
	var result application.BlingConfigResponse
	if err := json.Unmarshal(response.Payload, &result); err != nil {
		return application.BlingConfigResponse{ErrorCode: "WORKER_INVALID_RESPONSE", Message: diagnosticMessage("WORKER_INVALID_RESPONSE", "O serviço local respondeu em formato inválido.", response.RequestID)}
	}
	result.Message = diagnosticMessage(result.ErrorCode, result.Message, response.RequestID)
	return result
}

// SaveBlingConfig forwards the editable Bling configuration to the worker.
// The Wails boundary does not persist or echo the secret; the worker owns the
// DPAPI write and returns only sanitized metadata.
func (a *App) SaveBlingConfig(input application.BlingConfigRequest) application.BlingConfigResponse {
	fallback := application.BlingConfigResponse{ErrorCode: "WORKER_UNAVAILABLE", Message: "O serviço local ainda não está disponível."}
	client, err := a.clientFactory()
	if err != nil {
		return fallback
	}
	defer client.Close()
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	payload, err := json.Marshal(input)
	if err != nil {
		return application.BlingConfigResponse{ErrorCode: "BLING_CONFIG_INVALID", Message: "A configuração do Bling não pôde ser preparada."}
	}
	response, err := client.Call(ctx, ipc.Request{Version: ipc.ProtocolVersion, RequestID: requestID("bling-config"), Method: ipc.MethodBlingConfigSave, Payload: payload})
	if err != nil {
		return fallback
	}
	if !response.OK {
		if response.Error == nil {
			return application.BlingConfigResponse{ErrorCode: "WORKER_INVALID_RESPONSE", Message: diagnosticMessage("WORKER_INVALID_RESPONSE", "O serviço local respondeu sem explicar o erro.", response.RequestID)}
		}
		return application.BlingConfigResponse{ErrorCode: response.Error.Code, Message: workerErrorMessage(response)}
	}
	var result application.BlingConfigResponse
	if err := json.Unmarshal(response.Payload, &result); err != nil {
		return application.BlingConfigResponse{ErrorCode: "WORKER_INVALID_RESPONSE", Message: diagnosticMessage("WORKER_INVALID_RESPONSE", "O serviço local respondeu em formato inválido.", response.RequestID)}
	}
	result.Message = diagnosticMessage(result.ErrorCode, result.Message, response.RequestID)
	return result
}

// SaveNuvemshopConfig forwards editable Nuvemshop app metadata to the worker.
// OAuth and synchronization remain separate until the HTTPS relay is
// homologated; the client secret is never returned to the WebView.
func (a *App) SaveNuvemshopConfig(input application.NuvemshopConfigRequest) application.NuvemshopConfigResponse {
	fallback := application.NuvemshopConfigResponse{ErrorCode: "WORKER_UNAVAILABLE", Message: "O serviço local ainda não está disponível."}
	client, err := a.clientFactory()
	if err != nil {
		return fallback
	}
	defer client.Close()
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	payload, err := json.Marshal(input)
	if err != nil {
		return application.NuvemshopConfigResponse{ErrorCode: "NUVEMSHOP_CONFIG_INVALID", Message: "A configuração da Nuvemshop não pôde ser preparada."}
	}
	response, err := client.Call(ctx, ipc.Request{Version: ipc.ProtocolVersion, RequestID: requestID("nuvemshop-config"), Method: ipc.MethodNuvemshopConfigSave, Payload: payload})
	if err != nil {
		return fallback
	}
	if !response.OK {
		if response.Error == nil {
			return application.NuvemshopConfigResponse{ErrorCode: "WORKER_INVALID_RESPONSE", Message: diagnosticMessage("WORKER_INVALID_RESPONSE", "O serviço local respondeu sem explicar o erro.", response.RequestID)}
		}
		return application.NuvemshopConfigResponse{ErrorCode: response.Error.Code, Message: workerErrorMessage(response)}
	}
	var result application.NuvemshopConfigResponse
	if err := json.Unmarshal(response.Payload, &result); err != nil {
		return application.NuvemshopConfigResponse{ErrorCode: "WORKER_INVALID_RESPONSE", Message: diagnosticMessage("WORKER_INVALID_RESPONSE", "O serviço local respondeu em formato inválido.", response.RequestID)}
	}
	result.Message = diagnosticMessage(result.ErrorCode, result.Message, response.RequestID)
	return result
}

// StartBlingOAuth asks the worker to create a short-lived loopback callback,
// then opens the provider authorization page in the user's external browser.
// The URL contains no client secret or token.
func (a *App) StartBlingOAuth() application.BlingOAuthStartResponse {
	fallback := application.BlingOAuthStartResponse{ErrorCode: "WORKER_UNAVAILABLE", Message: "O serviço local ainda não está disponível."}
	client, err := a.clientFactory()
	if err != nil {
		return fallback
	}
	defer client.Close()
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	response, err := client.Call(ctx, ipc.Request{Version: ipc.ProtocolVersion, RequestID: requestID("bling-oauth-start"), Method: ipc.MethodBlingOAuthStart})
	if err != nil {
		return fallback
	}
	if !response.OK {
		return application.BlingOAuthStartResponse{ErrorCode: workerErrorCode(response), Message: workerErrorMessage(response)}
	}
	var result application.BlingOAuthStartResponse
	if err := json.Unmarshal(response.Payload, &result); err != nil {
		return application.BlingOAuthStartResponse{ErrorCode: "WORKER_INVALID_RESPONSE", Message: diagnosticMessage("WORKER_INVALID_RESPONSE", "O serviço local respondeu em formato inválido.", response.RequestID)}
	}
	result.Message = diagnosticMessage(result.ErrorCode, result.Message, response.RequestID)
	if result.AuthorizationURL != "" && a.ctx != nil {
		runtime.BrowserOpenURL(a.ctx, result.AuthorizationURL)
	}
	return result
}

// GetBlingOAuthStatus returns only the sanitized state of a pending OAuth
// session. Codes, tokens and callback details never cross this boundary.
func (a *App) GetBlingOAuthStatus(sessionID string) application.BlingOAuthStatusResponse {
	fallback := application.BlingOAuthStatusResponse{SessionID: sessionID, ErrorCode: "WORKER_UNAVAILABLE", Message: "O serviço local ainda não está disponível."}
	client, err := a.clientFactory()
	if err != nil {
		return fallback
	}
	defer client.Close()
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	payload, err := json.Marshal(application.BlingOAuthStatusRequest{SessionID: sessionID})
	if err != nil {
		return application.BlingOAuthStatusResponse{SessionID: sessionID, ErrorCode: "BLING_OAUTH_SESSION_INVALID", Message: "A sessão de autorização não é válida."}
	}
	response, err := client.Call(ctx, ipc.Request{Version: ipc.ProtocolVersion, RequestID: requestID("bling-oauth-status"), Method: ipc.MethodBlingOAuthStatus, Payload: payload})
	if err != nil {
		return fallback
	}
	if !response.OK {
		return application.BlingOAuthStatusResponse{SessionID: sessionID, ErrorCode: workerErrorCode(response), Message: workerErrorMessage(response)}
	}
	var result application.BlingOAuthStatusResponse
	if err := json.Unmarshal(response.Payload, &result); err != nil {
		return application.BlingOAuthStatusResponse{SessionID: sessionID, ErrorCode: "WORKER_INVALID_RESPONSE", Message: diagnosticMessage("WORKER_INVALID_RESPONSE", "O serviço local respondeu em formato inválido.", response.RequestID)}
	}
	result.Message = diagnosticMessage(result.ErrorCode, result.Message, response.RequestID)
	return result
}

// TestBlingConnection performs the documented one-record read without
// importing, changing or synchronizing any financial data.
func (a *App) TestBlingConnection() application.BlingOAuthTestResponse {
	fallback := application.BlingOAuthTestResponse{ErrorCode: "WORKER_UNAVAILABLE", Message: "O serviço local ainda não está disponível."}
	client, err := a.clientFactory()
	if err != nil {
		return fallback
	}
	defer client.Close()
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	response, err := client.Call(ctx, ipc.Request{Version: ipc.ProtocolVersion, RequestID: requestID("bling-oauth-test"), Method: ipc.MethodBlingOAuthTest, Payload: json.RawMessage(`{}`)})
	if err != nil {
		return fallback
	}
	if !response.OK {
		return application.BlingOAuthTestResponse{ErrorCode: workerErrorCode(response), Message: workerErrorMessage(response)}
	}
	var result application.BlingOAuthTestResponse
	if err := json.Unmarshal(response.Payload, &result); err != nil {
		return application.BlingOAuthTestResponse{ErrorCode: "WORKER_INVALID_RESPONSE", Message: diagnosticMessage("WORKER_INVALID_RESPONSE", "O serviço local respondeu em formato inválido.", response.RequestID)}
	}
	result.Message = diagnosticMessage(result.ErrorCode, result.Message, response.RequestID)
	return result
}

// DisconnectBlingOAuth removes the local authorization tokens while keeping
// the editable client configuration and all imported financial records.
func (a *App) DisconnectBlingOAuth() application.BlingOAuthDisconnectResponse {
	fallback := application.BlingOAuthDisconnectResponse{ErrorCode: "WORKER_UNAVAILABLE", Message: "O serviço local ainda não está disponível."}
	client, err := a.clientFactory()
	if err != nil {
		return fallback
	}
	defer client.Close()
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	response, err := client.Call(ctx, ipc.Request{Version: ipc.ProtocolVersion, RequestID: requestID("bling-oauth-disconnect"), Method: ipc.MethodBlingOAuthDisconnect, Payload: json.RawMessage(`{}`)})
	if err != nil {
		return fallback
	}
	if !response.OK {
		return application.BlingOAuthDisconnectResponse{ErrorCode: workerErrorCode(response), Message: workerErrorMessage(response)}
	}
	var result application.BlingOAuthDisconnectResponse
	if err := json.Unmarshal(response.Payload, &result); err != nil {
		return application.BlingOAuthDisconnectResponse{ErrorCode: "WORKER_INVALID_RESPONSE", Message: diagnosticMessage("WORKER_INVALID_RESPONSE", "O serviço local respondeu em formato inválido.", response.RequestID)}
	}
	result.Message = diagnosticMessage(result.ErrorCode, result.Message, response.RequestID)
	return result
}

// SyncBling starts an explicit, filtered RAW synchronization. It never
// chooses a financial window implicitly and returns only sanitized counters.
func (a *App) SyncBling(input application.BlingSyncRequest) application.BlingSyncResponse {
	fallback := application.BlingSyncResponse{Status: "FAILED", ErrorCode: "WORKER_UNAVAILABLE", Message: "O serviço local ainda não está disponível."}
	client, err := a.clientFactory()
	if err != nil {
		return fallback
	}
	defer client.Close()
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	timeout := ipc.BlingSyncTimeout
	method := ipc.MethodBlingSync
	if input.FullRefresh {
		method = ipc.MethodBlingRefresh
		input = application.BlingSyncRequest{}
	} else if input.ReceivablesRefresh {
		method = ipc.MethodBlingRefresh
		input = application.BlingSyncRequest{ReceivablesRefresh: true}
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	payload, err := json.Marshal(input)
	if err != nil {
		return application.BlingSyncResponse{Status: "FAILED", ErrorCode: "BLING_SYNC_FILTER_REQUIRED", Message: "Informe uma janela de datas ou situação antes de sincronizar."}
	}
	response, err := client.Call(ctx, ipc.Request{Version: ipc.ProtocolVersion, RequestID: requestID("bling-sync"), Method: method, Payload: payload})
	if err != nil {
		return fallback
	}
	if !response.OK {
		return application.BlingSyncResponse{Status: "FAILED", ErrorCode: workerErrorCode(response), Message: workerErrorMessage(response)}
	}
	var result application.BlingSyncResponse
	if err := json.Unmarshal(response.Payload, &result); err != nil {
		return application.BlingSyncResponse{Status: "FAILED", ErrorCode: "WORKER_INVALID_RESPONSE", Message: diagnosticMessage("WORKER_INVALID_RESPONSE", "O serviço local respondeu em formato inválido.", response.RequestID)}
	}
	result.Message = diagnosticMessage(result.ErrorCode, result.Message, response.RequestID)
	return result
}

func workerErrorCode(response ipc.Response) string {
	if response.Error == nil || response.Error.Code == "" {
		return "WORKER_INVALID_RESPONSE"
	}
	return response.Error.Code
}

func workerErrorMessage(response ipc.Response) string {
	message := "O serviço local respondeu sem explicar o erro."
	if response.Error == nil || response.Error.Message == "" {
		return diagnosticMessage(workerErrorCode(response), message, response.RequestID)
	}
	message = response.Error.Message
	return diagnosticMessage(workerErrorCode(response), message, response.RequestID)
}

func diagnosticMessage(errorCode, message, requestID string) string {
	if errorCode == "" || requestID == "" {
		return message
	}
	if message == "" {
		return fmt.Sprintf("Código de referência: %s", requestID)
	}
	return fmt.Sprintf("%s Código de referência: %s.", message, requestID)
}

// PreviewBlingReceipts asks the worker to validate a local Bling export folder.
// It returns counts and sanitized issues only; financial rows stay in the worker.
func (a *App) PreviewBlingReceipts(folder string) application.BlingReceiptImportPreview {
	fallback := application.BlingReceiptImportPreview{ErrorCode: "WORKER_UNAVAILABLE", Message: "O serviço local ainda não está disponível."}
	client, err := a.clientFactory()
	if err != nil {
		return fallback
	}
	defer client.Close()
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	payload, err := json.Marshal(map[string]string{"folder": folder})
	if err != nil {
		return application.BlingReceiptImportPreview{ErrorCode: "IMPORT_REQUEST_INVALID", Message: "A pasta informada não pôde ser preparada."}
	}
	response, err := client.Call(ctx, ipc.Request{Version: ipc.ProtocolVersion, RequestID: requestID("bling-preview"), Method: ipc.MethodBlingReceiptsPreview, Payload: payload})
	if err != nil {
		return fallback
	}
	if !response.OK {
		if response.Error == nil {
			return application.BlingReceiptImportPreview{ErrorCode: "WORKER_INVALID_RESPONSE", Message: diagnosticMessage("WORKER_INVALID_RESPONSE", "O serviço local respondeu sem explicar o erro.", response.RequestID)}
		}
		return application.BlingReceiptImportPreview{ErrorCode: response.Error.Code, Message: workerErrorMessage(response)}
	}
	var preview application.BlingReceiptImportPreview
	if err := json.Unmarshal(response.Payload, &preview); err != nil {
		return application.BlingReceiptImportPreview{ErrorCode: "WORKER_INVALID_RESPONSE", Message: diagnosticMessage("WORKER_INVALID_RESPONSE", "O serviço local respondeu em formato inválido.", response.RequestID)}
	}
	preview.Message = diagnosticMessage(preview.ErrorCode, preview.Message, response.RequestID)
	return preview
}

// ImportBlingReceipts asks the worker to persist the validated folder in one
// PostgreSQL transaction. The UI receives counts and stable error codes only.
func (a *App) ImportBlingReceipts(folder string) application.BlingReceiptImportResult {
	fallback := application.BlingReceiptImportResult{ErrorCode: "WORKER_UNAVAILABLE", Message: "O serviço local ainda não está disponível."}
	client, err := a.clientFactory()
	if err != nil {
		return fallback
	}
	defer client.Close()
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 60*time.Second)
	defer cancel()
	payload, err := json.Marshal(map[string]string{"folder": folder})
	if err != nil {
		return application.BlingReceiptImportResult{ErrorCode: "IMPORT_REQUEST_INVALID", Message: "A pasta informada não pôde ser preparada."}
	}
	response, err := client.Call(ctx, ipc.Request{Version: ipc.ProtocolVersion, RequestID: requestID("bling-import"), Method: ipc.MethodBlingReceiptsImport, Payload: payload})
	if err != nil {
		return fallback
	}
	if !response.OK {
		if response.Error == nil {
			return application.BlingReceiptImportResult{ErrorCode: "WORKER_INVALID_RESPONSE", Message: diagnosticMessage("WORKER_INVALID_RESPONSE", "O serviço local respondeu sem explicar o erro.", response.RequestID)}
		}
		return application.BlingReceiptImportResult{ErrorCode: response.Error.Code, Message: workerErrorMessage(response)}
	}
	var result application.BlingReceiptImportResult
	if err := json.Unmarshal(response.Payload, &result); err != nil {
		return application.BlingReceiptImportResult{ErrorCode: "WORKER_INVALID_RESPONSE", Message: diagnosticMessage("WORKER_INVALID_RESPONSE", "O serviço local respondeu em formato inválido.", response.RequestID)}
	}
	result.Message = diagnosticMessage(result.ErrorCode, result.Message, response.RequestID)
	return result
}

// PreviewNuvemPagoFuture asks the worker to validate the controlled future
// receivables folder. Only file metadata and sanitized issues cross the pipe.
func (a *App) PreviewNuvemPagoFuture(folder string) application.NuvemPagoFutureImportPreview {
	fallback := application.NuvemPagoFutureImportPreview{ErrorCode: "WORKER_UNAVAILABLE", Message: "O serviço local ainda não está disponível."}
	client, err := a.clientFactory()
	if err != nil {
		return fallback
	}
	defer client.Close()
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	payload, err := json.Marshal(map[string]string{"folder": folder})
	if err != nil {
		return application.NuvemPagoFutureImportPreview{ErrorCode: "IMPORT_REQUEST_INVALID", Message: "A pasta informada não pôde ser preparada."}
	}
	response, err := client.Call(ctx, ipc.Request{Version: ipc.ProtocolVersion, RequestID: requestID("nuvem-future-preview"), Method: ipc.MethodNuvemPagoFuturePreview, Payload: payload})
	if err != nil {
		return fallback
	}
	if !response.OK {
		if response.Error == nil {
			return application.NuvemPagoFutureImportPreview{ErrorCode: "WORKER_INVALID_RESPONSE", Message: diagnosticMessage("WORKER_INVALID_RESPONSE", "O serviço local respondeu sem explicar o erro.", response.RequestID)}
		}
		return application.NuvemPagoFutureImportPreview{ErrorCode: response.Error.Code, Message: workerErrorMessage(response)}
	}
	var preview application.NuvemPagoFutureImportPreview
	if err := json.Unmarshal(response.Payload, &preview); err != nil {
		return application.NuvemPagoFutureImportPreview{ErrorCode: "WORKER_INVALID_RESPONSE", Message: diagnosticMessage("WORKER_INVALID_RESPONSE", "O serviço local respondeu em formato inválido.", response.RequestID)}
	}
	preview.Message = diagnosticMessage(preview.ErrorCode, preview.Message, response.RequestID)
	return preview
}

// ImportNuvemPagoFuture persists the controlled future folder in one worker
// transaction. It never writes the Bling-only receipts ledger.
func (a *App) ImportNuvemPagoFuture(folder string) application.NuvemPagoFutureImportResult {
	fallback := application.NuvemPagoFutureImportResult{ErrorCode: "WORKER_UNAVAILABLE", Message: "O serviço local ainda não está disponível."}
	client, err := a.clientFactory()
	if err != nil {
		return fallback
	}
	defer client.Close()
	parent := a.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 60*time.Second)
	defer cancel()
	payload, err := json.Marshal(map[string]string{"folder": folder})
	if err != nil {
		return application.NuvemPagoFutureImportResult{ErrorCode: "IMPORT_REQUEST_INVALID", Message: "A pasta informada não pôde ser preparada."}
	}
	response, err := client.Call(ctx, ipc.Request{Version: ipc.ProtocolVersion, RequestID: requestID("nuvem-future-import"), Method: ipc.MethodNuvemPagoFutureImport, Payload: payload})
	if err != nil {
		return fallback
	}
	if !response.OK {
		if response.Error == nil {
			return application.NuvemPagoFutureImportResult{ErrorCode: "WORKER_INVALID_RESPONSE", Message: diagnosticMessage("WORKER_INVALID_RESPONSE", "O serviço local respondeu sem explicar o erro.", response.RequestID)}
		}
		return application.NuvemPagoFutureImportResult{ErrorCode: response.Error.Code, Message: workerErrorMessage(response)}
	}
	var result application.NuvemPagoFutureImportResult
	if err := json.Unmarshal(response.Payload, &result); err != nil {
		return application.NuvemPagoFutureImportResult{ErrorCode: "WORKER_INVALID_RESPONSE", Message: diagnosticMessage("WORKER_INVALID_RESPONSE", "O serviço local respondeu em formato inválido.", response.RequestID)}
	}
	result.Message = diagnosticMessage(result.ErrorCode, result.Message, response.RequestID)
	return result
}

func unavailableIntegrations() []application.IntegrationStatus {
	return []application.IntegrationStatus{
		{Provider: domain.OriginBling, Status: domain.IntegrationNotConfigured},
		{Provider: domain.OriginNuvemshop, Status: domain.IntegrationNotConfigured},
		{Provider: domain.OriginNuvemPago, Status: domain.IntegrationUnavailable},
	}
}

func requestID(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UTC().UnixNano())
}
