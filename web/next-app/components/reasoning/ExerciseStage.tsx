'use client'

import { type RefObject } from 'react'
import Link from 'next/link'
import KatexContent from '../KatexContent'
import ProofInput from '../proof/ProofInput'
import { BookOpen, ChevronLeft, ChevronRight, Lightbulb } from '../icons'
import type {
  ProofItem,
  ReasoningAttemptRes,
  ReasoningExercise,
  ReasoningRollup,
} from '../../lib/api'
import { REASONING_KIND_HINT, reasoningKindLabel } from '../../lib/reasoning'
import { DOMAIN_LABELS } from '../../lib/graphDomains'

interface ExerciseStageProps {
  exercise: ReasoningExercise | null
  proof: ProofItem | null
  rollup?: ReasoningRollup
  order: string[]
  onChangeOrder: (next: string[]) => void
  canSubmit: boolean
  busy: boolean
  submitError: string
  result: ReasoningAttemptRes | null
  socraticMode: boolean
  onToggleSocraticMode: () => void
  socraticOpen: boolean
  onToggleSocraticOpen: () => void
  onLaunchTutor?: (exercise: ReasoningExercise) => void
  onSubmit: () => void
  onReset: () => void
  onPrev: () => void
  onNext: () => void
  canStep: boolean
  positionLabel?: string
  detailRef: RefObject<HTMLElement | null>
  headingRef: RefObject<HTMLHeadingElement | null>
  resultRef: RefObject<HTMLDivElement | null>
}

