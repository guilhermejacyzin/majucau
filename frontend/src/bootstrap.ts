export type WorkerHealthState = 'OK' | 'DEGRADED' | 'UNAVAILABLE'
export type IntegrationProvider = 'BLING' | 'NUVEMSHOP' | 'NUVEM_PAGO'
export type IntegrationState = 'NOT_CONFIGURED' | 'AUTHORIZING' | 'CONNECTED' | 'TOKEN_EXPIRING' | 'AUTH_ERROR' | 'SCHEMA_MISMATCH' | 'SYNCING' | 'STALE' | 'PARTIALLY_AVAILABLE' | 'UNAVAILABLE'

export type BootstrapIntegration = {
  provider: IntegrationProvider
  status: IntegrationState
  last_success_at?: string
  last_attempt_at?: string
  error_code?: string
}

export type BootstrapState = {
  app_version: string
  worker: { service: string; version: string; state: WorkerHealthState; checked_at: string; dependencies?: Array<{ name: string; state: WorkerHealthState; detail?: string }> }
  integrations: BootstrapIntegration[]
  error_code?: string
  message?: string
  checked_at: string
}

export type DashboardMetric = { value?: string; count?: number; state: 'CONFIRMED' | 'PROJECTED' | 'PARTIAL' | 'UNAVAILABLE'; source_system?: string }
export type DashboardReceivablesByMethod = { pix: DashboardMetric; boleto: DashboardMetric; card: DashboardMetric; bank_deposit: DashboardMetric; digital_wallet: DashboardMetric; unclassified: DashboardMetric }
export type DashboardReceivableRow = { customer?: string; origin: string; payment_method?: string; payment_group?: string; due_date?: string; gross_value?: string; net_value?: string; open_balance?: string; status: string }
export type DashboardCashMovementRow = { date: string; account?: string; origin?: string; value: string }
export type DashboardReceiptRow = { date: string; customer?: string; document?: string; method?: string; value: string }
export type DashboardPayableRow = { supplier?: string; document?: string; due_date: string; value: string; category?: string; status: string }
export type DashboardBankBalance = { account: string; value: string }
export type DashboardCashFlowDay = { date: string; inflows: DashboardMetric; outflows: DashboardMetric }
export type DashboardCashFlowPeriod = { from: string; through: string; inflows: DashboardMetric; outflows: DashboardMetric; opening_balance?: DashboardMetric; balance_adjustments?: DashboardMetric; closing_balance?: DashboardMetric }
export type DashboardMinimumBalance = { balance: DashboardMetric; date?: string; headroom: DashboardMetric }
export type DashboardCashFlow = { inflows_next_30_days: DashboardMetric; outflows_next_30_days: DashboardMetric; inflows_next_60_days: DashboardMetric; outflows_next_60_days: DashboardMetric; days?: DashboardCashFlowDay[]; periods?: DashboardCashFlowPeriod[]; critical_week?: DashboardCashFlowPeriod; minimum_balance_30_days?: DashboardMinimumBalance; minimum_balance_60_days?: DashboardMinimumBalance }
export type DashboardSnapshot = {
  as_of: string
  last_bling_sync_at?: string
  data_state: 'CONFIRMED' | 'PARTIAL' | 'UNAVAILABLE'
  receivables: DashboardMetric
  receivables_by_method?: DashboardReceivablesByMethod
  future_b2c: DashboardMetric
  receipts_month: DashboardMetric
  receivables_received?: DashboardMetric
  receivables_overdue: DashboardMetric
  receivables_due_next_90_days?: DashboardMetric
  receivables_due_next_30_days?: DashboardMetric
  payables: DashboardMetric
  payables_due_today: DashboardMetric
  payables_overdue: DashboardMetric
  payables_due_next_7_days: DashboardMetric
  payables_due_next_90_days?: DashboardMetric
  payables_due_next_30_days?: DashboardMetric
  cash_balance?: DashboardMetric
  cash_flow?: DashboardCashFlow
  bank_balances?: DashboardBankBalance[]
  payments_month: DashboardMetric
  capex_paid_month?: DashboardMetric
  capex_accumulated?: DashboardMetric
  receivable_rows?: DashboardReceivableRow[]
  receipt_rows?: DashboardReceiptRow[]
  cash_movement_rows?: DashboardCashMovementRow[]
  payable_rows?: DashboardPayableRow[]
  error_code?: string
  message?: string
}
export type DashboardSnapshotSource = () => Promise<unknown>
export type DashboardSnapshotAdapter = { getSnapshot: () => Promise<DashboardSnapshot> }

export type DREMemoryOperand = { code: string; amount?: string; available: boolean; unavailable_reason?: string }
export type DREMemoryStep = { operation: string; formula: string; output?: string; available: boolean; unavailable_reason?: string; operands: DREMemoryOperand[] }
export type DREMemorySourceRow = { included: boolean; inclusion_rule: string; exclusion_reason?: string; source_type: string; source_record_id: string; source_item_key?: string; document_ref?: string; competence_date?: string; category_id?: string; source_status?: string; source_amount?: string; contribution_amount?: string }
export type DREMemoryLine = { id: string; code: string; label: string; amount?: string; available: boolean; unavailable_reason?: string; steps: DREMemoryStep[]; sources?: DREMemorySourceRow[] }
export type DRECalculationMemory = { id: string; run_id: string; period_start: string; period_end: string; status: string; rule_code: string; rule_version: number; input_hash: string; lines: DREMemoryLine[] }
export type DREMemoryResult = { snapshot?: DRECalculationMemory; error_code?: string; message?: string }
export type DREMemorySource = (competence: string) => Promise<unknown>
export type DREMemoryAdapter = { getMemory: (competence: string) => Promise<DREMemoryResult> }

