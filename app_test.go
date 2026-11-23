package main

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"majucau.local/financial-intelligence/internal/application"
	"majucau.local/financial-intelligence/internal/domain"
	"majucau.local/financial-intelligence/internal/ipc"
)

func TestGetBootstrapStateFromWorker(t *testing.T) {
	handler := ipc.HandlerFunc(func(ctx context.Context, req ipc.Request) (ipc.Response, error) {
		switch req.Method {
		case ipc.MethodHealth:
			return ipc.NewResponse(req.RequestID, application.StaticHealth{
				Service: "majucau-worker",
				Version: "test",
			}.CheckHealth(ctx))
		case ipc.MethodIntegrationStatus:
			return ipc.NewResponse(req.RequestID, []application.IntegrationStatus{{
				Provider: domain.OriginBling,
				Status:   domain.IntegrationConnected,
			}})
		default:
			return ipc.Response{}, ipc.ErrUnsupportedMethod
		}
	})
	app := NewApp()
	app.clientFactory = func() (ipc.Client, error) { return ipc.NewFakeClient(handler), nil }

	got := app.GetBootstrapState()
	if got.ErrorCode != "" {
		t.Fatalf("unexpected public error: %s", got.ErrorCode)
	}
	if got.Worker.State != application.HealthOK || got.Worker.Version != "test" {
		t.Fatalf("unexpected worker state: %+v", got.Worker)
	}
	if len(got.Integrations) != 1 || got.Integrations[0].Status != domain.IntegrationConnected {
		t.Fatalf("unexpected integration state: %+v", got.Integrations)
	}
}

func TestGetBootstrapStateFailsClosed(t *testing.T) {
	app := NewApp()
	app.clientFactory = func() (ipc.Client, error) {
		return nil, errors.New("transport details must not leak")
	}

	got := app.GetBootstrapState()
	if got.ErrorCode != "WORKER_UNAVAILABLE" {
		t.Fatalf("expected stable unavailable code, got %q", got.ErrorCode)
	}
	if got.Worker.State != application.HealthUnavailable {
		t.Fatalf("expected unavailable worker, got %q", got.Worker.State)
	}
	if len(got.Integrations) != 3 {
		t.Fatalf("expected safe integration defaults, got %d", len(got.Integrations))
	}
}

func TestGetDashboardSnapshotRejectsNonStreamingClient(t *testing.T) {
	var calls int
	handler := ipc.HandlerFunc(func(ctx context.Context, req ipc.Request) (ipc.Response, error) {
		calls++
		return ipc.NewResponse(req.RequestID, application.DashboardSnapshot{DataState: "CONFIRMED"})
	})
	app := NewApp()
	app.clientFactory = func() (ipc.Client, error) { return ipc.NewFakeClient(handler), nil }

	got := app.GetDashboardSnapshot()
	if got.ErrorCode != "WORKER_STREAM_UNAVAILABLE" || got.DataState != "UNAVAILABLE" {
		t.Fatalf("expected safe streaming-unavailable result, got %+v", got)
	}
	if calls != 0 {
		t.Fatalf("dashboard snapshot fell back to whole-response IPC call %d times", calls)
	}
}

