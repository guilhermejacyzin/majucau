package bling

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"majucau.local/financial-intelligence/database/gen"
	"majucau.local/financial-intelligence/internal/domain"
	"majucau.local/financial-intelligence/internal/security"
)

const (
	blingOAuthSessionTTL        = 5 * time.Minute
	blingOAuthCodeMaxBytes      = 4 * 1024
	blingRefreshTokenLifetime   = 30 * 24 * time.Hour
	blingOAuthStatusAuthorizing = "AUTHORIZING"
	blingOAuthStatusConnected   = "CONNECTED"
	blingOAuthStatusError       = "AUTH_ERROR"
	blingOAuthStatusCancelled   = "CANCELLED"
)

var (
	ErrBlingOAuthConfiguration = errors.New("bling oauth configuration is invalid")
	ErrBlingOAuthSession       = errors.New("bling oauth session is invalid or expired")
	ErrBlingOAuthCallback      = errors.New("bling oauth callback is invalid")
	ErrBlingOAuthNotConnected  = errors.New("bling oauth connection is not authorized")
	ErrBlingOAuthStorage       = errors.New("bling oauth token storage failed")
	ErrBlingOAuthDisconnect    = errors.New("bling oauth disconnect failed")
)

const (
	blingBridgeRedirectURI   = "https://majucau-bling-bridge.giselegalha.chatgpt.site/oauth/bling/callback"
	blingBridgeLocalCallback = "http://127.0.0.1:43821/callback"
)

type BlingOAuthStartResult struct {
	SessionID        string `json:"session_id"`
	AuthorizationURL string `json:"authorization_url"`
	Status           string `json:"status"`
}

type BlingOAuthStatusResult struct {
	SessionID string `json:"session_id"`
	Status    string `json:"status"`
	ErrorCode string `json:"error_code,omitempty"`
	Message   string `json:"message,omitempty"`
}

type BlingOAuthTestResult struct {
	Status          string `json:"status"`
	PageRecordCount int    `json:"page_record_count"`
}

type BlingRawSyncResult struct {
	Status                  string
	Receivables             APISyncResult
	Payables                APISyncResult
	CashMovements           APISyncResult `json:"-"`
	ReconciledCashMovements APISyncResult `json:"-"`
	PaymentMethods          APISyncResult `json:"-"`
	FinancialAccounts       APISyncResult `json:"-"`
}

type blingSyncStep struct {
	resource string
	target   *APISyncResult
	run      func() (APISyncResult, error)
}

func buildBlingSyncSteps(result *BlingRawSyncResult, dateMode string, includeCashMovements, includePaymentMethods, includeFinancialAccounts, includePayables bool, cash, reconciledCash, receivables, payables, paymentMethods, financialAccounts func() (APISyncResult, error)) []blingSyncStep {
	steps := make([]blingSyncStep, 0, 6)
	if includeCashMovements {
		steps = append(steps, blingSyncStep{resource: CashMovementsAPIResource, target: &result.CashMovements, run: cash})
		steps = append(steps, blingSyncStep{resource: ReconciledCashMovementsAPIResource, target: &result.ReconciledCashMovements, run: reconciledCash})
	}
	if dateMode != blingDateFilterPayment {
		steps = append(steps, blingSyncStep{resource: ReceivablesAPIResource, target: &result.Receivables, run: receivables})
	}
	// Payment terms and financial account identities are quick reference data
	// needed to render receivable net values and balance lineage. Read them
	// before the potentially very large payable detail hydration so a timeout in
	// that final source does not leave the dashboard without current terms.
	if includePaymentMethods {
		steps = append(steps, blingSyncStep{resource: PaymentMethodsAPIResource, target: &result.PaymentMethods, run: paymentMethods})
	}
	if includeFinancialAccounts {
		steps = append(steps, blingSyncStep{resource: FinancialAccountsAPIResource, target: &result.FinancialAccounts, run: financialAccounts})
	}
	if includePayables && dateMode != blingDateFilterReceived {
		steps = append(steps, blingSyncStep{resource: PayablesAPIResource, target: &result.Payables, run: payables})
	}
	return steps
}