export type BlingReceiptImportPreview = {
  files: Array<{ name: string; sha256: string; receipt_count: number; error_count: number }>
  file_count?: number
  receipt_count: number
  error_count: number
  ignored_count: number
  issues?: Array<{ file: string; line: number; code: string; message: string }>
  error_code?: string
  message?: string
}

export type BootstrapSource = () => Promise<unknown>
export type BootstrapAdapter = { getState: () => Promise<BootstrapState> }
export type BlingPreviewSource = (folder: string) => Promise<unknown>
export type BlingPreviewAdapter = { preview: (folder: string) => Promise<BlingReceiptImportPreview> }
export type BlingReceiptImportResult = {
  batch_id?: string
  status?: string
  records_read: number
  records_created: number
  records_updated: number
  records_failed: number
  ignored_count: number
  error_code?: string
  message?: string
}
export type BlingImportSource = (folder: string) => Promise<unknown>
export type BlingImportAdapter = { import: (folder: string) => Promise<BlingReceiptImportResult> }

export type NuvemPagoFutureImportPreview = {
  files: Array<{ name: string; sha256: string; receivable_count: number; rejected_row_count: number }>
  file_count?: number
  receivable_count: number
  error_count: number
  ignored_count: number
  issues?: Array<{ file: string; line: number; code: string; message: string }>
  error_code?: string
  message?: string
}
export type NuvemPagoFuturePreviewSource = (folder: string) => Promise<unknown>
export type NuvemPagoFuturePreviewAdapter = { preview: (folder: string) => Promise<NuvemPagoFutureImportPreview> }
export type NuvemPagoFutureImportResult = {
  batch_id?: string
  status?: string
  records_read: number
  records_created: number
  records_updated: number
  records_failed: number
  ignored_count: number
  error_code?: string
  message?: string
}
export type NuvemPagoFutureImportSource = (folder: string) => Promise<unknown>
export type NuvemPagoFutureImportAdapter = { import: (folder: string) => Promise<NuvemPagoFutureImportResult> }

export type BlingConfigInput = { client_id: string; redirect_uri: string; client_secret: string }
export type BlingConfigResult = { client_id?: string; redirect_uri?: string; secret_configured: boolean; status?: string; error_code?: string; message?: string }
export type BlingConfigSource = (input: BlingConfigInput) => Promise<unknown>
export type BlingConfigLoadSource = () => Promise<unknown>
export type BlingConfigAdapter = { load: () => Promise<BlingConfigResult>; save: (input: BlingConfigInput) => Promise<BlingConfigResult> }
export type NuvemshopConfigInput = { app_id: string; redirect_uri: string; client_secret: string }
export type NuvemshopConfigResult = { app_id?: string; redirect_uri?: string; secret_configured: boolean; status?: string; error_code?: string; message?: string }
export type NuvemshopConfigSource = (input: NuvemshopConfigInput) => Promise<unknown>
export type NuvemshopConfigAdapter = { save: (input: NuvemshopConfigInput) => Promise<NuvemshopConfigResult> }
export type BlingOAuthStartResult = { session_id?: string; authorization_url?: string; status?: string; error_code?: string; message?: string }
export type BlingOAuthStatusResult = { session_id?: string; status?: string; error_code?: string; message?: string }
export type BlingOAuthTestResult = { status?: string; page_record_count: number; error_code?: string; message?: string }
export type BlingOAuthDisconnectResult = { status?: string; error_code?: string; message?: string }
export type BlingSyncInput = { full_refresh?: boolean; receivables_refresh?: boolean; page?: number; limit?: number; due_date_from?: string; due_date_to?: string; received_date_from?: string; received_date_to?: string; payment_date_from?: string; payment_date_to?: string; status?: string }
export type BlingSyncResourceResult = { status?: string; batch_id?: string; pages_read: number; records_read: number }
export type BlingSyncResult = { status?: string; receivables: BlingSyncResourceResult; payables: BlingSyncResourceResult; error_code?: string; message?: string }
export type BlingOAuthAdapter = {
  start: () => Promise<BlingOAuthStartResult>
  status: (sessionId: string) => Promise<BlingOAuthStatusResult>
  test: () => Promise<BlingOAuthTestResult>
  disconnect: () => Promise<BlingOAuthDisconnectResult>
  sync: (input: BlingSyncInput) => Promise<BlingSyncResult>
}

const unavailableIntegration = (provider: IntegrationProvider, status: IntegrationState = 'NOT_CONFIGURED'): BootstrapIntegration => ({ provider, status })

export function unavailableBootstrap(errorCode = 'WORKER_UNAVAILABLE', message = 'O serviço local ainda não está disponível.'): BootstrapState {
  const checkedAt = new Date().toISOString()
  return {
    app_version: 'unknown',
    worker: { service: 'majucau-worker', version: 'unknown', state: 'UNAVAILABLE', checked_at: checkedAt },
    integrations: [unavailableIntegration('BLING'), unavailableIntegration('NUVEMSHOP'), unavailableIntegration('NUVEM_PAGO', 'UNAVAILABLE')],
    error_code: errorCode,
    message,
    checked_at: checkedAt,
  }
}

