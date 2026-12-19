import { describe, expect, it, vi, beforeEach } from 'vitest'
import { render, screen } from '@testing-library/react'
import AdminBillingInfrastructure from '../components/admin/billing-infrastructure'
import AdminBillingRevenue from '../components/admin/billing-revenue'
import { ADMIN_GROUPS, ADMIN_ITEMS, adminActiveHref } from '../components/admin/nav'
import { AdminInfrastructureSchema, AdminRevenueSchema, adminInfrastructure, adminRevenue } from '../lib/api'

vi.mock('../lib/api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../lib/api')>()),
  adminRevenue: vi.fn(),
  adminInfrastructure: vi.fn(),
}))

beforeEach(() => {
  vi.clearAllMocks()
  vi.mocked(adminRevenue).mockResolvedValue({
    generated_at: '2026-12-18T12:00:00Z',
    range: { from: '2026-11-19T12:00:00Z', to: '2026-12-18T12:00:00Z', days: 30 },
    previous_range: { from: '2026-10-20T00:00:00Z', to: '2026-11-18T23:59:59Z', days: 30 },
    labels: {
      actual_provider_reported: 'Verified provider webhooks or operator imports.',
      estimated_mrr: 'Active subscriptions times the configured price list.',
      daily_series: 'One point per UTC day and currency.',
      previous_period: 'The immediately preceding window of the same length.',
    },
    totals: [{
      currency: 'USD', gross_minor: 2000, refund_minor: 1000, chargeback_minor: 0,
      fee_minor: 100, net_minor: 900, payments: 2, refunds: 1, chargebacks: 0,
    }],
    previous_totals: [{
      currency: 'USD', gross_minor: 1000, refund_minor: 0, chargeback_minor: 0,
      fee_minor: 50, net_minor: 950, payments: 1, refunds: 0, chargebacks: 0,
    }],
    daily: [
      {
        day: '2026-11-19', currency: 'USD', gross_minor: 0, refund_minor: 0, chargeback_minor: 0,
        fee_minor: 0, net_minor: 0, payments: 0, refunds: 0, chargebacks: 0,
      },
      {
        day: '2026-12-18', currency: 'USD', gross_minor: 2000, refund_minor: 1000, chargeback_minor: 0,
        fee_minor: 100, net_minor: 900, payments: 2, refunds: 1, chargebacks: 0,
      },
    ],
    subscriptions: [{ price_id: 'pri_monthly', status: 'active', count: 2 }],
    mrr_estimate: {
      currency: 'USD', estimated_monthly_minor: 2000, active_subscriptions: 2,
      price_matched_subscriptions: 2, prices_configured: true, note: 'Estimate only.',
    },
    recent: [{
      id: 1, provider: 'paddle', provider_transaction_id: 'txn_1', kind: 'payment', status: 'completed',
      currency: 'USD', gross_minor: 1000, fee_minor: 50, net_minor: 950,
      occurred_at: '2026-12-18T10:00:00Z', student_id: 'stu_1', student_username: 'ada', student_name: 'Ada',
    }],
  })
  vi.mocked(adminInfrastructure).mockResolvedValue({
    generated_at: '2026-12-18T12:00:00Z',
    range: { from: '2026-11-19T12:00:00Z', to: '2026-12-18T12:00:00Z', days: 30 },
    labels: {
      actual_provider_reported: 'Imported provider billing records.',
      estimated: 'Configured rate card times measured usage.',
      allocated_per_user: 'Estimated total divided by active users.',
    },
    usage: {
      active_users: { free_registered: 10, plus_registered: 2, anonymous: 3, registered_total: 12 },
      totals: [],
      daily: [
        { day: '2026-12-18', metric: 'api_requests', value: 500 },
        { day: '2026-12-18', metric: 'ai_requests', value: 4 },
        { day: '2026-12-18', metric: 'ai_tokens', value: 1200 },
        { day: '2026-12-18', metric: 'quota_denials', value: 2 },
      ],
      active_daily: [
        { day: '2026-11-19', registered: 0, anonymous: 0, active: 0 },
        { day: '2026-12-18', registered: 12, anonymous: 3, active: 15 },
      ],
      gauges: [],
      summary: { api_requests: 500, ai_requests: 4, ai_tokens: 1200, db_queries: 800, quota_denials: 2 },
    },
    cost: {
      currency: 'USD',
      actual_provider_reported: { amount_minor: 12345, records: [] },
      estimated_monthly: {
        total_usd: 250.5, fixed_usd: 200.5, variable_usd: 50,
        breakdown: { fly_web: 132 }, inputs: { web_machines: 2 },
        rate_card: { FlyWebHourlyUSD: 0.0904 },
      },
      allocated_per_user: { cost_per_active_user_usd: 20.88, cost_per_paying_user_usd: 125.25 },
      monthly_budget_usd: 400,
      budget_exceeded: false,
    },
  })
})