func TestWailsDashboardSnapshotPreserves30DayFlowMetrics(t *testing.T) {
	input := application.DashboardSnapshot{
		ReceivablesReceived:      application.DashboardMetric{Value: "125.45", Count: 1, State: "CONFIRMED", SourceSystem: "BLING CONTAS A RECEBER"},
		ReceiptRows:              []application.DashboardReceiptRow{{Date: "2026-11-12", Customer: "Cliente", Document: "NF-1", Method: "PIX", Value: "125.45"}},
		ReceivablesDueNext30Days: application.DashboardMetric{Value: "123.45", State: "PARTIAL"},
		PayablesDueNext30Days:    application.DashboardMetric{Value: "-67.89", State: "PARTIAL"},
		ReceivablesByMethod: &application.DashboardReceivablesByMethod{
			Pix:          application.DashboardMetric{Value: "100.00", Count: 2, State: "CONFIRMED", SourceSystem: "BLING"},
			Boleto:       application.DashboardMetric{Value: "150.00", Count: 3, State: "CONFIRMED", SourceSystem: "BLING"},
			Card:         application.DashboardMetric{Value: "200.00", Count: 4, State: "CONFIRMED", SourceSystem: "BLING"},
			Unclassified: application.DashboardMetric{Value: "50.00", Count: 1, State: "CONFIRMED", SourceSystem: "BLING"},
		},
		CashFlow: &application.DashboardCashFlow{
			InflowsNext30Days:  application.DashboardMetric{Value: "69994.1200", State: "PARTIAL", SourceSystem: "BLING"},
			OutflowsNext30Days: application.DashboardMetric{Value: "-263930.4700", State: "PARTIAL", SourceSystem: "BLING"},
			Days: []application.DashboardCashFlowDay{{
				Date:     "2026-11-03",
				Inflows:  application.DashboardMetric{Value: "110.00", State: "PARTIAL", SourceSystem: "BLING"},
				Outflows: application.DashboardMetric{Value: "-25.00", State: "PARTIAL", SourceSystem: "BLING"},
			}},
			Periods: []application.DashboardCashFlowPeriod{{
				From:     "2026-11-03",
				Through:  "2026-11-07",
				Inflows:  application.DashboardMetric{Value: "110.00", State: "PARTIAL", SourceSystem: "BLING"},
				Outflows: application.DashboardMetric{Value: "-25.00", State: "PARTIAL", SourceSystem: "BLING"},
			}},
		},
	}
	got := wailsDashboardSnapshot(input)
	if got.ReceivablesReceived != input.ReceivablesReceived || len(got.ReceiptRows) != 1 || got.ReceiptRows[0] != input.ReceiptRows[0] {
		t.Fatalf("received Contas a Receber data was lost in Wails mapping: got metric=%+v rows=%+v", got.ReceivablesReceived, got.ReceiptRows)
	}
	if got.ReceivablesDueNext30Days.Value != input.ReceivablesDueNext30Days.Value || got.ReceivablesDueNext30Days.State != input.ReceivablesDueNext30Days.State {
		t.Fatalf("receivables due in 30 days were lost in Wails mapping: got %+v", got.ReceivablesDueNext30Days)
	}
	if got.PayablesDueNext30Days.Value != input.PayablesDueNext30Days.Value || got.PayablesDueNext30Days.State != input.PayablesDueNext30Days.State {
		t.Fatalf("payables due in 30 days were lost in Wails mapping: got %+v", got.PayablesDueNext30Days)
	}
	if got.ReceivablesByMethod == nil || *got.ReceivablesByMethod != *input.ReceivablesByMethod {
		t.Fatalf("receivables by payment method were lost in Wails mapping: got %+v", got.ReceivablesByMethod)
	}
	if got.CashFlow == nil || got.CashFlow.InflowsNext30Days != input.CashFlow.InflowsNext30Days || got.CashFlow.OutflowsNext30Days != input.CashFlow.OutflowsNext30Days || len(got.CashFlow.Days) != 1 || got.CashFlow.Days[0] != input.CashFlow.Days[0] || len(got.CashFlow.Periods) != 1 || got.CashFlow.Periods[0] != input.CashFlow.Periods[0] {
		t.Fatalf("cash-flow report composition was lost in Wails mapping: got %+v, want %+v", got.CashFlow, input.CashFlow)
	}

	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal Wails dashboard snapshot: %v", err)
	}
	var payload map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &payload); err != nil {
		t.Fatalf("decode Wails dashboard snapshot: %v", err)
	}
	var serializedFlow application.DashboardCashFlow
	if raw, ok := payload["cash_flow"]; !ok || json.Unmarshal(raw, &serializedFlow) != nil || serializedFlow.InflowsNext30Days != input.CashFlow.InflowsNext30Days || len(serializedFlow.Days) != 1 || len(serializedFlow.Periods) != 1 || serializedFlow.Periods[0] != input.CashFlow.Periods[0] {
		t.Fatalf("cash_flow JSON contract was not preserved: %s", encoded)
	}
	var serializedMethods application.DashboardReceivablesByMethod
	if raw, ok := payload["receivables_by_method"]; !ok || json.Unmarshal(raw, &serializedMethods) != nil || serializedMethods != *input.ReceivablesByMethod {
		t.Fatalf("receivables_by_method JSON contract was not preserved: %s", encoded)
	}
}

func TestDecodeDashboardSnapshotLimitsBytesAndRejectsTrailingJSON(t *testing.T) {
	valid := `{"data_state":"CONFIRMED"}`
	got, tooLarge, err := decodeDashboardSnapshot(strings.NewReader(valid), int64(len(valid)))
	if err != nil || tooLarge || got.DataState != "CONFIRMED" {
		t.Fatalf("valid bounded snapshot = %+v, tooLarge=%t, err=%v", got, tooLarge, err)
	}

	_, tooLarge, err = decodeDashboardSnapshot(strings.NewReader(valid+" "), int64(len(valid)))
	if !tooLarge {
		t.Fatalf("snapshot over the byte limit was not rejected: tooLarge=%t, err=%v", tooLarge, err)
	}

	_, tooLarge, err = decodeDashboardSnapshot(strings.NewReader(valid+` {}`), int64(len(valid)+8))
	if tooLarge || err == nil {
		t.Fatalf("trailing JSON was not rejected: tooLarge=%t, err=%v", tooLarge, err)
	}
}