function isBootstrapState(value: unknown): value is BootstrapState {
  if (!value || typeof value !== 'object') return false
  const candidate = value as Partial<BootstrapState>
  const workerStates = ['OK', 'DEGRADED', 'UNAVAILABLE']
  const integrationStates = ['NOT_CONFIGURED', 'AUTHORIZING', 'CONNECTED', 'TOKEN_EXPIRING', 'AUTH_ERROR', 'SCHEMA_MISMATCH', 'SYNCING', 'STALE', 'PARTIALLY_AVAILABLE', 'UNAVAILABLE']
  const providers = ['BLING', 'NUVEMSHOP', 'NUVEM_PAGO']
  return Boolean(candidate.worker && typeof candidate.worker === 'object' && workerStates.includes(candidate.worker.state as string) && Array.isArray(candidate.integrations) && candidate.integrations.every((item) => Boolean(item && providers.includes((item as BootstrapIntegration).provider) && integrationStates.includes((item as BootstrapIntegration).status))))
}

async function readWailsBootstrap(): Promise<unknown> {
  const wailsApp = window.go?.main?.App
  if (typeof wailsApp?.GetBootstrapState !== 'function') return unavailableBootstrap()
  return wailsApp.GetBootstrapState()
}

const unavailableDashboardSnapshot = (errorCode = 'WORKER_UNAVAILABLE', message = 'O serviço local ainda não está disponível.'): DashboardSnapshot => {
  const asOf = new Date().toISOString()
  const unavailable = (): DashboardMetric => ({ state: 'UNAVAILABLE' })
  return { as_of: asOf, data_state: 'UNAVAILABLE', receivables: unavailable(), future_b2c: unavailable(), receipts_month: unavailable(), receivables_received: unavailable(), receivables_overdue: unavailable(), payables: unavailable(), payables_due_today: unavailable(), payables_overdue: unavailable(), payables_due_next_7_days: unavailable(), payments_month: unavailable(), error_code: errorCode, message }
}

async function readWailsDashboardSnapshot(): Promise<unknown> {
  const method = window.go?.main?.App?.GetDashboardSnapshot
  if (typeof method !== 'function') return unavailableDashboardSnapshot()
  return method()
}

async function readWailsDRECalculationMemory(competence: string): Promise<unknown> {
  const method = window.go?.main?.App?.GetDRECalculationMemory
  if (typeof method !== 'function') return { error_code: 'WORKER_UNAVAILABLE', message: 'A consulta da memória da DRE ainda não está disponível.' }
  return method(competence)
}

function isDREMemoryLine(value: unknown): value is DREMemoryLine {
  if (!value || typeof value !== 'object') return false
  const line = value as Partial<DREMemoryLine>
  const validSources = line.sources === undefined || (Array.isArray(line.sources) && line.sources.every((source) => Boolean(source) && typeof source.included === 'boolean' && typeof source.inclusion_rule === 'string' && typeof source.source_type === 'string' && typeof source.source_record_id === 'string'))
  return typeof line.id === 'string' && typeof line.code === 'string' && typeof line.label === 'string' && typeof line.available === 'boolean' && Array.isArray(line.steps) && line.steps.every((step) => Boolean(step) && typeof step.formula === 'string' && typeof step.operation === 'string' && typeof step.available === 'boolean' && Array.isArray(step.operands) && step.operands.every((operand) => Boolean(operand) && typeof operand.code === 'string' && typeof operand.available === 'boolean')) && validSources && (line.amount === undefined || typeof line.amount === 'string')
}

function isDREMemorySnapshot(value: unknown): value is DRECalculationMemory {
  if (!value || typeof value !== 'object') return false
  const snapshot = value as Partial<DRECalculationMemory>
  return typeof snapshot.id === 'string' && typeof snapshot.run_id === 'string' && typeof snapshot.period_start === 'string' && /^\d{4}-\d{2}-\d{2}/.test(snapshot.period_start) && typeof snapshot.period_end === 'string' && /^\d{4}-\d{2}-\d{2}/.test(snapshot.period_end) && typeof snapshot.status === 'string' && typeof snapshot.rule_code === 'string' && typeof snapshot.rule_version === 'number' && typeof snapshot.input_hash === 'string' && /^[0-9a-f]{64}$/.test(snapshot.input_hash) && Array.isArray(snapshot.lines) && snapshot.lines.every(isDREMemoryLine)
}

export function createDREMemoryAdapter(source: DREMemorySource = readWailsDRECalculationMemory): DREMemoryAdapter {
  return {
    getMemory: async (competence) => {
      if (!/^\d{4}-(0[1-9]|1[0-2])$/.test(competence)) return { error_code: 'DRE_MEMORY_REQUEST_INVALID', message: 'Selecione uma competência válida.' }
      try {
        const result = await source(competence)
        if (result && typeof result === 'object') {
          const candidate = result as Partial<DREMemoryResult>
          if (candidate.snapshot === undefined && typeof candidate.error_code === 'string') return { error_code: candidate.error_code, message: typeof candidate.message === 'string' ? candidate.message : undefined }
          if (isDREMemorySnapshot(candidate.snapshot)) return { snapshot: candidate.snapshot }
        }
        return { error_code: 'WORKER_INVALID_RESPONSE', message: 'O serviço local respondeu em formato inválido.' }
      } catch {
        return { error_code: 'WORKER_UNAVAILABLE', message: 'A memória da DRE não pôde ser consultada agora.' }
      }
    },
  }
}

