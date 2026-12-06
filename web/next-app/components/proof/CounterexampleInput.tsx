'use client'

import { useId, useState } from 'react'
import KatexContent from '../KatexContent'
import type { ProofStep } from '../../lib/api'

// Native radio group for counterexample selection. No drag, no custom widget:
// arrow keys, Tab and Space work because the controls are real radios.
export default function CounterexampleInput({
  candidates,
  selected,
  onChange,
  disabled = false,
  showHint = true,
}: {
  candidates: ProofStep[]
  selected: string
  onChange: (candidateId: string) => void
  disabled?: boolean
  showHint?: boolean
}) {
  const group = useId()
  const hintId = `${group}-hint`
  const [announcement, setAnnouncement] = useState('')

  return (
    <div className="flex flex-col gap-2.5">
      {showHint && (
        <p id={hintId} className="font-mono text-[11px] text-mathua-secondary">
          Select exactly one example. A counterexample must satisfy the stated hypotheses and still make the conclusion fail.
        </p>
      )}
      <ul className="space-y-2" aria-describedby={showHint ? hintId : undefined}>
        {candidates.map((candidate, idx) => {
          const isSelected = selected === candidate.id
          const letter = String.fromCharCode(65 + idx)
          return (
            <li key={candidate.id}>
              <label
                className={`flex cursor-pointer items-start gap-3 border px-4 py-3 transition-colors ${
                  isSelected
                    ? 'border-mathua-blue bg-mathua-blue-faint'
                    : 'border-mathua-border bg-mathua-surface hover:border-mathua-blue'
                } ${disabled ? 'cursor-not-allowed opacity-60' : ''}`}
              >
                <input
                  type="radio"
                  name={group}
                  value={candidate.id}
                  checked={isSelected}
                  disabled={disabled}
                  onChange={() => {
                    onChange(candidate.id)
                    setAnnouncement(`Selected: ${candidate.statement}`)
                  }}
                  className="mt-0.5 h-4 w-4 shrink-0 accent-mathua-blue"
                />
                <span
                  aria-hidden="true"
                  className={`mt-0.5 shrink-0 font-mono text-[10px] ${
                    isSelected ? 'text-mathua-blue' : 'text-mathua-muted'
                  }`}
                >
                  {letter}
                </span>
                <span className="min-w-0 flex-1 overflow-x-auto text-sm leading-relaxed text-mathua-primary">
                  <KatexContent>{candidate.statement}</KatexContent>
                </span>
              </label>
            </li>
          )
        })}
      </ul>
      <p role="status" aria-live="polite" className="sr-only">{announcement}</p>
    </div>
  )
}
