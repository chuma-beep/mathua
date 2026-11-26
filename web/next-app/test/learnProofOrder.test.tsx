import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import LearnStepper from '../components/LearnStepper'
import { getLessonKPs, getLessonPractice, getLessonReadiness, submitStudyAnswer, type ProofItem } from '../lib/api'

// The learner card is the surface that matters for key containment: the answer
// key never reaches the browser, so the card must arrange the public steps,
// submit the ordered ids and never print an expected answer.

vi.mock('../lib/api', async (importOriginal) => {
  const mod = await importOriginal<typeof import('../lib/api')>()
  return {
    ...mod,
    getLessonKPs: vi.fn(),
    getLessonPractice: vi.fn(),
    getLessonReadiness: vi.fn(),
    submitStudyAnswer: vi.fn(),
  }
})

Element.prototype.scrollIntoView = vi.fn() as unknown as typeof Element.prototype.scrollIntoView

const CID = 'topo.brouwer'

const PROOF = {
  v: 1,
  kind: 'proof_order' as const,
  prompt: 'Arrange these steps into the retraction proof.',
  steps: [
    { id: 's1', statement: 'Assume the map has no fixed point.' },
    { id: 's2', statement: 'Construct the retraction.' },
    { id: 's3', statement: 'Reach the contradiction.' },
  ],
}

beforeEach(() => {
  vi.mocked(submitStudyAnswer).mockClear()
  vi.mocked(getLessonKPs).mockResolvedValue({
    concept_id: CID,
    kps: [{ label: 'The proof', subgoals: [], worked_example: '' }],
  })
  vi.mocked(getLessonReadiness).mockResolvedValue({ concept_id: CID, ready: true, weak: [], missing: [] })
  vi.mocked(getLessonPractice).mockResolvedValue({
    concept_id: CID,
    questions: [
      {
        question: PROOF.prompt,
        answer_hint: 'Arrange the steps in the order the proof needs',
        answer_input_mode: 'text',
        proof: PROOF,
      },
    ],
  })
  vi.mocked(submitStudyAnswer).mockResolvedValue({
    correct: false,
    score: 0.86,
    feedback:
      'You placed 3 of 3 required steps. 2 of 2 dependencies respected. Selection is worth 40 points and order 60. A required statement you leave out loses its share of both; each extra statement you submit costs 10. Partial credit does not count toward mastery.',
    explanation: 'The retraction is the contradiction.',
    expected_answer: '',
    xp: 0,
  })
})

describe('LearnStepper proof order', () => {
  it('arranges the public steps, submits ids and hides the expected answer', async () => {
    render(<LearnStepper conceptId={CID} />)

    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByText(PROOF.prompt, {}, { timeout: 4000 })).toBeTruthy()
    expect(screen.getByText('Assume the map has no fixed point.')).toBeTruthy()
    expect(screen.getByRole('button', { name: /Move step 1 up/ })).toBeTruthy()

    // Nothing in the rendered document reveals the key.
    expect(document.body.textContent).not.toContain('required_steps')
    expect(document.body.textContent).not.toContain('"key"')

    fireEvent.click(screen.getByRole('button', { name: /Set aside step 3: Reach the contradiction/ }))
    // Reordering after an omission must not quietly put the omitted statement
    // back: a distractor costs points, so the learner's omission is the answer.
    fireEvent.click(screen.getByRole('button', { name: /Move step 2 up: Construct the retraction/ }))
    fireEvent.click(screen.getByRole('button', { name: 'Check' }))

    await waitFor(() => expect(submitStudyAnswer).toHaveBeenCalledTimes(1))
    const answer = vi.mocked(submitStudyAnswer).mock.calls[0][1]
    expect(JSON.parse(answer)).toEqual({ v: 1, kind: 'proof_order', order: ['s2', 's1'] })

    expect(await screen.findByText(/You placed 3 of 3 required steps/)).toBeTruthy()
    expect(screen.getByText('Score: 86 / 100')).toBeTruthy()
    expect(screen.getByText(/Partial credit does not count toward mastery/)).toBeTruthy()
    expect(screen.getByText('Grading')).toBeTruthy()
    expect(screen.getByText('Your order')).toBeTruthy()
    expect(screen.queryByText(/^Answer:/)).toBeNull()
    expect(document.body.textContent).not.toContain('"order"')
  }, 15000)
})