// resumableBlingSyncCorrelation finds the newest full-snapshot run whose
// durable page checkpoints remain but which has not published normalized
// payables. It must ignore an older run once a newer full refresh has begun,
// because that newer run is now the authoritative refresh attempt.
type blingQueryRower interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func resumableBlingSyncCorrelation(ctx context.Context, connection blingQueryRower, connectionID pgtype.UUID) (uuid.UUID, bool, error) {
	if connection == nil || !connectionID.Valid {
		return uuid.UUID{}, false, ErrBlingAPISyncConnectionMissing
	}
	var correlation uuid.UUID
	err := connection.QueryRow(ctx, `
		SELECT b.correlation_id
		FROM integration_sync_batches b
		WHERE b.connection_id = $1
		  AND b.resource = $2
		  AND b.data_stage = 'RAW_ONLY'
		  AND b.status IN ('RUNNING', 'FAILED', 'CANCELLED')
		  AND EXISTS (
		    SELECT 1 FROM bling_sync_page_checkpoints p
		    WHERE p.connection_id = b.connection_id
		      AND p.correlation_id = b.correlation_id
		      AND p.resource IN ($2, $2 || '.prepared')
		  )
		  AND EXISTS (
		    SELECT 1 FROM integration_sync_batches full_run
		    WHERE full_run.connection_id = b.connection_id
		      AND full_run.correlation_id = b.correlation_id
		      AND full_run.resource = 'caixas'
		  )
		  AND EXISTS (
		    SELECT 1 FROM integration_sync_batches full_run
		    WHERE full_run.connection_id = b.connection_id
		      AND full_run.correlation_id = b.correlation_id
		      AND full_run.resource = 'caixas.conciliadas'
		  )
		  AND EXISTS (
		    SELECT 1 FROM integration_sync_batches full_run
		    WHERE full_run.connection_id = b.connection_id
		      AND full_run.correlation_id = b.correlation_id
		      AND full_run.resource = 'contas.receber'
		  )
		  AND EXISTS (
		    SELECT 1 FROM integration_sync_batches full_run
		    WHERE full_run.connection_id = b.connection_id
		      AND full_run.correlation_id = b.correlation_id
		      AND full_run.resource = 'formas-pagamentos'
		  )
		  AND EXISTS (
		    SELECT 1 FROM integration_sync_batches full_run
		    WHERE full_run.connection_id = b.connection_id
		      AND full_run.correlation_id = b.correlation_id
		      AND full_run.resource = 'contas-contabeis'
		  )
		  AND NOT EXISTS (
		    SELECT 1 FROM integration_sync_batches published
		    WHERE published.connection_id = b.connection_id
		      AND published.resource = b.resource
		      AND published.correlation_id = b.correlation_id
		      AND published.data_stage = 'NORMALIZED'
		      AND published.status IN ('SUCCESS', 'PARTIAL')
		  )
		  AND NOT EXISTS (
		    SELECT 1 FROM integration_sync_batches newer_run
		    WHERE newer_run.connection_id = b.connection_id
		      AND newer_run.resource = 'caixas'
		      AND newer_run.correlation_id <> b.correlation_id
		      AND newer_run.started_at > b.started_at
		  )
		ORDER BY b.started_at DESC
		LIMIT 1`, connectionID, PayablesAPIResource).Scan(&correlation)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.UUID{}, false, nil
	}
	if err != nil {
		return uuid.UUID{}, false, fmt.Errorf("find resumable Bling payable snapshot: %w", err)
	}
	return correlation, true, nil
}

func skipPublishedBlingSyncSteps(ctx context.Context, pool *pgxpool.Pool, connectionID pgtype.UUID, correlationID *uuid.UUID, steps []blingSyncStep) {
	if pool == nil || !connectionID.Valid || correlationID == nil {
		return
	}
	for i := range steps {
		step := &steps[i]
		if step.resource == "" || step.run == nil {
			continue
		}
		originalRun := step.run
		resource := step.resource
		step.run = func() (APISyncResult, error) {
			var status, stage string
			err := pool.QueryRow(ctx, `
				SELECT status, data_stage
				FROM integration_sync_batches
				WHERE connection_id = $1 AND resource = $2 AND correlation_id = $3
				  AND data_stage = 'NORMALIZED' AND status IN ('SUCCESS', 'PARTIAL')
				  AND NOT EXISTS (
				    SELECT 1 FROM bling_sync_page_checkpoints checkpoint
				    WHERE checkpoint.connection_id = $1
				      AND checkpoint.correlation_id = $3
				      AND checkpoint.resource IN ($2, $2 || '.prepared')
				  )
				ORDER BY started_at DESC
				LIMIT 1`, connectionID, resource, pgUUID(*correlationID)).Scan(&status, &stage)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return APISyncResult{}, fmt.Errorf("check resumable Bling %s snapshot: %w", resource, err)
			}
			if err == nil && stage == "NORMALIZED" && (status == "SUCCESS" || status == "PARTIAL") {
				return APISyncResult{Status: status}, nil
			}
			return originalRun()
		}
	}
}

// runIndependentBlingSyncSteps attempts every applicable resource. A failure
// in one financial source must not prevent other independently readable Bling
// sources from refreshing their own snapshots.
func runIndependentBlingSyncSteps(steps ...blingSyncStep) []error {
	var failures []error
	for _, step := range steps {
		if step.target == nil || step.run == nil {
			failures = append(failures, ErrBlingAPIConfiguration)
			continue
		}
		result, err := step.run()
		*step.target = result
		if err != nil {
			failures = append(failures, err)
		}
	}
	return failures
}

func finishBlingRawSyncResult(result BlingRawSyncResult, failures []error) (BlingRawSyncResult, error) {
	completed := result.Receivables.Status == "SUCCESS" || result.Receivables.Status == "PARTIAL" ||
		result.Payables.Status == "SUCCESS" || result.Payables.Status == "PARTIAL" ||
		result.CashMovements.Status == "SUCCESS" || result.CashMovements.Status == "PARTIAL" ||
		result.ReconciledCashMovements.Status == "SUCCESS" || result.ReconciledCashMovements.Status == "PARTIAL" ||
		result.PaymentMethods.Status == "SUCCESS" || result.PaymentMethods.Status == "PARTIAL" ||
		result.FinancialAccounts.Status == "SUCCESS" || result.FinancialAccounts.Status == "PARTIAL"
	partial := result.Receivables.Status == "PARTIAL" || result.Payables.Status == "PARTIAL" || result.CashMovements.Status == "PARTIAL" || result.ReconciledCashMovements.Status == "PARTIAL" || result.PaymentMethods.Status == "PARTIAL" || result.FinancialAccounts.Status == "PARTIAL"
	if len(failures) > 0 {
		if completed {
			result.Status = "PARTIAL"
		} else {
			result.Status = "FAILED"
		}
		return result, errors.Join(failures...)
	}
	if partial {
		result.Status = "PARTIAL"
	} else {
		result.Status = "SUCCESS"
	}
	return result, nil
}

type blingOAuthRepository interface {
	Connection(context.Context) (database.IntegrationConnection, error)
	MarkAuthorizing(context.Context) error
	CompleteOAuth(context.Context, []string, *time.Time, *time.Time) error
	MarkDisconnected(context.Context) error
	MarkOAuthError(context.Context, string) error
	RecordTestSuccess(context.Context) error
	RecordTestFailure(context.Context, string) error
}

