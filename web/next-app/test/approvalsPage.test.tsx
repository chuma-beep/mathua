import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'

const getConfigMock = vi.fn()
const listApprovalsMock = vi.fn()
const decideApprovalMock = vi.fn()

vi.mock('../lib/api', () => ({
  getConfig: (...a: unknown[]) => getConfigMock(...a),
  listApprovals: (...a: unknown[]) => listApprovalsMock(...a),
  decideApproval: (...a: unknown[]) => decideApprovalMock(...a),
}))

vi.mock('../lib/auth', () => ({
  isLoggedIn: () => true,
}))

vi.mock('../components/app-shell', () => ({
  default: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
}))
vi.mock('../components/Footer', () => ({ default: () => <div data-testid="footer-stub" /> }))

import ApprovalsPage from '../app/approvals/page'

const proposal = {
  id: 'p1',
  kind: 'course_topic.confirm',
  target_type: 'course_topic',
  target_id: 'topic-1',
  summary: 'Confirm "Limits" as a course topic',
  changes: [{ field: 'status', before: 'suggested', after: 'confirmed' }],
  status: 'pending',
  proposed_by: 'agent',
  created_at: '2026-12-01T10:00:00Z',
  expires_at: '2026-12-02T10:00:00Z',
}

describe('Approvals page', () => {
  beforeEach(() => {
    getConfigMock.mockReset().mockResolvedValue({ approvals_enabled: true })
    listApprovalsMock.mockReset().mockResolvedValue([])
    decideApprovalMock.mockReset().mockResolvedValue({ ...proposal, status: 'approved' })
  })

  it('explains when approvals are turned off', async () => {
    getConfigMock.mockResolvedValue({ approvals_enabled: false })
    render(<ApprovalsPage />)
    expect(await screen.findByText('Approvals are not enabled here.')).toBeInTheDocument()
    expect(listApprovalsMock).not.toHaveBeenCalled()
  })

  it('shows an empty state when nothing is waiting', async () => {
    render(<ApprovalsPage />)
    expect(await screen.findByText('No change is waiting for you.')).toBeInTheDocument()
  })

  it('shows the summary and the exact before and after', async () => {
    listApprovalsMock.mockResolvedValue([proposal])
    render(<ApprovalsPage />)
    expect(await screen.findByText('Confirm "Limits" as a course topic')).toBeInTheDocument()
    expect(screen.getByText(/suggested/)).toBeInTheDocument()
    expect(screen.getByText(/confirmed/)).toBeInTheDocument()
    expect(screen.getByText(/Proposed by the assistant/)).toBeInTheDocument()
  })

  it('applies an approved proposal and removes it from the list', async () => {
    listApprovalsMock.mockResolvedValue([proposal])
    render(<ApprovalsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Approve' }))
    await waitFor(() => expect(decideApprovalMock).toHaveBeenCalledWith('p1', 'approve'))
    expect(await screen.findByText(/Applied:/)).toBeInTheDocument()
    expect(screen.queryByText('Confirm "Limits" as a course topic')).toBeNull()
  })

  it('rejects without claiming the change was applied', async () => {
    listApprovalsMock.mockResolvedValue([proposal])
    render(<ApprovalsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Reject' }))
    await waitFor(() => expect(decideApprovalMock).toHaveBeenCalledWith('p1', 'reject'))
    expect(await screen.findByText(/Rejected:/)).toBeInTheDocument()
  })

  it('reports a decision the server refuses', async () => {
    listApprovalsMock.mockResolvedValue([proposal])
    decideApprovalMock.mockRejectedValue(new Error('that change was already decided'))
    render(<ApprovalsPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Approve' }))
    expect(await screen.findByText('that change was already decided')).toBeInTheDocument()
    expect(screen.getByText('Confirm "Limits" as a course topic')).toBeInTheDocument()
  })
})