function isDashboardMetric(value: unknown): value is DashboardMetric {
  if (!value || typeof value !== 'object') return false
  const candidate = value as Partial<DashboardMetric>
  return typeof candidate.state === 'string' && ['CONFIRMED', 'PROJECTED', 'PARTIAL', 'UNAVAILABLE'].includes(candidate.state) && (candidate.value === undefined || typeof candidate.value === 'string') && (candidate.count === undefined || typeof candidate.count === 'number')
}

function isDashboardReceivableRow(value: unknown): value is DashboardReceivableRow {
  if (!value || typeof value !== 'object') return false
  const row = value as Partial<DashboardReceivableRow>
  return typeof row.origin === 'string' && typeof row.status === 'string' && (row.customer === undefined || typeof row.customer === 'string') && (row.payment_method === undefined || typeof row.payment_method === 'string') && (row.payment_group === undefined || typeof row.payment_group === 'string') && (row.due_date === undefined || typeof row.due_date === 'string') && (row.gross_value === undefined || typeof row.gross_value === 'string') && (row.net_value === undefined || typeof row.net_value === 'string') && (row.open_balance === undefined || typeof row.open_balance === 'string')
}

function isDashboardReceivablesByMethod(value: unknown): value is DashboardReceivablesByMethod {
  if (!value || typeof value !== 'object') return false
  const breakdown = value as Partial<DashboardReceivablesByMethod>
  return isDashboardMetric(breakdown.pix) && isDashboardMetric(breakdown.boleto) && isDashboardMetric(breakdown.card) && isDashboardMetric(breakdown.bank_deposit) && isDashboardMetric(breakdown.digital_wallet) && isDashboardMetric(breakdown.unclassified)
}

function isDashboardCashMovementRow(value: unknown): value is DashboardCashMovementRow {
  if (!value || typeof value !== 'object') return false
  const row = value as Partial<DashboardCashMovementRow>
  return typeof row.date === 'string' && typeof row.value === 'string' && (row.account === undefined || typeof row.account === 'string') && (row.origin === undefined || typeof row.origin === 'string')
}

function isDashboardReceiptRow(value: unknown): value is DashboardReceiptRow {
  if (!value || typeof value !== 'object') return false
  const row = value as Partial<DashboardReceiptRow>
  return typeof row.date === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(row.date) && typeof row.value === 'string' && (row.customer === undefined || typeof row.customer === 'string') && (row.document === undefined || typeof row.document === 'string') && (row.method === undefined || typeof row.method === 'string')
}

function isDashboardPayableRow(value: unknown): value is DashboardPayableRow {
  if (!value || typeof value !== 'object') return false
  const row = value as Partial<DashboardPayableRow>
  return typeof row.due_date === 'string' && typeof row.value === 'string' && typeof row.status === 'string' && (row.supplier === undefined || typeof row.supplier === 'string') && (row.document === undefined || typeof row.document === 'string') && (row.category === undefined || typeof row.category === 'string')
}

function isDashboardBankBalance(value: unknown): value is DashboardBankBalance {
  if (!value || typeof value !== 'object') return false
  const balance = value as Partial<DashboardBankBalance>
  return typeof balance.account === 'string' && balance.account.length <= 4096 && typeof balance.value === 'string' && balance.value.length <= 4096
}

function isDashboardCashFlowPeriod(value: unknown): value is DashboardCashFlowPeriod {
  if (!value || typeof value !== 'object') return false
  const period = value as Partial<DashboardCashFlowPeriod>
  return typeof period.from === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(period.from) && typeof period.through === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(period.through) && isDashboardMetric(period.inflows) && isDashboardMetric(period.outflows) && (period.opening_balance === undefined || isDashboardMetric(period.opening_balance)) && (period.balance_adjustments === undefined || isDashboardMetric(period.balance_adjustments)) && (period.closing_balance === undefined || isDashboardMetric(period.closing_balance))
}

function isDashboardCashFlow(value: unknown): value is DashboardCashFlow {
  if (!value || typeof value !== 'object') return false
  const candidate = value as Partial<DashboardCashFlow>
  const isMinimum = (item: unknown): item is DashboardMinimumBalance => Boolean(item) && typeof item === 'object' && isDashboardMetric((item as DashboardMinimumBalance).balance) && ((item as DashboardMinimumBalance).date === undefined || /^\d{4}-\d{2}-\d{2}$/.test((item as DashboardMinimumBalance).date ?? '')) && isDashboardMetric((item as DashboardMinimumBalance).headroom)
  return isDashboardMetric(candidate.inflows_next_30_days) && isDashboardMetric(candidate.outflows_next_30_days) && isDashboardMetric(candidate.inflows_next_60_days) && isDashboardMetric(candidate.outflows_next_60_days) && (candidate.days === undefined || (Array.isArray(candidate.days) && candidate.days.length <= 61 && candidate.days.every((day) => Boolean(day) && typeof day.date === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(day.date) && isDashboardMetric(day.inflows) && isDashboardMetric(day.outflows)))) && (candidate.periods === undefined || (Array.isArray(candidate.periods) && candidate.periods.length <= 10 && candidate.periods.every(isDashboardCashFlowPeriod))) && (candidate.critical_week === undefined || isDashboardCashFlowPeriod(candidate.critical_week)) && (candidate.minimum_balance_30_days === undefined || isMinimum(candidate.minimum_balance_30_days)) && (candidate.minimum_balance_60_days === undefined || isMinimum(candidate.minimum_balance_60_days))
}

