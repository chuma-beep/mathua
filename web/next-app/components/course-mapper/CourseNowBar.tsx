'use client'

import Link from 'next/link'
import type { CourseTopic } from '../../lib/api'

export interface StudyNextItem {
  kind: 'review' | 'plan' | 'prerequisite' | 'concept'
  title: string
  detail: string
  action: string
  conceptId: string
}

export interface CourseNowBarProps {
  studyNext: StudyNextItem | null
  activeConceptId: string | null
  activeLabel: string
  activeStateLabel: string
  activeCta: string
  activeTopic?: CourseTopic | null
  diagBusy: boolean
  diagError: string
  briefCopied: boolean
  onOpenLesson: (conceptId: string) => void
  onOpenTutor: () => void
  onPickOnGraph: () => void
  onBeginDiagnostic: () => void
  onCopyStudyBrief: () => void
}

export default function CourseNowBar({
  studyNext,
  activeConceptId,
  activeLabel,
  activeStateLabel,
  activeCta,
  activeTopic,
  diagBusy,
  diagError,
  briefCopied,
  onOpenLesson,
  onOpenTutor,
  onPickOnGraph,
  onBeginDiagnostic,
  onCopyStudyBrief,
}: CourseNowBarProps) {
  const hasSeparateNext = Boolean(
    studyNext && studyNext.kind !== 'concept' && studyNext.conceptId !== activeConceptId,
  )

  return (
    <div className="space-y-3">
      {hasSeparateNext && studyNext ? (
        <div className="flex flex-col gap-3 border border-mathua-border bg-mathua-surface px-4 py-3 sm:flex-row sm:items-center sm:justify-between">
          <div className="min-w-0">
            <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Study next</p>
            <p className="mt-0.5 text-sm font-medium text-mathua-primary break-words">{studyNext.title}</p>
            <p className="mt-0.5 text-xs text-mathua-muted break-words">{studyNext.detail}</p>
          </div>
          {studyNext.kind === 'review' ? (
            <Link
              href="/review"
              className="inline-flex min-h-[38px] shrink-0 items-center border border-mathua-blue px-3.5 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint"
            >
              Review
            </Link>
          ) : (
            <button
              type="button"
              onClick={() => onOpenLesson(studyNext.conceptId)}
              className="min-h-[38px] shrink-0 border border-mathua-blue px-3.5 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint"
            >
              {studyNext.action}
            </button>
          )}
        </div>
      ) : null}

      <div className="border border-mathua-blue bg-mathua-surface p-4">
        <div className="flex flex-col gap-3 xl:flex-row xl:items-center xl:justify-between">
          <div className="min-w-0">
            <div className="flex flex-wrap items-center gap-2">
              <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">
                {hasSeparateNext ? 'Now' : 'Study next'}
              </span>
              <span className="font-mono text-[10px] text-mathua-muted">
                {activeStateLabel}
                {activeTopic?.source_location ? ` · ${activeTopic.source_location}` : ''}
                {activeTopic?.parent ? ` · under ${activeTopic.parent}` : ''}
              </span>
            </div>
            <p className="mt-1 text-base sm:text-lg font-medium text-mathua-primary break-words">
              {activeLabel}
            </p>
            {activeTopic?.status === 'suggested' && activeTopic.confidence === 'low' ? (
              <p className="mt-1 text-xs text-mathua-muted break-words">
                This mapping needs a quick check. You can still start the lesson.
              </p>
            ) : null}
          </div>

          <div className="flex shrink-0 flex-col gap-2 sm:flex-row sm:flex-wrap sm:items-center">
            {activeConceptId ? (
              <button
                type="button"
                onClick={() => onOpenLesson(activeConceptId)}
                className="min-h-[44px] w-full sm:w-auto bg-mathua-blue px-4 font-mono text-xs text-white hover:bg-mathua-blue-hover"
              >
                {activeCta}
              </button>
            ) : (
              <button
                type="button"
                onClick={onPickOnGraph}
                className="min-h-[44px] w-full sm:w-auto bg-mathua-blue px-4 font-mono text-xs text-white hover:bg-mathua-blue-hover"
              >
                Pick a topic
              </button>
            )}

            {activeConceptId || activeTopic ? (
              <button
                type="button"
                onClick={onOpenTutor}
                className="min-h-[44px] w-full sm:w-auto border border-mathua-blue bg-mathua-bg px-3.5 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint"
              >
                Socratic Tutor
              </button>
            ) : null}
          </div>
        </div>

        <div className="mt-3 flex flex-wrap items-center justify-between gap-2 border-t border-mathua-border pt-2.5">
          <div className="flex flex-wrap items-center gap-3">
            <button
              type="button"
              onClick={onBeginDiagnostic}
              disabled={diagBusy}
              className="min-h-[36px] font-mono text-[11px] text-mathua-blue underline underline-offset-2 disabled:opacity-50"
            >
              {diagBusy ? 'Finding your level...' : 'Not sure? Find my level'}
            </button>
            <button
              type="button"
              onClick={onPickOnGraph}
              className="min-h-[36px] font-mono text-[11px] text-mathua-muted hover:text-mathua-blue"
            >
              Choose another topic
            </button>
            <button
              type="button"
              onClick={onCopyStudyBrief}
              className="min-h-[36px] font-mono text-[11px] text-mathua-muted hover:text-mathua-blue"
            >
              {briefCopied ? 'Copied study brief' : 'Copy study brief'}
            </button>
          </div>
          <p className="text-[11px] text-mathua-muted">
            Optional quick check to skip topics you already know.
          </p>
        </div>

        {diagError ? (
          <p className="mt-2 text-xs text-mathua-red" role="alert">
            {diagError}
          </p>
        ) : null}
      </div>
    </div>
  )
}
