import { fireEvent, render, screen, within } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { DashboardMetric, DashboardSnapshot } from './bootstrap'
import { MockupDashboard } from './mockupDashboard'

const unavailable: DashboardMetric = { state: 'UNAVAILABLE' }

const snapshot: DashboardSnapshot = {
  as_of: '2026-11-15T12:00:00Z',
  data_state: 'PARTIAL',
  receivables: { value: '500.00', count: 2, state: 'CONFIRMED' },
  receivables_by_method: {
    pix: { value: '100.00', count: 1, state: 'CONFIRMED' },
    boleto: { value: '150.00', count: 1, state: 'CONFIRMED' },
    card: { value: '200.00', count: 1, state: 'CONFIRMED' },
    bank_deposit: { value: '0.00', count: 0, state: 'CONFIRMED' },
    digital_wallet: { value: '0.00', count: 0, state: 'CONFIRMED' },
    unclassified: { value: '50.00', count: 1, state: 'CONFIRMED' },
  },
  future_b2c: unavailable,
  receipts_month: { value: '125.00', count: 1, state: 'CONFIRMED' },
  receivables_received: { value: '125.00', count: 1, state: 'CONFIRMED', source_system: 'BLING CONTAS A RECEBER' },
  receivables_overdue: { value: '100.00', count: 1, state: 'CONFIRMED' },
  payables: unavailable,
  payables_due_today: unavailable,
  payables_overdue: unavailable,
  payables_due_next_7_days: unavailable,
  payments_month: unavailable,
  receivable_rows: [
    { customer: 'Cliente vencido', origin: 'Bling', payment_method: 'Cartão', due_date: '2026-11-14', gross_value: '100.00', net_value: '95.00', open_balance: '100.00', status: 'OPEN' },
    { customer: 'Cliente parcialmente pago', origin: 'Bling', payment_method: 'Boleto', due_date: '2026-11-13', gross_value: '120.00', net_value: '110.00', open_balance: '20.00', status: 'PARTIALLY_PAID' },
    { customer: 'Cliente futuro', origin: 'Nuvem Pago', payment_method: 'PIX', due_date: '2026-11-20', gross_value: '400.00', net_value: '380.00', status: 'PROJECTED' },
    { customer: 'Cliente já recebido', origin: 'Bling', payment_method: 'PIX', due_date: '2021-10-28', gross_value: '2100.00', net_value: '2100.00', status: 'PAID' },
  ],
  receipt_rows: [{ date: '2026-11-12', customer: 'Cliente que pagou', document: 'NF-125', method: 'PIX', value: '125.00' }],
  cash_movement_rows: [{ date: '2026-11-12', account: 'Itaú', origin: 'Recebimento', value: '999.99' }],
}

