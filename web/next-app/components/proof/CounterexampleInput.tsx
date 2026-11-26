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
}: {
  candidates: ProofStep[]
  selected: string
  onChange: (candidateId: string) => void
  disabled?: boolean
}) {
  const group = useId()
  const hintId = `${group}-hint`
  const [announcement, setAnnouncement] = useState('')

  return (
    <div className="border border-mathua-border bg-mathua-surface p-3">
      <p id={hintId} className="mb-2 font-mono text-[11px] text-mathua-secondary">
        Select exactly one example. A counterexample must satisfy the stated hypotheses and still make the conclusion fail.
      </p>
      <ul className="space-y-2" aria-describedby={hintId}>
        {candidates.map((candidate) => (
          <li key={candidate.id}>
            <label className="flex cursor-pointer items-start gap-2 border border-mathua-border px-2 py-2 hover:bg-mathua-blue-faint">
              <input
                type="radio"
                name={group}
                value={candidate.id}
                checked={selected === candidate.id}
                disabled={disabled}
                onChange={() => {
                  onChange(candidate.id)
                  setAnnouncement(`Selected: ${candidate.statement}`)
                }}
                className="mt-0.5 h-4 w-4 shrink-0"
              />
              <span className="min-w-0 text-sm text-mathua-primary">
                <KatexContent>{candidate.statement}</KatexContent>
              </span>
            </label>
          </li>
        ))}
      </ul>
      <p role="status" aria-live="polite" className="sr-only">{announcement}</p>
    </div>
  )
}
