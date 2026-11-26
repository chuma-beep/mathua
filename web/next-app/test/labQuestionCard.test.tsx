import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'

vi.mock('../lib/api', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../lib/api')>()
  return { ...actual, gradeLabAnswer: vi.fn() }
})

vi.mock('../components/math/MathInput', () => ({
  MathAnswerInput: ({
    value,
    onChange,
    id,
    ariaLabel,
    inputMode,
  }: {
    value: string
    onChange: (v: string) => void
    id?: string
    ariaLabel?: string
    inputMode?: string
  }) => (
    <input
      id={id}
      aria-label={ariaLabel}
      data-input-mode={inputMode}
      value={value}
      onChange={(e) => onChange(e.target.value)}
    />
  ),
}))

import LabQuestionCard from '../components/LabQuestionCard'
import { gradeLabAnswer } from '../lib/api'

const question = {
  question: 'Divide 47 by 5. Give the quotient and remainder.',
  answer: '9 R 2',
  explanation: '47 = 9 x 5 + 2',
  answer_hint: 'Quotient and remainder, e.g. 5 R 2',
  answer_input_mode: 'text' as const,
}

function renderCard() {
  return render(
    <ul>
      <LabQuestionCard
        question={question}
        conceptId="arith.div.remainder"
        gradingType="numeric"
        index={0}
      />
    </ul>,
  )
}

describe('LabQuestionCard', () => {
  beforeEach(() => {
    vi.mocked(gradeLabAnswer).mockReset()
  })

  it('hides the expected answer and gives the field the declared mode and hint', () => {
    renderCard()
    expect(screen.getByText(/Divide 47 by 5/)).toBeTruthy()
    expect(screen.getByText('Quotient and remainder, e.g. 5 R 2')).toBeTruthy()
    expect(screen.queryByText('9 R 2')).toBeNull()
    expect(screen.getByLabelText('Answer to question 1').getAttribute('data-input-mode')).toBe('text')
    fireEvent.click(screen.getByRole('button', { name: 'Show expected answer' }))
    expect(screen.getByText('9 R 2')).toBeTruthy()
  })

  it('grades with the expected answer and says that nothing was written', async () => {
    vi.mocked(gradeLabAnswer).mockResolvedValue({
      correct: true,
      score: 1,
      feedback: 'Correct.',
      graded_answer: '9 R 2',
      expected: '9 R 2',
      answer_hint: question.answer_hint,
      answer_input_mode: 'text',
      writes: false,
    })
    renderCard()
    fireEvent.change(screen.getByLabelText('Answer to question 1'), { target: { value: '9 R 2' } })
    fireEvent.click(screen.getByRole('button', { name: 'Grade this answer' }))
    await waitFor(() => expect(screen.getByText('Correct')).toBeTruthy())
    expect(vi.mocked(gradeLabAnswer)).toHaveBeenCalledWith('arith.div.remainder', '9 R 2', '9 R 2', undefined)
    expect(screen.getByText(/Writes nothing/)).toBeTruthy()
  })

  it('shows the diagnosis on an incorrect answer', async () => {
    vi.mocked(gradeLabAnswer).mockResolvedValue({
      correct: false,
      score: 0,
      feedback: 'The remainder is 2.',
      diagnosis: 'wrong_remainder',
      graded_answer: '9',
      expected: '9 R 2',
      writes: false,
    })
    renderCard()
    fireEvent.change(screen.getByLabelText('Answer to question 1'), { target: { value: '9' } })
    fireEvent.click(screen.getByRole('button', { name: 'Grade this answer' }))
    await waitFor(() => expect(screen.getByText('Incorrect')).toBeTruthy())
    expect(screen.getByText('Diagnosis: wrong_remainder')).toBeTruthy()
  })

  it('warns when the grader could not evaluate the answer', async () => {
    vi.mocked(gradeLabAnswer).mockResolvedValue({
      correct: false,
      score: 0,
      unavailable: true,
      graded_answer: '',
      expected: '9 R 2',
      writes: false,
    })
    renderCard()
    fireEvent.change(screen.getByLabelText('Answer to question 1'), { target: { value: '9 R 2' } })
    fireEvent.click(screen.getByRole('button', { name: 'Grade this answer' }))
    await waitFor(() => expect(screen.getByText(/not evidence either way/)).toBeTruthy())
  })
})

// The pilot's proof item: the lab receives steps and a server-side reference
// and never the answer, so the card may not render the expected answer or send
// one back.
const proofQuestion = {
  question: 'Arrange these steps into a proof.\n\n1. Assume the contrary.\n2. Construct the retraction.\n3. Reach the contradiction.',
  explanation: 'The canonical order follows the dependencies.',
  answer_hint: 'Arrange the steps in the order the proof needs',
  answer_input_mode: 'text' as const,
  proof: {
    v: 1,
    kind: 'proof_order' as const,
    prompt: 'Arrange these steps into a proof.',
    steps: [
      { id: 's1', statement: 'Assume the contrary.' },
      { id: 's2', statement: 'Construct the retraction.' },
      { id: 's3', statement: 'Reach the contradiction.' },
    ],
  },
  proof_ref: 'opaque-reference',
}

function renderProofCard() {
  return render(
    <ul>
      <LabQuestionCard
        question={proofQuestion}
        conceptId="topo.brouwer"
        gradingType="proof"
        index={0}
      />
    </ul>,
  )
}

describe('LabQuestionCard proof order', () => {
  beforeEach(() => {
    vi.mocked(gradeLabAnswer).mockReset()
  })

  it('renders the public steps without an expected-answer reveal', () => {
    const { container } = renderProofCard()
    expect(screen.getByText('Arrange these steps into a proof.')).toBeTruthy()
    expect(screen.getByText('Assume the contrary.')).toBeTruthy()
    expect(screen.getByText('Reach the contradiction.')).toBeTruthy()
    expect(container.querySelector('ol')).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Show expected answer' })).toBeNull()
    expect(screen.queryByText(/required_steps/)).toBeNull()
  })

  it('submits the ordered ids against the reference and shows the score', async () => {
    vi.mocked(gradeLabAnswer).mockResolvedValue({
      correct: false,
      score: 0.7,
      feedback: 'You placed 3 of 3 required steps. 1 of 2 dependencies respected.',
      expected: '',
      graded_answer: '{"v":1,"kind":"proof_order","order":["s1","s2","s3"]}',
      writes: false,
    })
    renderProofCard()
    fireEvent.click(screen.getByRole('button', { name: 'Grade this answer' }))
    await waitFor(() => expect(screen.getByText('Incorrect')).toBeTruthy())

    const call = vi.mocked(gradeLabAnswer).mock.calls[0]
    expect(call[0]).toBe('topo.brouwer')
    expect(call[1]).toBe('')
    expect(JSON.parse(call[2])).toEqual({ v: 1, kind: 'proof_order', order: ['s1', 's2', 's3'] })
    expect(call[3]).toBe('opaque-reference')
    expect(document.body.textContent).toContain('dependencies respected')
    expect(screen.getByText('score 0.70')).toBeTruthy()
    expect(screen.queryByText(/Graded/)).toBeNull()
  })
})
