import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import App from './App'
import { tooltipCatalog } from './tooltips'
import type { BlingConfigAdapter, BlingImportAdapter, BlingOAuthAdapter, BlingPreviewAdapter, BootstrapAdapter, BootstrapState, DashboardSnapshotAdapter, DREMemoryAdapter, NuvemPagoFutureImportAdapter, NuvemPagoFuturePreviewAdapter } from './bootstrap'

const connectedBootstrap: BootstrapState = { app_version: '0.1.0-g1', worker: { service: 'majucau-worker', version: 'test-worker', state: 'OK', checked_at: '2026-08-16T12:00:00Z' }, integrations: [{ provider: 'BLING', status: 'CONNECTED', last_success_at: '2026-08-16T11:58:00Z', last_attempt_at: '2026-08-16T11:58:00Z' }, { provider: 'NUVEMSHOP', status: 'PARTIALLY_AVAILABLE' }, { provider: 'NUVEM_PAGO', status: 'UNAVAILABLE' }], checked_at: '2026-08-16T12:00:00Z' }
const adapterFor = (state: BootstrapState): BootstrapAdapter => ({ getState: () => Promise.resolve(state) })
const snapshotAdapterFor = (value = '100.0000'): DashboardSnapshotAdapter => ({ getSnapshot: () => Promise.resolve({ as_of: '2026-09-21T12:00:00Z', last_bling_sync_at: '2026-09-21T11:30:00Z', data_state: 'PARTIAL', receivables: { value, count: 1, state: 'CONFIRMED', source_system: 'BLING + NUVEM_PAGO' }, receivables_due_next_90_days: { value, count: 1, state: 'CONFIRMED', source_system: 'BLING + NUVEM_PAGO' }, future_b2c: { state: 'UNAVAILABLE', source_system: 'NUVEM_PAGO' }, receipts_month: { state: 'UNAVAILABLE', source_system: 'BLING' }, receivables_overdue: { state: 'UNAVAILABLE', source_system: 'BLING + NUVEM_PAGO' }, payables: { state: 'UNAVAILABLE', source_system: 'BLING' }, payables_due_today: { state: 'UNAVAILABLE', source_system: 'BLING' }, payables_overdue: { state: 'UNAVAILABLE', source_system: 'BLING' }, payables_due_next_7_days: { state: 'UNAVAILABLE', source_system: 'BLING' }, payables_due_next_90_days: { state: 'UNAVAILABLE', source_system: 'BLING' }, payments_month: { state: 'UNAVAILABLE', source_system: 'BLING' }, cash_flow: { inflows_next_30_days: { value, state: 'CONFIRMED', source_system: 'BLING' }, outflows_next_30_days: { value: `-${value}`, state: 'CONFIRMED', source_system: 'BLING' }, inflows_next_60_days: { value, state: 'CONFIRMED', source_system: 'BLING' }, outflows_next_60_days: { value: `-${value}`, state: 'CONFIRMED', source_system: 'BLING' } } }) })

beforeEach(() => window.localStorage.clear())

