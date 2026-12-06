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
  showHint = true,
}: {
  assumptions: ProofStep[]
  selected: string[]
  onChange: (selected: string[]) => void
  disabled?: boolean
  showHint?: boolean
}) {
  const group = useId()
  const hintId = `${group}-hint`

  function toggle(id: string) {
    onChange(selected.includes(id) ? selected.filter((x) => x !== id) : [...selected, id])
  }

  return (
    <div className="flex flex-col gap-2.5">
      {showHint && (
        <p id={hintId} className="font-mono text-[11px] text-mathua-muted">
          Select every assumption the claim needs. Leave out assumptions that are sufficient but stronger than needed, and assumptions that do not affect the claim.
        </p>
      )}
      <ul aria-describedby={showHint ? hintId : undefined} className="space-y-2">
        {assumptions.map((assumption, idx) => {
          const checked = selected.includes(assumption.id)
          const letter = String.fromCharCode(65 + idx)
          return (
            <li key={assumption.id}>
              <label
                className={`flex cursor-pointer items-start gap-3 border px-4 py-3 transition-colors ${
                  checked
                    ? 'border-mathua-blue bg-mathua-blue-faint'
                    : 'border-mathua-border bg-mathua-surface hover:border-mathua-blue'
                } ${disabled ? 'cursor-not-allowed opacity-60' : ''}`}
              >
                <input
                  type="checkbox"
                  className="mt-0.5 h-4 w-4 shrink-0 accent-mathua-blue"
                  checked={checked}
                  disabled={disabled}
                  onChange={() => toggle(assumption.id)}
                  aria-label={`Select assumption: ${assumption.statement}`}
                />
                <span
                  aria-hidden="true"
                  className={`mt-0.5 shrink-0 font-mono text-[10px] ${
                    checked ? 'text-mathua-blue' : 'text-mathua-muted'
                  }`}
                >
                  {letter}
                </span>
                <KatexContent className="min-w-0 flex-1 overflow-x-auto text-sm leading-relaxed text-mathua-primary">
                  {assumption.statement}
                </KatexContent>
              </label>
            </li>
          )
        })}
      </ul>
    </div>
  )
}
