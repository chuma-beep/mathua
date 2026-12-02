import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'

const getConfigMock = vi.fn()
const askAgentMock = vi.fn()

vi.mock('../lib/api', () => ({
  getConfig: (...a: unknown[]) => getConfigMock(...a),
  askAgent: (...a: unknown[]) => askAgentMock(...a),
}))

vi.mock('../lib/auth', () => ({
  isLoggedIn: () => true,
}))

vi.mock('../components/app-shell', () => ({
  default: ({ children }: { children: React.ReactNode }) => <div>{children}</div>,
}))
vi.mock('../components/Footer', () => ({ default: () => <div data-testid="footer-stub" /> }))

import AgentPage from '../app/agent/page'

describe('Assistant page', () => {
  beforeEach(() => {
    getConfigMock.mockReset().mockResolvedValue({ agent_enabled: true })
    askAgentMock.mockReset()
  })

  it('explains when the deployment has no assistant', async () => {
    getConfigMock.mockResolvedValue({ agent_enabled: false })
    render(<AgentPage />)
    expect(await screen.findByText('The assistant is not enabled here.')).toBeInTheDocument()
    expect(screen.queryByLabelText('Your question')).toBeNull()
  })

  it('answers with the passages the server collected', async () => {
    askAgentMock.mockResolvedValue({
      answer: 'Week 1 covers limits.',
      citations: [
        {
          document_id: 'doc-1',
          document_name: 'syllabus.pdf',
          extraction_version: 1,
          page: 2,
          ordinal: 2,
          heading: 'Week 1',
          sha256: 'a'.repeat(64),
        },
      ],
      truncated: false,
      tool_calls: 1,
    })
    render(<AgentPage />)
    fireEvent.change(await screen.findByLabelText('Your question'), {
      target: { value: 'Which week covers limits?' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Ask' }))

    expect(await screen.findByText('Week 1 covers limits.')).toBeInTheDocument()
    expect(askAgentMock).toHaveBeenCalledWith('Which week covers limits?')
    expect(screen.getByText('syllabus.pdf')).toBeInTheDocument()
    expect(screen.getByText(/page 2 · Week 1 · text v1/)).toBeInTheDocument()
  })

  it('names a section when the file does not paginate', async () => {
    askAgentMock.mockResolvedValue({
      answer: 'Derivatives are in week 2.',
      citations: [
        {
          document_id: 'doc-2',
          document_name: 'notes.md',
          extraction_version: 2,
          page: 0,
          ordinal: 3,
          sha256: 'b'.repeat(64),
        },
      ],
      truncated: false,
      tool_calls: 1,
    })
    render(<AgentPage />)
    fireEvent.change(await screen.findByLabelText('Your question'), { target: { value: 'Where are derivatives?' } })
    fireEvent.click(screen.getByRole('button', { name: 'Ask' }))

    expect(await screen.findByText(/section 3 · text v2/)).toBeInTheDocument()
  })

  it('reports a refusal without inventing an answer', async () => {
    askAgentMock.mockRejectedValue(new Error('integrations are paused'))
    render(<AgentPage />)
    fireEvent.change(await screen.findByLabelText('Your question'), { target: { value: 'anything' } })
    fireEvent.click(screen.getByRole('button', { name: 'Ask' }))

    await waitFor(() => expect(screen.getByText('integrations are paused')).toBeInTheDocument())
    expect(screen.queryByText('Answer')).toBeNull()
  })

  it('says so plainly when no passage was used', async () => {
    askAgentMock.mockResolvedValue({ answer: 'I could not find that in your documents.', citations: [], truncated: false, tool_calls: 0 })
    render(<AgentPage />)
    fireEvent.change(await screen.findByLabelText('Your question'), { target: { value: 'anything' } })
    fireEvent.click(screen.getByRole('button', { name: 'Ask' }))

    expect(await screen.findByText('No passage was used for this answer.')).toBeInTheDocument()
  })

  it('names the plan when the assistant is refused on a Free account', async () => {
    askAgentMock.mockRejectedValue(new Error('capability not available on this plan'))
    render(<AgentPage />)
    fireEvent.change(await screen.findByLabelText(/Your question/i), { target: { value: 'Which week covers limits?' } })
    fireEvent.click(screen.getByRole('button', { name: 'Ask' }))
    expect(await screen.findByText(/The assistant needs Mathua Plus/)).toBeInTheDocument()
  })
})
