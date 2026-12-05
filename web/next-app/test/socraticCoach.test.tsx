import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'

const requestSocraticTurnMock = vi.fn()

vi.mock('../lib/api', () => ({
  requestSocraticTurn: (...a: unknown[]) => requestSocraticTurnMock(...a),
  getErrorMessage: (err: unknown) => (err instanceof Error ? err.message : 'Request failed'),
}))

import SocraticCoach from '../components/socratic/SocraticCoach'

describe('SocraticCoach', () => {
  beforeEach(() => {
    requestSocraticTurnMock.mockReset()
  })

  it('loads an opening question, handles a reply and renders server-resolved links', async () => {
    requestSocraticTurnMock
      .mockResolvedValueOnce({
        reply: 'Check the hypotheses first: does $f(x) = |x|$ stay differentiable at $0$?',
        turn: 1,
        max_turns: 6,
        used_ai: true,
        suggested_action: {
          label: 'Start prerequisite: Continuity and Differentiability',
          href: '/learn?concept=calc.deriv.diff_cont',
        },
      })
      .mockResolvedValueOnce({
        reply: 'Right, there is a corner at $0$. Which condition of the Mean Value Theorem fails there?',
        turn: 2,
        max_turns: 6,
        used_ai: true,
        suggested_action: {
          label: 'Start prerequisite: Continuity and Differentiability',
          href: '/learn?concept=calc.deriv.diff_cont',
        },
      })

    render(
      <SocraticCoach
        surface="course_topic"
        contextKey="m1:t1"
        mapId="m1"
        topicId="t1"
        conceptId="calc.deriv.mvt"
      />,
    )

    expect(await screen.findByText(/Turn 1 of 6/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /Start prerequisite: Continuity and Differentiability/ })).toHaveAttribute(
      'href',
      '/learn?concept=calc.deriv.diff_cont',
    )

    const input = screen.getByLabelText('Reply to Socratic coach')
    fireEvent.change(input, { target: { value: 'It has a sharp corner at zero.' } })
    fireEvent.click(screen.getByRole('button', { name: 'Send' }))

    await waitFor(() => expect(requestSocraticTurnMock).toHaveBeenCalledTimes(2))
    expect(await screen.findByText(/Turn 2 of 6/)).toBeInTheDocument()
    expect(screen.getByText(/Which condition of the Mean Value Theorem fails there/)).toBeInTheDocument()
  })

  it('shows built-in fallback note when used_ai is false and respects turn limit', async () => {
    requestSocraticTurnMock.mockResolvedValueOnce({
      reply: 'What earlier fact does this step rely on before it can be stated?',
      turn: 6,
      max_turns: 6,
      used_ai: false,
    })

    render(
      <SocraticCoach
        surface="reasoning"
        contextKey="ex-1"
        exerciseId="ex-1"
      />,
    )

    expect(await screen.findByText(/Using built-in Socratic guidance/)).toBeInTheDocument()
    expect(screen.getByText(/Turn limit reached/)).toBeInTheDocument()
    expect(screen.queryByLabelText('Reply to Socratic coach')).toBeNull()
  })
})
