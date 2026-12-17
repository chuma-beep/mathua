import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import AdminUserDetailPage from '../app/admin/users/detail/page'
import { approveAdminContributor, getAdminUser, revokeAdminContributor } from '../lib/api'
import type { AdminContributor, AdminUserDetail } from '../lib/api'

const params = new URLSearchParams('id=s1')

vi.mock('next/navigation', () => ({
  usePathname: () => '/admin/users/detail',
  useSearchParams: () => params,
}))

vi.mock('../lib/api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../lib/api')>()),
  getAdminUser: vi.fn(),
  approveAdminContributor: vi.fn(),
  revokeAdminContributor: vi.fn(),
}))

vi.mock('../hooks/useAdminMe', () => ({
  useAdminMe: () => ({
    me: { id: 'root', role: 'owner', permissions: ['admin.access'], assignable_roles: [] },
    loading: false,
    can: () => true,
    isStaff: true,
  }),
}))

vi.mock('../components/app-shell', () => ({
  default: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
}))
vi.mock('../components/Footer', () => ({ default: () => <footer /> }))
vi.mock('../components/AdminNav', () => ({ default: () => <nav aria-label="Admin sections" /> }))

const BASE: AdminUserDetail = {
  user: {
    id: 's1',
    name: 'Ada',
    username: 'ada',
    email: 'ada@example.com',
    role: 'student',
    created_at: '2026-02-03T04:05:06Z',
    has_password: false,
  },
  avatar: { avatar_dicebear: { style: 'notionists', seed: 'ada-seed' } },
  history: [],
  activity: {
    xp_total: 10,
    xp_today: 2,
    concepts_touched: 3,
    concepts_mastered: 1,
    attempts: 5,
    last_attempt_at: '',
    last_active_day: '',
    diagnostic_completed_at: '',
    reports_filed: 0,
  },
  reports: [],
}

describe('admin account detail avatar', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(getAdminUser).mockResolvedValue(BASE)
  })

  it('draws the learner avatar from their DiceBear pick', async () => {
    render(<AdminUserDetailPage />)
    await screen.findByRole('heading', { name: 'Ada' })
    const avatar = screen.getByRole('img', { name: 'Ada avatar' })
    expect(avatar.getAttribute('src')).toBe('https://api.dicebear.com/10.x/notionists/svg?seed=ada-seed')
  })

  it('shows the contributor emblem for an approved contributor', async () => {
    vi.mocked(getAdminUser).mockResolvedValue({
      ...BASE,
      plus: { active: true, access_source: 'contributor', can_grant: false, can_revoke: false },
    })
    render(<AdminUserDetailPage />)
    const badge = await screen.findByRole('img', { name: 'Mathua Contributor' })
    expect(badge.querySelector('svg')).toBeInTheDocument()
    expect(screen.getByRole('img', { name: 'Mathua Plus' }).querySelector('svg')).toBeInTheDocument()
  })

  it('grants contributor status to an account without a linked identity', async () => {
    vi.mocked(getAdminUser).mockResolvedValue({
      ...BASE,
      contributor: { active: false, can_grant: true, can_revoke: false },
    })
    vi.mocked(approveAdminContributor).mockResolvedValue({
      id: 'c1', github_id: '', github_username: '', email: '', student_id: 's1',
      status: 'approved', approved_by: 'root', approval_source: 'admin',
      approval_reason: 'donated books', revoked_by: '', revocation_reason: '',
    } satisfies Partial<AdminContributor> as AdminContributor)
    render(<AdminUserDetailPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Grant Contributor' }))
    const dialog = await screen.findByRole('dialog')
    fireEvent.change(within(dialog).getByLabelText('Reason'), { target: { value: 'donated books' } })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Grant Contributor' }))
    await waitFor(() => {
      expect(approveAdminContributor).toHaveBeenCalledWith({ student_id: 's1', reason: 'donated books' })
    })
  })

  it('revokes an active contributor grant with a reason', async () => {
    vi.mocked(getAdminUser).mockResolvedValue({
      ...BASE,
      contributor: { active: true, contributor_id: 'c1', github_username: 'ada-gh', can_grant: false, can_revoke: true },
    })
    vi.mocked(revokeAdminContributor).mockResolvedValue({
      id: 'c1', github_id: '8181', github_username: 'ada-gh', email: '', student_id: 's1',
      status: 'revoked', approved_by: 'root', approval_source: 'admin',
      approval_reason: 'donated books', revoked_by: 'root', revocation_reason: 'grant corrected',
    } satisfies Partial<AdminContributor> as AdminContributor)
    render(<AdminUserDetailPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Revoke Contributor' }))
    const dialog = await screen.findByRole('dialog')
    fireEvent.change(within(dialog).getByLabelText('Reason'), { target: { value: 'grant corrected' } })
    fireEvent.click(within(dialog).getByRole('button', { name: 'Revoke Contributor' }))
    await waitFor(() => {
      expect(revokeAdminContributor).toHaveBeenCalledWith('c1', 'grant corrected')
    })
  })

  it('keeps a custom avatar on the API origin', async () => {
    vi.mocked(getAdminUser).mockResolvedValue({
      ...BASE,
      avatar: { avatar_url: '/api/avatar/s1?v=7' },
    })
    render(<AdminUserDetailPage />)
    const avatar = await screen.findByRole('img', { name: 'Ada avatar' })
    expect(avatar.getAttribute('src')).toBe('/api/avatar/s1?v=7')
  })
})