function isDashboardSnapshot(value: unknown): value is DashboardSnapshot {
  if (!value || typeof value !== 'object') return false
  const candidate = value as Partial<DashboardSnapshot>
  return typeof candidate.as_of === 'string' && (candidate.last_bling_sync_at === undefined || typeof candidate.last_bling_sync_at === 'string') && ['CONFIRMED', 'PARTIAL', 'UNAVAILABLE'].includes(candidate.data_state as string) && isDashboardMetric(candidate.receivables) && (candidate.receivables_by_method === undefined || isDashboardReceivablesByMethod(candidate.receivables_by_method)) && isDashboardMetric(candidate.future_b2c) && isDashboardMetric(candidate.receipts_month) && (candidate.receivables_received === undefined || isDashboardMetric(candidate.receivables_received)) && isDashboardMetric(candidate.receivables_overdue) && (candidate.receivables_due_next_90_days === undefined || isDashboardMetric(candidate.receivables_due_next_90_days)) && (candidate.receivables_due_next_30_days === undefined || isDashboardMetric(candidate.receivables_due_next_30_days)) && isDashboardMetric(candidate.payables) && isDashboardMetric(candidate.payables_due_today) && isDashboardMetric(candidate.payables_overdue) && isDashboardMetric(candidate.payables_due_next_7_days) && (candidate.payables_due_next_90_days === undefined || isDashboardMetric(candidate.payables_due_next_90_days)) && (candidate.payables_due_next_30_days === undefined || isDashboardMetric(candidate.payables_due_next_30_days)) && (candidate.cash_balance === undefined || isDashboardMetric(candidate.cash_balance)) && (candidate.cash_flow === undefined || isDashboardCashFlow(candidate.cash_flow)) && (candidate.bank_balances === undefined || (Array.isArray(candidate.bank_balances) && candidate.bank_balances.length <= 50 && candidate.bank_balances.every(isDashboardBankBalance))) && isDashboardMetric(candidate.payments_month) && (candidate.capex_paid_month === undefined || isDashboardMetric(candidate.capex_paid_month)) && (candidate.capex_accumulated === undefined || isDashboardMetric(candidate.capex_accumulated)) && (candidate.receivable_rows === undefined || (Array.isArray(candidate.receivable_rows) && candidate.receivable_rows.length <= 10000 && candidate.receivable_rows.every(isDashboardReceivableRow))) && (candidate.receipt_rows === undefined || (Array.isArray(candidate.receipt_rows) && candidate.receipt_rows.length <= 10000 && candidate.receipt_rows.every(isDashboardReceiptRow))) && (candidate.cash_movement_rows === undefined || (Array.isArray(candidate.cash_movement_rows) && candidate.cash_movement_rows.length <= 10000 && candidate.cash_movement_rows.every(isDashboardCashMovementRow))) && (candidate.payable_rows === undefined || (Array.isArray(candidate.payable_rows) && candidate.payable_rows.length <= 10000 && candidate.payable_rows.every(isDashboardPayableRow)))
}

export function createDashboardSnapshotAdapter(source: DashboardSnapshotSource = readWailsDashboardSnapshot): DashboardSnapshotAdapter {
  return {
    getSnapshot: async () => {
      try {
        const snapshot = await source()
        return isDashboardSnapshot(snapshot) ? snapshot : unavailableDashboardSnapshot('WORKER_INVALID_RESPONSE', 'O serviço local respondeu em formato inválido.')
      } catch {
        return unavailableDashboardSnapshot()
      }
    },
  }
}

const unavailableBlingPreview = (errorCode = 'WORKER_UNAVAILABLE', message = 'O serviço local ainda não está disponível.'): BlingReceiptImportPreview => ({ files: [], receipt_count: 0, error_count: 0, ignored_count: 0, error_code: errorCode, message })

async function readWailsBlingPreview(folder: string): Promise<unknown> {
  const method = window.go?.main?.App?.PreviewBlingReceipts
  if (typeof method !== 'function') return unavailableBlingPreview()
  return method(folder)
}

function isBlingReceiptImportPreview(value: unknown): value is BlingReceiptImportPreview {
  if (!value || typeof value !== 'object') return false
  const candidate = value as Partial<BlingReceiptImportPreview>
  return Array.isArray(candidate.files) && typeof candidate.receipt_count === 'number' && typeof candidate.error_count === 'number' && typeof candidate.ignored_count === 'number'
}

