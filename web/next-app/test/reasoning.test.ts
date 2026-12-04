import { describe, it, expect } from 'vitest'
import { REASONING_KIND_HINT, reasoningKindLabel, reasoningProofItem } from '../lib/reasoning'
import type { ReasoningExercise } from '../lib/api'

const base = {
  id: 'reason.proof.x',
  title: 'A proof',
  concept_id: 'dsa.search.binary',
  concept_label: 'Binary search and ordered-search invariants',
  domain: 'data_structures_algorithms',
  kp_ordinal: 2,
  kp_label: 'The bound invariant',
  prompt: 'Order the steps.',
  origin: { source_title: 'A source', note: 'Original wording.' },
}

function exercise(over: Partial<ReasoningExercise>): ReasoningExercise {
  return { ...base, kind: 'proof_order', ...over }
}

describe('the Reasoning Lab maps its catalogue onto the shared proof widgets', () => {
  it('turns proof_order steps into statements', () => {
    const proof = reasoningProofItem(exercise({
      kind: 'proof_order',
      steps: [{ id: 's1', text: 'First' }, { id: 's2', text: 'Second' }],
    }))
    expect(proof.kind).toBe('proof_order')
    expect(proof.steps?.map((s) => s.statement)).toEqual(['First', 'Second'])
  })

  it('turns counterexample options into candidates', () => {
    const proof = reasoningProofItem(exercise({
      kind: 'counterexample_selection',
      options: [{ id: 'c1', text: 'One' }, { id: 'c2', text: 'Two' }],
    }))
    expect(proof.kind).toBe('counterexample')
    expect(proof.candidates?.map((c) => c.statement)).toEqual(['One', 'Two'])
  })

  it('turns assumption options into assumptions', () => {
    const proof = reasoningProofItem(exercise({
      kind: 'assumption_identification',
      options: [{ id: 'o1', text: 'Necessary' }],
    }))
    expect(proof.kind).toBe('assumption')
    expect(proof.assumptions?.map((a) => a.statement)).toEqual(['Necessary'])
  })

  it('labels every catalogue kind', () => {
    expect(reasoningKindLabel('assumption_identification')).toBe('Assumptions')
    expect(reasoningKindLabel('counterexample_selection')).toBe('Counterexample')
    expect(reasoningKindLabel('proof_order')).toBe('Proof order')
  })

  it('describes the assumption control as a necessary-condition selection', () => {
    expect(REASONING_KIND_HINT.assumption_identification).toContain('Select every condition that is necessary')
    expect(REASONING_KIND_HINT.assumption_identification).not.toContain('Classify')
  })
})
