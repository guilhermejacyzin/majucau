package bling

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"majucau.local/financial-intelligence/internal/scheduler"
)

const (
	dailyBlingLockClass          int32 = 0x4D414A55
	dailyBlingLockKey            int32 = 0x424C494E
	approvedCashHistoryStartDate       = "2026-01-01"
)

var (
	ErrBlingDailyScheduleInvalid = errors.New("daily Bling schedule time is invalid")
	ErrBlingDailySyncLock        = errors.New("daily Bling sync lock is unavailable")
	ErrBlingDailySyncLockRelease = errors.New("daily Bling sync lock could not be released")
)

// SyncDaily runs a full Bling refresh for the scheduled São Paulo business
// date. A PostgreSQL session lock prevents parallel worker instances from
// processing the same daily load, and the batch correlation ID lets a restart
// skip a load whose receivables, payables, cash movements, normalized
// payment-method settings, and financial-account list all finished successfully.
func (s *BlingOAuthService) SyncDaily(ctx context.Context, scheduledAt time.Time) (result BlingRawSyncResult, skipped bool, returnErr error) {
	correlationID, err := dailyBlingCorrelationID(scheduledAt)
	if err != nil {
		return BlingRawSyncResult{}, false, err
	}
	cashMovementFilter, err := dailyCashMovementHistoryFilter(scheduledAt)
	if err != nil {
		return BlingRawSyncResult{}, false, err
	}
	if s == nil || s.pool == nil {
		return BlingRawSyncResult{}, false, ErrBlingAPISyncDatabaseUnavailable
	}
	connection, err := s.pool.Acquire(ctx)
	if err != nil {
		return BlingRawSyncResult{}, false, fmt.Errorf("acquire daily Bling sync lock connection: %w", err)
	}
	if _, err := connection.Exec(ctx, `SELECT pg_advisory_lock($1, $2)`, dailyBlingLockClass, dailyBlingLockKey); err != nil {
		closeHijackedConnection(connection)
		return BlingRawSyncResult{}, false, errors.Join(ErrBlingDailySyncLock, err)
	}
	defer func() {
		if err := releaseDailyBlingLock(connection); err != nil {
			returnErr = errors.Join(returnErr, err)
		}
	}()

	correlation := pgUUID(correlationID)
	completed, err := dailyBlingSyncCompleted(ctx, connection, correlation)
	if err != nil {
		return BlingRawSyncResult{}, false, fmt.Errorf("check daily Bling sync completion: %w", err)
	}
	if completed {
		return BlingRawSyncResult{Status: "SUCCESS"}, true, nil
	}
	result, err = s.sync(ctx, ReceivablesFilter{}, &correlationID, true, &cashMovementFilter, true, true)
	return result, false, err
}

// SyncNow runs the same complete, read-only set of Bling resources as the
// daily job. Every explicit refresh gets a new correlation ID so previously
// published resources are fetched again; this is required when the source
// normalizer or local rules have changed since the last successful batch.
// Resource publication remains atomic and serialized with the scheduled load.
func (s *BlingOAuthService) SyncNow(ctx context.Context) (result BlingRawSyncResult, returnErr error) {
	return s.syncNow(ctx, true, true)
}

// SyncReceivablesNow refreshes the sources displayed on T03 without waiting
// for unrelated cash-movement or payable snapshots. T03 is sourced from
// receivables plus the payment-method and financial-account dictionaries used
// to identify the rows in that report.
func (s *BlingOAuthService) SyncReceivablesNow(ctx context.Context) (result BlingRawSyncResult, returnErr error) {
	return s.syncNow(ctx, false, false)
}

func (s *BlingOAuthService) syncNow(ctx context.Context, includePayables, includeCashMovements bool) (result BlingRawSyncResult, returnErr error) {
	if s == nil || s.pool == nil {
		return BlingRawSyncResult{}, ErrBlingAPISyncDatabaseUnavailable
	}
	var cashMovementFilter *CashMovementsFilter
	if includeCashMovements {
		location, err := time.LoadLocation(scheduler.SaoPauloTimeZone)
		if err != nil {
			return BlingRawSyncResult{}, errors.Join(ErrBlingDailyScheduleInvalid, err)
		}
		now := time.Now().In(location)
		filter := CashMovementsFilter{DateFrom: approvedCashHistoryStartDate, DateTo: now.Format("2006-01-02"), Situation: "R"}
		if _, err := filter.normalized(); err != nil {
			return BlingRawSyncResult{}, errors.Join(ErrBlingDailyScheduleInvalid, err)
		}
		cashMovementFilter = &filter
	}
	connection, err := s.pool.Acquire(ctx)
	if err != nil {
		return BlingRawSyncResult{}, fmt.Errorf("acquire manual Bling sync lock connection: %w", err)
	}
	if _, err := connection.Exec(ctx, `SELECT pg_advisory_lock($1, $2)`, dailyBlingLockClass, dailyBlingLockKey); err != nil {
		closeHijackedConnection(connection)
		return BlingRawSyncResult{}, errors.Join(ErrBlingDailySyncLock, err)
	}
	defer func() {
		if err := releaseDailyBlingLock(connection); err != nil {
			returnErr = errors.Join(returnErr, err)
		}
	}()

	var integrationConnectionID pgtype.UUID
	if err := connection.QueryRow(ctx, `SELECT id FROM integration_connections WHERE provider = 'BLING'`).Scan(&integrationConnectionID); err != nil || !integrationConnectionID.Valid {
		return BlingRawSyncResult{}, errors.Join(ErrBlingAPISyncConnectionMissing, err)
	}
	correlationID, err := uuid.NewRandom()
	if err != nil {
		return BlingRawSyncResult{}, fmt.Errorf("create manual Bling sync correlation ID: %w", err)
	}
	result, returnErr = s.sync(ctx, ReceivablesFilter{}, &correlationID, includeCashMovements, cashMovementFilter, true, includePayables)
	return result, returnErr
}