type postgresBlingOAuthRepository struct {
	queries *database.Queries
}

func newPostgresBlingOAuthRepository(pool *pgxpool.Pool) *postgresBlingOAuthRepository {
	if pool == nil {
		return nil
	}
	return &postgresBlingOAuthRepository{queries: database.New(pool)}
}

func (r *postgresBlingOAuthRepository) Connection(ctx context.Context) (database.IntegrationConnection, error) {
	if r == nil || r.queries == nil {
		return database.IntegrationConnection{}, ErrBlingOAuthConfiguration
	}
	return r.queries.GetIntegrationConnectionByProvider(ctx, "BLING")
}

func (r *postgresBlingOAuthRepository) MarkAuthorizing(ctx context.Context) error {
	return r.queries.MarkBlingAuthorizing(ctx)
}

func (r *postgresBlingOAuthRepository) CompleteOAuth(ctx context.Context, scopes []string, accessExpiresAt, refreshExpiresAt *time.Time) error {
	return r.queries.CompleteBlingOAuth(ctx, database.CompleteBlingOAuthParams{
		AuthorizedScopes:      scopes,
		TokenExpiresAt:        nullableTimestamp(accessExpiresAt),
		RefreshTokenExpiresAt: nullableTimestamp(refreshExpiresAt),
	})
}

func (r *postgresBlingOAuthRepository) MarkDisconnected(ctx context.Context) error {
	return r.queries.MarkBlingDisconnected(ctx)
}

func (r *postgresBlingOAuthRepository) MarkOAuthError(ctx context.Context, code string) error {
	return r.queries.MarkBlingOAuthError(ctx, &code)
}

func (r *postgresBlingOAuthRepository) RecordTestSuccess(ctx context.Context) error {
	return r.queries.RecordBlingTestSuccess(ctx)
}

func (r *postgresBlingOAuthRepository) RecordTestFailure(ctx context.Context, code string) error {
	return r.queries.RecordBlingTestFailure(ctx, &code)
}

func nullableTimestamp(value *time.Time) pgtype.Timestamptz {
	if value == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *value, Valid: true}
}

type blingOAuthSession struct {
	id        string
	state     string
	path      string
	listener  net.Listener
	expiresAt time.Time
	status    string
	errorCode string
	message   string
}

type BlingOAuthService struct {
	repo        blingOAuthRepository
	credentials *BlingCredentialState
	pool        *pgxpool.Pool
	httpClient  HTTPDoer
	listen      func(string, string) (net.Listener, error)
	now         func() time.Time

	mu       sync.Mutex
	sessions map[string]*blingOAuthSession
}

// NewBlingOAuthService creates a standalone OAuth service. When sharing the
// vault with BlingCredentialService, use the same BlingCredentialState for
// both services via their WithState constructors.
func NewBlingOAuthService(pool *pgxpool.Pool, store security.SecretStore) *BlingOAuthService {
	return NewBlingOAuthServiceWithState(pool, NewBlingCredentialState(store))
}

func NewBlingOAuthServiceWithState(pool *pgxpool.Pool, credentials *BlingCredentialState) *BlingOAuthService {
	return &BlingOAuthService{
		repo:        newPostgresBlingOAuthRepository(pool),
		credentials: credentials,
		pool:        pool,
		httpClient:  withBlingRequestPacing(&http.Client{Timeout: 30 * time.Second}),
		listen:      net.Listen,
		now:         time.Now,
		sessions:    make(map[string]*blingOAuthSession),
	}
}

func newBlingOAuthService(repo blingOAuthRepository, store security.SecretStore, httpClient HTTPDoer) *BlingOAuthService {
	return newBlingOAuthServiceWithState(repo, NewBlingCredentialState(store), httpClient)
}

func newBlingOAuthServiceWithState(repo blingOAuthRepository, credentials *BlingCredentialState, httpClient HTTPDoer) *BlingOAuthService {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	httpClient = withBlingRequestPacing(httpClient)
	return &BlingOAuthService{repo: repo, credentials: credentials, httpClient: httpClient, listen: net.Listen, now: time.Now, sessions: make(map[string]*blingOAuthSession)}
}

func (s *BlingOAuthService) Start(ctx context.Context) (BlingOAuthStartResult, error) {
	if s == nil || s.repo == nil || s.credentials == nil || s.credentials.store == nil {
		return BlingOAuthStartResult{}, ErrBlingOAuthConfiguration
	}
	s.credentials.mu.Lock()
	defer s.credentials.mu.Unlock()
	connection, err := s.repo.Connection(ctx)
	if err != nil {
		return BlingOAuthStartResult{}, ErrBlingOAuthConfiguration
	}
	clientID, redirectURI, err := connectionOAuthConfig(connection)
	if err != nil {
		return BlingOAuthStartResult{}, err
	}
	if _, err := loadBlingSecret(ctx, s.credentials.store); err != nil {
		return BlingOAuthStartResult{}, err
	}
	callback, err := resolveBlingOAuthCallback(redirectURI)
	if err != nil {
		return BlingOAuthStartResult{}, err
	}
	state, err := randomHex(32)
	if err != nil {
		return BlingOAuthStartResult{}, fmt.Errorf("%w: state", ErrBlingOAuthConfiguration)
	}
	sessionID, err := randomHex(16)
	if err != nil {
		return BlingOAuthStartResult{}, fmt.Errorf("%w: session", ErrBlingOAuthConfiguration)
	}
	listener, err := s.listen("tcp", net.JoinHostPort("127.0.0.1", callback.Port()))
	if err != nil {
		return BlingOAuthStartResult{}, fmt.Errorf("%w: callback port unavailable", ErrBlingOAuthConfiguration)
	}
	if err := s.repo.MarkAuthorizing(ctx); err != nil {
		_ = listener.Close()
		return BlingOAuthStartResult{}, fmt.Errorf("%w: state could not be persisted", ErrBlingOAuthConfiguration)
	}
	authorizationURL, err := buildBlingAuthorizeURL(clientID, redirectURI, state)
	if err != nil {
		_ = listener.Close()
		return BlingOAuthStartResult{}, err
	}
	session := &blingOAuthSession{
		id: sessionID, state: state, path: callback.Path, listener: listener,
		expiresAt: s.now().Add(blingOAuthSessionTTL), status: blingOAuthStatusAuthorizing,
	}
	s.mu.Lock()
	s.sessions[sessionID] = session
	s.mu.Unlock()
	go s.runSession(session, clientID, redirectURI)
	return BlingOAuthStartResult{SessionID: sessionID, AuthorizationURL: authorizationURL, Status: blingOAuthStatusAuthorizing}, nil
}