describe('admin finance navigation and report contracts', () => {
  it('groups billing and infrastructure costs under Finance', () => {
    expect(ADMIN_GROUPS).toEqual(['Operate', 'Finance', 'Publish', 'Review'])
    expect(ADMIN_ITEMS.filter(item => item.group === 'Finance')).toMatchObject([
      { label: 'Billing & revenue', href: '/admin/billing' },
      { label: 'Infrastructure costs', href: '/admin/billing/costs' },
    ])
    expect(ADMIN_ITEMS.filter(item => item.href.startsWith('/admin/billing')).every(item => item.group === 'Finance')).toBe(true)
    expect(ADMIN_ITEMS.filter(item => item.group === 'Review').some(item => item.href.startsWith('/admin/billing'))).toBe(false)
  })

  it('marks only the most specific finance route active', () => {
    expect(adminActiveHref(ADMIN_ITEMS, '/admin/billing')).toBe('/admin/billing')
    expect(adminActiveHref(ADMIN_ITEMS, '/admin/billing/costs')).toBe('/admin/billing/costs')
  })

  it('accepts empty report arrays from the server', () => {
    const revenue = AdminRevenueSchema.safeParse({
      generated_at: '2026-12-18T12:00:00Z',
      range: { from: '2026-11-19T00:00:00Z', to: '2026-12-18T12:00:00Z', days: 30 },
      previous_range: { from: '2026-10-20T00:00:00Z', to: '2026-11-18T23:59:59Z', days: 30 },
      labels: {},
      totals: [],
      previous_totals: [],
      daily: [],
      subscriptions: [],
      mrr_estimate: {
        currency: 'USD', estimated_monthly_minor: 0, active_subscriptions: 0,
        price_matched_subscriptions: 0, prices_configured: false, note: '',
      },
      recent: [],
    })
    expect(revenue.success).toBe(true)

    const infrastructure = AdminInfrastructureSchema.safeParse({
      generated_at: '2026-12-18T12:00:00Z',
      range: { from: '2026-11-19', to: '2026-12-18', days: 30 },
      labels: {},
      usage: {
        active_users: { free_registered: 0, plus_registered: 0, anonymous: 0, registered_total: 0 },
        totals: [], daily: [], active_daily: [], gauges: [], summary: {},
      },
      cost: {
        currency: 'USD',
        actual_provider_reported: { amount_minor: 0, records: [] },
        estimated_monthly: {
          total_usd: 0, fixed_usd: 0, variable_usd: 0,
          breakdown: {}, inputs: {}, rate_card: {},
        },
        allocated_per_user: { cost_per_active_user_usd: 0, cost_per_paying_user_usd: 0 },
        monthly_budget_usd: 0,
        budget_exceeded: false,
      },
    })
    expect(infrastructure.success).toBe(true)
  })
})

describe('admin finance pages', () => {
  it('shows the revenue dashboard without loading infrastructure data', async () => {
    render(<AdminBillingRevenue />)
    await screen.findByRole('heading', { name: 'Payments and revenue' })
    expect(screen.getByText('Gross payments (USD)')).toBeTruthy()
    expect(screen.getAllByText('$20.00').length).toBeGreaterThan(0)
    expect(screen.getByText('@ada')).toBeTruthy()
    expect(screen.getByText('Daily cash flow')).toBeTruthy()
    expect(screen.getByText('Cumulative net revenue')).toBeTruthy()
    expect(adminRevenue).toHaveBeenCalledWith(30)
    expect(adminInfrastructure).not.toHaveBeenCalled()
  })

  it('shows the infrastructure dashboard without loading revenue data', async () => {
    render(<AdminBillingInfrastructure />)
    await screen.findByRole('heading', { name: 'Costs and usage' })
    expect(screen.getByText('Estimated cost breakdown')).toBeTruthy()
    expect(screen.getByText('Active learners')).toBeTruthy()
    expect(screen.getAllByText('$250.50').length).toBeGreaterThan(0)
    expect(screen.getAllByText('$123.45').length).toBeGreaterThan(0)
    expect(screen.getByText(/within the configured budget/)).toBeTruthy()
    expect(screen.getByText(/No provider usage samples are imported/)).toBeTruthy()
    expect(screen.getByText(/Neon compute, object-storage bytes and edge egress are missing/)).toBeTruthy()
    expect(adminInfrastructure).toHaveBeenCalledWith(30)
    expect(adminRevenue).not.toHaveBeenCalled()
  })

  it('clears the Neon usage warning when a Neon provider sample is imported', async () => {
    const base = await vi.mocked(adminInfrastructure)()
    vi.mocked(adminInfrastructure).mockResolvedValueOnce({
      ...base,
      imported_usage_samples: [{
        Provider: 'neon', Resource: 'postgres', Metric: 'compute_cu_hours', Value: 2,
      }],
    })
    render(<AdminBillingInfrastructure />)
    await screen.findByRole('heading', { name: 'Costs and usage' })
    expect(screen.queryByText(/Neon compute is still missing/)).toBeNull()
    expect(screen.getByText(/1 provider usage sample imported/)).toBeTruthy()
  })
})
