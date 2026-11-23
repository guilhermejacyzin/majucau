-- Execute as the controlled database administrator after every migration.
-- The installer creates majucau_runtime as a non-owner LOGIN role with SCRAM.
-- The administrator context is required to revoke PUBLIC access from routines
-- owned by installed extensions such as pgcrypto; this script changes ACLs only.

REVOKE ALL ON SCHEMA public FROM PUBLIC;
GRANT USAGE ON SCHEMA public TO majucau_runtime;

REVOKE ALL ON ALL TABLES IN SCHEMA public FROM PUBLIC;
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM majucau_runtime;

-- The worker reads integration/dashboard data and the sanitized DRE memory.
-- New modules must add only the exact relations they use instead of inheriting
-- access to every financial and identity table. DRE source ingestion remains
-- read-only until a separately reviewed writer and its grants are implemented.
GRANT SELECT ON TABLE
  integration_connections,
  integration_status,
  integration_sync_batches,
  bling_sync_page_checkpoints,
  google_drive_sync_page_checkpoints,
  google_drive_sync_folders,
  google_drive_file_versions,
  google_drive_files,
  google_drive_source_validation_runs,
  sync_cursors,
  raw_records,
  bling_cash_movements,
  bling_cash_movement_reconciled_snapshot_rows,
  bling_cash_balance_checkpoints,
  bling_payment_method_terms,
  bling_financial_account_identities,
  receivable_sync_snapshot_rows,
  payable_sync_snapshot_rows,
  receipts,
  receivables,
  payables,
  payments,
  contacts,
  statement_snapshots,
  statement_lines,
  dre_calculation_steps,
  dre_calculation_operands
TO majucau_runtime;
-- DRE source detail is limited to the columns returned by the sanitized
-- calculation-memory query. The runtime must not read raw payload references
-- or unrelated source attributes merely to render line contributions.
GRANT SELECT (id, statement_line_id, source_row_id, inventory_event_id,
  sale_cost_id, adjustment_id, category_id, source_amount, contribution_amount,
  included, inclusion_rule, exclusion_reason)
  ON TABLE dre_line_sources TO majucau_runtime;
GRANT SELECT (id, source_table, source_record_id, source_item_key,
  source_document_ref, competence_date, category_id, source_status, original_amount)
  ON TABLE dre_source_rows TO majucau_runtime;
GRANT SELECT (id, event_id, event_date, value_effect)
  ON TABLE dre_inventory_events TO majucau_runtime;
GRANT SELECT (id, order_id, item_id, event_date, cmv)
  ON TABLE dre_sale_costs TO majucau_runtime;
GRANT SELECT (id, reason_code, evidence_ref, approved_at, amount_signed)
  ON TABLE dre_adjustments TO majucau_runtime;
GRANT SELECT (id, rule_code, version, status)
  ON TABLE financial_rule_versions TO majucau_runtime;
-- The DRE memory reader needs only the execution identity, rule reference,
-- competence status, completion timestamp, and immutable input hash.
GRANT SELECT (id, calculation_type, rule_version_id, finished_at, status, input_hash)
  ON TABLE calculation_runs TO majucau_runtime;

-- Writes are restricted to the configuration, sync ledger, RAW ingestion,
-- cursors, normalized financial facts, and bounded snapshot/checkpoint rows.
-- The worker cannot delete published Drive inventory or mutate other domain tables.
GRANT INSERT, UPDATE ON TABLE
  integration_connections,
  integration_sync_batches,
  google_drive_source_validation_runs,
  sync_cursors,
  receipts,
  receivables,
  payables,
  bling_cash_movements,
  bling_payment_method_terms,
  bling_financial_account_identities
TO majucau_runtime;
GRANT INSERT ON TABLE calculation_runs TO majucau_runtime;
GRANT INSERT ON TABLE statement_snapshots, statement_lines,
  dre_calculation_steps, dre_calculation_operands TO majucau_runtime;
GRANT INSERT ON TABLE
  raw_records,
  bling_sync_page_checkpoints,
  bling_cash_movement_reconciled_snapshot_rows,
  receivable_sync_snapshot_rows,
  payable_sync_snapshot_rows,
  receivable_sources,
  payable_sources
TO majucau_runtime;
-- ON CONFLICT DO NOTHING checks the unique lineage key. The worker may read
-- only those identifiers; rule_version_id and created_at remain unavailable.
REVOKE SELECT (payable_id, raw_record_id, rule_version_id, created_at)
  ON TABLE payable_sources FROM PUBLIC, majucau_runtime;
GRANT SELECT (payable_id, raw_record_id)
  ON TABLE payable_sources TO majucau_runtime;
REVOKE SELECT (receivable_id, raw_record_id, rule_version_id, created_at)
  ON TABLE receivable_sources FROM PUBLIC, majucau_runtime;
GRANT SELECT (receivable_id, raw_record_id)
  ON TABLE receivable_sources TO majucau_runtime;
GRANT DELETE ON TABLE bling_sync_page_checkpoints TO majucau_runtime;
GRANT INSERT, DELETE ON TABLE google_drive_sync_page_checkpoints TO majucau_runtime;
GRANT INSERT, UPDATE, DELETE ON TABLE google_drive_sync_folders TO majucau_runtime;
GRANT INSERT ON TABLE google_drive_file_versions TO majucau_runtime;
GRANT INSERT, UPDATE ON TABLE google_drive_files TO majucau_runtime;

-- RAW and audit are append-only for the runtime account. The sync version
-- rollover is restricted to the SECURITY DEFINER function below.
REVOKE ALL ON TABLE audit_events FROM PUBLIC, majucau_runtime;

-- User-defined routines default to PUBLIC EXECUTE in PostgreSQL. Close that
-- path for functions and procedures, then grant only the RAW version-retirement
-- function and the sanitized Drive-credential audit writer to the worker.
REVOKE ALL ON ALL ROUTINES IN SCHEMA public FROM PUBLIC, majucau_runtime;
GRANT EXECUTE ON FUNCTION retire_current_raw_record(uuid) TO majucau_runtime;
GRANT EXECUTE ON FUNCTION audit_google_drive_credential_configured(text, uuid, boolean) TO majucau_runtime;
GRANT EXECUTE ON FUNCTION upsert_bling_supplier_contact(uuid, text, text, uuid) TO majucau_runtime;
GRANT EXECUTE ON FUNCTION upsert_bling_customer_contact(uuid, text, text, uuid) TO majucau_runtime;
GRANT EXECUTE ON FUNCTION finish_dre_calculation(uuid, text) TO majucau_runtime;

-- The schema uses UUID defaults and does not need runtime sequence access.
REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM PUBLIC;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM majucau_runtime;
