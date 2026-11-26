'use client'

import ProofOrderInput from './ProofOrderInput'
import { proofOrderSubmission, type ProofItem } from '../../lib/api'

// One dispatcher for every proof answer surface. Only proof_order has an input
// today; adding a second kind means adding a case here rather than editing
// every host. An unknown kind is shown as an explicit unsupported state and
// seeds no submission, so a future server can serve it without any current
// host silently submitting the wrong shape.
export function isSupportedProofKind(kind: ProofItem['kind']): boolean {
  return kind === 'proof_order'
}

// The order a proof_order item starts with. Any other kind starts empty, which
// keeps the host's Check button disabled until an input for it exists.
export function proofInitialOrder(proof: ProofItem | null | undefined): string[] {
  if (!proof || !isSupportedProofKind(proof.kind)) return []
  return proof.steps?.map((step) => step.id) ?? []
}

// The answer a freshly served item submits. Empty for an unsupported kind so
// no host can post a proof_order payload for a different contract.
export function proofSeedAnswer(proof: ProofItem | null | undefined): string {
  const order = proofInitialOrder(proof)
  return order.length > 0 ? proofOrderSubmission(order) : ''
}

// The answer for the learner's current arrangement. Every host funnels moves
// through this, so an unsupported kind stays unsubmittable even if its public
// payload happens to carry steps.
export function proofAnswerForOrder(
  proof: ProofItem | null | undefined,
  order: string[],
): string {
  return proof && isSupportedProofKind(proof.kind) ? proofOrderSubmission(order) : ''
}

export default function ProofInput({
  proof,
  order,
  onChange,
  disabled = false,
}: {
  proof: ProofItem
  order: string[]
  onChange: (order: string[]) => void
  disabled?: boolean
}) {
  if (proof.kind === 'proof_order') {
    return (
      <ProofOrderInput
        steps={proof.steps ?? []}
        order={order}
        onChange={onChange}
        disabled={disabled}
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
