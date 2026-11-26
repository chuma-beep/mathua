import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import TimedQuizHost from '../app/timed-quiz/TimedQuizHost'
import { getTimedQuiz, startTimedQuizSession, submitTimedQuizAnswer, type TimedQuizSessionRes } from '../lib/api'
import { findAnswerField, typeAnswer } from './helpers/answerInput'

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    getTimedQuiz: vi.fn(),
    startTimedQuizSession: vi.fn(),
    submitTimedQuizAnswer: vi.fn(),
    skipTimedQuizItem: vi.fn(),
    finalizeTimedQuiz: vi.fn(),
    getTimedQuizResult: vi.fn(),
  }
})

vi.mock('next/link', () => ({
  default: ({ href, children, ...rest }: { href: string; children: React.ReactNode }) => (
    <a href={href} {...rest}>{children}</a>
  ),
}))

vi.mock('../components/KatexContent', () => ({
  default: ({ children }: { children: React.ReactNode }) => <span>{children}</span>,
}))

const summary = {
  eligible_xp: 150,
  gate_xp: 150,
  due: true,
  server_now: Date.now(),
} as Awaited<ReturnType<typeof getTimedQuiz>>

const session = {
  run_id: 'run-1',
  status: 'active',
  started_at: Date.now(),
  deadline_at: Date.now() + 10 * 60 * 1000,
  server_now: Date.now(),
  duration_seconds: 600,
  questions_total: 1,
  closed_book: true,
  items: [
    {
      id: 'run-1:0',
      item_id: 'run-1:0',
      concept_id: 'a',
      concept_name: 'Concept A',
      position: 0,
      question: '2 + 2',
      grading_type: 'numeric',
      answer_hint: 'A number',
      answer_input_mode: 'numeric' as const,
      served_at: Date.now(),
      status: 'served',
    },
  ],
} as TimedQuizSessionRes

const result = {
  run_id: 'run-1',
  status: 'completed',
  started_at: Date.now() - 60_000,
  deadline_at: Date.now() + 540_000,
  completed_at: Date.now(),
  question_count: 1,
  correct_count: 1,
  unanswered_count: 0,
  xp_earned: 5,
  score_percent: 100,
  items: [
    {
      item_id: 'run-1:0',
      concept_id: 'a',
      concept_name: 'Concept A',
      position: 0,
      question: '2 + 2',
      expected_answer: '4',
      answer: '4',
      correct: true,
      status: 'answered',
      explanation: 'Two plus two is four.',
      xp_earned: 5,
      elapsed_seconds: 4,
    },
  ],
  remediation: [],
}

