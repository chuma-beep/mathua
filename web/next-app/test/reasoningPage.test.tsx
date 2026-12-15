import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import ReasoningPage from '../app/reasoning/page'

const listExercises = vi.fn()
const listAttempts = vi.fn()
const submitAttempt = vi.fn()
const requestSocraticTurn = vi.fn()

vi.mock('../hooks/useAuthState', () => ({
  useAuthState: () => ({ loggedIn: true }),
}))

vi.mock('../hooks/useTheme', () => ({
  useTheme: () => ({ mounted: true, theme: 'light', toggleTheme: vi.fn() }),
}))

vi.mock('../components/app-shell', () => ({
  default: ({ children }: { children: ReactNode }) => <div>{children}</div>,
}))

vi.mock('../lib/api', () => ({
  getErrorMessage: (err: unknown) => String(err),
  listReasoningExercises: (query?: unknown) => listExercises(query),
  listReasoningAttempts: () => listAttempts(),
  submitReasoningAttempt: (...args: unknown[]) => submitAttempt(...args),
  requestSocraticTurn: (...args: unknown[]) => requestSocraticTurn(...args),
}))

vi.mock('next/link', () => ({
  default: ({ href, children, ...props }: { href: string; children: ReactNode }) => (
    <a href={href} {...props}>{children}</a>
  ),
}))

vi.mock('../components/proof/ProofInput', () => ({
  default: ({ onChange }: { onChange: (order: string[]) => void }) => (
    <button type="button" onClick={() => onChange(['a', 'b'])}>Set order</button>
  ),
  proofInitialOrder: () => ['a', 'b'],
  proofAnswerForOrder: () => '{"v":1,"kind":"proof_order","order":["a","b"]}',
}))

const exercises = [
  {
    id: 'reason.proof.first',
    kind: 'proof_order',
    title: 'First exercise',
    concept_id: 'dsa.search.binary',
    concept_label: 'Binary search and ordered-search invariants',
    domain: 'data_structures_algorithms',
    kp_ordinal: 2,
    kp_label: 'The bound invariant',
    prompt: 'Order the first proof.',
    origin: { source_title: 'A source', note: 'Original wording.' },
    steps: [{ id: 'a', text: 'A' }, { id: 'b', text: 'B' }],
  },
  {
    id: 'reason.proof.second',
    kind: 'proof_order',
    title: 'Second exercise',
    concept_id: 'dsa.sorting.merge',
    concept_label: 'Merge sort: merging, stability and recurrence',
    domain: 'data_structures_algorithms',
    kp_ordinal: 1,
    kp_label: 'The merge step',
    prompt: 'Order the second proof.',
    origin: { source_title: 'A source', note: 'Original wording.' },
    steps: [{ id: 'a', text: 'A' }, { id: 'b', text: 'B' }],
  },
]

const fullPayload = {
  exercises,
  domain_counts: { data_structures_algorithms: 2 },
  is_sampler: false,
}

beforeEach(() => {
  listExercises.mockReset().mockResolvedValue(fullPayload)
  listAttempts.mockReset().mockResolvedValue({ attempts: [], summary: [], by_exercise: {} })
  window.history.replaceState({}, '', '/reasoning')
  submitAttempt.mockReset().mockResolvedValue({
    attempt_id: 1,
    exercise_id: 'reason.proof.first',
    kind: 'proof_order',
    concept_id: 'dsa.search.binary',
    correct: true,
    score: 100,
    feedback: 'This is a valid proof.',
    created_at: '2026-11-27T00:00:00Z',
  })
  requestSocraticTurn.mockReset().mockResolvedValue({
    reply: 'What invariant must hold after shrinking the interval?',
    turn: 1,
    max_turns: 6,
    used_ai: true,
    using_user_model: true,
    provider: 'gemini',
  })
})