export function createBlingPreviewAdapter(source: BlingPreviewSource = readWailsBlingPreview): BlingPreviewAdapter {
  return {
    preview: async (folder) => {
      try {
        const result = await source(folder)
        return isBlingReceiptImportPreview(result) ? result : unavailableBlingPreview('WORKER_INVALID_RESPONSE', 'O serviço local respondeu em formato inválido.')
      } catch {
        return unavailableBlingPreview()
      }
    },
  }
}

const unavailableBlingImport = (errorCode = 'WORKER_UNAVAILABLE', message = 'O serviço local ainda não está disponível.'): BlingReceiptImportResult => ({ records_read: 0, records_created: 0, records_updated: 0, records_failed: 0, ignored_count: 0, error_code: errorCode, message })

async function readWailsBlingImport(folder: string): Promise<unknown> {
  const method = window.go?.main?.App?.ImportBlingReceipts
  if (typeof method !== 'function') return unavailableBlingImport()
  return method(folder)
}

function isBlingReceiptImportResult(value: unknown): value is BlingReceiptImportResult {
  if (!value || typeof value !== 'object') return false
  const candidate = value as Partial<BlingReceiptImportResult>
  return typeof candidate.records_read === 'number' && typeof candidate.records_created === 'number' && typeof candidate.records_updated === 'number' && typeof candidate.records_failed === 'number' && typeof candidate.ignored_count === 'number'
}

export function createBlingImportAdapter(source: BlingImportSource = readWailsBlingImport): BlingImportAdapter {
  return {
    import: async (folder) => {
      try {
        const result = await source(folder)
        return isBlingReceiptImportResult(result) ? result : unavailableBlingImport('WORKER_INVALID_RESPONSE', 'O serviço local respondeu em formato inválido.')
      } catch {
        return unavailableBlingImport()
      }
    },
  }
}

const unavailableNuvemPagoFuturePreview = (errorCode = 'WORKER_UNAVAILABLE', message = 'O serviço local ainda não está disponível.'): NuvemPagoFutureImportPreview => ({ files: [], receivable_count: 0, error_count: 0, ignored_count: 0, error_code: errorCode, message })

async function readWailsNuvemPagoFuturePreview(folder: string): Promise<unknown> {
  const method = window.go?.main?.App?.PreviewNuvemPagoFuture
  if (typeof method !== 'function') return unavailableNuvemPagoFuturePreview()
  return method(folder)
}

function isNuvemPagoFuturePreview(value: unknown): value is NuvemPagoFutureImportPreview {
  if (!value || typeof value !== 'object') return false
  const candidate = value as Partial<NuvemPagoFutureImportPreview>
  return Array.isArray(candidate.files) && typeof candidate.receivable_count === 'number' && typeof candidate.error_count === 'number' && typeof candidate.ignored_count === 'number'
}

export function createNuvemPagoFuturePreviewAdapter(source: NuvemPagoFuturePreviewSource = readWailsNuvemPagoFuturePreview): NuvemPagoFuturePreviewAdapter {
  return {
    preview: async (folder) => {
      try {
        const result = await source(folder)
        return isNuvemPagoFuturePreview(result) ? result : unavailableNuvemPagoFuturePreview('WORKER_INVALID_RESPONSE', 'O serviço local respondeu em formato inválido.')
      } catch {
        return unavailableNuvemPagoFuturePreview()
      }
    },
  }
}

const unavailableNuvemPagoFutureImport = (errorCode = 'WORKER_UNAVAILABLE', message = 'O serviço local ainda não está disponível.'): NuvemPagoFutureImportResult => ({ records_read: 0, records_created: 0, records_updated: 0, records_failed: 0, ignored_count: 0, error_code: errorCode, message })

async function readWailsNuvemPagoFutureImport(folder: string): Promise<unknown> {
  const method = window.go?.main?.App?.ImportNuvemPagoFuture
  if (typeof method !== 'function') return unavailableNuvemPagoFutureImport()
  return method(folder)
}

function isNuvemPagoFutureImportResult(value: unknown): value is NuvemPagoFutureImportResult {
  if (!value || typeof value !== 'object') return false
  const candidate = value as Partial<NuvemPagoFutureImportResult>
  return typeof candidate.records_read === 'number' && typeof candidate.records_created === 'number' && typeof candidate.records_updated === 'number' && typeof candidate.records_failed === 'number' && typeof candidate.ignored_count === 'number'
}

export function createNuvemPagoFutureImportAdapter(source: NuvemPagoFutureImportSource = readWailsNuvemPagoFutureImport): NuvemPagoFutureImportAdapter {
  return {
    import: async (folder) => {
      try {
        const result = await source(folder)
        return isNuvemPagoFutureImportResult(result) ? result : unavailableNuvemPagoFutureImport('WORKER_INVALID_RESPONSE', 'O serviço local respondeu em formato inválido.')
      } catch {
        return unavailableNuvemPagoFutureImport()
      }
    },
  }
}

const unavailableBlingConfig = (errorCode = 'WORKER_UNAVAILABLE', message = 'O serviço local ainda não está disponível.'): BlingConfigResult => ({ secret_configured: false, error_code: errorCode, message })

async function readWailsBlingConfig(): Promise<unknown> {
  const method = window.go?.main?.App?.GetBlingConfig
  if (typeof method !== 'function') return unavailableBlingConfig()
  return method()
}

async function saveWailsBlingConfig(input: BlingConfigInput): Promise<unknown> {
  const method = window.go?.main?.App?.SaveBlingConfig
  if (typeof method !== 'function') return unavailableBlingConfig()
  return method(input)
}

