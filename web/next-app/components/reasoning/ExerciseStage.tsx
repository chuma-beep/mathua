'use client'

import { type RefObject } from 'react'
import Link from 'next/link'
import KatexContent from '../KatexContent'
import ProofInput from '../proof/ProofInput'
import { ChevronLeft, ChevronRight, Lightbulb } from '../icons'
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
      className="mx-auto w-full max-w-3xl px-4 py-6 sm:px-8 sm:py-8 space-y-6"
    >
      {/* Compact top metadata and navigation strip */}
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-mathua-border pb-3">
        <div className="flex flex-wrap items-center gap-x-2.5 gap-y-1 font-mono text-[11px] text-mathua-muted">
          <span className="uppercase tracking-wider text-mathua-secondary">{domainLabel}</span>
          <span aria-hidden="true">·</span>
          <span>{reasoningKindLabel(exercise.kind)}</span>
          {positionLabel && (
            <>
              <span aria-hidden="true">·</span>
              <span>{positionLabel}</span>
            </>
          )}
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

        <div className="flex items-center gap-1.5">
          <Link
            href={`/learn?concept=${encodeURIComponent(exercise.concept_id)}`}
            className="inline-flex min-h-[44px] items-center px-2 font-mono text-[11px] text-mathua-blue hover:underline underline-offset-2"
          >
            Open {exercise.concept_label} in Learn →
          </Link>
          {canStep && (
            <div className="flex items-center border border-mathua-border bg-mathua-surface">
              <button
                type="button"
                onClick={onPrev}
                aria-label="Previous exercise"
                title="Previous exercise"
                className="flex h-9 w-9 items-center justify-center text-mathua-secondary hover:bg-mathua-bg hover:text-mathua-blue"
              >
                <ChevronLeft size={15} isAnimated={false} />
              </button>
              <span aria-hidden="true" className="h-5 w-px bg-mathua-border" />
              <button
                type="button"
                onClick={onNext}
                aria-label="Next exercise in list"
                title="Next exercise"
                className="flex h-9 w-9 items-center justify-center text-mathua-secondary hover:bg-mathua-bg hover:text-mathua-blue"
              >
                <ChevronRight size={15} isAnimated={false} />
              </button>
            </div>
          )}
        </div>
      </div>

      {/* Exercise title and prompt */}
      <div className="space-y-3">
        <div>
          <h2
            ref={headingRef}
            tabIndex={-1}
            className="text-xl sm:text-2xl font-normal tracking-tight text-mathua-primary focus:outline-none"
          >
            {exercise.title}
          </h2>
          {exercise.kp_label && (
            <p className="mt-1 font-mono text-xs text-mathua-muted">
              KP {exercise.kp_ordinal}: {exercise.kp_label}
            </p>
          )}
        </div>

        <div className="border border-mathua-border bg-mathua-surface p-4 sm:p-5 space-y-2.5">
          <div className="text-sm sm:text-[15px] leading-relaxed text-mathua-primary">
            <KatexContent>{exercise.prompt}</KatexContent>
          </div>
          <p className="font-mono text-[11px] text-mathua-muted">
            {REASONING_KIND_HINT[exercise.kind]}
          </p>
        </div>
      </div>

      {/* Interactive answer surface */}
      <div>
        <ProofInput
          proof={proof}
          order={order}
          onChange={onChangeOrder}
          disabled={busy}
        />
      </div>

      {/* Clean split action bar */}
      <div className="flex flex-wrap items-center justify-between gap-3 border-t border-mathua-border pt-4">
        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={onSubmit}
            disabled={busy || !canSubmit}
            className="min-h-[44px] border border-mathua-blue bg-mathua-blue px-5 font-mono text-xs text-mathua-surface transition-colors hover:bg-mathua-primary hover:border-mathua-primary disabled:opacity-40"
          >
            {busy ? 'Checking...' : 'Submit answer'}
          </button>
          <button
            type="button"
            onClick={onReset}
            disabled={busy}
            className="min-h-[44px] border border-mathua-border bg-mathua-surface px-4 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-40"
          >
            Reset
          </button>
          {result?.correct && (
            <button
              type="button"
              onClick={onNext}
              className="min-h-[44px] border border-mathua-blue bg-mathua-blue-faint px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-surface"
            >
              Next exercise
            </button>
          )}
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={onToggleSocraticMode}
            aria-pressed={socraticMode}
            className={`min-h-[40px] border px-3 font-mono text-[11px] transition-colors ${
              socraticMode
                ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-blue'
                : 'border-mathua-border bg-mathua-surface text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue'
            }`}
          >
            Socratic hints: {socraticMode ? 'On' : 'Off'}
          </button>
          <button
            type="button"
            onClick={onToggleSocraticOpen}
            aria-expanded={socraticOpen}
            className={`inline-flex min-h-[40px] items-center gap-1.5 border px-3 font-mono text-[11px] transition-colors ${
              socraticOpen
                ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-blue'
                : 'border-mathua-border bg-mathua-surface text-mathua-primary hover:border-mathua-blue hover:text-mathua-blue'
            }`}
          >
            <Lightbulb size={14} isAnimated={false} />
            <span>{socraticOpen ? 'Hide coach' : 'Talk it through'}</span>
          </button>
        </div>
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
            <div className="border border-mathua-blue bg-mathua-blue-faint p-3.5 space-y-1.5">
              <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-blue">
                Guiding question
              </p>
              <div className="text-xs leading-relaxed text-mathua-primary">
                <KatexContent>{result.socratic_hint}</KatexContent>
              </div>
            </div>
          )}

          {result.feedback && (
            <div className="text-xs leading-relaxed text-mathua-primary">
              <KatexContent>{result.feedback}</KatexContent>
            </div>
          )}

          {result.explanation && (
            <div className="border-t border-mathua-border pt-2.5 text-xs leading-relaxed text-mathua-secondary">
              <KatexContent>{result.explanation}</KatexContent>
            </div>
          )}
        </div>
      )}

      {/* Subtle provenance footer */}
      <footer className="border-t border-mathua-border pt-3 font-mono text-[11px] text-mathua-muted">
        <span>
          Source: {exercise.origin.source_title}
          {exercise.origin.note ? ` · ${exercise.origin.note}` : ''}
        </span>
        <span className="block mt-1">
          Recorded for your own review only. No XP, mastery, streak or review schedule changes.
        </span>
      </footer>
    </article>
  )
}