func TestSaveBlingConfigForwardsSecretOnlyToWorker(t *testing.T) {
	handler := ipc.HandlerFunc(func(ctx context.Context, req ipc.Request) (ipc.Response, error) {
		if req.Method != ipc.MethodBlingConfigSave {
			return ipc.Response{}, ipc.ErrUnsupportedMethod
		}
		var input application.BlingConfigRequest
		if err := json.Unmarshal(req.Payload, &input); err != nil || input.ClientSecret != "secret-only-in-worker-call" {
			t.Fatalf("unexpected config payload: %#v %v", input, err)
		}
		return ipc.NewResponse(req.RequestID, application.BlingConfigResponse{ClientID: input.ClientID, RedirectURI: input.RedirectURI, SecretConfigured: true, Status: "NOT_CONFIGURED"})
	})
	app := NewApp()
	app.clientFactory = func() (ipc.Client, error) { return ipc.NewFakeClient(handler), nil }
	result := app.SaveBlingConfig(application.BlingConfigRequest{ClientID: "client", RedirectURI: "https://app.example.test/callback", ClientSecret: "secret-only-in-worker-call"})
	if result.ErrorCode != "" || !result.SecretConfigured || result.ClientID != "client" {
		t.Fatalf("unexpected config result: %+v", result)
	}
}

func TestGetBlingConfigReadsOnlySanitizedMetadataFromWorker(t *testing.T) {
	handler := ipc.HandlerFunc(func(ctx context.Context, req ipc.Request) (ipc.Response, error) {
		if req.Method != ipc.MethodBlingConfigRead || string(req.Payload) != `{}` {
			return ipc.Response{}, ipc.ErrUnsupportedMethod
		}
		return ipc.NewResponse(req.RequestID, application.BlingConfigResponse{
			ClientID: "public-client-id", RedirectURI: "https://app.example.test/callback", SecretConfigured: true, Status: "NOT_CONFIGURED",
		})
	})
	app := NewApp()
	app.clientFactory = func() (ipc.Client, error) { return ipc.NewFakeClient(handler), nil }
	result := app.GetBlingConfig()
	if result.ErrorCode != "" || result.ClientID != "public-client-id" || result.RedirectURI == "" || !result.SecretConfigured {
		t.Fatalf("unexpected config read result: %+v", result)
	}
}

func TestSaveNuvemshopConfigForwardsSecretOnlyToWorker(t *testing.T) {
	handler := ipc.HandlerFunc(func(ctx context.Context, req ipc.Request) (ipc.Response, error) {
		if req.Method != ipc.MethodNuvemshopConfigSave {
			return ipc.Response{}, ipc.ErrUnsupportedMethod
		}
		var input application.NuvemshopConfigRequest
		if err := json.Unmarshal(req.Payload, &input); err != nil || input.ClientSecret != "secret-only-in-worker-call" {
			t.Fatalf("unexpected config payload: %#v %v", input, err)
		}
		return ipc.NewResponse(req.RequestID, application.NuvemshopConfigResponse{AppID: input.AppID, RedirectURI: input.RedirectURI, SecretConfigured: true, Status: "NOT_CONFIGURED"})
	})
	app := NewApp()
	app.clientFactory = func() (ipc.Client, error) { return ipc.NewFakeClient(handler), nil }
	result := app.SaveNuvemshopConfig(application.NuvemshopConfigRequest{AppID: "app-id", RedirectURI: "https://relay.example.test/nuvemshop/callback", ClientSecret: "secret-only-in-worker-call"})
	if result.ErrorCode != "" || !result.SecretConfigured || result.AppID != "app-id" || result.RedirectURI == "" {
		t.Fatalf("unexpected config result: %+v", result)
	}
}

func TestBlingOAuthMethodsUseSanitizedWorkerContracts(t *testing.T) {
	handler := ipc.HandlerFunc(func(ctx context.Context, req ipc.Request) (ipc.Response, error) {
		switch req.Method {
		case ipc.MethodBlingOAuthStart:
			return ipc.NewResponse(req.RequestID, application.BlingOAuthStartResponse{SessionID: "session-1", AuthorizationURL: "https://www.bling.com.br/authorize?state=opaque", Status: "AUTHORIZING"})
		case ipc.MethodBlingOAuthStatus:
			return ipc.NewResponse(req.RequestID, application.BlingOAuthStatusResponse{SessionID: "session-1", Status: "CONNECTED", Message: "Autorização concluída."})
		case ipc.MethodBlingOAuthTest:
			return ipc.NewResponse(req.RequestID, application.BlingOAuthTestResponse{Status: "SUCCESS", PageRecordCount: 1})
		default:
			return ipc.Response{}, ipc.ErrUnsupportedMethod
		}
	})
	app := NewApp()
	app.clientFactory = func() (ipc.Client, error) { return ipc.NewFakeClient(handler), nil }
	start := app.StartBlingOAuth()
	if start.ErrorCode != "" || start.SessionID != "session-1" || start.AuthorizationURL == "" {
		t.Fatalf("unexpected OAuth start result: %+v", start)
	}
	status := app.GetBlingOAuthStatus("session-1")
	if status.ErrorCode != "" || status.Status != "CONNECTED" {
		t.Fatalf("unexpected OAuth status result: %+v", status)
	}
	testResult := app.TestBlingConnection()
	if testResult.ErrorCode != "" || testResult.PageRecordCount != 1 {
		t.Fatalf("unexpected OAuth test result: %+v", testResult)
	}
}