function isBlingConfigResult(value: unknown): value is BlingConfigResult {
  if (!value || typeof value !== 'object') return false
  const candidate = value as Partial<BlingConfigResult>
  const allowedKeys = new Set(['client_id', 'redirect_uri', 'secret_configured', 'status', 'error_code', 'message'])
  return typeof candidate.secret_configured === 'boolean' && Object.keys(candidate).every((key) => allowedKeys.has(key)) &&
    (candidate.client_id === undefined || typeof candidate.client_id === 'string') &&
    (candidate.redirect_uri === undefined || typeof candidate.redirect_uri === 'string') &&
    (candidate.status === undefined || typeof candidate.status === 'string') &&
    (candidate.error_code === undefined || typeof candidate.error_code === 'string') &&
    (candidate.message === undefined || typeof candidate.message === 'string')
}

export function createBlingConfigAdapter(source: BlingConfigSource = saveWailsBlingConfig, loadSource: BlingConfigLoadSource = readWailsBlingConfig): BlingConfigAdapter {
  return {
    load: async () => {
      try {
        const result = await loadSource()
        return isBlingConfigResult(result) ? result : unavailableBlingConfig('WORKER_INVALID_RESPONSE', 'O serviço local respondeu em formato inválido.')
      } catch {
        return unavailableBlingConfig()
      }
    },
    save: async (input) => {
      try {
        const result = await source(input)
        return isBlingConfigResult(result) ? result : unavailableBlingConfig('WORKER_INVALID_RESPONSE', 'O serviço local respondeu em formato inválido.')
      } catch {
        return unavailableBlingConfig()
      }
    },
  }
}

const unavailableNuvemshopConfig = (errorCode = 'WORKER_UNAVAILABLE', message = 'O serviço local ainda não está disponível.'): NuvemshopConfigResult => ({ secret_configured: false, error_code: errorCode, message })

async function readWailsNuvemshopConfig(input: NuvemshopConfigInput): Promise<unknown> {
  const method = window.go?.main?.App?.SaveNuvemshopConfig
  if (typeof method !== 'function') return unavailableNuvemshopConfig()
  return method(input)
}

function isNuvemshopConfigResult(value: unknown): value is NuvemshopConfigResult {
  if (!value || typeof value !== 'object') return false
  const candidate = value as Partial<NuvemshopConfigResult>
  return typeof candidate.secret_configured === 'boolean'
}

export function createNuvemshopConfigAdapter(source: NuvemshopConfigSource = readWailsNuvemshopConfig): NuvemshopConfigAdapter {
  return {
    save: async (input) => {
      try {
        const result = await source(input)
        return isNuvemshopConfigResult(result) ? result : unavailableNuvemshopConfig('WORKER_INVALID_RESPONSE', 'O serviço local respondeu em formato inválido.')
      } catch {
        return unavailableNuvemshopConfig()
      }
    },
  }
}

const unavailableBlingOAuthStart = (errorCode = 'WORKER_UNAVAILABLE', message = 'O serviço local ainda não está disponível.'): BlingOAuthStartResult => ({ error_code: errorCode, message })
const unavailableBlingOAuthStatus = (sessionId: string, errorCode = 'WORKER_UNAVAILABLE', message = 'O serviço local ainda não está disponível.'): BlingOAuthStatusResult => ({ session_id: sessionId, error_code: errorCode, message })
const unavailableBlingOAuthTest = (errorCode = 'WORKER_UNAVAILABLE', message = 'O serviço local ainda não está disponível.'): BlingOAuthTestResult => ({ page_record_count: 0, error_code: errorCode, message })

async function readWailsBlingOAuthStart(): Promise<unknown> {
  const method = window.go?.main?.App?.StartBlingOAuth
  if (typeof method !== 'function') return unavailableBlingOAuthStart()
  return method()
}

async function readWailsBlingOAuthStatus(sessionId: string): Promise<unknown> {
  const method = window.go?.main?.App?.GetBlingOAuthStatus
  if (typeof method !== 'function') return unavailableBlingOAuthStatus(sessionId)
  return method(sessionId)
}

async function readWailsBlingOAuthTest(): Promise<unknown> {
  const method = window.go?.main?.App?.TestBlingConnection
  if (typeof method !== 'function') return unavailableBlingOAuthTest()
  return method()
}

async function readWailsBlingSync(input: BlingSyncInput): Promise<unknown> {
  const method = window.go?.main?.App?.SyncBling
  if (typeof method !== 'function') return unavailableBlingSync()
  return method(input)
}

const unavailableBlingSync = (errorCode = 'WORKER_UNAVAILABLE', message = 'O serviço local ainda não está disponível.'): BlingSyncResult => ({ status: 'FAILED', receivables: { pages_read: 0, records_read: 0 }, payables: { pages_read: 0, records_read: 0 }, error_code: errorCode, message })

function isBlingOAuthStartResult(value: unknown): value is BlingOAuthStartResult {
  if (!value || typeof value !== 'object') return false
  const candidate = value as Partial<BlingOAuthStartResult>
  return (candidate.session_id === undefined || typeof candidate.session_id === 'string') && (candidate.status === undefined || typeof candidate.status === 'string')
}