func (s *BlingOAuthService) Status(_ context.Context, sessionID string) (BlingOAuthStatusResult, error) {
	if s == nil || strings.TrimSpace(sessionID) == "" {
		return BlingOAuthStatusResult{}, ErrBlingOAuthSession
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[sessionID]
	if !ok {
		return BlingOAuthStatusResult{}, ErrBlingOAuthSession
	}
	if session.status == blingOAuthStatusAuthorizing && s.now().After(session.expiresAt) {
		session.status = blingOAuthStatusCancelled
		session.errorCode = "BLING_OAUTH_EXPIRED"
		session.message = "A autorização expirou. Inicie a conexão novamente."
	}
	return BlingOAuthStatusResult{SessionID: session.id, Status: session.status, ErrorCode: session.errorCode, Message: session.message}, nil
}

func (s *BlingOAuthService) Test(ctx context.Context) (BlingOAuthTestResult, error) {
	if s == nil || s.repo == nil || s.credentials == nil || s.credentials.store == nil {
		return BlingOAuthTestResult{}, ErrBlingOAuthConfiguration
	}
	s.credentials.mu.Lock()
	defer s.credentials.mu.Unlock()
	return s.testLocked(ctx)
}

func (s *BlingOAuthService) testLocked(ctx context.Context) (BlingOAuthTestResult, error) {
	bundle, err := s.ensureAccessTokenLocked(ctx)
	if err != nil {
		return BlingOAuthTestResult{}, err
	}
	client, err := NewBlingAPIClient(s.httpClient, "", bundle.AccessToken)
	if err != nil {
		return BlingOAuthTestResult{}, err
	}
	probe, err := client.TestConnection(ctx)
	if err != nil {
		_ = s.repo.RecordTestFailure(ctx, oauthErrorCode(err))
		return BlingOAuthTestResult{}, err
	}
	if err := s.repo.RecordTestSuccess(ctx); err != nil {
		return BlingOAuthTestResult{}, ErrBlingOAuthStorage
	}
	return BlingOAuthTestResult{Status: "SUCCESS", PageRecordCount: probe.PageRecordCount}, nil
}

// ensureAccessTokenLocked loads or refreshes credentials without probing a
// financial endpoint. The caller holds credentials.mu while using the result.
func (s *BlingOAuthService) ensureAccessTokenLocked(ctx context.Context) (blingSecretBundle, error) {
	connection, err := s.repo.Connection(ctx)
	if err != nil {
		return blingSecretBundle{}, ErrBlingOAuthConfiguration
	}
	clientID, _, err := connectionOAuthConfig(connection)
	if err != nil {
		return blingSecretBundle{}, err
	}
	bundle, err := loadBlingSecret(ctx, s.credentials.store)
	if err != nil {
		return blingSecretBundle{}, err
	}
	if bundle.AccessToken == "" {
		return blingSecretBundle{}, ErrBlingOAuthNotConnected
	}
	if bundle.AccessTokenExpiresUnix > 0 && bundle.AccessTokenExpiresUnix <= s.now().Add(time.Minute).Unix() {
		if bundle.RefreshToken == "" || (bundle.RefreshTokenExpiresUnix > 0 && bundle.RefreshTokenExpiresUnix <= s.now().Unix()) {
			return blingSecretBundle{}, ErrBlingOAuthNotConnected
		}
		oauthClient, clientErr := NewBlingOAuthClient(s.httpClient, "")
		if clientErr != nil {
			_ = s.repo.RecordTestFailure(ctx, "BLING_OAUTH_CLIENT_INVALID")
			return blingSecretBundle{}, clientErr
		}
		refreshed, refreshErr := oauthClient.RefreshAccessToken(ctx, clientID, bundle.ClientSecret, bundle.RefreshToken)
		if refreshErr != nil {
			_ = s.repo.RecordTestFailure(ctx, "BLING_REFRESH_FAILED")
			return blingSecretBundle{}, refreshErr
		}
		bundle = updateBundleWithToken(bundle, refreshed, s.now())
		encoded, encodeErr := json.Marshal(bundle)
		if encodeErr != nil || s.credentials.store.Put(ctx, BlingCredentialSecretRef, encoded) != nil {
			_ = s.repo.RecordTestFailure(ctx, "BLING_TOKEN_STORE_FAILED")
			return blingSecretBundle{}, ErrBlingOAuthStorage
		}
		if err := s.repo.CompleteOAuth(ctx, splitScopes(bundle.Scope), tokenExpiry(s.now(), refreshed.ExpiresIn), refreshExpiry(s.now(), bundle.RefreshToken)); err != nil {
			_ = s.repo.RecordTestFailure(ctx, "BLING_TOKEN_METADATA_FAILED")
			return blingSecretBundle{}, ErrBlingOAuthStorage
		}
	}
	return bundle, nil
}

// refreshAccessTokenAfterUnauthorized refreshes only after a safe read has
// received 401. The stored bundle is rechecked under the credential lock so
// concurrent callers reuse a token already refreshed by another request.
func (s *BlingOAuthService) refreshAccessTokenAfterUnauthorized(ctx context.Context, rejectedAccessToken string) (string, error) {
	if s == nil || s.repo == nil || s.credentials == nil || s.credentials.store == nil {
		return "", ErrBlingOAuthConfiguration
	}
	s.credentials.mu.Lock()
	defer s.credentials.mu.Unlock()

	connection, err := s.repo.Connection(ctx)
	if err != nil {
		return "", ErrBlingOAuthConfiguration
	}
	clientID, _, err := connectionOAuthConfig(connection)
	if err != nil {
		return "", err
	}
	bundle, err := loadBlingSecret(ctx, s.credentials.store)
	if err != nil {
		return "", err
	}
	if bundle.AccessToken == "" || bundle.RefreshToken == "" ||
		(bundle.RefreshTokenExpiresUnix > 0 && bundle.RefreshTokenExpiresUnix <= s.now().Unix()) {
		return "", ErrBlingOAuthNotConnected
	}
	if bundle.AccessToken != rejectedAccessToken {
		return bundle.AccessToken, nil
	}
	oauthClient, err := NewBlingOAuthClient(s.httpClient, "")
	if err != nil {
		return "", err
	}
	refreshed, err := oauthClient.RefreshAccessToken(ctx, clientID, bundle.ClientSecret, bundle.RefreshToken)
	if err != nil {
		_ = s.repo.RecordTestFailure(ctx, "BLING_REFRESH_FAILED")
		return "", err
	}
	bundle = updateBundleWithToken(bundle, refreshed, s.now())
	encoded, err := json.Marshal(bundle)
	if err != nil || s.credentials.store.Put(ctx, BlingCredentialSecretRef, encoded) != nil {
		_ = s.repo.RecordTestFailure(ctx, "BLING_TOKEN_STORE_FAILED")
		return "", ErrBlingOAuthStorage
	}
	if err := s.repo.CompleteOAuth(ctx, splitScopes(bundle.Scope), tokenExpiry(s.now(), refreshed.ExpiresIn), refreshExpiry(s.now(), bundle.RefreshToken)); err != nil {
		_ = s.repo.RecordTestFailure(ctx, "BLING_TOKEN_METADATA_FAILED")
		return "", ErrBlingOAuthStorage
	}
	return bundle.AccessToken, nil
}

// Disconnect revokes the local authorization state without deleting imported
// financial data. The client secret remains protected so the user can
// reconnect later; access and refresh tokens are removed from the vault.
func (s *BlingOAuthService) Disconnect(ctx context.Context) error {
	if s == nil || s.repo == nil || s.credentials == nil || s.credentials.store == nil {
		return ErrBlingOAuthDisconnect
	}
	s.credentials.mu.Lock()
	defer s.credentials.mu.Unlock()
	previous, previousErr := s.credentials.store.Get(ctx, BlingCredentialSecretRef)
	if previousErr != nil && !errors.Is(previousErr, fs.ErrNotExist) {
		return ErrBlingOAuthDisconnect
	}
	if previousErr == nil && len(previous) > 0 {
		var bundle blingSecretBundle
		if err := json.Unmarshal(previous, &bundle); err != nil || strings.TrimSpace(bundle.ClientSecret) == "" {
			return ErrBlingOAuthDisconnect
		}
		bundle.AccessToken = ""
		bundle.RefreshToken = ""
		bundle.TokenType = ""
		bundle.Scope = ""
		bundle.AccessTokenExpiresUnix = 0
		bundle.RefreshTokenExpiresUnix = 0
		encoded, err := json.Marshal(bundle)
		if err != nil || s.credentials.store.Put(ctx, BlingCredentialSecretRef, encoded) != nil {
			return ErrBlingOAuthDisconnect
		}
	}
	if err := s.repo.MarkDisconnected(ctx); err != nil {
		if previousErr == nil && len(previous) > 0 {
			_ = s.credentials.store.Put(ctx, BlingCredentialSecretRef, previous)
		}
		return ErrBlingOAuthDisconnect
	}
	s.mu.Lock()
	for id, session := range s.sessions {
		if session.listener != nil {
			_ = session.listener.Close()
		}
		delete(s.sessions, id)
	}
	s.mu.Unlock()
	return nil
}

// Sync performs an explicit, read-only RAW synchronization using only the
// Bling financial resources that support the selected date filter. Due dates
// apply to both resources, received dates to receivables, and payment dates to
// payables. Status-only requests retain the existing behavior and read both.
// This method never invents a financial window and never normalizes records.
func (s *BlingOAuthService) Sync(ctx context.Context, filter ReceivablesFilter) (BlingRawSyncResult, error) {
	return s.sync(ctx, filter, nil, false, nil, false, true)
}

func (s *BlingOAuthService) sync(ctx context.Context, filter ReceivablesFilter, correlationID *uuid.UUID, includeCashMovements bool, cashMovementFilter *CashMovementsFilter, includePaymentMethods, includePayables bool) (BlingRawSyncResult, error) {
	if includeCashMovements && correlationID == nil {
		return BlingRawSyncResult{}, errors.New("daily cash movement sync requires a stable correlation ID")
	}
	if includeCashMovements && cashMovementFilter == nil {
		return BlingRawSyncResult{}, fmt.Errorf("%w: daily cash movement sync requires an explicit date range", ErrBlingAPIConfiguration)
	}
	if !includeCashMovements && cashMovementFilter != nil {
		return BlingRawSyncResult{}, fmt.Errorf("%w: cash movement date range is only valid for a cash movement sync", ErrBlingAPIConfiguration)
	}
	if includePaymentMethods && correlationID == nil {
		return BlingRawSyncResult{}, errors.New("daily payment method sync requires a stable correlation ID")
	}
	dateMode, err := financialDateFilterMode(filter)
	if err != nil {
		return BlingRawSyncResult{}, err
	}
	if s == nil || s.pool == nil {
		return BlingRawSyncResult{}, ErrBlingAPISyncDatabaseUnavailable
	}
	var bundle blingSecretBundle
	err = func() error {
		if s.repo == nil || s.credentials == nil || s.credentials.store == nil {
			return ErrBlingOAuthConfiguration
		}
		s.credentials.mu.Lock()
		defer s.credentials.mu.Unlock()
		var err error
		bundle, err = s.ensureAccessTokenLocked(ctx)
		return err
	}()
	if err != nil {
		return BlingRawSyncResult{}, err
	}
	client, err := NewBlingAPIClient(s.httpClient, "", bundle.AccessToken)
	if err != nil {
		return BlingRawSyncResult{}, err
	}
	client.SetUnauthorizedTokenRefresh(s.refreshAccessTokenAfterUnauthorized)
	notApplicable := APISyncResult{Status: "NOT_APPLICABLE"}
	result := BlingRawSyncResult{Receivables: notApplicable, Payables: notApplicable, CashMovements: notApplicable, PaymentMethods: notApplicable, FinancialAccounts: notApplicable}
	var cashSync, reconciledCashSync, receivablesSync, payablesSync, paymentMethodsSync, financialAccountsSync func() (APISyncResult, error)
	// Publish realized cash movements first. The cash-flow view can then use
	// confirmed receipts/payments even when detail hydration for a large payable
	// snapshot takes longer; each resource still commits independently.
	if includeCashMovements {
		cashMovements := newCashMovementsAPISyncService(s.pool, client, *cashMovementFilter)
		cashSync = func() (APISyncResult, error) {
			return cashMovements.SyncWithCorrelationID(ctx, ReceivablesFilter{}, pgUUID(*correlationID))
		}
		reconciledCashMovements := newReconciledCashMovementsAPISyncService(s.pool, client, *cashMovementFilter)
		reconciledCashSync = func() (APISyncResult, error) {
			return reconciledCashMovements.SyncWithCorrelationID(ctx, pgUUID(*correlationID))
		}
	}
	if dateMode != blingDateFilterPayment {
		receivables := NewReceivablesAPISyncService(s.pool, client)
		receivablesSync = func() (APISyncResult, error) {
			if correlationID == nil {
				return receivables.Sync(ctx, filter)
			}
			return receivables.SyncWithCorrelationID(ctx, filter, pgUUID(*correlationID))
		}
	}
	if includePaymentMethods {
		paymentMethods := NewPaymentMethodsAPISyncService(s.pool, client)
		paymentMethodsSync = func() (APISyncResult, error) {
			return paymentMethods.SyncWithCorrelationID(ctx, ReceivablesFilter{}, pgUUID(*correlationID))
		}
	}
	if includePaymentMethods {
		financialAccounts := NewFinancialAccountsAPISyncService(s.pool, client)
		financialAccountsSync = func() (APISyncResult, error) {
			return financialAccounts.SyncWithCorrelationID(ctx, ReceivablesFilter{}, pgUUID(*correlationID))
		}
	}
	if includePayables && dateMode != blingDateFilterReceived {
		payables := NewPayablesAPISyncService(s.pool, client)
		payablesSync = func() (APISyncResult, error) {
			if correlationID == nil {
				return payables.Sync(ctx, filter)
			}
			return payables.SyncWithCorrelationID(ctx, filter, pgUUID(*correlationID))
		}
	}
	steps := buildBlingSyncSteps(&result, dateMode, includeCashMovements, includePaymentMethods, includePaymentMethods, includePayables, cashSync, reconciledCashSync, receivablesSync, payablesSync, paymentMethodsSync, financialAccountsSync)
	if correlationID != nil {
		connection, lookupErr := database.New(s.pool).GetIntegrationConnectionByProvider(ctx, string(domain.OriginBling))
		if lookupErr != nil {
			return finishBlingRawSyncResult(result, []error{fmt.Errorf("load Bling connection before resuming snapshots: %w", lookupErr)})
		}
		skipPublishedBlingSyncSteps(ctx, s.pool, connection.ID, correlationID, steps)
	}
	return finishBlingRawSyncResult(result, runIndependentBlingSyncSteps(steps...))
}

func (s *BlingOAuthService) runSession(session *blingOAuthSession, clientID, redirectURI string) {
	ctx, cancel := context.WithTimeout(context.Background(), blingOAuthSessionTTL)
	defer cancel()
	code, err := s.awaitCallback(ctx, session)
	if s.credentials == nil || s.credentials.store == nil {
		return
	}
	s.credentials.mu.Lock()
	defer s.credentials.mu.Unlock()
	if !s.isCurrentSession(session) {
		return
	}
	if err != nil {
		s.failSession(session, oauthErrorCode(err), oauthErrorMessage(err))
		_ = s.repo.MarkOAuthError(ctx, oauthErrorCode(err))
		return
	}
	bundle, err := loadBlingSecret(ctx, s.credentials.store)
	if err != nil {
		s.failSession(session, "BLING_SECRET_REQUIRED", "Configure o Client Secret antes de conectar.")
		_ = s.repo.MarkOAuthError(ctx, "BLING_SECRET_REQUIRED")
		return
	}
	oauthClient, err := NewBlingOAuthClient(s.httpClient, "")
	if err != nil {
		s.failSession(session, "BLING_OAUTH_CLIENT_INVALID", "A configuração do cliente OAuth do Bling é inválida.")
		_ = s.repo.MarkOAuthError(ctx, "BLING_OAUTH_CLIENT_INVALID")
		return
	}
	token, err := oauthClient.ExchangeAuthorizationCode(ctx, clientID, bundle.ClientSecret, redirectURI, code)
	if err != nil {
		s.failSession(session, oauthErrorCode(err), oauthErrorMessage(err))
		_ = s.repo.MarkOAuthError(ctx, oauthErrorCode(err))
		return
	}
	apiClient, err := NewBlingAPIClient(s.httpClient, "", token.AccessToken)
	if err != nil {
		s.failSession(session, "BLING_TEST_FAILED", "A conexão foi autorizada, mas não pôde ser validada.")
		_ = s.repo.MarkOAuthError(ctx, "BLING_TEST_FAILED")
		return
	}
	if _, err := apiClient.TestConnection(ctx); err != nil {
		s.failSession(session, oauthErrorCode(err), "A autorização foi recebida, mas o teste do Bling falhou.")
		_ = s.repo.MarkOAuthError(ctx, oauthErrorCode(err))
		return
	}
	previous, previousErr := s.credentials.store.Get(ctx, BlingCredentialSecretRef)
	updated := updateBundleWithToken(bundle, token, s.now())
	encoded, err := json.Marshal(updated)
	if err != nil || s.credentials.store.Put(ctx, BlingCredentialSecretRef, encoded) != nil {
		s.failSession(session, "BLING_TOKEN_STORE_FAILED", "A autorização foi concluída, mas o token não pôde ser protegido.")
		_ = s.repo.MarkOAuthError(ctx, "BLING_TOKEN_STORE_FAILED")
		return
	}
	if err := s.repo.CompleteOAuth(ctx, splitScopes(updated.Scope), tokenExpiry(s.now(), token.ExpiresIn), refreshExpiry(s.now(), updated.RefreshToken)); err != nil {
		restoreSecret(ctx, s.credentials.store, previous, previousErr)
		s.failSession(session, "BLING_OAUTH_PERSIST_FAILED", "A autorização não pôde ser registrada no banco local.")
		_ = s.repo.MarkOAuthError(ctx, "BLING_OAUTH_PERSIST_FAILED")
		return
	}
	s.completeSession(session)
}

func (s *BlingOAuthService) awaitCallback(ctx context.Context, session *blingOAuthSession) (string, error) {
	callback := make(chan struct {
		code string
		err  error
	}, 1)
	sendCallback := func(result struct {
		code string
		err  error
	}) {
		select {
		case callback <- result:
		default:
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc(session.path, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != session.path {
			http.Error(w, "callback inválido", http.StatusBadRequest)
			return
		}
		query := r.URL.Query()
		if query.Get("state") != session.state {
			http.Error(w, "estado inválido", http.StatusBadRequest)
			return
		}
		code := query.Get("code")
		if len(code) > blingOAuthCodeMaxBytes {
			http.Error(w, "código OAuth inválido", http.StatusBadRequest)
			return
		}
		if query.Get("error") != "" || strings.TrimSpace(code) == "" {
			sendCallback(struct {
				code string
				err  error
			}{err: ErrBlingOAuthRejected})
			writeBlingOAuthCallbackPage(w, "A autorização foi recusada. Você pode voltar ao Majucau.")
			return
		}
		sendCallback(struct {
			code string
			err  error
		}{code: code})
		writeBlingOAuthCallbackPage(w, "Autorização recebida. Você pode voltar ao Majucau.")
	})
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second, MaxHeaderBytes: 16 * 1024}
	go func() { _ = server.Serve(session.listener) }()
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
		_ = session.listener.Close()
	}()
	select {
	case result := <-callback:
		return result.code, result.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func writeBlingOAuthCallbackPage(w http.ResponseWriter, message string) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; base-uri 'none'; frame-ancestors 'none'")
	nonce, err := randomHex(16)
	if err != nil {
		http.Error(w, "Não foi possível concluir a autorização. Volte ao Majucau.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'nonce-"+nonce+"'; base-uri 'none'; frame-ancestors 'none'")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = fmt.Fprintf(w, "<!doctype html><html lang=\"pt-BR\"><meta charset=\"utf-8\"><meta name=\"referrer\" content=\"no-referrer\"><title>Majucau</title><body><main><p>%s</p></main><script nonce=\"%s\">history.replaceState(null,\"\",location.pathname)</script></body></html>", html.EscapeString(message), nonce)
}

func (s *BlingOAuthService) failSession(session *blingOAuthSession, code, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session.status = blingOAuthStatusError
	session.errorCode = code
	session.message = message
}

func (s *BlingOAuthService) completeSession(session *blingOAuthSession) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session.status = blingOAuthStatusConnected
	session.errorCode = ""
	session.message = "Bling autorizado e testado com sucesso."
}

func (s *BlingOAuthService) isCurrentSession(session *blingOAuthSession) bool {
	if s == nil || session == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.sessions[session.id]
	return ok && current == session
}

func connectionOAuthConfig(connection database.IntegrationConnection) (string, string, error) {
	if connection.ClientID == nil || strings.TrimSpace(*connection.ClientID) == "" || connection.RedirectUri == nil || strings.TrimSpace(*connection.RedirectUri) == "" {
		return "", "", ErrBlingOAuthConfiguration
	}
	return strings.TrimSpace(*connection.ClientID), strings.TrimSpace(*connection.RedirectUri), nil
}

func validateBlingLoopbackRedirect(raw string) (*url.URL, error) {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "http" || parsed.Hostname() != "127.0.0.1" || parsed.Port() == "" || parsed.Path == "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, fmt.Errorf("%w: redirect must be registered as http://127.0.0.1:port/path", ErrBlingOAuthConfiguration)
	}
	port, err := strconv.Atoi(parsed.Port())
	if err != nil || port < 1 || port > 65535 {
		return nil, fmt.Errorf("%w: callback port", ErrBlingOAuthConfiguration)
	}
	return parsed, nil
}

