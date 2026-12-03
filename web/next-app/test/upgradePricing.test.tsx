import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'

const requestCheckoutMock = vi.fn()
const getConfigMock = vi.fn()

vi.mock('next/navigation', () => ({
  useRouter: () => ({ push: vi.fn(), replace: vi.fn() }),
  usePathname: () => '/upgrade',
}))

vi.mock('../components/Header', () => ({ default: () => <header /> }))
vi.mock('../components/Footer', () => ({ default: () => <footer /> }))
vi.mock('../components/SectionHeader', () => ({
  default: ({ title }: { title: string }) => <h1>{title}</h1>,
}))

vi.mock('../hooks/useAuthState', () => ({
  useAuthState: () => ({ loggedIn: true, user: { student_id: 's1' } }),
}))

vi.mock('../lib/api', () => ({
  getConfig: (...a: unknown[]) => getConfigMock(...a),
  getEntitlements: () => Promise.resolve({ premium: false, contributor: false, status: 'free' }),
  getBillingStatus: () =>
    Promise.resolve({
      plan: 'free',
      status: 'active',
      checkout_available: true,
      message: 'Paddle sandbox checkout is enabled for testing.',
    }),
  getErrorMessage: (err: unknown) => (err instanceof Error ? err.message : 'failed'),
  requestCheckout: (...a: unknown[]) => requestCheckoutMock(...a),
}))

import UpgradePage from '../app/upgrade/page'

const pricing = {
  currency: 'USD',
  monthly_minor: 1000,
  annual_minor: 8400,
  annual_monthly_equivalent_minor: 700,
  savings_percent: 30,
  annual_billed_upfront: true,
  trial_days: 0,
}

describe('Plus pricing page', () => {
  beforeEach(() => {
    requestCheckoutMock.mockReset()
    requestCheckoutMock.mockResolvedValue({ checkout_url: 'https://sandbox-checkout.paddle.com/x' })
    getConfigMock.mockReset()
    getConfigMock.mockResolvedValue({ plus_pricing: pricing })
  })

  it('shows the monthly price and a monthly and annual choice', async () => {
    render(<UpgradePage />)
    expect(await screen.findByText('$10')).toBeTruthy()
    expect(screen.getByRole('button', { name: /Monthly/ })).toBeTruthy()
    expect(screen.getByRole('button', { name: /Annual/ })).toBeTruthy()
    expect(screen.getByText(/Billed every month/)).toBeTruthy()
  })

  it('shows the annual price, the monthly equivalent and the saving', async () => {
    render(<UpgradePage />)
    fireEvent.click(await screen.findByRole('button', { name: /Annual/ }))
    expect(await screen.findByText('$84')).toBeTruthy()
    expect(screen.getByText(/\$7 a month equivalent/)).toBeTruthy()
    expect(screen.getByText(/Save 30%/)).toBeTruthy()
  })

  it('discloses that the annual price is collected once a year', async () => {
    render(<UpgradePage />)
    fireEvent.click(await screen.findByRole('button', { name: /Annual/ }))
    expect(await screen.findByText(/billed \$84 once a year/)).toBeTruthy()
  })

  it('sends the selected plan and no amount', async () => {
    render(<UpgradePage />)
    fireEvent.click(await screen.findByRole('button', { name: /Annual/ }))
    fireEvent.click(await screen.findByRole('button', { name: /Continue with annual/ }))
    await waitFor(() => expect(requestCheckoutMock).toHaveBeenCalledWith('annual'))
    expect(requestCheckoutMock.mock.calls[0]).toHaveLength(1)
  })

  it('states that there is no trial and never promises a seven-day one', async () => {
    render(<UpgradePage />)
    await screen.findByText('$10')
    expect(screen.getByText(/No free trial/)).toBeTruthy()
    expect(screen.queryByText(/7-day/i)).toBeNull()
  })

  it('stacks the comparison into one column on small screens', async () => {
    render(<UpgradePage />)
    await screen.findByText('$10')
    expect(document.querySelector('.grid.lg\\:grid-cols-2')).toBeTruthy()
  })
})
