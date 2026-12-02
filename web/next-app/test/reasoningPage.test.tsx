import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import type { ReactNode } from 'react'
import ReasoningPage from '../app/reasoning/page'

const listExercises = vi.fn()
const listAttempts = vi.fn()
const submitAttempt = vi.fn()

vi.mock('../hooks/useAuthState', () => ({
  useAuthState: () => ({ loggedIn: true }),
}))

vi.mock('../lib/api', () => ({
  getErrorMessage: (err: unknown) => String(err),
  listReasoningExercises: () => listExercises(),
  listReasoningAttempts: () => listAttempts(),
  submitReasoningAttempt: (...args: unknown[]) => submitAttempt(...args),
}))

vi.mock('../components/Header', () => ({ default: () => null }))
vi.mock('../components/BottomTabs', () => ({ default: () => null }))
vi.mock('../components/Footer', () => ({ default: () => null }))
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
    kp_ordinal: 1,
    kp_label: 'The merge step',
    prompt: 'Order the second proof.',
    origin: { source_title: 'A source', note: 'Original wording.' },
    steps: [{ id: 'a', text: 'A' }, { id: 'b', text: 'B' }],
  },
]

beforeEach(() => {
  listExercises.mockReset().mockResolvedValue(exercises)
  listAttempts.mockReset().mockResolvedValue({ attempts: [], summary: [] })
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
})

describe('the Reasoning Lab page', () => {
  it('puts the selected exercise before the list in the document', async () => {
    render(<ReasoningPage />)
    const list = await screen.findByRole('region', { name: 'Exercises' })
    const article = screen.getByRole('article')
    expect(article.compareDocumentPosition(list) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy()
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
})