func resolveBlingOAuthCallback(registeredRedirectURI string) (*url.URL, error) {
	if callback, err := validateBlingLoopbackRedirect(registeredRedirectURI); err == nil {
		return callback, nil
	}
	if registeredRedirectURI == blingBridgeRedirectURI {
		callback, err := url.Parse(blingBridgeLocalCallback)
		if err == nil {
			return callback, nil
		}
	}
	return nil, fmt.Errorf("%w: unsupported registered redirect", ErrBlingOAuthConfiguration)
}

func buildBlingAuthorizeURL(clientID, redirectURI, state string) (string, error) {
	if strings.TrimSpace(clientID) == "" || strings.TrimSpace(state) == "" {
		return "", ErrBlingOAuthConfiguration
	}
	parsed, err := url.Parse(BlingAuthorizeURL)
	if err != nil {
		return "", ErrBlingOAuthConfiguration
	}
	query := parsed.Query()
	query.Set("response_type", "code")
	query.Set("client_id", clientID)
	query.Set("redirect_uri", redirectURI)
	query.Set("state", state)
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

func randomHex(size int) (string, error) {
	value := make([]byte, size)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return hex.EncodeToString(value), nil
}

func loadBlingSecret(ctx context.Context, store security.SecretStore) (blingSecretBundle, error) {
	if store == nil {
		return blingSecretBundle{}, ErrBlingCredentialVault
	}
	encoded, err := store.Get(ctx, BlingCredentialSecretRef)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return blingSecretBundle{}, ErrBlingCredentialMissing
		}
		return blingSecretBundle{}, ErrBlingCredentialVault
	}
	var bundle blingSecretBundle
	if err := json.Unmarshal(encoded, &bundle); err != nil || strings.TrimSpace(bundle.ClientSecret) == "" {
		return blingSecretBundle{}, ErrBlingCredentialMissing
	}
	return bundle, nil
}