func TestSyncBlingForwardsExplicitFilterAndOnlyCounts(t *testing.T) {
	handler := ipc.HandlerFunc(func(ctx context.Context, req ipc.Request) (ipc.Response, error) {
		if req.Method != ipc.MethodBlingSync {
			return ipc.Response{}, ipc.ErrUnsupportedMethod
		}
		deadline, ok := ctx.Deadline()
		remaining := time.Until(deadline)
		if !ok || remaining <= 29*time.Minute || remaining > ipc.BlingSyncTimeout {
			t.Fatalf("filtered sync deadline remaining = %s, want up to %s", remaining, ipc.BlingSyncTimeout)
		}
		var input application.BlingSyncRequest
		if err := json.Unmarshal(req.Payload, &input); err != nil || input.ReceivedDateFrom != "2026-09-01" {
			t.Fatalf("unexpected sync request: %#v %v", input, err)
		}
		return ipc.NewResponse(req.RequestID, application.BlingSyncResponse{Status: "SUCCESS", Receivables: application.BlingSyncResourceResult{Status: "SUCCESS", RecordsRead: 2}, Payables: application.BlingSyncResourceResult{Status: "SUCCESS", RecordsRead: 1}})
	})
	app := NewApp()
	app.clientFactory = func() (ipc.Client, error) { return ipc.NewFakeClient(handler), nil }
	result := app.SyncBling(application.BlingSyncRequest{ReceivedDateFrom: "2026-09-01", ReceivedDateTo: "2026-09-30", PaymentDateFrom: "2026-09-01", PaymentDateTo: "2026-09-30"})
	if result.ErrorCode != "" || result.Status != "SUCCESS" || result.Receivables.RecordsRead != 2 || result.Payables.RecordsRead != 1 {
		t.Fatalf("unexpected sync result: %+v", result)
	}
}

func TestSyncBlingFullRefreshUsesDedicatedWorkerMethodWithEmptyPayload(t *testing.T) {
	handler := ipc.HandlerFunc(func(ctx context.Context, req ipc.Request) (ipc.Response, error) {
		if req.Method != ipc.MethodBlingRefresh || string(req.Payload) != "{}" {
			t.Fatalf("unexpected full refresh request: method=%q payload=%s", req.Method, req.Payload)
		}
		deadline, ok := ctx.Deadline()
		remaining := time.Until(deadline)
		if !ok || remaining <= 29*time.Minute || remaining > ipc.BlingRefreshTimeout {
			t.Fatalf("full refresh deadline remaining = %s, want up to %s", remaining, ipc.BlingRefreshTimeout)
		}
		return ipc.NewResponse(req.RequestID, application.BlingSyncResponse{Status: "SUCCESS"})
	})
	app := NewApp()
	app.clientFactory = func() (ipc.Client, error) { return ipc.NewFakeClient(handler), nil }
	result := app.SyncBling(application.BlingSyncRequest{FullRefresh: true})
	if result.ErrorCode != "" || result.Status != "SUCCESS" {
		t.Fatalf("unexpected full refresh result: %+v", result)
	}
}

func TestSyncBlingReceivablesRefreshUsesDashboardSourcesOnly(t *testing.T) {
	handler := ipc.HandlerFunc(func(ctx context.Context, req ipc.Request) (ipc.Response, error) {
		if req.Method != ipc.MethodBlingRefresh || string(req.Payload) != `{"receivables_refresh":true}` {
			t.Fatalf("unexpected receivables refresh request: method=%q payload=%s", req.Method, req.Payload)
		}
		return ipc.NewResponse(req.RequestID, application.BlingSyncResponse{Status: "SUCCESS", Receivables: application.BlingSyncResourceResult{Status: "SUCCESS", RecordsRead: 201}})
	})
	app := NewApp()
	app.clientFactory = func() (ipc.Client, error) { return ipc.NewFakeClient(handler), nil }
	result := app.SyncBling(application.BlingSyncRequest{ReceivablesRefresh: true})
	if result.ErrorCode != "" || result.Status != "SUCCESS" || result.Receivables.RecordsRead != 201 {
		t.Fatalf("unexpected receivables refresh result: %+v", result)
	}
}