export default function ExerciseStage({
  exercise,
  proof,
  rollup,
  order,
  onChangeOrder,
  canSubmit,
  busy,
  submitError,
  result,
  socraticMode,
  onToggleSocraticMode,
  socraticOpen,
  onToggleSocraticOpen,
  onLaunchTutor,
  onSubmit,
  onReset,
  onPrev,
  onNext,
  canStep,
  positionLabel,
  detailRef,
  headingRef,
  resultRef,
}: ExerciseStageProps) {
  if (!exercise || !proof) {
    return (
      <article
        ref={detailRef}
        className="mx-auto flex w-full max-w-3xl flex-1 flex-col items-center justify-center px-4 py-16 text-center"
      >
        <p className="font-mono text-sm text-mathua-primary">
          Select an exercise to begin.
        </p>
        <p className="mt-2 max-w-md font-mono text-xs text-mathua-secondary">
          Answers are recorded for your own review and never change your XP, mastery, streak or review schedule.
        </p>
      </article>
    )
  }

  const domainLabel = DOMAIN_LABELS[exercise.domain] ?? exercise.domain

  return (
    <article
      ref={detailRef}
      className="flex flex-1 flex-col min-w-0 lg:h-full lg:min-h-0"
    >
      {/* Scrollable exercise content */}
      <div className="min-h-0 min-w-0 flex-1 lg:overflow-y-auto">
        <div className="mx-auto w-full max-w-3xl px-3.5 py-4 sm:px-8 sm:py-7 space-y-4 sm:space-y-6">
          {/* Responsive metadata + quick navigation header */}
          <div className="border-b border-mathua-border pb-3 space-y-2">
            <div className="flex items-center justify-between gap-2">
              <div className="flex items-center gap-2 min-w-0 font-mono text-[10px] sm:text-[11px] text-mathua-muted">
                <span className="truncate border border-mathua-border bg-mathua-surface px-2 py-0.5 uppercase tracking-wider text-mathua-secondary">
                  {domainLabel}
                </span>
                {positionLabel && (
                  <span className="shrink-0">{positionLabel}</span>
                )}
              </div>

              <div className="flex items-center gap-1.5 shrink-0">
                <Link
                  href={`/learn?concept=${encodeURIComponent(exercise.concept_id)}`}
                  aria-label={`Open ${exercise.concept_label} in Learn`}
                  title={`Open ${exercise.concept_label} in Learn`}
                  className="inline-flex min-h-[44px] items-center gap-1 border border-mathua-border bg-mathua-surface px-2.5 sm:px-3 font-mono text-[11px] text-mathua-blue hover:border-mathua-blue no-underline"
                >
                  <BookOpen size={13} isAnimated={false} />
                  <span>Learn →</span>
                </Link>
                {canStep && (
                  <div className="flex items-center border border-mathua-border bg-mathua-surface">
                    <button
                      type="button"
                      onClick={onPrev}
                      aria-label="Previous exercise"
                      title="Previous exercise"
                      className="flex h-11 w-9 items-center justify-center text-mathua-secondary hover:bg-mathua-bg hover:text-mathua-blue"
                    >
                      <ChevronLeft size={15} isAnimated={false} />
                    </button>
                    <span aria-hidden="true" className="h-5 w-px bg-mathua-border" />
                    <button
                      type="button"
                      onClick={onNext}
                      aria-label="Next exercise in list"
                      title="Next exercise"
                      className="flex h-11 w-9 items-center justify-center text-mathua-secondary hover:bg-mathua-bg hover:text-mathua-blue"
                    >
                      <ChevronRight size={15} isAnimated={false} />
                    </button>
                  </div>
                )}
              </div>
            </div>

            <div className="flex flex-wrap items-center gap-x-2 gap-y-1 font-mono text-[11px] text-mathua-muted">
              <span>{reasoningKindLabel(exercise.kind)}</span>
              {rollup && rollup.attempts > 0 && (
                <>
                  <span aria-hidden="true">·</span>
                  <span className="text-mathua-primary">
                    Best {rollup.best_score} / 100
                  </span>
                  <span>
                    {rollup.attempts === 1 ? '1 attempt' : `${rollup.attempts} attempts`}
                  </span>
                </>
              )}
            </div>
          </div>

          {/* Exercise title + concept subtitle */}
          <div className="space-y-1">
            <h2
              ref={headingRef}
              tabIndex={-1}
              className="text-lg sm:text-2xl font-normal tracking-tight text-mathua-primary focus:outline-none break-words"
            >
              {exercise.title}
            </h2>
            <div className="flex flex-wrap items-center gap-x-2 gap-y-0.5 font-mono text-[11px] sm:text-xs text-mathua-muted">
              <span>{exercise.concept_label}</span>
              {exercise.kp_label && (
                <>
                  <span aria-hidden="true">·</span>
                  <span>
                    KP {exercise.kp_ordinal}: {exercise.kp_label}
                  </span>
                </>
              )}
            </div>
          </div>

          {/* Framed prompt card (single concise instruction, overflow-x-auto for wide formulas) */}
          <div className="border border-mathua-border bg-mathua-surface p-4 sm:p-5 space-y-2.5 min-w-0">
            <div className="overflow-x-auto text-sm sm:text-[15px] leading-relaxed text-mathua-primary">
              <KatexContent>{exercise.prompt}</KatexContent>
            </div>
            <p className="border-t border-mathua-border pt-2.5 font-mono text-[11px] leading-relaxed text-mathua-muted">
              {REASONING_KIND_HINT[exercise.kind]}
            </p>
          </div>

          {/* Interactive answer surface */}
          <div className="min-w-0">
            <ProofInput
              proof={proof}
              order={order}
              onChange={onChangeOrder}
              disabled={busy}
              showHint={false}
            />
          </div>

          {/* Submission error */}
          {submitError && (
            <div
              role="alert"
              className="border border-mathua-red bg-mathua-surface p-3.5 font-mono text-xs text-mathua-red"
            >
              {submitError}
            </div>
          )}

          {/* Verdict and guiding question */}
          {result && (
            <div
              ref={resultRef}
              role="status"
              tabIndex={-1}
              aria-live="polite"
              className={`border bg-mathua-surface p-4 sm:p-5 space-y-3 focus:outline-none ${
                result.correct ? 'border-mathua-green' : 'border-mathua-border'
              }`}
            >
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span
                  className={`font-mono text-xs uppercase tracking-wider ${
                    result.correct ? 'text-mathua-green' : 'text-mathua-primary'
                  }`}
                >
                  {result.correct ? 'Correct' : 'Not quite yet'} · {result.score} / 100
                </span>
                {result.correct && (
                  <button
                    type="button"
                    onClick={onNext}
                    className="font-mono text-xs text-mathua-blue hover:underline"
                  >
                    Continue to next →
                  </button>
                )}
              </div>

              {result.socratic_hint && !result.correct && (
                <div className="border border-mathua-blue bg-mathua-blue-faint p-3.5 space-y-1.5 overflow-x-auto">
                  <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-blue">
                    Guiding question
                  </p>
                  <div className="text-xs leading-relaxed text-mathua-primary">
                    <KatexContent>{result.socratic_hint}</KatexContent>
                  </div>
                </div>
              )}

              {result.feedback && (
                <div className="overflow-x-auto text-xs leading-relaxed text-mathua-primary">
                  <KatexContent>{result.feedback}</KatexContent>
                </div>
              )}

              {result.explanation && (
                <div className="border-t border-mathua-border pt-2.5 overflow-x-auto text-xs leading-relaxed text-mathua-secondary">
                  <KatexContent>{result.explanation}</KatexContent>
                </div>
              )}
            </div>
          )}

          {/* Subtle provenance footer */}
          <footer className="border-t border-mathua-border pt-3 pb-2 font-mono text-[11px] leading-relaxed text-mathua-muted">
            <span>
              Source: {exercise.origin.source_title}
              {exercise.origin.note ? ` · ${exercise.origin.note}` : ''}
            </span>
            <span className="block mt-1">
              Recorded for your own review only. No XP, mastery, streak or review schedule changes.
            </span>
          </footer>
        </div>
      </div>

      {/* Responsive docked action bar: crisp 2-row mobile layout, single-row desktop layout */}
      <div className="sticky bottom-0 z-20 shrink-0 border-t border-mathua-border bg-mathua-surface px-3.5 pt-2.5 pb-[calc(0.625rem+env(safe-area-inset-bottom))] sm:px-8 sm:py-3">
        <div className="mx-auto flex w-full max-w-3xl flex-col gap-2 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between">
          {/* Primary submit + reset + next */}
          <div className="flex items-center gap-2">
            <button
              type="button"
              onClick={onSubmit}
              disabled={busy || !canSubmit}
              className="min-h-[44px] flex-1 sm:flex-none border border-mathua-blue bg-mathua-blue px-4 sm:px-5 font-mono text-xs text-mathua-surface transition-colors hover:bg-mathua-primary hover:border-mathua-primary disabled:opacity-40"
            >
              {busy ? 'Checking...' : 'Submit answer'}
            </button>
            <button
              type="button"
              onClick={onReset}
              disabled={busy}
              className="min-h-[44px] shrink-0 border border-mathua-border bg-mathua-bg px-3.5 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-40"
            >
              Reset
            </button>
            {result?.correct && (
              <button
                type="button"
                onClick={onNext}
                className="min-h-[44px] shrink-0 border border-mathua-blue bg-mathua-blue-faint px-3.5 font-mono text-xs text-mathua-blue hover:bg-mathua-bg"
              >
                Next exercise
              </button>
            )}
          </div>

          {/* Learning aids: clean single horizontal strip on mobile, right-aligned on desktop */}
          <div className="flex items-center gap-1.5 overflow-x-auto pb-0.5 sm:pb-0">
            <button
              type="button"
              onClick={onToggleSocraticMode}
              aria-pressed={socraticMode}
              className={`min-h-[36px] shrink-0 border px-2.5 font-mono text-[11px] whitespace-nowrap transition-colors ${
                socraticMode
                  ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-blue'
                  : 'border-mathua-border bg-mathua-bg text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue'
              }`}
            >
              Socratic hints: {socraticMode ? 'On' : 'Off'}
            </button>
            <button
              type="button"
              onClick={onToggleSocraticOpen}
              aria-expanded={socraticOpen}
              className={`inline-flex min-h-[36px] shrink-0 items-center gap-1.5 border px-2.5 font-mono text-[11px] whitespace-nowrap transition-colors ${
                socraticOpen
                  ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-blue'
                  : 'border-mathua-border bg-mathua-bg text-mathua-primary hover:border-mathua-blue hover:text-mathua-blue'
              }`}
            >
              <Lightbulb size={13} isAnimated={false} />
              <span>{socraticOpen ? 'Hide Socratic reasoning' : 'Talk it through'}</span>
            </button>
            {onLaunchTutor && (
              <button
                type="button"
                onClick={() => onLaunchTutor(exercise)}
                className="inline-flex min-h-[36px] shrink-0 items-center gap-1 border border-mathua-border bg-mathua-bg px-2.5 font-mono text-[11px] whitespace-nowrap text-mathua-blue hover:border-mathua-blue hover:bg-mathua-blue-faint"
              >
                <span>Master with Tutor →</span>
              </button>
            )}
          </div>
        </div>
      </div>
    </article>
  )
}
