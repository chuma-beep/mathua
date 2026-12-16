import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import AdminMessagesPage from '../app/admin/messages/page'
import LearnerMessagesPage from '../app/messages/page'
import {
  getAdminMessageThread,
  getMyMessageThread,
  listAdminMessages,
  listMyMessages,
  replyAdminMessageThread,
  replyMyMessageThread,
  setAdminMessageThreadStatus,
  type DirectMessage,
  type DirectThread,
} from '../lib/api'

vi.mock('next/navigation', () => ({
  usePathname: () => '/admin/messages',
  useSearchParams: () => new URLSearchParams(),
}))

vi.mock('../lib/api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../lib/api')>()),
  listAdminMessages: vi.fn(),
  getAdminMessageThread: vi.fn(),
  replyAdminMessageThread: vi.fn(),
  setAdminMessageThreadStatus: vi.fn(),
  listMyMessages: vi.fn(),
  getMyMessageThread: vi.fn(),
  replyMyMessageThread: vi.fn(),
}))

vi.mock('../hooks/useAdminMe', () => ({
  useAdminMe: () => ({
    me: { id: 'owner-1', role: 'owner', permissions: ['admin.access', 'users.read'], assignable_roles: ['admin'] },
    loading: false,
    can: () => true,
    isStaff: true,
  }),
}))

vi.mock('../hooks/useAuthState', () => ({
  useAuthState: () => ({ loggedIn: true, user: { student_id: 's1', name: 'Ada' }, loading: false }),
}))

vi.mock('../components/app-shell', () => ({
  default: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
}))
vi.mock('../components/admin/AdminShell', () => ({
  default: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
}))

const sampleThread: DirectThread = {
  id: 'thr_abc',
  student_id: 's1',
  student_name: 'Ada',
  student_username: 'ada',
  student_email: 'ada@example.com',
  subject: 'Mathua Plus access',
  status: 'open',
  admin_unread: 1,
  student_unread: 0,
  last_message_at: '2026-12-16T12:00:00Z',
  last_sender_role: 'student',
  last_preview: 'Thanks, quick question.',
  message_count: 2,
  created_at: '2026-12-16T11:55:00Z',
  updated_at: '2026-12-16T12:00:00Z',
}

const sampleMessages: DirectMessage[] = [
  {
    id: 'msg_1',
    thread_id: 'thr_abc',
    sender_role: 'admin',
    sender_name: 'Mathua team',
    body: 'We enabled Plus on your account.',
    created_at: '2026-12-16T11:55:00Z',
  },
  {
    id: 'msg_2',
    thread_id: 'thr_abc',
    sender_role: 'student',
    sender_name: 'Ada',
    body: 'Thanks, quick question.',
    created_at: '2026-12-16T12:00:00Z',
  },
]

beforeEach(() => {
  vi.clearAllMocks()
})

describe('two-way direct messages UI', () => {
  it('lets an administrator read, reply and close a thread in /admin/messages', async () => {
    vi.mocked(listAdminMessages).mockResolvedValue({
      threads: [sampleThread],
      total: 1,
      unread_threads: 1,
    })
    vi.mocked(getAdminMessageThread).mockResolvedValue({
      thread: { ...sampleThread, admin_unread: 0 },
      messages: sampleMessages,
    })
    vi.mocked(replyAdminMessageThread).mockResolvedValue({
      thread: { ...sampleThread, admin_unread: 0, message_count: 3 },
      messages: [
        ...sampleMessages,
        {
          id: 'msg_3',
          thread_id: 'thr_abc',
          sender_role: 'admin',
          sender_name: 'Owner',
          body: 'Happy to help!',
          created_at: '2026-12-16T12:05:00Z',
        },
      ],
    })
    vi.mocked(setAdminMessageThreadStatus).mockResolvedValue({
      thread: { ...sampleThread, status: 'closed' },
    })

    render(<AdminMessagesPage />)
    expect(await screen.findByText('We enabled Plus on your account.')).toBeTruthy()

    fireEvent.change(screen.getByLabelText('Reply to learner'), { target: { value: 'Happy to help!' } })
    fireEvent.click(screen.getByRole('button', { name: 'Send reply' }))

    await waitFor(() => {
      expect(replyAdminMessageThread).toHaveBeenCalledWith('thr_abc', 'Happy to help!', true)
    })
    expect(await screen.findByText('Happy to help!')).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: 'Close thread' }))
    await waitFor(() => {
      expect(setAdminMessageThreadStatus).toHaveBeenCalledWith('thr_abc', 'closed')
    })
  })

  it('lets a learner read messages and reply inside /messages', async () => {
    vi.mocked(listMyMessages).mockResolvedValue({
      threads: [{ ...sampleThread, student_unread: 1 }],
      unread: 1,
    })
    vi.mocked(getMyMessageThread).mockResolvedValue({
      thread: { ...sampleThread, student_unread: 0 },
      messages: sampleMessages,
    })
    vi.mocked(replyMyMessageThread).mockResolvedValue({
      thread: { ...sampleThread, message_count: 3 },
      messages: [
        ...sampleMessages,
        {
          id: 'msg_4',
          thread_id: 'thr_abc',
          sender_role: 'student',
          sender_name: 'Ada',
          body: 'Got it, appreciate the help.',
          created_at: '2026-12-16T12:10:00Z',
        },
      ],
    })

    render(<LearnerMessagesPage />)
    expect(await screen.findByText('We enabled Plus on your account.')).toBeTruthy()

    fireEvent.change(screen.getByLabelText('Your reply'), { target: { value: 'Got it, appreciate the help.' } })
    fireEvent.click(screen.getByRole('button', { name: 'Send reply' }))

    await waitFor(() => {
      expect(replyMyMessageThread).toHaveBeenCalledWith('thr_abc', 'Got it, appreciate the help.')
    })
    expect(await screen.findByText('Got it, appreciate the help.')).toBeTruthy()
  })
})
