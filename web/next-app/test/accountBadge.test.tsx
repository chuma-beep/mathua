import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import AccountBadge, { resolveAccountBadge, resolveAdminAccountBadge } from '../components/AccountBadge'
import BillingSettings from '../components/settings/BillingSettings'
import PrivacySettings from '../components/settings/PrivacySettings'

describe('AccountBadge and opt-out controls', () => {
  it('resolves contributor and plus badges and omits owner and free accounts', () => {
    expect(
      resolveAccountBadge({
        plan: 'premium',
        status: 'owner',
        premium: true,
        access_source: 'owner',
        capabilities: [],
      }),
    ).toBeNull()
    expect(
      resolveAccountBadge({
        plan: 'premium',
        status: 'contributor',
        premium: true,
        contributor: true,
        capabilities: [],
      }),
    ).toBe('contributor')
    expect(
      resolveAccountBadge({
        plan: 'premium',
        status: 'active',
        premium: true,
        capabilities: [],
      }),
    ).toBe('plus')
    expect(
      resolveAccountBadge({
        plan: 'free',
        status: 'unknown',
        premium: false,
        capabilities: [],
      }),
    ).toBeNull()

    expect(resolveAdminAccountBadge('student', { active: true, access_source: 'contributor' })).toBe('contributor')
    expect(resolveAdminAccountBadge('student', { active: true, access_source: 'admin_grant' })).toBe('plus')
    expect(resolveAdminAccountBadge('owner', { active: true, access_source: 'owner' })).toBeNull()
    expect(resolveAdminAccountBadge('admin', { active: true, access_source: 'admin' })).toBeNull()
    expect(resolveAdminAccountBadge('student', { active: false, access_source: 'free' })).toBeNull()
  })

  it('renders 3D SVG emblems for Contributor and Plus and nothing when unset', () => {
    const { rerender, container } = render(<AccountBadge kind="contributor" />)
    const contribBadge = screen.getByRole('img', { name: 'Mathua Contributor' })
    expect(contribBadge.querySelector('svg')).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'Mathua Plus' }).querySelector('svg')).toBeInTheDocument()

    rerender(<AccountBadge kind="plus" compact />)
    const plusBadge = screen.getByRole('img', { name: 'Mathua Plus' })
    expect(plusBadge.querySelector('svg')).toBeInTheDocument()
    expect(screen.queryByRole('img', { name: 'Mathua Contributor' })).toBeNull()

    rerender(<AccountBadge kind="contributor" showLabel />)
    expect(screen.getByText('Contributor · Plus')).toBeInTheDocument()

    rerender(<AccountBadge kind={null} />)
    expect(container).toBeEmptyDOMElement()
  })

  it('lets contributors turn off their badge from Billing settings', () => {
    const onShowBadges = vi.fn()
    render(
      <BillingSettings
        billing={{
          configured: true,
          checkout_available: true,
          prices_approved: true,
          provider: 'paddle',
          plan: 'premium',
          status: 'contributor',
          source: 'contributor',
          message: 'Approved contributor access includes every Mathua Plus capability.',
        }}
        onBillingChange={vi.fn()}
        settings={{ show_badges: true }}
        onShowBadges={onShowBadges}
        highlightedId=""
      />,
    )

    expect(screen.getByRole('img', { name: 'Mathua Contributor' }).querySelector('svg')).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'Mathua Plus' }).querySelector('svg')).toBeInTheDocument()
    expect(screen.getByText('Contributor · Plus')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Hide my badge' }))
    expect(onShowBadges).toHaveBeenCalledWith(false)
  })

  it('lets learners toggle their account badge from Privacy settings', () => {
    const onShowBadges = vi.fn()
    render(
      <PrivacySettings
        settings={{ show_badges: false }}
        friendsEnabled={false}
        onLeaderboardPrivacy={vi.fn()}
        onFriendsVisibility={vi.fn()}
        onShowBadges={onShowBadges}
        highlightedId=""
      />,
    )

    expect(screen.getByRole('button', { name: 'Hide my badge' })).toHaveAttribute('aria-pressed', 'true')
    fireEvent.click(screen.getByRole('button', { name: 'Show my badge' }))
    expect(onShowBadges).toHaveBeenCalledWith(true)
  })
})
