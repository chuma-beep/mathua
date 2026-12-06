'use client'

import { useState } from 'react'
import Link from 'next/link'
import { Check, Plus } from '../icons'
import type { SocraticSessionView } from '../../lib/api'

const LEVEL_LABELS: Record<number, string> = {
  0: 'Unaware',
  1: 'Heard of it',
  2: 'Can follow',
  3: 'With help',
  4: 'Independent',
  5: 'Can teach',
}

interface SkillMapRailProps {
  session: SocraticSessionView
  busy: boolean
  onSelectSubskill: (subskillId: string) => void
  onChangeTargetLevel: (level: 4 | 5) => void
  onNewSession: () => void
  onShowSessions: () => void
  sessionCount: number
}

export default function SkillMapRail({
  session,
  busy,
  onSelectSubskill,
  onChangeTargetLevel,
  onNewSession,
  onShowSessions,
  sessionCount,
}: SkillMapRailProps) {
  const [copied, setCopied] = useState(false)

  const allMisconceptions = session.subskills.flatMap((sub) =>
    (sub.misconceptions ?? []).map((note) => ({ subskill: sub.title, note })),
  )

  async function copyStateBlock() {
    try {
      await navigator.clipboard.writeText(session.state_block)
      setCopied(true)
      window.setTimeout(() => setCopied(false), 2000)
    } catch {
      setCopied(false)
    }
  }

  return (
    <aside
      aria-label="Skill map"
      className="flex h-full min-h-0 flex-col bg-mathua-surface overflow-hidden"
    >
      {/* Top rail controls */}
      <div className="shrink-0 border-b border-mathua-border p-3 space-y-3">
        <div className="flex items-center justify-between gap-2">
          <button
            type="button"
            onClick={onShowSessions}
            className="font-mono text-[11px] text-mathua-secondary hover:text-mathua-blue"
          >
            ← All sessions ({sessionCount})
          </button>
          <button
            type="button"
            onClick={onNewSession}
            className="inline-flex h-8 items-center gap-1 border border-mathua-border bg-mathua-bg px-2.5 font-mono text-[10px] uppercase tracking-wider text-mathua-primary hover:border-mathua-blue hover:text-mathua-blue"
          >
            <Plus size={12} isAnimated={false} />
            <span>New</span>
          </button>
        </div>

        {/* Overall mastery progress */}
        <div className="space-y-1.5">
          <div className="flex items-baseline justify-between gap-2">
            <span className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
              Overall mastery
            </span>
            <span className="font-mono text-sm text-mathua-primary">
              {session.overall_percent}%
            </span>
          </div>
          <div
            role="progressbar"
            aria-label="Overall Socratic mastery"
            aria-valuenow={session.overall_percent}
            aria-valuemin={0}
            aria-valuemax={100}
            className="h-2 w-full bg-mathua-bg border border-mathua-border overflow-hidden"
          >
            <div
              className="h-full bg-mathua-blue transition-[width] duration-200"
              style={{ width: `${Math.min(100, Math.max(0, session.overall_percent))}%` }}
            />
          </div>
          <div className="flex items-center justify-between gap-2 pt-1">
            <span className="font-mono text-[10px] text-mathua-muted">Target level</span>
            <div className="flex border border-mathua-border bg-mathua-bg p-0.5">
              <button
                type="button"
                disabled={busy}
                onClick={() => onChangeTargetLevel(4)}
                className={`px-2 py-0.5 font-mono text-[10px] ${
                  session.target_level === 4
                    ? 'bg-mathua-blue-faint text-mathua-blue'
                    : 'text-mathua-secondary hover:text-mathua-primary'
                }`}
              >
                4/5
              </button>
              <button
                type="button"
                disabled={busy}
                onClick={() => onChangeTargetLevel(5)}
                className={`px-2 py-0.5 font-mono text-[10px] ${
                  session.target_level === 5
                    ? 'bg-mathua-blue-faint text-mathua-blue'
                    : 'text-mathua-secondary hover:text-mathua-primary'
                }`}
              >
                5/5
              </button>
            </div>
          </div>
        </div>
      </div>

      {/* Scrollable subskill list + misconceptions */}
      <div className="min-h-0 flex-1 overflow-y-auto p-3 space-y-4">
        <div className="space-y-1.5">
          <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
            Subskills (click to focus)
          </p>
          <div className="space-y-1.5">
            {session.subskills.map((sub) => {
              const isFocus = session.active_subskill_id === sub.id
              const isReview =
                session.phase === 'spaced_review' && session.review_subskill_id === sub.id
              const reachedTarget = sub.level >= session.target_level
              return (
                <button
                  key={sub.id}
                  type="button"
                  disabled={busy}
                  onClick={() => onSelectSubskill(sub.id)}
                  className={`w-full border p-2.5 text-left transition-colors ${
                    isReview
                      ? 'border-mathua-blue bg-mathua-blue-faint'
                      : isFocus
                        ? 'border-mathua-blue bg-mathua-blue-faint'
                        : 'border-mathua-border bg-mathua-bg hover:border-mathua-blue'
                  }`}
                >
                  <div className="flex items-start justify-between gap-2">
                    <span className="text-xs leading-snug text-mathua-primary">
                      {sub.title}
                    </span>
                    <span className="shrink-0 font-mono text-[10px] text-mathua-secondary">
                      {sub.level}/5
                    </span>
                  </div>

                  {/* Crisp 5-segment mastery meter */}
                  <div className="mt-2 grid grid-cols-5 gap-1" aria-hidden="true">
                    {[1, 2, 3, 4, 5].map((step) => (
                      <span
                        key={step}
                        className={`h-1.5 ${
                          sub.level >= step
                            ? reachedTarget
                              ? 'bg-mathua-green'
                              : 'bg-mathua-blue'
                            : 'bg-mathua-border'
                        }`}
                      />
                    ))}
                  </div>

                  <div className="mt-1.5 flex flex-wrap items-center justify-between gap-1 font-mono text-[10px] text-mathua-muted">
                    <span>{LEVEL_LABELS[sub.level] ?? 'Unaware'}</span>
                    <div className="flex items-center gap-1.5">
                      {!reachedTarget && sub.checks_passed > 0 && (
                        <span>{sub.checks_passed}/2 checks</span>
                      )}
                      {isReview && <span className="text-mathua-blue">Review</span>}
                      {!isReview && isFocus && <span className="text-mathua-blue">Focus</span>}
                      {reachedTarget && (
                        <span className="inline-flex items-center gap-0.5 text-mathua-green">
                          <Check size={10} isAnimated={false} />
                          <span>Ready</span>
                        </span>
                      )}
                    </div>
                  </div>
                </button>
              )
            })}
          </div>
        </div>

        {allMisconceptions.length > 0 && (
          <div className="space-y-1.5 border-t border-mathua-border pt-3">
            <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
              Misconceptions to watch
            </p>
            <ul className="space-y-1.5">
              {allMisconceptions.map((item, idx) => (
                <li
                  key={`${item.subskill}-${idx}`}
                  className="border border-mathua-border bg-mathua-bg p-2 font-mono text-[11px] leading-relaxed text-mathua-secondary"
                >
                  <span className="block text-[10px] text-mathua-muted">{item.subskill}</span>
                  <span>{item.note}</span>
                </li>
              ))}
            </ul>
          </div>
        )}
      </div>

      {/* Rail footer: portable state export + official Learn link */}
      <div className="shrink-0 border-t border-mathua-border p-3 space-y-2">
        <button
          type="button"
          onClick={() => void copyStateBlock()}
          className="h-9 w-full border border-mathua-border bg-mathua-bg px-3 font-mono text-[11px] text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue"
        >
          {copied ? 'State block copied' : 'Copy portable state block'}
        </button>
        {session.suggested_action && (
          <Link
            href={session.suggested_action.href}
            className="flex h-9 w-full items-center justify-center border border-mathua-blue bg-mathua-blue-faint px-3 font-mono text-[11px] text-mathua-blue no-underline hover:bg-mathua-bg"
          >
            {session.suggested_action.label} →
          </Link>
        )}
      </div>
    </aside>
  )
}
