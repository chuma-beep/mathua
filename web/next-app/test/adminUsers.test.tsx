import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import AdminUsersPage from '../app/admin/users/page'
import { createAdminMessage, grantAdminUserPlus, revokeAdminUserPlus, searchAdminUsers } from '../lib/api'
import type { AdminUser } from '../lib/api'

vi.mock('next/navigation', () => ({
  usePathname: () => '/admin/users',
}))

vi.mock('../lib/api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../lib/api')>()),
  searchAdminUsers: vi.fn(),
  setUserRole: vi.fn(),
  grantAdminUserPlus: vi.fn(),
  revokeAdminUserPlus: vi.fn(),
  createAdminMessage: vi.fn(),
}))

vi.mock('../hooks/useAdminMe', () => ({
  useAdminMe: () => ({
    me: { id: 'root', role: 'owner', permissions: ['admin.access'], assignable_roles: ['admin'] },
    loading: false,
    can: () => true,
    isStaff: true,
  }),
}))

vi.mock('../hooks/useAuthState', () => ({
  useAuthState: () => ({ user: { student_id: 's1' }, loading: false }),
}))

vi.mock('../components/app-shell', () => ({
  default: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
}))
vi.mock('../components/Footer', () => ({ default: () => <footer /> }))

function user(over: Partial<AdminUser> & { id: string }): AdminUser {
  return {
    name: 'Ada',
    username: 'ada',
    email: 'ada@example.com',
    role: 'student',
    created_at: '2026-02-03T04:05:06Z',
    has_password: true,
    ...over,
  }
}

beforeEach(() => {
  vi.clearAllMocks()
  vi.mocked(searchAdminUsers).mockResolvedValue({
    users: [
      user({
        id: 's1',
        avatar: { avatar_dicebear: { style: 'notionists', seed: 'ada-seed' } },
        league_tier: 'platinum',
        xp_total: 420,
        last_seen_at: '2026-11-20T18:30:00Z',
        device: 'mobile',
        country: 'NG',
      }),
      user({ id: 's2', name: 'Bob', username: 'bob', email: 'bob@example.com', role: 'owner' }),
    ],
  })
})

