import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import SocraticStudio from '../components/socratic/SocraticStudio'

const listSessions = vi.fn()
const createSession = vi.fn()
const getSession = vi.fn()
const sendTurn = vi.fn()
const deleteSession = vi.fn()

vi.mock('../lib/api', () => ({
  getErrorMessage: (err: unknown) => String(err),
  listSocraticSessions: () => listSessions(),
  createSocraticSession: (...args: unknown[]) => createSession(...args),
  getSocraticSession: (...args: unknown[]) => getSession(...args),
  sendSocraticSessionTurn: (...args: unknown[]) => sendTurn(...args),
  deleteSocraticSession: (...args: unknown[]) => deleteSession(...args),
}))

vi.mock('next/link', () => ({
  default: ({ href, children, ...props }: { href: string; children: ReactNode }) => (
    <a href={href} {...props}>{children}</a>
  ),
}))

const sampleSession = {
  id: 'soc_123',
  surface: 'custom',
  topic_title: 'Intermediate Value Theorem',
  source_ref: { concept_id: 'calc1.continuity.ivt' },
  phase: 'diagnostic' as const,
  target_level: 4,
  difficulty_bias: 0,
  active_subskill_id: 'sub_1',
  overall_percent: 25,
  subskills: [
    {
      id: 'sub_1',
      title: 'Continuity on [a, b]',
      level: 1,
      checks_passed: 0,
      unprompted_recall_passed: false,
      edge_case_passed: false,
      teach_back_passed: false,
      consecutive_misses: 0,
      must_retest: false,
    },
    {
      id: 'sub_2',
      title: 'Boundary counterexamples',
      level: 1,
      checks_passed: 0,
      unprompted_recall_passed: false,
      edge_case_passed: false,
      teach_back_passed: false,
      consecutive_misses: 0,
      must_retest: false,
    },
  ],
  turns: [
    {
      role: 'assistant' as const,
      content: 'Why must $f$ be continuous on the closed interval $[a, b]$?',
      phase: 'diagnostic',
      move: 'diagnostic',
    },
  ],
  diagnostic_asked: 0,
  diagnostic_target: 3,
  state_block: 'MATHUA-SOCRATIC-STATE v1\nTopic: Intermediate Value Theorem | Phase: diagnostic | Target: 4/5',
  used_ai: true,
  using_user_model: true,
  provider: 'gemini',
  suggested_action: { label: 'Practice in Learn: IVT', href: '/learn?concept=calc1.continuity.ivt' },
  updated_at: '2026-12-06T04:00:00Z',
}

beforeEach(() => {
  listSessions.mockReset().mockResolvedValue({ sessions: [] })
  createSession.mockReset().mockResolvedValue(sampleSession)
  getSession.mockReset().mockResolvedValue(sampleSession)
  sendTurn.mockReset().mockResolvedValue({
    ...sampleSession,
    phase: 'teaching',
    overall_percent: 50,
    turns: [
      ...sampleSession.turns,
      { role: 'user', content: 'Because a jump discontinuity can skip values.' },
      {
        role: 'assistant',
        content: 'Are you sure? What if $f$ is continuous on $(0,1)$ only?',
        phase: 'teaching',
        move: 'devils_advocate',
        assessment: 'correct',
      },
    ],
  })
  deleteSession.mockReset().mockResolvedValue({ deleted: true, id: 'soc_123' })
})

describe('SocraticStudio', () => {
  it('starts a structured session, renders the 0-5 Skill Map and handles a reply with quick commands', async () => {
    render(<SocraticStudio />)
    const input = await screen.findByLabelText('Topic to master with Socratic Tutor')
    fireEvent.change(input, { target: { value: 'Intermediate Value Theorem' } })
    fireEvent.click(screen.getByRole('button', { name: /Start diagnostic/i }))

    expect(await screen.findByText(/Using your model \(gemini\)/)).toBeTruthy()
    expect(screen.getByText('Continuity on [a, b]')).toBeTruthy()
    expect(screen.getByText('25%')).toBeTruthy()

    const replyBox = screen.getByLabelText('Reply to Socratic Tutor')
    fireEvent.change(replyBox, { target: { value: 'Because a jump discontinuity can skip values.' } })
    fireEvent.click(screen.getByRole('button', { name: 'Send' }))

    await waitFor(() => expect(sendTurn).toHaveBeenCalledWith('soc_123', {
      message: 'Because a jump discontinuity can skip values.',
    }))
    expect(await screen.findByText("Devil's advocate")).toBeTruthy()
    expect(screen.getByText('50%')).toBeTruthy()

    fireEvent.click(screen.getByRole('button', { name: 'Harder' }))
    await waitFor(() => expect(sendTurn).toHaveBeenCalledWith('soc_123', { command: 'harder' }))
  })
})
