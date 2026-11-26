import { describe, expect, it } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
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

const counterexampleItem: ProofItem = {
  v: 1,
  kind: 'counterexample',
  prompt: 'Choose a counterexample.',
  candidates: [
    { id: 'c1', statement: 'The zero map.' },
    { id: 'c2', statement: 'The identity map.' },
  ],
}

const unsupportedItems: ProofItem[] = [
  {
    v: 1,
    kind: 'proof_steps',
    prompt: 'Select the steps of the proof.',
    steps: [{ id: 's1', statement: 'Assume the contrary.' }],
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

  it('renders a native counterexample radio group and seeds no answer until selection', () => {
    let selected: string[] = []
    const { rerender } = render(
      <ProofInput proof={counterexampleItem} order={selected} onChange={(ids) => { selected = ids }} />,
    )
    expect(screen.getByRole('radio', { name: /zero map/i })).toBeTruthy()
    expect(screen.getByRole('radio', { name: /identity map/i })).toBeTruthy()
    expect(proofInitialOrder(counterexampleItem)).toEqual([])
    expect(proofSeedAnswer(counterexampleItem)).toBe('')
    expect(proofAnswerForOrder(counterexampleItem, [])).toBe('')

    fireEvent.click(screen.getByRole('radio', { name: /zero map/i }))
    expect(selected).toEqual(['c1'])
    rerender(
      <ProofInput proof={counterexampleItem} order={selected} onChange={(ids) => { selected = ids }} />,
    )
    expect(proofAnswerForOrder(counterexampleItem, selected)).toBe(
      '{"v":1,"kind":"counterexample","candidate_id":"c1"}',
    )
    expect(isSupportedProofKind('counterexample')).toBe(true)
  })

  it('renders a checkbox group for assumption roles and seeds no answer', () => {
    let selected: string[] = []
    const item: ProofItem = {
      v: 1,
      kind: 'assumption',
      prompt: 'Select the necessary assumptions.',
      assumptions: [
        { id: 'a1', statement: 'The map is continuous.' },
        { id: 'a2', statement: 'The map is injective.' },
      ],
    }
    const { rerender } = render(<ProofInput proof={item} order={selected} onChange={(ids) => { selected = ids }} />)
    expect(proofInitialOrder(item)).toEqual([])
    expect(proofSeedAnswer(item)).toBe('')
    expect(proofAnswerForOrder(item, [])).toBe('')
    fireEvent.click(screen.getByRole('checkbox', { name: /The map is continuous/ }))
    expect(selected).toEqual(['a1'])
    rerender(<ProofInput proof={item} order={selected} onChange={(ids) => { selected = ids }} />)
    expect(proofAnswerForOrder(item, selected)).toBe('{"v":1,"kind":"assumption","selected":["a1"]}')
    expect(isSupportedProofKind('assumption')).toBe(true)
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