describe('the account list', () => {
  it('draws the picture each account chose and an initial when it has none', async () => {
    render(<AdminUsersPage />)
    await screen.findByText('Ada')

    const picked = screen.getByRole('img', { name: 'Ada avatar' })
    expect(picked.getAttribute('src')).toBe('https://api.dicebear.com/10.x/notionists/svg?seed=ada-seed')

    // No upload and no pick: the generated initial is still an avatar, not a gap.
    expect(screen.getByLabelText('Bob avatar')).toBeTruthy()
    // Earned league border renders around the user's PFP in /admin/users too.
    expect(document.querySelector('[data-league-frame="platinum"]')).toBeTruthy()
  })

  it('shows when the account joined without opening it', async () => {
    render(<AdminUsersPage />)
    await screen.findByText('Ada')

    const joined = document.querySelector('time[datetime="2026-02-03T04:05:06Z"]')
    expect(joined).toBeTruthy()
    expect(joined?.textContent).toMatch(/Joined/)
    expect(joined?.textContent).not.toContain('2026-02-03T')
  })

  it('names the role in language a reader understands rather than the storage value', async () => {
    render(<AdminUsersPage />)
    await screen.findByText('Ada')

    expect(screen.getAllByText('learner').length).toBeGreaterThan(0)
    expect(screen.getAllByText('owner').length).toBeGreaterThan(0)
  })

  it('shows the last visit, device class and country without opening the account', async () => {
    render(<AdminUsersPage />)
    await screen.findByText('Ada')

    const seen = document.querySelector('time[datetime="2026-11-20T18:30:00Z"]')
    expect(seen).toBeTruthy()
    expect(seen?.textContent).toMatch(/Last seen/)
    expect(seen?.textContent).not.toContain('2026-11-20T')
    expect(screen.getByText('mobile')).toBeTruthy()
    expect(screen.getByText('Nigeria')).toBeTruthy()
  })

  it('lets an administrator grant and revoke Plus directly from the user list', async () => {
    vi.mocked(searchAdminUsers).mockResolvedValue({
      users: [
        user({
          id: 's3',
          name: 'Grace',
          username: 'grace',
          email: 'grace@example.com',
          plus: { active: false, access_source: 'free', can_grant: true, can_revoke: false },
        }),
        user({
          id: 's4',
          name: 'Emmy',
          username: 'emmy',
          email: 'emmy@example.com',
          plus: { active: true, access_source: 'admin_grant', can_grant: false, can_revoke: true },
        }),
      ],
    })
    vi.mocked(grantAdminUserPlus).mockResolvedValue({
      user_id: 's3',
      changed: true,
      plus: { active: true, access_source: 'admin_grant', can_grant: false, can_revoke: true },
    })
    vi.mocked(revokeAdminUserPlus).mockResolvedValue({
      user_id: 's4',
      changed: true,
      plus: { active: false, access_source: 'free', can_grant: true, can_revoke: false },
    })

    render(<AdminUsersPage />)
    await screen.findByText('Grace')

    fireEvent.click(screen.getByRole('button', { name: 'Grant Plus' }))
    fireEvent.change(screen.getByLabelText('Duration'), { target: { value: '90' } })
    fireEvent.change(screen.getByLabelText('Audit note (optional)'), { target: { value: 'Supporter' } })
    const confirmButtons = screen.getAllByRole('button', { name: 'Grant Plus' })
    fireEvent.click(confirmButtons[confirmButtons.length - 1])

    await waitFor(() => {
      expect(grantAdminUserPlus).toHaveBeenCalledWith('s3', { duration_days: 90, reason: 'Supporter' })
    })

    fireEvent.click(screen.getByRole('button', { name: 'Revoke Plus' }))
    const revokeButtons = screen.getAllByRole('button', { name: 'Revoke Plus' })
    fireEvent.click(revokeButtons[revokeButtons.length - 1])

    await waitFor(() => {
      expect(revokeAdminUserPlus).toHaveBeenCalledWith('s4', '')
    })
  })

  it('shows who has hidden their badge and filters the list by it', async () => {
    vi.mocked(searchAdminUsers).mockResolvedValue({
      users: [
        user({ id: 's1', name: 'Ada', email: 'ada@example.com', show_badges: false }),
        user({ id: 's2', name: 'Bob', email: 'bob@example.com' }),
      ],
    })

    render(<AdminUsersPage />)
    await screen.findByText('Ada')

    expect(screen.getAllByText('Hidden').length).toBeGreaterThan(0)
    expect(screen.getAllByText('Shown').length).toBeGreaterThan(0)

    fireEvent.change(screen.getByLabelText('Badge visibility'), { target: { value: 'hidden' } })
    await waitFor(() => {
      expect(searchAdminUsers).toHaveBeenCalledWith('', 'hidden')
    })
  })

  it('shows the contributor and Plus emblems beside account names', async () => {
    vi.mocked(searchAdminUsers).mockResolvedValue({
      users: [
        user({
          id: 'c1',
          name: 'Cora',
          plus: { active: true, access_source: 'contributor', can_grant: false, can_revoke: false },
        }),
        user({
          id: 'p1',
          name: 'Pat',
          plus: { active: true, access_source: 'admin_grant', can_grant: false, can_revoke: true },
        }),
      ],
    })

    render(<AdminUsersPage />)
    await screen.findByText('Cora')
    expect(screen.getByRole('img', { name: 'Mathua Contributor' }).querySelector('svg')).toBeInTheDocument()
    expect(screen.getAllByRole('img', { name: 'Mathua Plus' })).toHaveLength(2)
  })

  it('lets an administrator send a direct message from the user list', async () => {
    vi.mocked(searchAdminUsers).mockResolvedValue({
      users: [
        user({
          id: 's3',
          name: 'Grace',
          username: 'grace',
          email: 'grace@example.com',
        }),
      ],
    })
    vi.mocked(createAdminMessage).mockResolvedValue({
      thread: {
        id: 'thr_1',
        student_id: 's3',
        student_name: 'Grace',
        subject: 'Hello Grace',
        status: 'open',
        admin_unread: 0,
        student_unread: 1,
        last_message_at: '2026-12-16T12:00:00Z',
        last_sender_role: 'admin',
        last_preview: 'Welcome aboard.',
        message_count: 1,
        created_at: '2026-12-16T12:00:00Z',
        updated_at: '2026-12-16T12:00:00Z',
      },
      messages: [],
    })

    render(<AdminUsersPage />)
    await screen.findByText('Grace')

    fireEvent.click(screen.getByRole('button', { name: 'Message' }))
    const subjectInput = screen.getByLabelText('Subject')
    subjectInput.focus()
    expect(document.activeElement).toBe(subjectInput)
    fireEvent.change(subjectInput, { target: { value: 'H' } })
    expect(document.activeElement).toBe(subjectInput)
    fireEvent.change(subjectInput, { target: { value: 'Hello Grace' } })
    expect(document.activeElement).toBe(subjectInput)

    const bodyInput = screen.getByLabelText('Message')
    bodyInput.focus()
    fireEvent.change(bodyInput, { target: { value: 'W' } })
    expect(document.activeElement).toBe(bodyInput)
    fireEvent.change(bodyInput, { target: { value: 'Welcome aboard.' } })
    expect(document.activeElement).toBe(bodyInput)

    fireEvent.click(screen.getByRole('button', { name: 'Send message' }))

    await waitFor(() => {
      expect(createAdminMessage).toHaveBeenCalledWith({
        student_id: 's3',
        subject: 'Hello Grace',
        body: 'Welcome aboard.',
        send_email: true,
      })
    })
    expect(await screen.findByRole('link', { name: 'Open thread' })).toBeTruthy()
  })
})