describe('T03 detalhes dos recebíveis', () => {
  it('abre a lista pelo card e mantém a tabela fora da tela principal', () => {
    render(<MockupDashboard screen="receivables" snapshot={snapshot} />)

    fireEvent.change(document.getElementById('mocap-receivable-from') as HTMLInputElement, { target: { value: '2026-11-20' } })
    fireEvent.change(document.getElementById('mocap-receivable-through') as HTMLInputElement, { target: { value: '2026-11-20' } })
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Ver detalhes: TOTAL A RECEBER' }))

    const dialog = screen.getByRole('dialog', { name: 'TOTAL A RECEBER' })
    expect(within(dialog).getByText('Cliente futuro')).toBeInTheDocument()
    expect(within(dialog).queryByText('Cliente vencido')).not.toBeInTheDocument()
  })

  it('filtra card e detalhe de atraso pelo intervalo De/Até e pela data atual', () => {
    vi.useFakeTimers({ now: new Date('2026-11-22T12:00:00-03:00'), toFake: ['Date'] })
    render(<MockupDashboard screen="receivables" snapshot={snapshot} />)
    fireEvent.change(document.getElementById('mocap-receivable-from') as HTMLInputElement, { target: { value: '2026-11-10' } })
    fireEvent.change(document.getElementById('mocap-receivable-through') as HTMLInputElement, { target: { value: '2026-11-15' } })
    expect(screen.getByText('EM ATRASO').closest('article')).toHaveTextContent('R$ 120,00')
    fireEvent.click(screen.getByRole('button', { name: 'Ver detalhes: EM ATRASO' }))

    const dialog = screen.getByRole('dialog', { name: 'EM ATRASO' })
    expect(within(dialog).getByText('Cliente vencido')).toBeInTheDocument()
    expect(within(dialog).getByText('Cliente parcialmente pago')).toBeInTheDocument()
    expect(within(dialog).getByText('R$ 20,00')).toBeInTheDocument()
    expect(within(dialog).queryByText('Cliente futuro')).not.toBeInTheDocument()
    expect(within(dialog).queryByText('Cliente já recebido')).not.toBeInTheDocument()
    expect(dialog).toHaveTextContent('2026-11-10 a 2026-11-15')
    expect(dialog).toHaveTextContent('R$ 120,00')
    expect(dialog).toHaveTextContent('Saldo restante')
    vi.useRealTimers()
  })

  it('não substitui saldo restante ausente pelo valor líquido original', () => {
    const incompleteSnapshot = {
      ...snapshot,
      receivable_rows: [{ customer: 'Cliente sem saldo na extração', origin: 'Bling', due_date: '2026-11-14', gross_value: '100.00', net_value: '95.00', status: 'PARTIALLY_PAID' }],
    }
    render(<MockupDashboard screen="receivables" snapshot={incompleteSnapshot} />)
    fireEvent.change(document.getElementById('mocap-receivable-from') as HTMLInputElement, { target: { value: '2026-11-10' } })
    fireEvent.change(document.getElementById('mocap-receivable-through') as HTMLInputElement, { target: { value: '2026-11-15' } })
    expect(screen.getByText('EM ATRASO').closest('article')?.querySelector('.mocap-empty-value')).toHaveTextContent('—')
  })

  it('abre Total recebido com o relatório de Contas a Receber e o mesmo valor líquido do card', () => {
    render(<MockupDashboard screen="receivables" snapshot={snapshot} />)
    fireEvent.change(document.getElementById('mocap-receivable-from') as HTMLInputElement, { target: { value: '2026-11-12' } })
    fireEvent.change(document.getElementById('mocap-receivable-through') as HTMLInputElement, { target: { value: '2026-11-12' } })
    expect(screen.getByText((_, element) => element?.classList.contains('mocap-empty-value') === true && element.textContent?.includes('125,00') === true)).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Ver detalhes: TOTAL RECEBIDO' }))

    const dialog = screen.getByRole('dialog', { name: 'TOTAL RECEBIDO' })
    expect(within(dialog).getByText('Cliente que pagou')).toBeInTheDocument()
    expect(within(dialog).getByText('NF-125')).toBeInTheDocument()
    expect(within(dialog).getByText('PIX')).toBeInTheDocument()
    expect(within(dialog).getByText(/R\$\s*125,00/)).toBeInTheDocument()
    expect(within(dialog).getByText(/relatório Contas a Receber/i)).toBeInTheDocument()
  })

  it('não mostra zero quando a API ainda não confirmou recebimentos', () => {
    const pendingSnapshot = {
      ...snapshot,
      receivables_received: unavailable,
      receipt_rows: undefined,
    }
    render(<MockupDashboard screen="receivables" snapshot={pendingSnapshot} />)

    const card = screen.getByText('TOTAL RECEBIDO').closest('article')
    expect(card).toHaveTextContent('—')
    expect(card).toHaveTextContent('Recebimento não confirmado pela API')
    expect(card).not.toHaveTextContent('R$ 0,00')
  })

  it('permite fechar o detalhe', () => {
    render(<MockupDashboard screen="receivables" snapshot={snapshot} />)
    fireEvent.click(screen.getByRole('button', { name: 'Ver detalhes: TOTAL A RECEBER' }))
    fireEvent.click(screen.getByRole('button', { name: 'Fechar detalhes' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('explica a composição líquida por forma de recebimento na data selecionada', () => {
    render(<MockupDashboard screen="receivables" snapshot={snapshot} />)
    fireEvent.change(document.getElementById('mocap-receivable-from') as HTMLInputElement, { target: { value: '2026-11-20' } })
    fireEvent.change(document.getElementById('mocap-receivable-through') as HTMLInputElement, { target: { value: '2026-11-20' } })

    expect(screen.getByText(/Valor líquido agrupado pelo tipo de pagamento cadastrado no Bling/)).toBeInTheDocument()
    expect(screen.getAllByText('R$ 380,00').length).toBeGreaterThanOrEqual(2)
    expect(document.querySelector('.mocap-donut')).toHaveClass('has-data')
    expect(screen.getByText('Não identificados')).toBeInTheDocument()
    expect(screen.getByText(/títulos cujo tipo de pagamento não veio informado/i)).toBeInTheDocument()
    expect(screen.queryByText('Confirmado:')).not.toBeInTheDocument()
  })

  it('mostra os mesmos totais líquidos da data nos cards por forma de pagamento', () => {
    render(<MockupDashboard screen="receivables" snapshot={snapshot} />)
    fireEvent.change(document.getElementById('mocap-receivable-from') as HTMLInputElement, { target: { value: '2026-11-20' } })
    fireEvent.change(document.getElementById('mocap-receivable-through') as HTMLInputElement, { target: { value: '2026-11-20' } })

    const lowerCards = document.querySelector('.mocap-lower-cards')
    const valueFor = (label: string) => [...(lowerCards?.querySelectorAll('article') ?? [])]
      .find((card) => card.querySelector('.mocap-card-label')?.textContent === label)
      ?.querySelector('.mocap-empty-value')?.textContent
    expect(valueFor('PIX')).toContain('380,00')
    expect(valueFor('BOLETOS')).toContain('0,00')
    expect(valueFor('CARTÃO')).toContain('0,00')
  })

  it('mantém os três cards por forma de recebimento e não exibe cards sem uso definido', () => {
    render(<MockupDashboard screen="receivables" snapshot={snapshot} />)

    for (const label of ['PIX', 'BOLETOS', 'CARTÃO']) {
      expect(screen.getAllByText(label).length).toBeGreaterThan(0)
      fireEvent.click(screen.getByRole('button', { name: `Ver detalhes: ${label}` }))
      expect(screen.getByRole('dialog', { name: label })).toBeInTheDocument()
      fireEvent.click(screen.getByRole('button', { name: 'Fechar detalhes' }))
    }
    expect(screen.queryByText('AMBÍGUOS')).not.toBeInTheDocument()
    expect(screen.queryByText('CHARGEBACKS')).not.toBeInTheDocument()
  })

  it('espelha na T01 a distribuição líquida da T03 a partir de Contas a Receber', () => {
    const { rerender } = render(<MockupDashboard screen="receivables" snapshot={snapshot} />)
    fireEvent.change(document.getElementById('mocap-receivable-from') as HTMLInputElement, { target: { value: '2026-11-20' } })
    fireEvent.change(document.getElementById('mocap-receivable-through') as HTMLInputElement, { target: { value: '2026-11-20' } })
    const t03 = document.querySelector('.mocap-receivables-middle .mocap-distribution')?.textContent
    rerender(<MockupDashboard screen="executive" snapshot={snapshot} />)
    const t01 = document.querySelector('.mocap-distribution')?.textContent
    expect(t03?.replace(/\u00a0/g, ' ')).toContain('R$ 380,00')
    expect(t01).toContain('DISTRIBUIÇÃO DOS RECEBÍVEIS')
    expect(t01).toContain('PIX')
    expect(t01?.replace(/\u00a0/g, ' ')).toContain('R$ 380,00')
  })
})
