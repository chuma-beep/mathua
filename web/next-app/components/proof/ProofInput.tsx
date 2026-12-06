'use client'

import ProofOrderInput from './ProofOrderInput'
import CounterexampleInput from './CounterexampleInput'
import AssumptionInput from './AssumptionInput'
import {
  proofAssumptionSubmission,
  proofCounterexampleSubmission,
  proofOrderSubmission,
  type ProofItem,
} from '../../lib/api'

// One dispatcher for every proof answer surface. A supported kind has a real
// input; an unknown kind is shown as an explicit unsupported state and seeds
// no submission, so a future server can serve it without any host silently
// submitting the wrong shape.
export function isSupportedProofKind(kind: ProofItem['kind']): boolean {
  return kind === 'proof_order' || kind === 'counterexample' || kind === 'assumption'
}

// The order a proof_order item starts with. Other kinds start empty, which
// keeps the host's Check button disabled until the learner selects something.
export function proofInitialOrder(proof: ProofItem | null | undefined): string[] {
  if (!proof || proof.kind !== 'proof_order') return []
  return proof.steps?.map((step) => step.id) ?? []
}

// The answer a freshly served item submits. Empty until the learner acts.
export function proofSeedAnswer(proof: ProofItem | null | undefined): string {
  const order = proofInitialOrder(proof)
  return order.length > 0 ? proofOrderSubmission(order) : ''
}

// The answer for the learner's current selection or arrangement. Every host
// funnels changes through this, so an unsupported kind stays unsubmittable.
export function proofAnswerForOrder(
  proof: ProofItem | null | undefined,
  order: string[],
): string {
  if (!proof) return ''
  if (proof.kind === 'proof_order') return proofOrderSubmission(order)
  if (proof.kind === 'counterexample') {
    return order[0] ? proofCounterexampleSubmission(order[0]) : ''
  }
  if (proof.kind === 'assumption') {
    return order.length > 0 ? proofAssumptionSubmission(order) : ''
  }
  return ''
}

export default function ProofInput({
  proof,
  order,
  onChange,
  disabled = false,
  allowAside = true,
  showHint = true,
}: {
  proof: ProofItem
  order: string[]
  onChange: (order: string[]) => void
  disabled?: boolean
  allowAside?: boolean
  showHint?: boolean
}) {
  if (proof.kind === 'proof_order') {
    return (
      <ProofOrderInput
        steps={proof.steps ?? []}
        order={order}
        onChange={onChange}
        disabled={disabled}
        allowAside={allowAside}
        showHint={showHint}
      />
    )
  }

  if (proof.kind === 'counterexample') {
    return (
      <CounterexampleInput
        candidates={proof.candidates ?? []}
        selected={order[0] ?? ''}
        onChange={(id) => onChange([id])}
        disabled={disabled}
        showHint={showHint}
      />
    )
  }

  if (proof.kind === 'assumption') {
    return (
      <AssumptionInput
        assumptions={proof.assumptions ?? []}
        selected={order}
        onChange={onChange}
        disabled={disabled}
        showHint={showHint}
      />
    )
  }

  return (
    <div
      role="alert"
      data-proof-kind={proof.kind}
      className="border border-mathua-border bg-mathua-surface px-3 py-2"
    >
      <p className="font-mono text-[11px] text-mathua-primary">
        This proof item uses a kind that this version cannot display yet.
      </p>
      <p className="mt-1 font-mono text-[11px] text-mathua-secondary">
        Nothing will be submitted for it. Skip the question or come back after an update.
      </p>
    </div>
  )
}
