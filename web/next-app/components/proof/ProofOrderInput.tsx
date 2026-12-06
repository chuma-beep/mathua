'use client'

import { useEffect, useId, useRef, useState } from 'react'
import KatexContent from '../KatexContent'
import type { ProofStep } from '../../lib/api'

// Arrange the statements of a structured proof item.
//
// The order of this list is the answer, so the interaction must work without a
// pointer: every row carries Move up and Move down buttons, and a live region
// names the position a moved step landed in. Dragging is deliberately absent.
// A drag-only control excludes keyboard and screen-reader users from the only
// answer the item accepts, and a drag implementation layered beside the buttons
// would be a second way to do the same thing with its own bugs.
//
// Some statements do not belong to the proof. They are listed separately and
// can be set aside, because the grader scores selection as well as order and the
// page supplies no hint about which is which: leaving a statement out is part
// of the answer, not a property the server can mark for the learner.
//
// Focus follows the step the learner just acted on. A boundary move disables
// the button that was pressed, and without this the browser drops focus to the
// document body, so the next Tab starts at the top of the page.
type FocusTarget = { id: string; kind: 'up' | 'down' | 'aside' | 'include' }

export default function ProofOrderInput({
  steps,
  order,
  onChange,
  disabled = false,
  allowAside = true,
  showHint = true,
}: {
  steps: ProofStep[]
  order: string[]
  onChange: (order: string[]) => void
  disabled?: boolean
  allowAside?: boolean
  showHint?: boolean
}) {
  const hintID = useId()
  const [announcement, setAnnouncement] = useState('')
  const pending = useRef<FocusTarget | null>(null)
  const upRefs = useRef(new Map<string, HTMLButtonElement>())
  const downRefs = useRef(new Map<string, HTMLButtonElement>())
  const asideRefs = useRef(new Map<string, HTMLButtonElement>())
  const includeRefs = useRef(new Map<string, HTMLButtonElement>())
  const byID = new Map(steps.map((step) => [step.id, step]))
  const list = order.map((id) => byID.get(id)).filter((step): step is ProofStep => Boolean(step))
  const included = new Set(order)
  const omitted = steps.filter((step) => !included.has(step.id))

  useEffect(() => {
    const goal = pending.current
    if (!goal) return
    pending.current = null
    const candidates = {
      up: upRefs.current.get(goal.id),
      down: downRefs.current.get(goal.id),
      aside: asideRefs.current.get(goal.id),
      include: includeRefs.current.get(goal.id),
    }
    // A boundary move disables the pressed direction, so fall back to the
    // other direction on the same statement before leaving the row. A button
    // that exists but is disabled cannot take focus, so it is not a candidate.
    const usable = (...buttons: Array<HTMLButtonElement | undefined>) =>
      buttons.find((button): button is HTMLButtonElement => button !== undefined && !button.disabled)
    const target =
      goal.kind === 'up'
        ? usable(candidates.up, candidates.down, candidates.aside)
        : goal.kind === 'down'
          ? usable(candidates.down, candidates.up, candidates.aside)
          : usable(candidates[goal.kind], candidates.up)
    target?.focus()
  }, [order, steps])

  function move(from: number, delta: number) {
    const to = from + delta
    if (to < 0 || to >= order.length) return
    const next = order.slice()
    ;[next[from], next[to]] = [next[to], next[from]]
    pending.current = { id: order[from], kind: delta < 0 ? 'up' : 'down' }
    onChange(next)
    setAnnouncement(`Moved "${list[from].statement}" to position ${to + 1} of ${order.length}.`)
  }

  function setAside(id: string) {
    const step = byID.get(id)
    if (!step) return
    pending.current = { id, kind: 'include' }
    onChange(order.filter((current) => current !== id))
    setAnnouncement(`Set aside "${step.statement}". It will not be submitted.`)
  }

  function include(id: string) {
    const step = byID.get(id)
    if (!step || included.has(id)) return
    pending.current = { id, kind: 'aside' }
    onChange([...order, id])
    setAnnouncement(`Included "${step.statement}" at position ${order.length + 1} of ${order.length + 1}.`)
  }

  function controlRef(kind: FocusTarget['kind'], id: string) {
    const map =
      kind === 'up' ? upRefs : kind === 'down' ? downRefs : kind === 'aside' ? asideRefs : includeRefs
    return (node: HTMLButtonElement | null) => {
      if (node) map.current.set(id, node)
      else map.current.delete(id)
    }
  }

  const buttonClass =
    'min-h-10 border border-mathua-border bg-mathua-bg px-2.5 font-mono text-[10px] text-mathua-secondary transition-colors hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-35 sm:min-h-8'

  return (
    <div className="space-y-3">
      {showHint && (
        <p id={hintID} className="font-mono text-[11px] text-mathua-secondary">
          Use Up and Down to put the statements in the order the proof needs
          {allowAside ? ', and set aside any statement the proof does not use' : ''}.
        </p>
      )}
      <ol aria-describedby={showHint ? hintID : undefined} className="space-y-2">
        {list.map((step, i) => (
          <li
            key={step.id}
            className="flex flex-col gap-2.5 border border-mathua-border bg-mathua-surface px-3.5 py-2.5 sm:px-4 sm:py-3 sm:flex-row sm:items-center sm:justify-between"
          >
            <div className="flex min-w-0 flex-1 items-start gap-2.5 sm:gap-3">
              <span
                aria-hidden="true"
                className="mt-0.5 inline-flex h-5 w-6 shrink-0 items-center justify-center border border-mathua-border bg-mathua-bg font-mono text-[10px] text-mathua-muted"
              >
                {String(i + 1).padStart(2, '0')}
              </span>
              <KatexContent className="min-w-0 flex-1 overflow-x-auto text-sm leading-relaxed text-mathua-primary">
                {step.statement}
              </KatexContent>
            </div>
            <div className="flex gap-1.5 sm:shrink-0">
              <button
                ref={controlRef('up', step.id)}
                type="button"
                onClick={() => move(i, -1)}
                disabled={disabled || i === 0}
                aria-label={`Move step ${i + 1} up: ${step.statement}`}
                className={`${buttonClass} flex-1 sm:flex-none`}
              >
                ↑ Up
              </button>
              <button
                ref={controlRef('down', step.id)}
                type="button"
                onClick={() => move(i, 1)}
                disabled={disabled || i === list.length - 1}
                aria-label={`Move step ${i + 1} down: ${step.statement}`}
                className={`${buttonClass} flex-1 sm:flex-none`}
              >
                ↓ Down
              </button>
              {allowAside && (
                <button
                  ref={controlRef('aside', step.id)}
                  type="button"
                  onClick={() => setAside(step.id)}
                  disabled={disabled}
                  aria-label={`Set aside step ${i + 1}: ${step.statement}`}
                  className={`${buttonClass} flex-1 sm:flex-none`}
                >
                  Set aside
                </button>
              )}
            </div>
          </li>
        ))}
      </ol>
      {allowAside && omitted.length > 0 && (
        <div className="border-t border-mathua-border pt-3 space-y-2">
          <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
            Set aside ({omitted.length})
          </p>
          <ul className="space-y-1.5">
            {omitted.map((step) => (
              <li
                key={step.id}
                className="flex flex-col gap-2 border border-dashed border-mathua-border bg-mathua-bg px-4 py-2.5 sm:flex-row sm:items-center sm:justify-between"
              >
                <div className="min-w-0 flex-1">
                  <KatexContent className="text-sm text-mathua-secondary">
                    {step.statement}
                  </KatexContent>
                </div>
                <button
                  ref={controlRef('include', step.id)}
                  type="button"
                  onClick={() => include(step.id)}
                  disabled={disabled}
                  aria-label={`Include statement: ${step.statement}`}
                  className={`${buttonClass} w-full sm:w-auto sm:shrink-0`}
                >
                  Include
                </button>
              </li>
            ))}
          </ul>
        </div>
      )}
      <p role="status" aria-live="polite" className="sr-only">
        {announcement}
      </p>
    </div>
  )
}
