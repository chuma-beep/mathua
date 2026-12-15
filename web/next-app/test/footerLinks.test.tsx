import { render, screen, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import Footer from '../components/Footer'
import * as api from '../lib/api'
import * as auth from '../lib/auth'
import { CREATOR_LINKS, SUPPORT_URL } from '../lib/creatorLinks'

afterEach(() => {
  vi.restoreAllMocks()
})

// The footer is the one surface every page shares. A support link that points at
// the private dashboard, or a social profile that still has the old handle, is a
// site-wide mistake rather than a one-page one, so it is worth asserting here.
describe('the footer creator links', () => {
  it('opens the public support page, not the creator dashboard', () => {
    render(<Footer />)

    const support = screen.getByRole('link', { name: 'Support Mathua' })
    expect(support).toHaveAttribute('href', SUPPORT_URL)
    expect(support).toHaveAttribute('target', '_blank')
    expect(support).toHaveAttribute('rel', 'noreferrer')
    expect(support.getAttribute('href')).not.toContain('dashboard')
  })

  it('publishes every public profile beside the project links', () => {
    render(<Footer />)

    for (const link of CREATOR_LINKS) {
      const anchor = screen.getByRole('link', { name: link.label })
      expect(anchor).toHaveAttribute('href', link.href)
      expect(anchor).toHaveAttribute('target', '_blank')
      expect(anchor).toHaveAttribute('rel', 'noreferrer')
    }
  })

  it('links the Mathua account, not a personal profile, from the project resources', () => {
    render(<Footer />)

    const anchor = screen.getByRole('link', { name: 'Mathua on X' })
    expect(anchor).toHaveAttribute('href', 'https://x.com/mathua__')
    expect(anchor).toHaveAttribute('target', '_blank')
    expect(anchor).toHaveAttribute('rel', 'noreferrer')
  })

  it('shows Explore Mathua Plus for guests and hides it for owners and Plus members', async () => {
    const { unmount } = render(<Footer />)
    expect(screen.getByRole('link', { name: 'Explore Mathua Plus' })).toBeInTheDocument()
    unmount()

    vi.spyOn(auth, 'isLoggedIn').mockReturnValue(true)
    vi.spyOn(auth, 'getUserInfo').mockReturnValue({
      student_id: 'owner-1',
      name: 'Owner',
      username: 'owner',
      email: 'owner@mathua.com',
      role: 'owner',
      concepts_mastered: 0,
      current_streak: 0,
      level: 'Foundations',
      diagnostic_completed: false,
    })
    const { unmount: unmountOwner } = render(<Footer />)
    expect(screen.queryByRole('link', { name: 'Explore Mathua Plus' })).not.toBeInTheDocument()
    unmountOwner()

    vi.spyOn(auth, 'getUserInfo').mockReturnValue({
      student_id: 'contrib-1',
      name: 'Contributor',
      username: 'contributor',
      email: 'contrib@example.com',
      role: 'student',
      concepts_mastered: 0,
      current_streak: 0,
      level: 'Foundations',
      diagnostic_completed: false,
    })
    vi.spyOn(api, 'getEntitlements').mockResolvedValue({
      plan: 'premium',
      status: 'contributor',
      premium: true,
      capabilities: [],
      access_source: 'contributor',
    })
    render(<Footer />)
    await waitFor(() => {
      expect(screen.queryByRole('link', { name: 'Explore Mathua Plus' })).not.toBeInTheDocument()
    })
  })
})