func dailyCashMovementHistoryFilter(scheduledAt time.Time) (CashMovementsFilter, error) {
	if scheduledAt.IsZero() {
		return CashMovementsFilter{}, ErrBlingDailyScheduleInvalid
	}
	location, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return CashMovementsFilter{}, errors.Join(ErrBlingDailyScheduleInvalid, err)
	}
	dateTo := scheduledAt.In(location).Format("2006-01-02")
	// Bling defaults dataInicial to the first day of the current month. Keep an
	// explicit project history boundary so the API does not silently return only
	// the current month. The reconstructed bank balance stays PARTIAL until its
	// opening history is confirmed against the latest closing balance in Bling.
	// Match the approved Caixa e Bancos view, which uses registered movements.
	filter := CashMovementsFilter{DateFrom: approvedCashHistoryStartDate, DateTo: dateTo, Situation: "R"}
	if _, err := filter.normalized(); err != nil {
		return CashMovementsFilter{}, errors.Join(ErrBlingDailyScheduleInvalid, err)
	}
	return filter, nil
}

func dailyBlingSyncCompleted(ctx context.Context, connection *pgxpool.Conn, correlation pgtype.UUID) (bool, error) {
	var completed bool
	err := connection.QueryRow(ctx, `
		SELECT
			EXISTS (SELECT 1 FROM integration_sync_batches WHERE correlation_id = $1 AND resource = $2 AND status IN ('SUCCESS', 'PARTIAL') AND data_stage = 'NORMALIZED')
		AND EXISTS (SELECT 1 FROM integration_sync_batches WHERE correlation_id = $1 AND resource = $3 AND status IN ('SUCCESS', 'PARTIAL') AND data_stage = 'NORMALIZED')
		AND EXISTS (SELECT 1 FROM integration_sync_batches WHERE correlation_id = $1 AND resource = $4 AND status IN ('SUCCESS', 'PARTIAL') AND data_stage = 'NORMALIZED')
		AND EXISTS (SELECT 1 FROM integration_sync_batches WHERE correlation_id = $1 AND resource = $5 AND status = 'SUCCESS' AND data_stage = 'NORMALIZED')
		AND EXISTS (SELECT 1 FROM integration_sync_batches WHERE correlation_id = $1 AND resource = $6 AND status = 'SUCCESS' AND data_stage = 'NORMALIZED')
		AND EXISTS (SELECT 1 FROM integration_sync_batches WHERE correlation_id = $1 AND resource = $7 AND status = 'SUCCESS' AND data_stage = 'NORMALIZED')`,
		correlation, ReceivablesAPIResource, PayablesAPIResource, CashMovementsAPIResource, PaymentMethodsAPIResource, FinancialAccountsAPIResource, ReconciledCashMovementsAPIResource,
	).Scan(&completed)
	return completed, err
}

func dailyBlingCorrelationID(scheduledAt time.Time) (uuid.UUID, error) {
	if scheduledAt.IsZero() {
		return uuid.Nil, ErrBlingDailyScheduleInvalid
	}
	location, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return uuid.Nil, errors.Join(ErrBlingDailyScheduleInvalid, err)
	}
	local := scheduledAt.In(location)
	if local.Hour() != 9 || local.Minute() != 30 || local.Second() != 0 || local.Nanosecond() != 0 {
		return uuid.Nil, ErrBlingDailyScheduleInvalid
	}
	return scheduler.DailyRunCorrelationID(scheduler.BlingDailyRunScope, local), nil
}

func pgUUID(value uuid.UUID) pgtype.UUID {
	var bytes [16]byte
	copy(bytes[:], value[:])
	return pgtype.UUID{Bytes: bytes, Valid: true}
}

func releaseDailyBlingLock(connection *pgxpool.Conn) error {
	unlockCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var unlocked bool
	if err := connection.QueryRow(unlockCtx, `SELECT pg_advisory_unlock($1, $2)`, dailyBlingLockClass, dailyBlingLockKey).Scan(&unlocked); err != nil || !unlocked {
		closeErr := closeHijackedConnection(connection)
		if err == nil {
			err = errors.New("database did not confirm the daily sync lock release")
		}
		return errors.Join(ErrBlingDailySyncLockRelease, err, closeErr)
	}
	connection.Release()
	return nil
}

func closeHijackedConnection(connection *pgxpool.Conn) error {
	if connection == nil {
		return nil
	}
	databaseConnection := connection.Hijack()
	if databaseConnection == nil {
		return nil
	}
	closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return databaseConnection.Close(closeCtx)
}