describe('the Reasoning Lab page', () => {
  it('renders inline math in the prompt through KaTeX', async () => {
    listExercises.mockResolvedValue({
      exercises: [{ ...exercises[0], prompt: 'Order the steps that prove $x^2 \\ge 0$.' }],
      domain_counts: { data_structures_algorithms: 1 },
      is_sampler: false,
    })
    render(<ReasoningPage />)
    await screen.findAllByText('First exercise')
    await waitFor(() => expect(document.querySelector('.katex')).not.toBeNull())
  })

  it('shows the Free sampler banner instead of a denial', async () => {
    listExercises.mockResolvedValue({
      exercises: [exercises[0]],
      domain_counts: { data_structures_algorithms: 1 },
      is_sampler: true,
      locked_total: 147,
    })
    render(<ReasoningPage />)
    expect(await screen.findByText(/3 free preview exercises/)).toBeTruthy()
    expect(screen.getByText(/147 more across 8 domains/)).toBeTruthy()
  })

  it('filters by domain from the compact domain picker without hiding the list', async () => {
    render(<ReasoningPage />)
    await screen.findAllByText('First exercise')
    fireEvent.click(screen.getByRole('button', { name: /Domain filter/ }))
    fireEvent.click(screen.getByRole('button', { name: /Data Structures/ }))
    expect(screen.getAllByText('First exercise').length).toBeGreaterThan(0)
  })

  it('filters exercises live using the search input', async () => {
    render(<ReasoningPage />)
    await screen.findAllByText('First exercise')
    fireEvent.change(screen.getByRole('searchbox', { name: 'Search exercises' }), {
      target: { value: 'merge' },
    })
    expect(screen.getByText('Showing 1 of 2')).toBeTruthy()
    expect(screen.getByText('Second exercise')).toBeTruthy()
  })

  it('filters to a concept from the deep link and offers a reset', async () => {
    window.history.replaceState({}, '', '/reasoning?concept=dsa.sorting.merge')
    render(<ReasoningPage />)
    expect(await screen.findByText('Showing exercises for Merge sort: merging, stability and recurrence')).toBeTruthy()
    expect(screen.queryAllByText('First exercise').length).toBe(0)
    fireEvent.click(screen.getByRole('button', { name: 'Show all' }))
    await waitFor(() => expect(screen.getAllByText('First exercise').length).toBeGreaterThan(0))
  })

  it('advances to the next exercise and focuses its heading', async () => {
    render(<ReasoningPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Submit answer' }))
    fireEvent.click(await screen.findByRole('button', { name: 'Next exercise' }))
    const heading = await screen.findByRole('heading', { name: 'Second exercise' })
    await waitFor(() => expect(document.activeElement).toBe(heading))
  })

  it('puts the selected exercise before the list in the document', async () => {
    render(<ReasoningPage />)
    const list = await screen.findByRole('region', { name: 'Exercises' })
    const article = screen.getByRole('article')
    const nodes = Array.from(document.querySelectorAll('article, section[aria-label="Exercises"]'))
    expect(nodes.indexOf(article)).toBeLessThan(nodes.indexOf(list))
  })

  it('moves focus to the selected exercise heading', async () => {
    render(<ReasoningPage />)
    fireEvent.click(await screen.findByText('Second exercise'))
    const heading = await screen.findByRole('heading', { name: 'Second exercise' })
    await waitFor(() => expect(document.activeElement).toBe(heading))
    expect(screen.getByText('KP 1: The merge step')).toBeTruthy()
  })

  it('announces the verdict and gives the Learn link a touch target', async () => {
    render(<ReasoningPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Submit answer' }))
    const status = await screen.findByRole('status')
    expect(status.textContent).toContain('This is a valid proof.')
    await waitFor(() => expect(document.activeElement).toBe(status))
    expect(screen.getByText('Best 100 / 100')).toBeTruthy()
    const link = screen.getByRole('link', { name: /Open .* in Learn/ })
    expect(link.className).toContain('min-h-[44px]')
  })

  it('clears a stale verdict when the arrangement changes', async () => {
    render(<ReasoningPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Submit answer' }))
    await screen.findByRole('status')
    fireEvent.click(screen.getByRole('button', { name: 'Set order' }))
    await waitFor(() => expect(screen.queryByRole('status')).toBeNull())
  })

  it('does not count a retried attempt twice', async () => {
    render(<ReasoningPage />)
    fireEvent.click(await screen.findByRole('button', { name: 'Submit answer' }))
    await screen.findByText('1 attempt')
    fireEvent.click(screen.getByRole('button', { name: 'Submit answer' }))
    await waitFor(() => expect(screen.getByText('1 attempt')).toBeTruthy())
    expect(screen.queryByText('2 attempts')).toBeNull()
  })

  it('loads the recommended order with the catalogue, in one request', async () => {
    render(<ReasoningPage />)
    await screen.findAllByText('First exercise')
    expect(listExercises).toHaveBeenCalledTimes(1)
    expect(listExercises).toHaveBeenCalledWith({ mode: 'recommended' })
  })

  it('explains a locked domain instead of showing an empty list', async () => {
    listExercises.mockResolvedValue({
      exercises: [exercises[0]],
      domain_counts: { data_structures_algorithms: 1, calc1: 18 },
      is_sampler: true,
      locked_total: 147,
      recommended_ids: [exercises[0].id],
    })
    render(<ReasoningPage />)
    await screen.findAllByText('First exercise')
    fireEvent.click(screen.getByRole('button', { name: /Domain filter/ }))
    fireEvent.click(screen.getByRole('button', { name: /Calculus I/ }))
    expect(await screen.findByText(/Calculus I has 18 drills in Mathua Plus/)).toBeTruthy()
    expect(screen.queryByText('No exercise matches these filters.')).toBeNull()
    fireEvent.click(screen.getByRole('button', { name: 'View the 3 free preview exercises' }))
    await waitFor(() => expect(screen.getAllByText('First exercise').length).toBeGreaterThan(0))
  })

  it('shows how many of a domain are solved for a Plus account', async () => {
    listAttempts.mockResolvedValue({
      attempts: [],
      summary: [],
      by_exercise: {
        'reason.proof.first': {
          attempts: 2,
          best_score: 100,
          last_score: 100,
          solved: true,
          last_attempted_at: '2026-11-27T00:00:00Z',
          needs_review: false,
        },
      },
    })
    render(<ReasoningPage />)
    await screen.findAllByText('First exercise')
    fireEvent.click(screen.getByRole('button', { name: /Domain filter/ }))
    const option = screen.getByRole('button', { name: /Data Structures/ })
    expect(option.textContent).toContain('1/2')
  })

  it('switches to the Progress tab and lets the learner jump back to an exercise', async () => {
    listAttempts.mockResolvedValue({
      attempts: [
        {
          attempt_id: 9,
          exercise_id: 'reason.proof.second',
          kind: 'proof_order',
          concept_id: 'dsa.sorting.merge',
          correct: true,
          score: 100,
          feedback: 'Valid proof.',
          created_at: '2026-12-01T00:00:00Z',
        },
      ],
      summary: [
        {
          concept_id: 'dsa.sorting.merge',
          attempts: 1,
          best_score: 100,
          last_attempt: '2026-12-01T00:00:00Z',
        },
      ],
      by_exercise: {},
    })
    render(<ReasoningPage />)
    await screen.findAllByText('First exercise')
    fireEvent.click(screen.getByRole('tab', { name: /Progress/ }))
    expect(await screen.findByText('By concept')).toBeTruthy()
    expect(screen.getByText('Recent attempts')).toBeTruthy()
    fireEvent.click(screen.getByRole('button', { name: /Second exercise/ }))
    expect(await screen.findByRole('heading', { name: 'Second exercise' })).toBeTruthy()
  })

  it('opens the Socratic reasoning side panel when Talk it through is clicked', async () => {
    render(<ReasoningPage />)
    await screen.findAllByText('First exercise')
    fireEvent.click(screen.getByRole('button', { name: 'Talk it through' }))
    expect(await screen.findByText('What invariant must hold after shrinking the interval?')).toBeTruthy()
    expect(screen.getByText('Using your model')).toBeTruthy()
  })
})
