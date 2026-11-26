import { describe, expect, it } from 'vitest'
import { render, screen } from '@testing-library/react'
import ProofInput, {
  isSupportedProofKind,
  proofAnswerForOrder,
  proofInitialOrder,
  proofSeedAnswer,
} from '../components/proof/ProofInput'
import type { ProofItem } from '../lib/api'

const orderItem: ProofItem = {
  v: 1,
  kind: 'proof_order',
  prompt: 'Arrange these steps into a proof.',
  steps: [
    { id: 's1', statement: 'Assume the contrary.' },
    { id: 's2', statement: 'Reach the contradiction.' },
  ],
}

// The four contract kinds are dispatched here, not in each host. Only
// proof_order has a renderer, so every other kind must land on the explicit
// unsupported state and seed no submission.
const unsupportedItems: ProofItem[] = [
  {
    v: 1,
    kind: 'proof_steps',
    prompt: 'Select the steps of the proof.',
    steps: [{ id: 's1', statement: 'Assume the contrary.' }],
  },
  {
    v: 1,
    kind: 'assumption',
    prompt: 'Accept the assumptions that are needed.',
    assumptions: [{ id: 'a1', statement: 'The domain is nonempty.' }],
  },
  {
    v: 1,
    kind: 'counterexample',
    prompt: 'Choose a counterexample.',
    candidates: [{ id: 'c1', statement: 'The zero map.' }],
  },
]

describe('proof kind dispatch', () => {
  it('renders the proof order input for proof_order', () => {
    render(<ProofInput proof={orderItem} order={['s1', 's2']} onChange={() => {}} />)

    expect(screen.getByRole('button', { name: /Move step 1 up/ })).toBeTruthy()
    expect(screen.getByText('Assume the contrary.')).toBeTruthy()
    expect(screen.queryByText(/cannot display yet/)).toBeNull()
    expect(isSupportedProofKind('proof_order')).toBe(true)
    expect(proofInitialOrder(orderItem)).toEqual(['s1', 's2'])
    expect(proofSeedAnswer(orderItem)).toBe('{"v":1,"kind":"proof_order","order":["s1","s2"]}')
    expect(proofAnswerForOrder(orderItem, ['s2', 's1'])).toBe(
      '{"v":1,"kind":"proof_order","order":["s2","s1"]}',
    )
  })

  for (const item of unsupportedItems) {
    it(`shows an explicit unsupported state for ${item.kind}`, () => {
      render(<ProofInput proof={item} order={[]} onChange={() => {}} />)

      const state = screen.getByRole('alert')
      expect(state.getAttribute('data-proof-kind')).toBe(item.kind)
      expect(state.textContent).toContain('cannot display yet')
      expect(state.textContent).toContain('Nothing will be submitted')
      expect(screen.queryByRole('button')).toBeNull()
      expect(isSupportedProofKind(item.kind)).toBe(false)
      expect(proofInitialOrder(item)).toEqual([])
      expect(proofSeedAnswer(item)).toBe('')
      expect(proofAnswerForOrder(item, ['s1'])).toBe('')
    })
  }
})
