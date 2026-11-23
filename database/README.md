# Database foundation

This directory is the SQL-first persistence boundary for Majucau Financial Intelligence.

## Layout

- `migrations/*.up.sql`: ordered, forward-only schema changes. `000001_init.up.sql` creates the schema; `000002_streaming_batch_counts.up.sql` widens sync-batch counters to `bigint`; `000003_director_report_export_permission.up.sql` adds the approved report-export capability; `000004_v1_access_catalog_alignment.up.sql` aligns V1 roles; `000005_bling_page_checkpoints.up.sql` stages Bling pages until atomic publication; `000006_google_drive_file_inventory.up.sql` creates private Drive metadata snapshots; `000007_google_drive_connection.up.sql` registers the Drive connection; `000008_nuvem_pago_import_connection.up.sql` registers the import identity; `000009_google_drive_tree_checkpoints.up.sql` adds resumable checkpoints for descendants of the three authorized Drive roots; `000010_google_drive_folder_id_checks.up.sql` makes the folder-ID checks compatible with PostgreSQL 18 while preserving the 1–256 character allowlist; `000011_google_drive_credential_audit.up.sql` audits protected credential setup; `000012_google_drive_source_validation.up.sql` stores daily structural-validation counts for the two unapproved financial sources, without file names or contents; `000013_sync_batch_data_stage.up.sql` distinguishes RAW-only from normalized sync batches; `000014_bling_payable_snapshots.up.sql` publishes the normalized daily accounts-payable snapshot; `000015_bling_cash_movements.up.sql` stores normalized cash/bank movements; `000016_payables_signed_outflow.up.sql` records payable open balances as negative outflows; `000017_bling_cash_movement_source_status.up.sql` preserves optional status values without assigning financial meaning; `000018_bling_receivable_snapshots.up.sql` adds atomic receivable snapshots; `000019_bling_cashflow_source_ids.up.sql`, `000020_bling_payment_method_terms.up.sql`, and `000021_bling_financial_account_identities.up.sql` retain the inputs needed for the approved T02 source reports; `000022_raw_history_recurrence.up.sql` allows a historical RAW payload hash to recur as a new immutable version while retaining uniqueness for the current source row; `000023_bling_balance_checkpoints.up.sql` stores user-approved, date-bound Itaú reconciliation starting points; `000024_bling_reconciled_cash_movement_snapshots.up.sql` records the IDs returned by the official reconciled-movement filter per daily batch; and `000025_dre_calculation_lineage.up.sql` creates DRE line availability, source references, calculation steps/operands, and immutable lineage for source rows, inventory costs, and adjustments. Migrations 000025–000029 are recorded as applied to the isolated local development database. The runtime role can read calculation snapshots and persist calculation runs, statement lines, and arithmetic steps; it cannot yet write the source-row, inventory-cost, adjustment, or line-contribution records needed for a complete source-backed DRE. `ExecuteReference` persists the approved manual waterfall when supplied a validated input, but no importer calls it and no real September DRE execution exists. Actual source extraction/classification, CMV/CMP from the 09/01/2026 SKU-level anchor, and reconciliation to the September reference remain open. This permission summary describes the checked-in SQL scripts; it does not assert that a live database has been reconfigured. A real successful Bling reconciliation sync is still required to validate projected balances.
- `queries/`: SQL consumed by `sqlc` for health, integration status/revocation, RAW ingestion, idempotent receipt batches, and normalized Bling receivables.
- `privileges/runtime.sql`: least-privilege grants applied after migrations by the controlled database administrator.

RAW payload rows remain immutable and one current row is allowed per source identity. Repeated payload hashes are allowed as separate historical rows when a source changes and later returns to the same content; the hash is evidence, not a unique version identity. This keeps every import's batch lineage while preserving idempotent reuse of an already-current identical payload.
- `sqlc.yaml`: PostgreSQL + `pgx/v5` generation configuration.
- `gen/`: generated Go code (created by `sqlc generate`; do not edit manually).

## Invariants