describe('TimedQuizHost', () => {
  beforeEach(() => {
    window.localStorage.removeItem('mathua_timed_quiz_phone_keypad')
    vi.mocked(getTimedQuiz).mockResolvedValue(summary)
    vi.mocked(startTimedQuizSession).mockResolvedValue(session)
    vi.mocked(submitTimedQuizAnswer).mockResolvedValue({
      run_id: 'run-1',
      item_id: 'run-1:0',
      correct: true,
      feedback: 'Correct',
      explanation: 'Two plus two is four.',
      xp: 5,
      completed: true,
      result,
    })
  })

  it('starts a due timed quiz and shows the persisted result', async () => {
    render(<TimedQuizHost />)
    const start = await screen.findByRole('button', { name: 'Start timed quiz' })
    fireEvent.click(start)

    typeAnswer(await findAnswerField(), '4')
    fireEvent.click(screen.getByRole('button', { name: 'Check answer' }))

    await waitFor(() => expect(screen.getByText('100% correct')).toBeDefined())
    expect(submitTimedQuizAnswer).toHaveBeenCalledWith(
      'run-1',
      'run-1:0',
      '4',
      expect.any(Number),
      expect.any(String),
      false,
    )
    expect(screen.getByText('Two plus two is four.')).toBeDefined()
  })

  it('uses the math editor, whose keypad carries the symbol keys', async () => {
    render(<TimedQuizHost />)
    fireEvent.click(await screen.findByRole('button', { name: 'Start timed quiz' }))
    const field = await findAnswerField('math')
    expect(field.tagName.toLowerCase()).toBe('math-field')
  })

  it('lets the learner switch to the phone keypad and back', async () => {
    render(<TimedQuizHost />)
    fireEvent.click(await screen.findByRole('button', { name: 'Start timed quiz' }))
    await findAnswerField('math')

    fireEvent.click(screen.getByRole('button', { name: 'Use phone keypad' }))
    const phoneInput = await screen.findByLabelText('Your answer')
    expect(phoneInput.tagName.toLowerCase()).toBe('input')
    expect(phoneInput).toHaveAttribute('inputmode', 'numeric')
    expect(window.localStorage.getItem('mathua_timed_quiz_phone_keypad')).toBe('1')

    fireEvent.click(screen.getByRole('button', { name: 'Use math keypad' }))
    const mathField = await findAnswerField('math')
    expect(mathField.tagName.toLowerCase()).toBe('math-field')
    expect(window.localStorage.getItem('mathua_timed_quiz_phone_keypad')).toBe('0')
  })

  it('restores a remembered phone-keypad choice', async () => {
    window.localStorage.setItem('mathua_timed_quiz_phone_keypad', '1')
    render(<TimedQuizHost />)
    fireEvent.click(await screen.findByRole('button', { name: 'Start timed quiz' }))
    await waitFor(() => {
      const field = screen.getByLabelText('Your answer')
      expect(field.tagName.toLowerCase()).toBe('input')
      expect(field).toHaveAttribute('inputmode', 'numeric')
    })
  })

  it('renders a proof arrangement, submits ordered ids and shows the grader feedback', async () => {
    vi.mocked(startTimedQuizSession).mockResolvedValue({
      ...session,
      items: [
        {
          ...session.items[0],
          question: 'Arrange the steps into a proof.',
          grading_type: 'proof',
          answer_input_mode: 'text',
          proof: {
            v: 1,
            kind: 'proof_order',
            prompt: 'Arrange the steps into a proof.',
            steps: [
              { id: 's1', statement: 'Assume the contrary.' },
              { id: 's2', statement: 'Reach the contradiction.' },
            ],
          },
        },
      ],
    })
    vi.mocked(submitTimedQuizAnswer).mockResolvedValue({
      run_id: 'run-1',
      item_id: 'run-1:0',
      correct: false,
      score: 0.86,
      feedback: 'You placed 1 of 2 required steps.',
      grading_feedback: 'You placed "Reach the contradiction." before "Assume the contrary.", but the reverse dependency is required.',
      explanation: 'The contradiction proves the theorem.',
      xp: 0,
      completed: false,
    })

    render(<TimedQuizHost />)
    fireEvent.click(await screen.findByRole('button', { name: 'Start timed quiz' }))
    expect(await screen.findByText('Assume the contrary.')).toBeDefined()
    // The arrangement seeds its submission in an effect, so the button is
    // disabled for the first render. Wait for it rather than racing the effect.
    const check = screen.getByRole('button', { name: 'Check answer' })
    await waitFor(() => expect(check).toHaveProperty('disabled', false))
    const before = vi.mocked(submitTimedQuizAnswer).mock.calls.length
    fireEvent.click(check)

    await waitFor(() => expect(vi.mocked(submitTimedQuizAnswer).mock.calls.length).toBe(before + 1))
    await waitFor(() => expect(document.body.textContent).toContain('Score: 86 / 100'), { timeout: 3000 })
    expect(document.body.textContent).toContain('reverse dependency is required')
    const submitted = vi.mocked(submitTimedQuizAnswer).mock.calls.at(-1)![2]
    expect(JSON.parse(submitted)).toEqual({
      v: 1,
      kind: 'proof_order',
      order: ['s1', 's2'],
    })
  })

  it('does not offer a start button when the gate is not due', async () => {
    vi.mocked(getTimedQuiz).mockResolvedValue({ ...summary, eligible_xp: 20, due: false })
    render(<TimedQuizHost />)
    await screen.findByText(/Earn 130 more eligible XP/)
    expect(screen.queryByRole('button', { name: 'Start timed quiz' })).toBeNull()
  })
})
