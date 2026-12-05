'use client'

import { useMemo } from 'react'
import Link from 'next/link'
import type {
  ReasoningAttemptRes,
  ReasoningExercise,
  ReasoningRollup,
  ReasoningSummaryRes,
} from '../../lib/api'
import { reasoningKindLabel } from '../../lib/reasoning'
import { DOMAIN_LABELS, DOMAIN_ORDER } from '../../lib/graphDomains'

interface ReasoningProgressViewProps {
  exercises: ReasoningExercise[]
  domainCounts: Record<string, number>
  rollup: Record<string, ReasoningRollup>
  summary: ReasoningSummaryRes[]
  history: ReasoningAttemptRes[]
  historyError: string
  onOpenExercise: (exerciseID: string) => void
  onFilterDomain: (domainKey: string) => void
  onFilterConcept: (conceptID: string, label: string) => void
}

export default function ReasoningProgressView({
  exercises,
  domainCounts,
  rollup,
  summary,
  history,
  historyError,
  onOpenExercise,
  onFilterDomain,
  onFilterConcept,
}: ReasoningProgressViewProps) {
  const stats = useMemo(() => {
    let solved = 0
    let attempted = 0
    let needsReview = 0
    for (const exercise of exercises) {
      const row = rollup[exercise.id]
      if (!row || row.attempts === 0) continue
      attempted += 1
      if (row.solved) solved += 1
      if (row.needs_review) needsReview += 1
    }
    return { solved, attempted, needsReview, total: exercises.length }
  }, [exercises, rollup])

  const domainRows = useMemo(() => {
    return DOMAIN_ORDER.filter((key) => (domainCounts[key] ?? 0) > 0).map((key) => {
      const available = exercises.filter((e) => e.domain === key)
      const solved = available.filter((e) => rollup[e.id]?.solved).length
      const total = domainCounts[key] ?? available.length
      return {
        key,
        label: DOMAIN_LABELS[key] ?? key,
        solved,
        total,
        unlocked: available.length > 0,
      }
    })
  }, [domainCounts, exercises, rollup])

  const titleFor = (exerciseID: string) =>
    exercises.find((e) => e.id === exerciseID)?.title ?? exerciseID
  const conceptLabelFor = (conceptID: string) =>
    exercises.find((e) => e.concept_id === conceptID)?.concept_label ?? conceptID

  return (
    <div className="min-h-0 flex-1 overflow-y-auto">
      <div className="mx-auto w-full max-w-5xl px-4 py-6 sm:px-8 sm:py-8 space-y-8">
        {/* KPI summary cards */}
        <section aria-label="Progress summary" className="grid grid-cols-2 sm:grid-cols-4 gap-3">
          <div className="border border-mathua-border bg-mathua-surface p-4">
            <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
              Solved
            </p>
            <p className="mt-1.5 font-mono text-2xl text-mathua-primary">
              {stats.solved}
              <span className="text-sm text-mathua-muted"> / {stats.total}</span>
            </p>
          </div>
          <div className="border border-mathua-border bg-mathua-surface p-4">
            <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
              Attempted
            </p>
            <p className="mt-1.5 font-mono text-2xl text-mathua-primary">
              {stats.attempted}
            </p>
          </div>
          <div className="border border-mathua-border bg-mathua-surface p-4">
            <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
              Needs review
            </p>
            <p className="mt-1.5 font-mono text-2xl text-mathua-primary">
              {stats.needsReview}
            </p>
          </div>
          <div className="border border-mathua-border bg-mathua-surface p-4">
            <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
              Concepts practiced
            </p>
            <p className="mt-1.5 font-mono text-2xl text-mathua-primary">
              {summary.length}
            </p>
          </div>
        </section>

        {historyError && (
          <div
            role="alert"
            className="border border-mathua-red bg-mathua-surface p-3.5 font-mono text-xs text-mathua-red"
          >
            {historyError}
          </div>
        )}

        {/* By domain */}
        <section aria-label="Progress by domain" className="space-y-3">
          <div className="flex items-center justify-between gap-2">
            <h2 className="font-mono text-xs uppercase tracking-wider text-mathua-primary">
              By domain
            </h2>
            <span className="font-mono text-[11px] text-mathua-muted">
              Click a domain to practice it
            </span>
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-2.5">
            {domainRows.map((row) => {
              const pct = row.total > 0 ? Math.round((row.solved / row.total) * 100) : 0
              return (
                <button
                  key={row.key}
                  type="button"
                  onClick={() => onFilterDomain(row.key)}
                  className="border border-mathua-border bg-mathua-surface p-3.5 text-left transition-colors hover:border-mathua-blue"
                >
                  <div className="flex items-baseline justify-between gap-2">
                    <span className="text-xs text-mathua-primary truncate">{row.label}</span>
                    <span className="shrink-0 font-mono text-[11px] text-mathua-secondary">
                      {row.solved}/{row.total}
                    </span>
                  </div>
                  <div className="mt-2.5 h-1.5 w-full bg-mathua-bg overflow-hidden">
                    <div
                      className="h-full bg-mathua-blue"
                      style={{ width: `${pct}%` }}
                    />
                  </div>
                </button>
              )
            })}
          </div>
        </section>

        {/* By concept + Recent attempts side by side on desktop */}
        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          {/* By concept */}
          <section aria-label="Progress by concept" className="space-y-3">
            <h2 className="font-mono text-xs uppercase tracking-wider text-mathua-primary">
              By concept
            </h2>
            {summary.length === 0 ? (
              <div className="border border-mathua-border bg-mathua-surface p-5 font-mono text-xs text-mathua-secondary">
                No reasoning attempts yet. Submit an answer in Practice to track concepts here.
              </div>
            ) : (
              <div className="border border-mathua-border bg-mathua-surface divide-y divide-mathua-border">
                {summary.map((row) => {
                  const label = conceptLabelFor(row.concept_id)
                  return (
                    <div
                      key={row.concept_id}
                      className="flex items-center justify-between gap-3 px-4 py-3"
                    >
                      <div className="min-w-0">
                        <button
                          type="button"
                          onClick={() => onFilterConcept(row.concept_id, label)}
                          className="text-left text-xs text-mathua-primary hover:text-mathua-blue truncate block max-w-full"
                        >
                          {label}
                        </button>
                        <p className="mt-0.5 font-mono text-[10px] text-mathua-muted">
                          {row.attempts === 1 ? '1 attempt' : `${row.attempts} attempts`} · Best {row.best_score} / 100
                        </p>
                      </div>
                      <Link
                        href={`/learn?concept=${encodeURIComponent(row.concept_id)}`}
                        className="shrink-0 font-mono text-[11px] text-mathua-blue hover:underline"
                      >
                        Learn →
                      </Link>
                    </div>
                  )
                })}
              </div>
            )}
          </section>

          {/* Recent attempts */}
          <section aria-label="Recent attempts" className="space-y-3">
            <h2 className="font-mono text-xs uppercase tracking-wider text-mathua-primary">
              Recent attempts
            </h2>
            {history.length === 0 ? (
              <div className="border border-mathua-border bg-mathua-surface p-5 font-mono text-xs text-mathua-secondary">
                Your recent reasoning submissions will appear here.
              </div>
            ) : (
              <div className="border border-mathua-border bg-mathua-surface divide-y divide-mathua-border">
                {history.map((attempt) => (
                  <button
                    key={attempt.attempt_id}
                    type="button"
                    onClick={() => onOpenExercise(attempt.exercise_id)}
                    className="flex w-full items-center justify-between gap-3 px-4 py-3 text-left transition-colors hover:bg-mathua-bg"
                  >
                    <div className="min-w-0">
                      <p className="truncate text-xs text-mathua-primary">
                        {titleFor(attempt.exercise_id)}
                      </p>
                      <p className="mt-0.5 font-mono text-[10px] text-mathua-muted">
                        {reasoningKindLabel(attempt.kind)} ·{' '}
                        {new Date(attempt.created_at).toLocaleDateString()}
                      </p>
                    </div>
                    <span
                      className={`shrink-0 border px-2 py-0.5 font-mono text-[10px] ${
                        attempt.correct
                          ? 'border-mathua-green text-mathua-green bg-mathua-bg'
                          : 'border-mathua-border text-mathua-secondary bg-mathua-bg'
                      }`}
                    >
                      {attempt.score} / 100
                    </span>
                  </button>
                ))}
              </div>
            )}
          </section>
        </div>
      </div>
    </div>
  )
}