func updateBundleWithToken(bundle blingSecretBundle, token BlingOAuthToken, now time.Time) blingSecretBundle {
	bundle.AccessToken = token.AccessToken
	if token.RefreshToken != "" {
		bundle.RefreshToken = token.RefreshToken
	}
	if token.TokenType != "" {
		bundle.TokenType = token.TokenType
	}
	if token.Scope != "" {
		bundle.Scope = token.Scope
	}
	if token.ExpiresIn > 0 {
		bundle.AccessTokenExpiresUnix = now.Add(time.Duration(token.ExpiresIn) * time.Second).Unix()
	} else {
		bundle.AccessTokenExpiresUnix = 0
	}
	if token.RefreshToken != "" || bundle.RefreshToken != "" {
		bundle.RefreshTokenExpiresUnix = now.Add(blingRefreshTokenLifetime).Unix()
	}
	return bundle
}

func tokenExpiry(now time.Time, seconds int64) *time.Time {
	if seconds <= 0 {
		return nil
	}
	value := now.Add(time.Duration(seconds) * time.Second)
	return &value
}

func refreshExpiry(now time.Time, refreshToken string) *time.Time {
	if strings.TrimSpace(refreshToken) == "" {
		return nil
	}
	value := now.Add(blingRefreshTokenLifetime)
	return &value
}

