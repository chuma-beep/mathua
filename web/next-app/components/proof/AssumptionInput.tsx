'use client'

import { useId } from 'react'
import KatexContent from '../KatexContent'
import type { ProofStep } from '../../lib/api'

// Assumption identification is a multi-select: more than one assumption can be
// necessary, and the learner may choose none. Native checkboxes keep the
// control keyboard-operable without a custom drag or roving-tabindex widget.
export default function AssumptionInput({
  assumptions,
  selected,
  onChange,
  disabled = false,
}: {
  assumptions: ProofStep[]
  selected: string[]
  onChange: (selected: string[]) => void
  disabled?: boolean
}) {
  const group = useId()
  const hintId = `${group}-hint`

  function toggle(id: string) {
    onChange(selected.includes(id) ? selected.filter((x) => x !== id) : [...selected, id])
  }

  return (
    <div className="flex flex-col gap-2">
      <p id={hintId} className="font-mono text-[10px] text-mathua-muted">
        Select every assumption the claim needs. Leave out assumptions that are sufficient but stronger than needed, and assumptions that do not affect the claim.
      </p>
      <ul aria-describedby={hintId} className="space-y-2">
        {assumptions.map((assumption) => {
          const checked = selected.includes(assumption.id)
          return (
            <li key={assumption.id}>
              <label className="flex items-start gap-3 border border-mathua-border bg-mathua-surface px-3 py-2.5">
                <input
                  type="checkbox"
                  className="mt-0.5 h-5 w-5 shrink-0"
                  checked={checked}
                  disabled={disabled}
                  onChange={() => toggle(assumption.id)}
                  aria-label={`Select assumption: ${assumption.statement}`}
                />
                <KatexContent className="min-w-0 text-sm text-mathua-primary">{assumption.statement}</KatexContent>
              </label>
            </li>
          )
        })}
      </ul>
    </div>
  )
}