describe('LearnStepper counterexample selection', () => {
  it('selects one candidate, submits candidate_id and hides the verdict key', async () => {
    const COUNTER: ProofItem = {
      v: 1,
      kind: 'counterexample',
      prompt: 'Choose one counterexample to the claim.',
      candidates: [
        { id: 'c1', statement: 'The zero map on the open disk.' },
        { id: 'c2', statement: 'The identity map on the open disk.' },
      ],
    }
    vi.mocked(getLessonPractice).mockResolvedValue({
      concept_id: CID,
      questions: [
        {
          question: COUNTER.prompt,
          answer_hint: 'Select one example',
          answer_input_mode: 'text',
          proof: COUNTER,
        },
      ],
    })
    vi.mocked(submitStudyAnswer).mockResolvedValue({
      correct: true,
      score: 1,
      feedback: 'Hypotheses hold and the conclusion fails.',
      explanation: 'The selected map has no fixed point.',
      expected_answer: '',
      xp: 1,
    })

    render(<LearnStepper conceptId={CID} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByText(COUNTER.prompt, {}, { timeout: 4000 })).toBeTruthy()
    const check = screen.getByRole('button', { name: 'Check' }) as HTMLButtonElement
    expect(check.disabled).toBe(true)

    fireEvent.click(screen.getByRole('radio', { name: /zero map on the open disk/i }))
    expect((screen.getByRole('radio', { name: /zero map on the open disk/i }) as HTMLInputElement).checked).toBe(true)
    expect(check.disabled).toBe(false)
    fireEvent.click(check)

    await waitFor(() => expect(submitStudyAnswer).toHaveBeenCalledTimes(1))
    const answer = vi.mocked(submitStudyAnswer).mock.calls[0][1]
    expect(JSON.parse(answer)).toEqual({ v: 1, kind: 'counterexample', candidate_id: 'c1' })
    expect(document.body.textContent).not.toContain('hypotheses_hold')
    expect(document.body.textContent).not.toContain('"key"')
  }, 15000)
})

describe('LearnStepper assumption identification', () => {
  it('selects necessary assumptions, submits selected ids and shows the choice', async () => {
    const ASSUMPTION: ProofItem = {
      v: 1,
      kind: 'assumption',
      prompt: 'Select the assumptions the claim needs.',
      assumptions: [
        { id: 'a1', statement: 'The map is continuous.' },
        { id: 'a2', statement: 'The map is injective.' },
      ],
    }
    vi.mocked(getLessonPractice).mockResolvedValue({
      concept_id: CID,
      questions: [{ question: ASSUMPTION.prompt, answer_hint: 'Select the necessary assumptions', answer_input_mode: 'text', proof: ASSUMPTION }],
    })
    vi.mocked(submitStudyAnswer).mockResolvedValue({
      correct: true,
      score: 1,
      feedback: 'You accepted 1 of 1 necessary assumptions.',
      explanation: 'Continuity is necessary; injectivity is irrelevant.',
      expected_answer: '',
      xp: 1,
    })

    render(<LearnStepper conceptId={CID} />)
    fireEvent.click(await screen.findByRole('button', { name: 'Next →' }))
    expect(await screen.findByText(ASSUMPTION.prompt, {}, { timeout: 4000 })).toBeTruthy()
    const check = screen.getByRole('button', { name: 'Check' }) as HTMLButtonElement
    expect(check.disabled).toBe(true)

    const continuous = screen.getByRole('checkbox', { name: /Select assumption: The map is continuous/ }) as HTMLInputElement
    fireEvent.click(continuous)
    expect(continuous.checked).toBe(true)
    expect(check.disabled).toBe(false)
    fireEvent.click(check)

    await waitFor(() => expect(submitStudyAnswer).toHaveBeenCalledTimes(1))
    const answer = vi.mocked(submitStudyAnswer).mock.calls[0][1]
    expect(JSON.parse(answer)).toEqual({ v: 1, kind: 'assumption', selected: ['a1'] })
    expect(await screen.findByText('Your assumptions')).toBeTruthy()
    expect(document.body.textContent).not.toContain('"key"')
    expect(document.body.textContent).not.toContain('assumption_roles')
  }, 15000)
})
