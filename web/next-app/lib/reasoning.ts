import type { ProofItem, ReasoningExercise, ReasoningKind } from './api'

// The Reasoning Lab stores its catalogue in the server's own vocabulary
// (assumption_identification, counterexample_selection, proof_order). The shared
// proof widgets speak the proof contract's shorter names. This module is the one
// translation point, so a page cannot accidentally pass the catalogue shape to a
// widget that expects `assumptions` or `candidates`.

export const REASONING_KIND_LABEL: Record<ReasoningKind, string> = {
  assumption_identification: 'Assumptions',
  counterexample_selection: 'Counterexample',
  proof_order: 'Proof order',
}

export const REASONING_KIND_HINT: Record<ReasoningKind, string> = {
  assumption_identification:
    'Select every condition that is necessary. Feedback also names conditions that are sufficient but unnecessary or irrelevant.',
  counterexample_selection:
    'Choose the example that satisfies the hypotheses and breaks the conclusion.',
  proof_order: 'Put the steps in an order that respects every dependency.',
}

export function reasoningKindLabel(kind: ReasoningKind): string {
  return REASONING_KIND_LABEL[kind] ?? kind
}

export function reasoningProofItem(e: ReasoningExercise): ProofItem {
  const base = { v: 1, prompt: e.prompt }
  if (e.kind === 'proof_order') {
    return {
      ...base,
      kind: 'proof_order',
      steps: (e.steps ?? []).map((s) => ({ id: s.id, statement: s.text })),
    }
  }
  if (e.kind === 'counterexample_selection') {
    return {
      ...base,
      kind: 'counterexample',
      candidates: (e.options ?? []).map((o) => ({ id: o.id, statement: o.text })),
    }
  }
  return {
    ...base,
    kind: 'assumption',
    assumptions: (e.options ?? []).map((o) => ({ id: o.id, statement: o.text })),
  }
}