- Money is `numeric(19,4)`; percentages are `numeric(20,8)`.
- External identity is `(connection_id, source_system, source_entity, source_id)`.
- RAW rows are append-only. In one transaction, call `retire_current_raw_record` for the old version, insert the new payload version, and commit the cursor only after the whole batch succeeds; rollback restores the previous current version.
- `payload_hash` identifies an exact canonical payload version. `raw_records` never stores client secrets, access tokens or refresh tokens.
- `integration_connections.secret_ref` is only an opaque reference to the worker vault. `DPAPI_CURRENT_USER` means the `NT SERVICE\MajucauWorker` identity: the UI sends credentials only through the authenticated Named Pipe and only the worker encrypts/decrypts them. Client secrets/tokens remain outside PostgreSQL.
- `integration_sync_logs` and `integration_status` are read views; `integration_sync_batches` and `integration_connections` are the sources of truth.
- `bling_cash_movements` stores dated cash/bank movements, not a verified current account balance. Movement totals must not be presented as the balance of Itaú, Mercado Pago, or another account; each balance needs its own approved source and reference date.
- `bling_cash_balance_checkpoints` stores the dated Itaú daily balance records currently approved in the local database (R$ 62.548,33 on 06/11/2026, sourced from the user's Bling screenshot). The card reads the latest record whose reference date is on or before the selected date. It must never reconstruct or replace that card value by summing movements, receipts, or payables. The weekly chart is a separate projection: its opening balance is the selected daily balance record and each projected close follows opening balance + liquid receivables − open payables.
- Current source limitation (verified against the official OpenAPI spec on 21/11/2026): `GET /caixas` returns movement fields but no daily closing-balance amount; `GET /caixas/{idCaixa}` has a field named `saldo`, whose documented meaning is an `S`/`N` flag for “ajuste de saldo após o lançamento,” not a monetary account balance. `GET /contas-contabeis` returns account identity/configuration. Therefore automatic daily balance refresh is not implemented until a documented balance source or approved report-import route is available. Do not label the 06/11 checkpoint as today's balance when no later daily record has been loaded.
- `bling_cash_movements.source_status` is source metadata. A blank or new Bling status is retained without implicitly treating it as reconciled; dashboard inclusion remains governed by the approved financial rule.
- `payables.open_balance` is a signed cash outflow and is stored as zero or a negative amount. The original invoice amount remains non-negative. This sign convention does not change bank/cash balance signs.
- Lineage uses typed tables with real foreign keys. `record_lineage` is a read-only convenience view and is not an integrity boundary. For idempotent Bling payable and receivable lineage writes, `majucau_runtime` can read only the matching fact ID and `raw_record_id` in the respective source table; PostgreSQL needs those unique-key columns for `ON CONFLICT DO NOTHING`. It cannot read `rule_version_id` or `created_at`.
- Production migrations are forward-only. There is intentionally no destructive `down` migration for the initial schema; a disposable development database may be dropped and recreated.
- Migrations run as a non-login schema owner. After migrations, the controlled database administrator runs `privileges/runtime.sql` and `privileges/verify_runtime.sql`; administrator access is needed to revoke default `PUBLIC` execution on routines owned by installed extensions such as pgcrypto. These scripts change permissions only, not financial data or object ownership. They grant the worker's exact permissions to the separately provisioned `majucau_runtime` SCRAM role. The role can read integration/dashboard data and the sanitized DRE snapshot/memory, and can persist integration data plus calculation runs, statement lines, and arithmetic steps. It cannot yet write DRE source rows, inventory events, sale costs, adjustments, or typed line contributions, so the checked-in permissions do not yet support a complete source-backed DRE run. It cannot delete published Drive inventory, mutate RAW/audit directly, write the access catalog, own database objects, or execute arbitrary public routines. It can execute the controlled RAW version-retirement function and validated supplier/customer-contact functions; redaction stays owner-only until it has an authenticated application path. This describes the scripts, not proof that a live database has been reconfigured.
- Apply the explicit privilege script after every migration. New modules must update `privileges/runtime.sql` and `privileges/verify_runtime.sql` with the exact relations and operations they need; no future table or function receives runtime access implicitly.

## Apply and validate

Run against a disposable PostgreSQL 14+ database first:

```text
for migration in migrations/*.up.sql; do
  psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f "$migration"
done
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f privileges/runtime.sql
sqlc generate
go test ./...
```

Then inspect:

```sql
SELECT current_database(), current_user, clock_timestamp(), NOT pg_is_in_recovery();
SELECT * FROM integration_status;
SELECT table_name FROM information_schema.tables WHERE table_schema = 'public' ORDER BY table_name;
SELECT table_name FROM information_schema.views WHERE table_schema = 'public' ORDER BY table_name;
```

The repository root owns the Go module, so this task does not change `go.mod`. The generated package is configured under `database/gen` and should only be created when the repository's `sqlc` toolchain is available.

## Required migration checks

1. Apply with `ON_ERROR_STOP=1` to an empty disposable database.
2. Apply the migration a second time only if the migration runner correctly records version state; the SQL itself is an initial migration and is not intended to be re-run directly.
3. Insert two identical RAW payloads and verify the unique identity/version constraint returns one row.
4. In one transaction retire the previous current row, insert a changed payload, and verify exactly one `is_current` row.
5. Attempt direct RAW `UPDATE`/`DELETE` and verify both fail.
6. As the schema owner in the disposable database, run `redact_raw_record` with an approved actor/reason and verify the tombstone metadata and `audit_events` row; confirm that `majucau_runtime` cannot execute it.
7. Verify a statement contribution cannot have both source FKs or neither source FK.
8. Verify `sqlc generate` produces no uncommitted diff after generation.
9. `SET ROLE majucau_runtime` and verify direct RAW/audit mutation fails and the sync retirement function works; redaction remains owner-only until an authenticated application flow exists.
10. Run `privileges/verify_runtime.sql` after `privileges/runtime.sql` to check the runtime role's exact read/write allowlist (including column-level grants), role attributes, object ownership, routine execution and append-only protections. CI performs this check against its disposable PostgreSQL service.

No real credentials or personal payloads belong in this directory or its fixtures.

## Memória de cálculo da DRE

Migration `000026_dre_run_finalization.up.sql` libera a finalização controlada de uma execução DRE já gravada. O adaptador `internal/drememory` grava atomicamente a execução, o snapshot, as linhas e os passos/operandos aritméticos, e lê a trilha por snapshot. Ele exige versão de regra aprovada e hash SHA-256 das entradas; valores indisponíveis permanecem `NULL` com motivo, nunca como zero. O worker chama a leitura da memória para T06. As migrations 000025–000029 constam como aplicadas no banco local isolado. Os scripts versionados agora incluem os campos mínimos de leitura de `calculation_runs`, mas a alteração dos arquivos não comprova que o ACL foi reaplicado no banco em execução. A auditoria local não encontrou snapshot DRE para setembro. O pipeline que extrai/classifica as fontes, monta custos CMV/CMP e chama `ExecuteReference` ainda precisa ser ligado e validado contra setembro. Portanto, não existe memória real para a T06 exibir; a integração das fontes, a gravação de uma execução real e o detalhe auditável continuam pendentes.