describe('shell financeiro', () => {
  it('exibe a composição oficial do mockup T1 sem números inventados', async () => {
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    for (const label of ['SALDO ATUAL', 'A RECEBER', 'A PAGAR', 'MENOR SALDO 30 / 60 DIAS', 'FLUXO DE CAIXA PROJETADO', 'DISTRIBUIÇÃO DOS RECEBÍVEIS', 'VENDAS DO MÊS', 'MARGEM BRUTA', 'ESTOQUE / COBERTURA', 'PRODUÇÃO PREVISTA', 'COMPRAS PREVISTAS', 'ALERTAS IMPORTANTES']) expect(screen.getByText(label)).toBeInTheDocument()
    expect(screen.getByText('30 dias')).toBeInTheDocument()
    expect(screen.getByText('60 dias')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Ajuda' })).not.toBeInTheDocument()
    expect(screen.getAllByText('Sem dados confirmados').length).toBeGreaterThan(0)
    expect(screen.queryByText('R$ 258.420,00')).not.toBeInTheDocument()
  })

  it('não oferece exportação em nenhuma tela nem geração de pedidos em Compras', async () => {
    const user = userEvent.setup()
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })

    const pages = ['Visão Executiva', 'Fluxo de Caixa', 'Contas a Receber', 'Contas a Pagar', 'DRE', 'Balancete', 'Calculadora de Aplicação', 'Estoque', 'Produção', 'Compras', 'Lançamentos & Pendências', 'Alertas', 'Integrações', 'Parâmetros', 'Usuários']
    for (const page of pages) {
      if (page !== 'Visão Executiva') await user.click(screen.getByRole('button', { name: page }))
      expect(screen.queryByRole('button', { name: /^Exportar/i })).not.toBeInTheDocument()
    }

    await user.click(screen.getByRole('button', { name: 'Compras' }))
    expect(screen.queryByRole('button', { name: /Gerar (?:pedidos|compras)/i })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: /Próximos 60 dias/ })).toBeDisabled()
    expect(screen.getByRole('button', { name: /Todos os insumos/ })).toBeDisabled()
  })

  it('mantém as correções aprovadas e mostra CAPEX pago e acumulado fora do lucro da DRE', async () => {
    const user = userEvent.setup()
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })

    expect(screen.getByRole('button', { name: 'Balancete' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Balanço Patrimonial' })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Calculadora de Aplicação' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Aplicações' })).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'DRE' }))
    expect(await screen.findByText('CAPEX PAGO NO MÊS')).toBeInTheDocument()
    expect(screen.getByText('CAPEX ACUMULADO')).toBeInTheDocument()
    expect(screen.getByText('EBIT')).toBeInTheDocument()
    expect(screen.getByText('EBITDA')).toBeInTheDocument()
    expect(screen.getByText('Lançamentos UNMAPPED na DRE')).toBeInTheDocument()
    expect(screen.getAllByText('Informativo; não entra no lucro da DRE.')).toHaveLength(2)
    const indicators = screen.getByRole('region', { name: 'Indicadores e composição da DRE' })
    expect(indicators.querySelectorAll('.mocap-card')).toHaveLength(8)
    expect(screen.getByRole('table')).toHaveTextContent('CAPEX')
  })

  it('preserva os dois alertas da T04 e remove somente os dois alertas retirados', async () => {
    const user = userEvent.setup()
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Contas a Pagar' }))

    expect(screen.getByText('Contas a pagar vencendo hoje')).toBeInTheDocument()
    expect(screen.getByText('Obrigações em atraso')).toBeInTheDocument()
    expect(screen.queryByText('Títulos com divergência de valor')).not.toBeInTheDocument()
    expect(screen.queryByText('Pagamentos parciais não permitidos')).not.toBeInTheDocument()
  })

  it('consulta o mês selecionado na T06 sem reutilizar outra competência', async () => {
    const user = userEvent.setup()
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'DRE' }))

    const month = screen.getByLabelText('Mês da DRE')
    expect(month).toHaveValue('2026-09')
    expect(await screen.findByText(/Não foi possível consultar a memória de setembro de 2026/)).toBeInTheDocument()

    fireEvent.change(month, { target: { value: '2026-10' } })

    expect(month).toHaveValue('2026-10')
    expect(await screen.findByText(/Não foi possível consultar a memória de outubro de 2026/)).toBeInTheDocument()
    expect(screen.getByText(/outubro de 2026 · regras do espelho de referência/)).toBeInTheDocument()
    expect(screen.queryByText(/Não foi possível consultar a memória de setembro de 2026/)).not.toBeInTheDocument()
  })

  it('reconsulta a memória da competência da DRE depois de atualizar a tela', async () => {
    const user = userEvent.setup()
    const getMemory = vi.fn(async () => ({ error_code: 'DRE_MEMORY_NOT_FOUND', message: 'Ainda não existe uma execução salva para esta competência.' }))
    const dreMemoryAdapter: DREMemoryAdapter = { getMemory }
    const blingOAuthAdapter: BlingOAuthAdapter = {
      start: async () => ({ status: 'AUTHORIZING' }),
      status: async () => ({ status: 'CONNECTED' }),
      test: async () => ({ status: 'SUCCESS', page_record_count: 1 }),
      disconnect: async () => ({ status: 'NOT_CONFIGURED' }),
      sync: async () => ({ status: 'SUCCESS', receivables: { pages_read: 1, records_read: 1 }, payables: { pages_read: 1, records_read: 1 } }),
    }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} dreMemoryAdapter={dreMemoryAdapter} blingOAuthAdapter={blingOAuthAdapter} />)
    await user.click(await screen.findByRole('button', { name: 'DRE' }))
    await waitFor(() => expect(getMemory).toHaveBeenCalledTimes(1))

    await user.click(screen.getByRole('button', { name: 'Atualizar dados da tela' }))

    await waitFor(() => expect(getMemory).toHaveBeenCalledTimes(2))
    expect(getMemory).toHaveBeenNthCalledWith(2, '2026-09')
  })

  it('abre a memória da linha DAS com a regra de competência M+1', async () => {
    const user = userEvent.setup()
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'DRE' }))

    const taxRow = screen.getByRole('row', { name: /^DAS/ })
    await user.click(within(taxRow).getByRole('button', { name: 'Ver regra e composição' }))

    expect(await screen.findByRole('dialog', { name: 'Memória de cálculo — DAS' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Regra informativa' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { name: 'Fontes e situação' })).toBeInTheDocument()
    expect(screen.getByText(/pagamento no mês M\+1 pertence à competência anterior/)).toBeInTheDocument()
    expect(screen.getByText(/estimativa calculada do manual; ao constar pago, substituir pela fonte real/)).toBeInTheDocument()
    expect(screen.getByText(/Este texto descreve a regra prevista; não representa valores calculados/)).toBeInTheDocument()
    expect(screen.getByText(/A consulta não foi concluída; não é possível afirmar se existe cálculo salvo/)).toBeInTheDocument()
  })

  it('exibe métrica confirmada e usa a data da última sincronização Bling', async () => {
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} dashboardSnapshotAdapter={snapshotAdapterFor()} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    expect(await screen.findByText('R$ 100,00')).toBeInTheDocument()
    expect(screen.getByText('21/09/2026, 08:30')).toBeInTheDocument()
  })

  it('não mostra a hora da consulta como se fosse sincronização do Bling', async () => {
    const dashboardSnapshotAdapter: DashboardSnapshotAdapter = {
      getSnapshot: async () => ({ ...await snapshotAdapterFor().getSnapshot(), last_bling_sync_at: undefined }),
    }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} dashboardSnapshotAdapter={dashboardSnapshotAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    expect(screen.getByText(/Última sincronização:/)).toHaveTextContent('Última sincronização: —')
  })

  it('atualiza os dados sem trocar de tela depois de uma sincronização em segundo plano', async () => {
    vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] })
    let snapshotReads = 0
    const dashboardSnapshotAdapter: DashboardSnapshotAdapter = {
      getSnapshot: async () => {
        snapshotReads += 1
        return snapshotAdapterFor(snapshotReads === 1 ? '100.0000' : '125.0000').getSnapshot()
      },
    }
    const rendered = render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} dashboardSnapshotAdapter={dashboardSnapshotAdapter} />)
    try {
      expect(await screen.findByText('R$ 100,00')).toBeInTheDocument()
      await act(async () => { await vi.advanceTimersByTimeAsync(60_000) })
      expect(await screen.findByText('R$ 125,00')).toBeInTheDocument()
      expect(snapshotReads).toBe(2)
    } finally {
      rendered.unmount()
      vi.useRealTimers()
    }
  })

  it('preserva o último fluxo confirmado quando uma leitura periódica fica indisponível', async () => {
    vi.useFakeTimers({ toFake: ['setInterval', 'clearInterval'] })
    let snapshotReads = 0
    const dashboardSnapshotAdapter: DashboardSnapshotAdapter = {
      getSnapshot: async () => {
        snapshotReads += 1
        const snapshot = await snapshotAdapterFor('100.0000').getSnapshot()
        if (snapshotReads === 1) {
          snapshot.cash_balance = { value: '62548.3300', state: 'CONFIRMED', source_system: 'BLING' }
          snapshot.cash_flow = { ...snapshot.cash_flow!, days: [{ date: '2026-09-21', inflows: { value: '100.0000', state: 'CONFIRMED', source_system: 'BLING' }, outflows: { value: '0.0000', state: 'CONFIRMED', source_system: 'BLING' } }] }
          return snapshot
        }
        return {
          ...snapshot,
          data_state: 'UNAVAILABLE',
          last_bling_sync_at: undefined,
          cash_balance: { state: 'UNAVAILABLE', source_system: 'BLING' },
          cash_flow: {
            inflows_next_30_days: { state: 'UNAVAILABLE', source_system: 'BLING' },
            outflows_next_30_days: { state: 'UNAVAILABLE', source_system: 'BLING' },
            inflows_next_60_days: { state: 'UNAVAILABLE', source_system: 'BLING' },
            outflows_next_60_days: { state: 'UNAVAILABLE', source_system: 'BLING' },
            days: [],
          },
        }
      },
    }
    const rendered = render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} dashboardSnapshotAdapter={dashboardSnapshotAdapter} />)
    try {
      expect(await screen.findByText('R$ 100,00')).toBeInTheDocument()
      await act(async () => { await vi.advanceTimersByTimeAsync(60_000) })
      expect(screen.getByText('R$ 100,00')).toBeInTheDocument()
      expect(snapshotReads).toBe(2)
    } finally {
      rendered.unmount()
      vi.useRealTimers()
    }
  })

  it('restaura o último painel confirmado enquanto o worker ainda não responde', async () => {
    const cached = await snapshotAdapterFor('100.0000').getSnapshot()
    cached.cash_balance = { value: '62548.3300', state: 'CONFIRMED', source_system: 'BLING' }
    window.localStorage.setItem('majucau.dashboardSnapshot.v1', JSON.stringify(cached))
    const dashboardSnapshotAdapter: DashboardSnapshotAdapter = { getSnapshot: () => new Promise(() => {}) }

    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} dashboardSnapshotAdapter={dashboardSnapshotAdapter} />)

    expect(await screen.findByText('R$ 62.548,33')).toBeInTheDocument()
  })

  it('o botão Atualizar busca uma nova carga completa do Bling e depois relê o snapshot', async () => {
    const user = userEvent.setup()
    let snapshotReads = 0
    let syncInput: Record<string, unknown> | undefined
    const dashboardSnapshotAdapter: DashboardSnapshotAdapter = {
      getSnapshot: async () => {
        snapshotReads += 1
        return snapshotAdapterFor(snapshotReads === 1 ? '100.0000' : '125.0000').getSnapshot()
      },
    }
    const blingOAuthAdapter: BlingOAuthAdapter = {
      start: async () => ({ status: 'AUTHORIZING' }),
      status: async () => ({ status: 'CONNECTED' }),
      test: async () => ({ status: 'SUCCESS', page_record_count: 1 }),
      disconnect: async () => ({ status: 'NOT_CONFIGURED' }),
      sync: async (input) => {
        syncInput = input
        return { status: 'SUCCESS', receivables: { pages_read: 3, records_read: 201 }, payables: { pages_read: 2, records_read: 101 } }
      },
    }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} dashboardSnapshotAdapter={dashboardSnapshotAdapter} blingOAuthAdapter={blingOAuthAdapter} />)
    expect(await screen.findByText('R$ 100,00')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Atualizar dados da tela' }))

    expect(await screen.findByText('R$ 125,00')).toBeInTheDocument()
    expect(syncInput).toEqual({ full_refresh: true })
    expect(snapshotReads).toBe(2)
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('a atualização de Contas a Receber consulta as fontes da T03 sem esperar Contas a Pagar', async () => {
    const user = userEvent.setup()
    let syncInput: Record<string, unknown> | undefined
    const blingOAuthAdapter: BlingOAuthAdapter = {
      start: async () => ({ status: 'AUTHORIZING' }),
      status: async () => ({ status: 'CONNECTED' }),
      test: async () => ({ status: 'SUCCESS', page_record_count: 1 }),
      disconnect: async () => ({ status: 'NOT_CONFIGURED' }),
      sync: async (input) => {
        syncInput = input
        return { status: 'SUCCESS', receivables: { status: 'SUCCESS', pages_read: 2, records_read: 201 }, payables: { status: 'NOT_APPLICABLE', pages_read: 0, records_read: 0 } }
      },
    }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} blingOAuthAdapter={blingOAuthAdapter} />)
    await user.click(await screen.findByRole('button', { name: 'Contas a Receber' }))
    await screen.findByRole('heading', { name: 'CONTAS A RECEBER' })

    await user.click(screen.getByRole('button', { name: 'Atualizar dados da tela' }))

    expect(syncInput).toEqual({ receivables_refresh: true })
    expect(await screen.findByText(/Última sincronização:/)).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('informa quando a atualização completa do Bling falha sem reler o snapshot', async () => {
    const user = userEvent.setup()
    let snapshotReads = 0
    const dashboardSnapshotAdapter: DashboardSnapshotAdapter = {
      getSnapshot: async () => {
        snapshotReads += 1
        return snapshotAdapterFor().getSnapshot()
      },
    }
    const blingOAuthAdapter: BlingOAuthAdapter = {
      start: async () => ({ status: 'AUTHORIZING' }),
      status: async () => ({ status: 'CONNECTED' }),
      test: async () => ({ status: 'SUCCESS', page_record_count: 1 }),
      disconnect: async () => ({ status: 'NOT_CONFIGURED' }),
      sync: async () => ({ status: 'FAILED', error_code: 'BLING_NOT_CONNECTED', message: 'Autorize o Bling antes de atualizar.', receivables: { pages_read: 0, records_read: 0 }, payables: { pages_read: 0, records_read: 0 } }),
    }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} dashboardSnapshotAdapter={dashboardSnapshotAdapter} blingOAuthAdapter={blingOAuthAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })

    await user.click(screen.getByRole('button', { name: 'Atualizar dados da tela' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('Autorize o Bling antes de atualizar.')
    expect(snapshotReads).toBe(1)
  })

  it('explica quando falta acesso de leitura a Contas a Receber numa atualização parcial', async () => {
    const user = userEvent.setup()
    let snapshotReads = 0
    const dashboardSnapshotAdapter: DashboardSnapshotAdapter = {
      getSnapshot: async () => {
        snapshotReads += 1
        return snapshotAdapterFor('269080.1400').getSnapshot()
      },
    }
    const blingOAuthAdapter: BlingOAuthAdapter = {
      start: async () => ({ status: 'AUTHORIZING' }),
      status: async () => ({ status: 'CONNECTED' }),
      test: async () => ({ status: 'SUCCESS', page_record_count: 1 }),
      disconnect: async () => ({ status: 'NOT_CONFIGURED' }),
      sync: async () => ({ status: 'PARTIAL', error_code: 'BLING_API_SCOPE_INSUFFICIENT', message: 'O aplicativo Bling não tem permissão para consultar este recurso.', receivables: { pages_read: 0, records_read: 0 }, payables: { pages_read: 2, records_read: 10313 } }),
    }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} dashboardSnapshotAdapter={dashboardSnapshotAdapter} blingOAuthAdapter={blingOAuthAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })

    await user.click(screen.getByRole('button', { name: 'Atualizar dados da tela' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('O Bling recusou a leitura de Borderôs e Contas Financeiras')
    expect(screen.getByRole('alert')).toHaveTextContent('depois execute a atualização novamente para preencher o card')
    expect(snapshotReads).toBe(2)
  })

  it('explica que Recebidos depende da permissão de Borderôs', async () => {
    const user = userEvent.setup()
    const blingOAuthAdapter: BlingOAuthAdapter = {
      start: async () => ({ status: 'AUTHORIZING' }),
      status: async () => ({ status: 'CONNECTED' }),
      test: async () => ({ status: 'SUCCESS', page_record_count: 1 }),
      disconnect: async () => ({ status: 'NOT_CONFIGURED' }),
      sync: async () => ({ status: 'PARTIAL', error_code: 'BLING_RECEIVABLE_BORDERO_SCOPE_INSUFFICIENT', message: 'permission denied', receivables: { pages_read: 157, records_read: 15651 }, payables: { pages_read: 0, records_read: 0 } }),
    }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} blingOAuthAdapter={blingOAuthAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Atualizar dados da tela' }))
    expect(await screen.findByRole('alert')).toHaveTextContent('leitura de Borderôs')
    expect(screen.getByRole('alert')).toHaveTextContent('depois execute a atualização novamente para preencher o card')
  })

  it('não apresenta zero como valor confirmado quando não há dados do Bling', async () => {
    const dashboardSnapshotAdapter: DashboardSnapshotAdapter = {
      getSnapshot: async () => ({
        ...await snapshotAdapterFor().getSnapshot(),
        data_state: 'UNAVAILABLE',
        last_bling_sync_at: undefined,
        receivables: { value: '0.0000', count: 0, state: 'UNAVAILABLE', source_system: 'BLING + NUVEM_PAGO' },
        receivables_due_next_90_days: { value: '0.0000', count: 0, state: 'UNAVAILABLE', source_system: 'BLING + NUVEM_PAGO' },
        cash_flow: { inflows_next_30_days: { value: '0.0000', state: 'UNAVAILABLE', source_system: 'BLING' }, outflows_next_30_days: { value: '0.0000', state: 'UNAVAILABLE', source_system: 'BLING' }, inflows_next_60_days: { value: '0.0000', state: 'UNAVAILABLE', source_system: 'BLING' }, outflows_next_60_days: { value: '0.0000', state: 'UNAVAILABLE', source_system: 'BLING' } },
      }),
    }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} dashboardSnapshotAdapter={dashboardSnapshotAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    const receivablesCard = screen.getByText('A RECEBER').closest('article')
    expect(receivablesCard).toHaveTextContent('—')
    expect(receivablesCard).not.toHaveTextContent('R$ 0,00')
    expect(screen.getByText(/Última sincronização:/)).toHaveTextContent('Última sincronização: —')
  })

  it('não usa o total bancário mensal como substituto de TOTAL RECEBIDO', async () => {
    const dashboardSnapshotAdapter: DashboardSnapshotAdapter = {
      getSnapshot: async () => ({
        ...await snapshotAdapterFor().getSnapshot(),
        receipts_month: { value: '0.0000', state: 'CONFIRMED', source_system: 'BLING' },
        receivables_received: { state: 'UNAVAILABLE', source_system: 'BLING CONTAS A RECEBER' },
        receipt_rows: [],
      }),
    }
    const user = userEvent.setup()
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} dashboardSnapshotAdapter={dashboardSnapshotAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Contas a Receber' }))
    const receivedCard = screen.getByText('TOTAL RECEBIDO').closest('article')
    expect(receivedCard).toHaveTextContent('—')
    expect(receivedCard).not.toHaveTextContent('R$ 0,00')
    expect(receivedCard).toHaveTextContent('Recebimento não confirmado pela API · Itaú')
  })

  it('atualiza o painel ao voltar da área de Integrações', async () => {
    const user = userEvent.setup()
    let snapshotReads = 0
    const dashboardSnapshotAdapter: DashboardSnapshotAdapter = {
      getSnapshot: async () => {
        snapshotReads += 1
        return snapshotAdapterFor(snapshotReads === 1 ? '100.0000' : '125.0000').getSnapshot()
      },
    }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} dashboardSnapshotAdapter={dashboardSnapshotAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    expect(await screen.findByText('R$ 100,00')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Integrações' }))
    await screen.findByRole('heading', { name: 'Integrações' })
    await user.click(screen.getByRole('button', { name: 'Visão Executiva' }))

    expect(await screen.findByText('R$ 125,00')).toBeInTheDocument()
    expect(snapshotReads).toBe(2)
  })

  it('abre as linhas normalizadas pelo detalhe do card de recebíveis', async () => {
    const dashboardSnapshotAdapter: DashboardSnapshotAdapter = {
      getSnapshot: async () => ({
        ...await snapshotAdapterFor().getSnapshot(),
        receivable_rows: [{ customer: 'Cliente real', origin: 'Nuvem Pago', due_date: '2026-09-22', gross_value: '40.0000', net_value: '39.0000', status: 'PROJECTED' }],
      }),
    }
    const user = userEvent.setup()
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} dashboardSnapshotAdapter={dashboardSnapshotAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Contas a Receber' }))
    expect(await screen.findByRole('heading', { name: 'CONTAS A RECEBER' })).toBeInTheDocument()
    expect(screen.queryByText('Cliente real')).not.toBeInTheDocument()
    fireEvent.change(screen.getByLabelText('Data inicial dos recebíveis'), { target: { value: '2026-09-22' } })
    fireEvent.change(screen.getByLabelText('Data final dos recebíveis'), { target: { value: '2026-09-22' } })
    await user.click(screen.getByRole('button', { name: 'Ver detalhes: TOTAL A RECEBER' }))
    expect(await screen.findByRole('dialog', { name: 'TOTAL A RECEBER' })).toBeInTheDocument()
    expect(screen.getByText('Cliente real')).toBeInTheDocument()
    expect(screen.getByText('R$ 40,00')).toBeInTheDocument()
    expect(screen.getByText('PROJECTED')).toBeInTheDocument()
  })

  it('usa o período selecionado para os cards e abre as mesmas contas nos detalhes', async () => {
    vi.useFakeTimers({ now: new Date('2026-11-22T12:00:00-03:00'), toFake: ['Date'] })
    const user = userEvent.setup()
    const dashboardSnapshotAdapter: DashboardSnapshotAdapter = {
      getSnapshot: async () => ({
        ...await snapshotAdapterFor().getSnapshot(),
        payables: { value: '-100.0000', count: 4, state: 'CONFIRMED', source_system: 'BLING' },
        payables_due_next_90_days: { value: '-100.0000', count: 4, state: 'CONFIRMED', source_system: 'BLING' },
        payables_due_next_7_days: { value: '-40.0000', count: 2, state: 'CONFIRMED', source_system: 'BLING' },
        payable_rows: [
          { supplier: 'Fornecedor do período A', document: 'DOC-A', due_date: '2026-11-17', value: '-40.0000', status: '1' },
          { supplier: 'Fornecedor do período B', document: 'DOC-B', due_date: '2026-11-25', value: '-60.0000', status: '1' },
          { supplier: 'Fornecedor antigo de 2023', document: 'DOC-2023', due_date: '2023-11-25', value: '-9000.0000', status: '1' },
          { supplier: 'Título cancelado', document: 'DOC-C', due_date: '2026-11-18', value: '-999.0000', status: '5' },
          { supplier: 'Fornecedor vencido', document: 'DOC-D', due_date: '2026-11-05', value: '-10.0000', status: '1' },
          { supplier: 'Conta já paga', document: 'DOC-PAGO', due_date: '2026-11-04', value: '-5.0000', status: '2' },
        ],
        cash_flow: { inflows_next_30_days: { value: '100.0000', state: 'CONFIRMED', source_system: 'BLING' }, outflows_next_30_days: { value: '-100.0000', state: 'CONFIRMED', source_system: 'BLING' }, inflows_next_60_days: { value: '100.0000', state: 'CONFIRMED', source_system: 'BLING' }, outflows_next_60_days: { value: '-100.0000', state: 'CONFIRMED', source_system: 'BLING' } },
      }),
    }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} dashboardSnapshotAdapter={dashboardSnapshotAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    const executivePayablesCard = screen.getByText('A PAGAR').closest('article')
    expect(executivePayablesCard?.textContent).toContain('100,00')
    await user.click(screen.getByRole('button', { name: 'Contas a Pagar' }))
    fireEvent.change(screen.getByLabelText('Data inicial das contas a pagar'), { target: { value: '2026-11-17' } })
    fireEvent.change(screen.getByLabelText('Data final das contas a pagar'), { target: { value: '2026-11-25' } })
    const payableTotalCard = screen.getByText('TOTAL A PAGAR NA DATA').closest('article')
    expect(payableTotalCard).toHaveTextContent('-R$ 100,00')
    expect(payableTotalCard?.querySelector('.mocap-empty-value')).toHaveClass('mocap-negative-value')
    expect(screen.getByText('VENCE NA DATA').closest('article')).toHaveTextContent('2 contas')
    expect(screen.getByText('EM ATRASO NA DATA').closest('article')).toHaveTextContent('-R$ 40,00')
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Ver detalhes: TOTAL A PAGAR NA DATA' }))
    const details = screen.getByRole('dialog', { name: 'TOTAL A PAGAR NA DATA' })
    expect(within(details).getByText('Fornecedor do período A')).toBeInTheDocument()
    expect(within(details).getByText('Fornecedor do período B')).toBeInTheDocument()
    expect(within(details).queryByText('Fornecedor antigo de 2023')).not.toBeInTheDocument()
    expect(within(details).queryByText('Título cancelado')).not.toBeInTheDocument()
    expect(within(details).queryByText('Conta já paga')).not.toBeInTheDocument()
    expect(within(details).queryByText('Fornecedor vencido')).not.toBeInTheDocument()
    await user.click(within(details).getByRole('button', { name: 'Fechar detalhes' }))
    await user.click(screen.getByRole('button', { name: 'Ver detalhes: EM ATRASO NA DATA' }))
    const overdueDetails = screen.getByRole('dialog', { name: 'EM ATRASO NA DATA' })
    expect(within(overdueDetails).getByText('Fornecedor do período A')).toBeInTheDocument()
    expect(within(overdueDetails).queryByText('Fornecedor vencido')).not.toBeInTheDocument()
    expect(within(overdueDetails).queryByText('Conta já paga')).not.toBeInTheDocument()
    vi.useRealTimers()
  })

  it('mantém títulos sem categoria visíveis sem exibir o rótulo parcial', async () => {
    const user = userEvent.setup()
    const dashboardSnapshotAdapter: DashboardSnapshotAdapter = {
      getSnapshot: async () => ({
        ...await snapshotAdapterFor().getSnapshot(),
        data_state: 'PARTIAL',
        payables: { value: '-250.0000', count: 1, state: 'PARTIAL', source_system: 'BLING' },
        payable_rows: [{ supplier: 'Fornecedor real', document: 'DOC-1', due_date: '2026-11-17', value: '-250.0000', status: '1' }],
      }),
    }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} dashboardSnapshotAdapter={dashboardSnapshotAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Contas a Pagar' }))
    fireEvent.change(screen.getByLabelText('Data inicial das contas a pagar'), { target: { value: '2026-11-17' } })
    fireEvent.change(screen.getByLabelText('Data final das contas a pagar'), { target: { value: '2026-11-17' } })
    const payableTotalCard = screen.getByText('TOTAL A PAGAR NA DATA').closest('article')
    expect(payableTotalCard).toHaveTextContent('-R$ 250,00')
    expect(payableTotalCard).not.toHaveTextContent('Parcial')
    expect(screen.queryByText('Fornecedor real')).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Ver detalhes: TOTAL A PAGAR NA DATA' }))
    const dialog = screen.getByRole('dialog', { name: 'TOTAL A PAGAR NA DATA' })
    const row = within(dialog).getByText('Fornecedor real').closest('tr')
    expect(row).toHaveTextContent('DOC-1')
    expect(row).toHaveTextContent('2026-11-17')
    expect(row?.textContent).toContain('-')
    expect(row).toHaveTextContent('—')
    expect(row).toHaveTextContent('1')
  })

  it('navega por teclado até integrações e mantém campos com labels visíveis', async () => {
    const user = userEvent.setup()
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Integrações' }))
    expect(screen.getByRole('heading', { name: 'Integrações' })).toBeInTheDocument()
    expect(screen.getByLabelText(/Client ID/)).toBeInTheDocument()
    expect(screen.getAllByLabelText(/Client Secret/)).toHaveLength(1)
    expect(screen.getByRole('heading', { name: 'Nuvem Pago' })).toBeInTheDocument()
    expect(screen.getByText('Indisponível para confirmação financeira')).toBeInTheDocument()
    expect(screen.getByText('Tarifário configurado')).toBeInTheDocument()
    expect(screen.getByText('4,49% + R$ 0,35')).toBeInTheDocument()
    expect(screen.getByText('Na hora')).toBeInTheDocument()
  })

  it('navega do aviso para a tela de origem e mantém os controles de integração disponíveis', async () => {
    const user = userEvent.setup()
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: /Ver fluxo: Saldo projetado/ }))
    expect(screen.getByRole('heading', { name: 'FLUXO DE CAIXA' })).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Integrações' }))
    expect(screen.getByRole('heading', { name: 'Integrações' })).toBeInTheDocument()
    expect(screen.getAllByRole('button', { name: 'Conectar' })[0]).toBeEnabled()
    expect(screen.getAllByRole('button', { name: 'Testar conexão' })[0]).toBeEnabled()
    expect(screen.getByRole('button', { name: 'Salvar configuração' })).toBeEnabled()
    expect(screen.getAllByText(/autorização e sincronização continuam separadas/)).toHaveLength(1)
  })

  it('mantém cobertura estrutural de ajuda em todos os controles funcionais', async () => {
    const { container } = render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    const controls = [...container.querySelectorAll('button, input, select')]
    expect(controls.length).toBeGreaterThan(10)
    expect(controls.every((control) => control.closest('.tooltip'))).toBe(true)
    expect(Object.keys(tooltipCatalog).length).toBeGreaterThan(40)
    const user = userEvent.setup()
    await user.click(screen.getByRole('button', { name: 'Integrações' }))
    const integrationControls = [...container.querySelectorAll('button, input, select')]
    expect(integrationControls.every((control) => control.closest('.tooltip'))).toBe(true)
    const secrets = screen.getAllByLabelText(/Client Secret/)
    expect(secrets.every((secret) => secret.getAttribute('autocomplete') === 'new-password')).toBe(true)
  })

  it('mostra loading enquanto o bootstrap ainda não resolve', () => {
    const adapter: BootstrapAdapter = { getState: () => new Promise(() => undefined) }
    render(<App bootstrapAdapter={adapter} />)
    expect(screen.getByRole('heading', { name: 'Carregando estado local' })).toBeInTheDocument()
  })

  it('reflete bootstrap real e falha explicitamente no worker', async () => {
    const unavailable: BootstrapState = { ...connectedBootstrap, worker: { ...connectedBootstrap.worker, state: 'UNAVAILABLE' }, integrations: [{ provider: 'BLING', status: 'AUTH_ERROR' }, { provider: 'NUVEMSHOP', status: 'NOT_CONFIGURED' }, { provider: 'NUVEM_PAGO', status: 'UNAVAILABLE' }], error_code: 'WORKER_UNAVAILABLE', message: 'O serviço local ainda não está disponível.' }
    render(<App bootstrapAdapter={adapterFor(unavailable)} />)
    await screen.findByText(/WORKER_UNAVAILABLE/)
    await userEvent.click(screen.getByRole('button', { name: 'Integrações' }))
    expect(screen.getByText('Erro de autorização')).toBeInTheDocument()
    expect(screen.getByText('Indisponível para confirmação financeira')).toBeInTheDocument()
    expect(screen.getAllByText(/autorização e sincronização continuam separadas/)).toHaveLength(1)
  })

  it('salva a configuração Bling sem exibir o segredo na resposta', async () => {
    const user = userEvent.setup()
    let receivedSecret = ''
    const blingConfigAdapter: BlingConfigAdapter = { load: async () => ({ secret_configured: false }), save: async (input) => { receivedSecret = input.client_secret; return { client_id: input.client_id, redirect_uri: input.redirect_uri, secret_configured: true, status: 'NOT_CONFIGURED' } } }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} blingConfigAdapter={blingConfigAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Integrações' }))
    await user.clear(screen.getByLabelText(/Client ID/))
    await user.type(screen.getByLabelText(/Client ID/), 'client-123')
    await user.clear(screen.getAllByLabelText(/Redirect URI/)[0])
    await user.type(screen.getAllByLabelText(/Redirect URI/)[0], 'https://app.example.test/callback')
    await user.type(screen.getAllByLabelText(/Client Secret/)[0], 'secret-only-in-request')
    await user.click(screen.getByRole('button', { name: 'Salvar configuração' }))
    expect(receivedSecret).toBe('secret-only-in-request')
    expect(await screen.findByText('Configuração salva')).toBeInTheDocument()
    expect(screen.queryByText('secret-only-in-request')).not.toBeInTheDocument()
    expect(screen.getAllByLabelText(/Client Secret/)[0]).toHaveValue('')
    expect(screen.getAllByLabelText(/Client Secret/)[0]).toHaveAttribute('placeholder', '••••••••••••')
    expect(screen.getByLabelText(/Client ID/)).toHaveValue('client-123')
    expect(screen.getAllByLabelText(/Redirect URI/)[0]).toHaveValue('https://app.example.test/callback')
  })

  it('limpa o Client Secret do formulário quando a gravação é rejeitada', async () => {
    const user = userEvent.setup()
    const blingConfigAdapter: BlingConfigAdapter = { load: async () => ({ secret_configured: false }), save: async () => ({ secret_configured: false, error_code: 'BLING_CONFIG_REJECTED', message: 'A configuração não foi aceita.' }) }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} blingConfigAdapter={blingConfigAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Integrações' }))
    const secret = screen.getAllByLabelText(/Client Secret/)[0]
    await user.type(secret, 'secret-only-in-request')
    await user.click(screen.getByRole('button', { name: 'Salvar configuração' }))
    expect(await screen.findByText('BLING_CONFIG_REJECTED')).toBeInTheDocument()
    expect(secret).toHaveValue('')
  })

  it('recarrega a configuração pública do Bling sem preencher nem revelar o segredo', async () => {
    const blingConfigAdapter: BlingConfigAdapter = {
      load: async () => ({ client_id: 'saved-client-id', redirect_uri: 'https://app.example.test/callback', secret_configured: true, status: 'NOT_CONFIGURED' }),
      save: async () => ({ secret_configured: true }),
    }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} blingConfigAdapter={blingConfigAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await userEvent.click(screen.getByRole('button', { name: 'Integrações' }))
    expect(await screen.findByLabelText(/Client ID/)).toHaveValue('saved-client-id')
    expect(screen.getAllByLabelText(/Redirect URI/)[0]).toHaveValue('https://app.example.test/callback')
    expect(screen.getAllByLabelText(/Client Secret/)[0]).toHaveValue('')
    expect(screen.getAllByLabelText(/Client Secret/)[0]).toHaveAttribute('placeholder', '••••••••••••')
  })

  it('informa que o segredo do aplicativo Bling ainda precisa ser configurado', async () => {
    const blingConfigAdapter: BlingConfigAdapter = {
      load: async () => ({ client_id: '', redirect_uri: '', secret_configured: false, status: 'NOT_CONFIGURED' }),
      save: async () => ({ secret_configured: false }),
    }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} blingConfigAdapter={blingConfigAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await userEvent.click(screen.getByRole('button', { name: 'Integrações' }))
    expect(screen.getAllByLabelText(/Client Secret/)[0]).toHaveAttribute('placeholder', 'Informe o segredo do app')
    expect(screen.getByLabelText(/Client ID/)).toHaveValue('b30aa019864b8ca8b974331d6a07d07bc4eaa1ae')
    expect(screen.getAllByLabelText(/Redirect URI/)[0]).toHaveValue('https://majucau-bling-bridge.giselegalha.chatgpt.site/oauth/bling/callback')
  })

  it('salva Client ID e Redirect URI do Bling quando o Client Secret ainda está pendente', async () => {
    const user = userEvent.setup()
    const blingConfigAdapter: BlingConfigAdapter = {
      load: async () => ({ secret_configured: false }),
      save: async (input) => ({ client_id: input.client_id, redirect_uri: input.redirect_uri, secret_configured: false, status: 'NOT_CONFIGURED' }),
    }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} blingConfigAdapter={blingConfigAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Integrações' }))
    await user.click(screen.getByRole('button', { name: 'Salvar configuração' }))
    expect(await screen.findByText('Dados públicos salvos. Informe o Client Secret do aplicativo antes de conectar.')).toBeInTheDocument()
    expect(screen.getByLabelText(/Client ID/)).toHaveValue('b30aa019864b8ca8b974331d6a07d07bc4eaa1ae')
    expect(screen.getAllByLabelText(/Redirect URI/)[0]).toHaveValue('https://majucau-bling-bridge.giselegalha.chatgpt.site/oauth/bling/callback')
    expect(screen.getAllByLabelText(/Client Secret/)[0]).toHaveValue('')
  })

  it('mantém Parâmetros e Usuários em telas próprias sem inventar dados', async () => {
    const user = userEvent.setup()
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Parâmetros' }))
    expect(await screen.findByRole('heading', { name: 'PARÂMETROS' })).toBeInTheDocument()
    expect(screen.getByRole('table')).toHaveTextContent('Histórico do forecast')
    expect(screen.getByRole('table')).toHaveTextContent('24 meses')
    expect(screen.getByRole('heading', { name: 'MAPA DE PARÂMETROS' })).toBeInTheDocument()
    for (const group of ['Projeções', 'Investimentos', 'Estoque', 'Compras', 'Integrações']) expect(screen.getAllByText(group).length).toBeGreaterThan(0)
    expect(screen.queryByText('Confirmado')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /^Exportar/i })).not.toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Usuários' }))
    expect(await screen.findByRole('heading', { name: 'USUÁRIOS' })).toBeInTheDocument()
    expect(screen.getByRole('table')).toHaveTextContent('Consulta segura de usuários ainda não está disponível')
    expect(screen.getByRole('heading', { name: 'DISTRIBUIÇÃO DE PERFIS' })).toBeInTheDocument()
    const profileDistribution = screen.getByRole('heading', { name: 'DISTRIBUIÇÃO DE PERFIS' }).closest('.mocap-panel')
    expect(profileDistribution).toHaveTextContent('ADMIN')
    expect(profileDistribution).toHaveTextContent('DIRETORES')
    expect(profileDistribution).not.toHaveTextContent('FINANCEIRO')
    expect(profileDistribution).not.toHaveTextContent('OPERAÇÃO')
    expect(screen.queryByText('Ana Majucau')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /^Exportar/i })).not.toBeInTheDocument()
  })

  it('não oferece conexão direta da Nuvemshop nem solicita segredo', async () => {
    const user = userEvent.setup()
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Integrações' }))
    expect(await screen.findByRole('heading', { name: 'Nuvemshop' })).toBeInTheDocument()
    expect(screen.getByText('Conexão direta desativada')).toBeInTheDocument()
    expect(screen.getByText(/arquivos externos aprovados ou no Bling/)).toBeInTheDocument()
    expect(screen.queryByLabelText(/App ID/)).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Salvar configuração da Nuvemshop' })).not.toBeInTheDocument()
    expect(screen.getAllByLabelText(/Client Secret/)).toHaveLength(1)
  })

  it('só habilita o teste do Bling depois da autorização e libera nova tentativa após cancelamento', async () => {
    const user = userEvent.setup()
    const notConnected: BootstrapState = {
      ...connectedBootstrap,
      integrations: connectedBootstrap.integrations.map((item) => item.provider === 'BLING' ? { ...item, status: 'NOT_CONFIGURED' as const } : item),
    }
    const blingOAuthAdapter: BlingOAuthAdapter = {
      start: async () => ({ session_id: 'session-1', status: 'AUTHORIZING' }),
      status: async () => ({ session_id: 'session-1', status: 'CANCELLED', error_code: 'BLING_OAUTH_EXPIRED', message: 'A autorização expirou. Inicie a conexão novamente.' }),
      test: async () => ({ error_code: 'BLING_NOT_CONNECTED', message: 'Autorize o Bling antes de testar a conexão.', page_record_count: 0 }),
      disconnect: async () => ({ status: 'NOT_CONFIGURED' }),
      sync: async () => ({ status: 'FAILED', receivables: { pages_read: 0, records_read: 0 }, payables: { pages_read: 0, records_read: 0 } }),
    }
    render(<App bootstrapAdapter={adapterFor(notConnected)} blingOAuthAdapter={blingOAuthAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Integrações' }))
    expect(screen.getAllByRole('button', { name: 'Testar conexão' })[0]).toBeDisabled()
    expect(screen.getAllByRole('button', { name: 'Conectar' })[0]).toBeEnabled()
    await user.click(screen.getAllByRole('button', { name: 'Conectar' })[0])
    expect(await screen.findByText('A autorização expirou. Inicie a conexão novamente.')).toBeInTheDocument()
    expect(screen.getAllByRole('button', { name: 'Conectar' })[0]).toBeEnabled()
    expect(screen.getAllByRole('button', { name: 'Testar conexão' })[0]).toBeDisabled()
  })

  it('inicia OAuth no navegador externo e acompanha o retorno sanitizado', async () => {
    const user = userEvent.setup()
    let statusCalls = 0
    const blingOAuthAdapter: BlingOAuthAdapter = {
      start: async () => ({ session_id: 'session-1', status: 'AUTHORIZING', authorization_url: 'https://www.bling.com.br/authorize?...' }),
      status: async () => { statusCalls += 1; return { session_id: 'session-1', status: 'CONNECTED', message: 'Bling autorizado e testado com sucesso.' } },
      test: async () => ({ status: 'SUCCESS', page_record_count: 1 }),
      disconnect: async () => ({ status: 'NOT_CONFIGURED', message: 'Autorização removida.' }),
      sync: async () => ({ status: 'SUCCESS', receivables: { pages_read: 1, records_read: 1 }, payables: { pages_read: 1, records_read: 1 } }),
    }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} blingOAuthAdapter={blingOAuthAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Integrações' }))
    await user.click(screen.getAllByRole('button', { name: 'Conectar' })[0])
    expect(await screen.findByText('Bling autorizado e testado com sucesso.')).toBeInTheDocument()
    expect(statusCalls).toBeGreaterThan(0)
    expect(screen.queryByText('session-1')).not.toBeInTheDocument()
  })

  it('desconecta o Bling sem apagar os dados importados', async () => {
    const user = userEvent.setup()
    let disconnectCalls = 0
    const blingOAuthAdapter: BlingOAuthAdapter = {
      start: async () => ({ status: 'AUTHORIZING' }),
      status: async () => ({ status: 'CONNECTED' }),
      test: async () => ({ status: 'SUCCESS', page_record_count: 1 }),
      disconnect: async () => { disconnectCalls += 1; return { status: 'NOT_CONFIGURED', message: 'Autorização removida. Os dados importados foram preservados.' } },
      sync: async () => ({ status: 'SUCCESS', receivables: { pages_read: 1, records_read: 1 }, payables: { pages_read: 1, records_read: 1 } }),
    }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} blingOAuthAdapter={blingOAuthAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Integrações' }))
    await user.click(screen.getAllByRole('button', { name: 'Desconectar' })[0])
    expect(disconnectCalls).toBe(1)
    expect(await screen.findByText('Autorização removida. Os dados importados foram preservados.')).toBeInTheDocument()
    expect(screen.getAllByRole('button', { name: 'Desconectar' })[0]).toBeDisabled()
  })

  it('exige filtro explícito antes de executar a sincronização do Bling', async () => {
    const user = userEvent.setup()
    let receivedInput: Record<string, unknown> | null = null
    const blingOAuthAdapter: BlingOAuthAdapter = {
      start: async () => ({ status: 'AUTHORIZING' }),
      status: async () => ({ status: 'CONNECTED' }),
      test: async () => ({ status: 'SUCCESS', page_record_count: 1 }),
      disconnect: async () => ({ status: 'NOT_CONFIGURED' }),
      sync: async (input) => { receivedInput = input; return { status: 'SUCCESS', receivables: { pages_read: 2, records_read: 4 }, payables: { pages_read: 1, records_read: 2 } } },
    }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} blingOAuthAdapter={blingOAuthAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Integrações' }))
    await user.click(screen.getAllByRole('button', { name: 'Sincronizar agora' })[0])
    expect(screen.getByRole('region', { name: 'Sincronização filtrada do Bling' })).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Executar sincronização' }))
    expect(await screen.findByText('Filtro inválido')).toBeInTheDocument()
    expect(receivedInput).toBeNull()
    await user.selectOptions(screen.getByLabelText(/Tipo de data/), 'received')
    await user.type(screen.getByLabelText(/Data inicial/), '2026-09-01')
    await user.type(screen.getByLabelText(/Data final/), '2026-09-30')
    await user.click(screen.getByRole('button', { name: 'Executar sincronização' }))
    expect(receivedInput).toMatchObject({ received_date_from: '2026-09-01', received_date_to: '2026-09-30' })
    expect(await screen.findByText(/Recebíveis: 4 registro\(s\)/)).toBeInTheDocument()
  })

  it('valida a pasta de recebimentos e mostra somente o resumo sanitizado', async () => {
    const user = userEvent.setup()
    const blingPreviewAdapter: BlingPreviewAdapter = { preview: async () => ({ files: [{ name: 'recebidos.csv', sha256: 'a'.repeat(64), receipt_count: 3, error_count: 1 }], receipt_count: 3, error_count: 1, ignored_count: 0, issues: [{ file: 'recebidos.csv', line: 5, code: 'NOT_PAID', message: 'linha não importada' }] }) }
    const blingImportAdapter: BlingImportAdapter = { import: async () => ({ status: 'SUCCESS', records_read: 3, records_created: 3, records_updated: 0, records_failed: 0, ignored_count: 0, batch_id: 'batch-1' }) }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} blingPreviewAdapter={blingPreviewAdapter} blingImportAdapter={blingImportAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Integrações' }))
    await user.type(screen.getByLabelText('Pasta dos relatórios CSV'), 'C:\\imports\\bling')
    await user.click(screen.getByRole('button', { name: 'Validar pasta' }))
    expect(await screen.findByText('3 recebimento(s) válido(s)')).toBeInTheDocument()
    expect(screen.getByText(/1 linha\(s\) com atenção/)).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Importar e gravar' }))
    expect(await screen.findByText(/Lote SUCCESS/)).toBeInTheDocument()
  })

  it('atualiza o snapshot após importar dados do Bling, inclusive em lote parcial', async () => {
    const user = userEvent.setup()
    let snapshotReads = 0
    const dashboardSnapshotAdapter: DashboardSnapshotAdapter = {
      getSnapshot: async () => {
        snapshotReads += 1
        return snapshotAdapterFor(snapshotReads === 1 ? '100.0000' : '125.0000').getSnapshot()
      },
    }
    const blingPreviewAdapter: BlingPreviewAdapter = { preview: async () => ({ files: [{ name: 'recebidos.csv', sha256: 'a'.repeat(64), receipt_count: 3, error_count: 1 }], receipt_count: 3, error_count: 1, ignored_count: 0 }) }
    const blingImportAdapter: BlingImportAdapter = { import: async () => ({ status: 'PARTIAL', records_read: 3, records_created: 2, records_updated: 0, records_failed: 1, ignored_count: 0, batch_id: 'batch-partial' }) }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} dashboardSnapshotAdapter={dashboardSnapshotAdapter} blingPreviewAdapter={blingPreviewAdapter} blingImportAdapter={blingImportAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Integrações' }))
    await user.type(screen.getByLabelText('Pasta dos relatórios CSV'), 'C:\\imports\\bling')
    await user.click(screen.getByRole('button', { name: 'Validar pasta' }))
    await screen.findByText('3 recebimento(s) válido(s)')
    await user.click(screen.getByRole('button', { name: 'Importar e gravar' }))
    expect(await screen.findByText(/Lote PARTIAL/)).toBeInTheDocument()
    await waitFor(() => expect(snapshotReads).toBe(2))
    await user.click(screen.getByRole('button', { name: 'Visão Executiva' }))
    expect(await screen.findByText('R$ 125,00')).toBeInTheDocument()
  })

  it('não recarrega o snapshot quando a importação do Bling falha', async () => {
    const user = userEvent.setup()
    let snapshotReads = 0
    const dashboardSnapshotAdapter: DashboardSnapshotAdapter = {
      getSnapshot: async () => {
        snapshotReads += 1
        return snapshotAdapterFor().getSnapshot()
      },
    }
    const blingPreviewAdapter: BlingPreviewAdapter = { preview: async () => ({ files: [{ name: 'recebidos.csv', sha256: 'a'.repeat(64), receipt_count: 1, error_count: 0 }], receipt_count: 1, error_count: 0, ignored_count: 0 }) }
    const blingImportAdapter: BlingImportAdapter = { import: async () => ({ status: 'FAILED', records_read: 1, records_created: 0, records_updated: 0, records_failed: 1, ignored_count: 0, error_code: 'BLING_IMPORT_FAILED' }) }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} dashboardSnapshotAdapter={dashboardSnapshotAdapter} blingPreviewAdapter={blingPreviewAdapter} blingImportAdapter={blingImportAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Integrações' }))
    await user.type(screen.getByLabelText('Pasta dos relatórios CSV'), 'C:\\imports\\bling')
    await user.click(screen.getByRole('button', { name: 'Validar pasta' }))
    await screen.findByText('1 recebimento(s) válido(s)')
    await user.click(screen.getByRole('button', { name: 'Importar e gravar' }))
    expect(await screen.findByText('BLING_IMPORT_FAILED')).toBeInTheDocument()
    expect(snapshotReads).toBe(1)
  })

  it('atualiza o snapshot depois de uma sincronização Bling bem-sucedida', async () => {
    const user = userEvent.setup()
    let snapshotReads = 0
    const dashboardSnapshotAdapter: DashboardSnapshotAdapter = {
      getSnapshot: async () => {
        snapshotReads += 1
        return snapshotAdapterFor().getSnapshot()
      },
    }
    const blingOAuthAdapter: BlingOAuthAdapter = {
      start: async () => ({ status: 'AUTHORIZING' }),
      status: async () => ({ status: 'CONNECTED' }),
      test: async () => ({ status: 'SUCCESS', page_record_count: 1 }),
      disconnect: async () => ({ status: 'NOT_CONFIGURED' }),
      sync: async () => ({ status: 'SUCCESS', receivables: { pages_read: 1, records_read: 2 }, payables: { pages_read: 1, records_read: 1 } }),
    }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} dashboardSnapshotAdapter={dashboardSnapshotAdapter} blingOAuthAdapter={blingOAuthAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Integrações' }))
    await user.click(screen.getAllByRole('button', { name: 'Sincronizar agora' })[0])
    await user.type(screen.getByLabelText(/Data inicial/), '2026-09-01')
    await user.click(screen.getByRole('button', { name: 'Executar sincronização' }))
    expect(await screen.findByText(/Lote SUCCESS/)).toBeInTheDocument()
    await waitFor(() => expect(snapshotReads).toBe(2))
  })

  it('atualiza o snapshot após importar recebimentos futuros do Nuvem Pago', async () => {
    const user = userEvent.setup()
    let snapshotReads = 0
    const dashboardSnapshotAdapter: DashboardSnapshotAdapter = {
      getSnapshot: async () => {
        snapshotReads += 1
        return snapshotAdapterFor().getSnapshot()
      },
    }
    const futurePreviewAdapter: NuvemPagoFuturePreviewAdapter = { preview: async () => ({ files: [{ name: 'futuros.csv', sha256: 'b'.repeat(64), receivable_count: 1, rejected_row_count: 0 }], receivable_count: 1, error_count: 0, ignored_count: 0 }) }
    const futureImportAdapter: NuvemPagoFutureImportAdapter = { import: async () => ({ status: 'SUCCESS', records_read: 1, records_created: 1, records_updated: 0, records_failed: 0, ignored_count: 0 }) }
    render(<App bootstrapAdapter={adapterFor(connectedBootstrap)} dashboardSnapshotAdapter={dashboardSnapshotAdapter} futurePreviewAdapter={futurePreviewAdapter} futureImportAdapter={futureImportAdapter} />)
    await screen.findByRole('heading', { name: 'Visão Executiva' })
    await user.click(screen.getByRole('button', { name: 'Integrações' }))
    await user.type(screen.getByLabelText('Pasta dos recebimentos futuros'), 'C:\\imports\\nuvem-pago')
    await user.click(screen.getByRole('button', { name: 'Validar futuros' }))
    await screen.findByText('1 recebível(is) futuro(s) válido(s)')
    await user.click(screen.getByRole('button', { name: 'Importar futuros' }))
    expect(await screen.findByText(/Lote SUCCESS/)).toBeInTheDocument()
    await waitFor(() => expect(snapshotReads).toBe(2))
  })
})
