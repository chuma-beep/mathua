import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import UpgradePage from '../app/upgrade/page'

const api = vi.hoisted(() => ({
  getEntitlements: vi.fn(),
  getBillingStatus: vi.fn(),
  requestCheckout: vi.fn(),
  getConfig: vi.fn(),
}))

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return { ...mod, ...api }
})

vi.mock('../hooks/useAuthState', () => ({
  useAuthState: () => ({ loggedIn: true, user: { student_id: 's1', name: 'Ada' } }),
}))
vi.mock('../components/Header', () => ({ default: () => <header /> }))
vi.mock('../components/Footer', () => ({ default: () => <footer /> }))
vi.mock('../components/SectionHeader', () => ({
  default: ({ label, title }: { label: string; title: string }) => (
    <header>
      <p>{label}</p>
      <h1>{title}</h1>
    </header>
  ),
}))
vi.mock('next/link', () => ({
  default: ({ href, children, ...rest }: { href: string; children: React.ReactNode }) => (
    <a href={href} {...rest}>{children}</a>
  ),
}))

beforeEach(() => {
  vi.clearAllMocks()
  api.getConfig.mockResolvedValue({
    plus_pricing: {
      currency: 'USD',
      monthly_minor: 1000,
      annual_minor: 8400,
      annual_monthly_equivalent_minor: 700,
      savings_percent: 30,
      annual_billed_upfront: true,
      trial_days: 0,
    },
  })
  api.getBillingStatus.mockResolvedValue({
    configured: false,
    checkout_available: false,
    prices_approved: false,
    provider: 'manual',
    plan: 'free',
    status: 'unknown',
    source: '',
    message: 'Billing is not open in this build.',
  })
})

describe('Mathua Plus upgrade page', () => {
  it('shows the free and Plus boundary with the published price', async () => {
    api.getEntitlements.mockResolvedValue({
      plan: 'free',
      status: 'active',
      premium: false,
      access_source: 'free',
      capabilities: ['core_learning', 'practice'],
    })
    render(<UpgradePage />)
    expect(await screen.findByText('The learning loop')).toBeTruthy()
    expect(screen.getByText('Reasoning Lab')).toBeTruthy()
    expect(screen.getByText('Register interest')).toBeTruthy()
    expect(screen.getByText('$10')).toBeTruthy()
    expect(screen.queryByText('$6')).toBeNull()
    expect(screen.getByText(/No free trial/i)).toBeTruthy()
  })

  it('shows contributor access without a subscription', async () => {
    api.getEntitlements.mockResolvedValue({
      plan: 'premium',
      status: 'contributor',
      premium: true,
      contributor: true,
      access_source: 'contributor',
      capabilities: ['core_learning', 'reasoning_lab', 'readiness_retention', 'course_mapper'],
    })
    render(<UpgradePage />)
    expect(await screen.findByText('Contributor access')).toBeTruthy()
    expect(screen.getByText(/There is no subscription and no charge/i)).toBeTruthy()
    expect(screen.getByText('Open Reasoning Lab')).toBeTruthy()
    expect(screen.queryByText('Register interest')).toBeNull()
  })

  it('records interest without pretending a checkout exists', async () => {
    api.getEntitlements.mockResolvedValue({
      plan: 'free',
      status: 'active',
      premium: false,
      capabilities: ['core_learning'],
    })
    api.requestCheckout.mockRejectedValue(Object.assign(new Error('Billing is not open'), { status: 503 }))
    render(<UpgradePage />)
    fireEvent.click(await screen.findByText('Register interest'))
    expect(await screen.findByText(/Your interest was recorded and no payment was taken/i)).toBeTruthy()
  })
})