function isBlingOAuthStatusResult(value: unknown): value is BlingOAuthStatusResult {
  if (!value || typeof value !== 'object') return false
  const candidate = value as Partial<BlingOAuthStatusResult>
  return (candidate.session_id === undefined || typeof candidate.session_id === 'string') && (candidate.status === undefined || typeof candidate.status === 'string')
}

function isBlingOAuthTestResult(value: unknown): value is BlingOAuthTestResult {
  if (!value || typeof value !== 'object') return false
  const candidate = value as Partial<BlingOAuthTestResult>
  return typeof candidate.page_record_count === 'number' && (candidate.status === undefined || typeof candidate.status === 'string')
}

async function readWailsBlingOAuthDisconnect(): Promise<unknown> {
  const method = window.go?.main?.App?.DisconnectBlingOAuth
  if (typeof method !== 'function') return unavailableBlingOAuthStatus('', 'WORKER_UNAVAILABLE', 'O serviço local ainda não está disponível.')
  return method()
}

function isBlingSyncResult(value: unknown): value is BlingSyncResult {
  if (!value || typeof value !== 'object') return false
  const candidate = value as Partial<BlingSyncResult>
  return Boolean(candidate.receivables && typeof candidate.receivables === 'object' && typeof candidate.receivables.pages_read === 'number' && typeof candidate.receivables.records_read === 'number' && candidate.payables && typeof candidate.payables === 'object' && typeof candidate.payables.pages_read === 'number' && typeof candidate.payables.records_read === 'number')
}

export function createBlingOAuthAdapter(sources: { start?: () => Promise<unknown>; status?: (sessionId: string) => Promise<unknown>; test?: () => Promise<unknown>; disconnect?: () => Promise<unknown>; sync?: (input: BlingSyncInput) => Promise<unknown> } = {}): BlingOAuthAdapter {
  return {
    start: async () => {
      try {
        const result = await (sources.start ?? readWailsBlingOAuthStart)()
        return isBlingOAuthStartResult(result) ? result : unavailableBlingOAuthStart('WORKER_INVALID_RESPONSE', 'O serviço local respondeu em formato inválido.')
      } catch {
        return unavailableBlingOAuthStart()
      }
    },
    status: async (sessionId) => {
      try {
        const result = await (sources.status ?? readWailsBlingOAuthStatus)(sessionId)
        return isBlingOAuthStatusResult(result) ? result : unavailableBlingOAuthStatus(sessionId, 'WORKER_INVALID_RESPONSE', 'O serviço local respondeu em formato inválido.')
      } catch {
        return unavailableBlingOAuthStatus(sessionId)
      }
    },
    test: async () => {
      try {
        const result = await (sources.test ?? readWailsBlingOAuthTest)()
        return isBlingOAuthTestResult(result) ? result : unavailableBlingOAuthTest('WORKER_INVALID_RESPONSE', 'O serviço local respondeu em formato inválido.')
      } catch {
        return unavailableBlingOAuthTest()
      }
    },
    disconnect: async () => {
      try {
        const result = await (sources.disconnect ?? readWailsBlingOAuthDisconnect)()
        return isBlingOAuthStatusResult(result) ? result : unavailableBlingOAuthStatus('', 'WORKER_INVALID_RESPONSE', 'O serviço local respondeu em formato inválido.')
      } catch {
        return unavailableBlingOAuthStatus('', 'WORKER_UNAVAILABLE', 'O serviço local ainda não está disponível.')
      }
    },
    sync: async (input) => {
      try {
        const result = await (sources.sync ?? readWailsBlingSync)(input)
        return isBlingSyncResult(result) ? result : unavailableBlingSync('WORKER_INVALID_RESPONSE', 'O serviço local respondeu em formato inválido.')
      } catch {
        return unavailableBlingSync()
      }
    },
  }
}

export function createBootstrapAdapter(source: BootstrapSource = readWailsBootstrap): BootstrapAdapter {
  return {
    getState: async () => {
      try {
        const state = await source()
        return isBootstrapState(state) ? state : unavailableBootstrap('WORKER_INVALID_RESPONSE', 'O serviço local respondeu em formato inválido.')
      } catch {
        return unavailableBootstrap()
      }
    },
  }
}

declare global {
    interface Window {
    go?: { main?: { App?: { GetBootstrapState?: () => Promise<unknown>; GetDashboardSnapshot?: () => Promise<unknown>; GetDRECalculationMemory?: (competence: string) => Promise<unknown>; GetBlingConfig?: () => Promise<unknown>; SaveBlingConfig?: (input: BlingConfigInput) => Promise<unknown>; SaveNuvemshopConfig?: (input: NuvemshopConfigInput) => Promise<unknown>; StartBlingOAuth?: () => Promise<unknown>; GetBlingOAuthStatus?: (sessionId: string) => Promise<unknown>; TestBlingConnection?: () => Promise<unknown>; DisconnectBlingOAuth?: () => Promise<unknown>; SyncBling?: (input: BlingSyncInput) => Promise<unknown>; PreviewBlingReceipts?: (folder: string) => Promise<unknown>; ImportBlingReceipts?: (folder: string) => Promise<unknown>; PreviewNuvemPagoFuture?: (folder: string) => Promise<unknown>; ImportNuvemPagoFuture?: (folder: string) => Promise<unknown> } } }
}
}