func splitScopes(scope string) []string {
	if strings.TrimSpace(scope) == "" {
		return []string{}
	}
	return strings.Fields(scope)
}

func oauthErrorCode(err error) string {
	switch {
	case errors.Is(err, ErrBlingOAuthCallback):
		return "BLING_OAUTH_CALLBACK_INVALID"
	case errors.Is(err, ErrBlingOAuthRejected):
		return "BLING_OAUTH_REJECTED"
	case errors.Is(err, ErrBlingAPIScopeInsufficient):
		return "BLING_API_SCOPE_INSUFFICIENT"
	case errors.Is(err, ErrBlingAPIUnauthorized):
		return "BLING_UNAUTHORIZED"
	case errors.Is(err, ErrBlingAPIRateLimited):
		return "BLING_RATE_LIMITED"
	case errors.Is(err, ErrBlingAPIUnavailable):
		return "BLING_PROVIDER_UNAVAILABLE"
	case errors.Is(err, context.DeadlineExceeded):
		return "BLING_OAUTH_EXPIRED"
	case errors.Is(err, ErrBlingOAuthNotConnected):
		return "BLING_NOT_CONNECTED"
	default:
		return "BLING_OAUTH_FAILED"
	}
}

func oauthErrorMessage(err error) string {
	switch oauthErrorCode(err) {
	case "BLING_OAUTH_CALLBACK_INVALID":
		return "O retorno do Bling não passou na validação de segurança."
	case "BLING_OAUTH_REJECTED":
		return "A autorização foi recusada ou cancelada no Bling."
	case "BLING_API_SCOPE_INSUFFICIENT":
		return "O aplicativo Bling não tem permissão para consultar este recurso. Ajuste a permissão e autorize a conexão novamente."
	case "BLING_UNAUTHORIZED":
		return "O Bling recusou a autorização. Confira o aplicativo e os escopos."
	case "BLING_RATE_LIMITED":
		return "O Bling limitou temporariamente as tentativas. Aguarde e tente novamente."
	case "BLING_PROVIDER_UNAVAILABLE":
		return "O Bling está indisponível no momento."
	case "BLING_OAUTH_EXPIRED":
		return "A autorização expirou. Inicie a conexão novamente."
	default:
		return "Não foi possível concluir a autorização do Bling."
	}
}
