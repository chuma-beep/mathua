'use client'

import { useState, type ReactNode, type RefObject } from 'react'
import Link from 'next/link'
import type { CourseDocument, CourseMap, CourseTopic } from '../../lib/api'
import type { GraphStatus } from '../../lib/graphStatus'
import CourseNowBar, { type StudyNextItem } from './CourseNowBar'
import EmptyMap from './EmptyMap'
import OriginBadge from './OriginBadge'

export interface CourseGraphNode {
  id: string
  label: string
  domain: string
  prerequisites: string[]
}

export interface CourseOverviewPaneProps {
  map: CourseMap
  currentDocument?: CourseDocument
  courseCode: string
  courseTitle: string
  institution: string
  mapAssisted: boolean
  draftTopics: CourseTopic[]
  activeTopics: CourseTopic[]
  mappedTopics: CourseTopic[]
  unmatchedTopics: CourseTopic[]
  courseConceptIDs: string[]
  coursePrerequisiteIDs: string[]
  courseGraphConcepts: CourseGraphNode[]
  courseConceptStatuses: Record<string, GraphStatus>
  activeConceptId: string | null
  activeConcept?: CourseGraphNode | null
  activeTopic?: CourseTopic | null
  panelTopic?: CourseTopic | null
  panelConceptId: string | null
  activeLabel: string
  activeStateLabel: string
  activeCta: string
  studyNext: StudyNextItem | null
  examDate: string
  dailyMinutes: number
  learnedCount: number
  inProgressCount: number
  dueReviewCount: number
  courseProgress: number
  showPrerequisites: boolean
  canGroupWithAI?: boolean
  aiOrganizeBusy?: boolean
  aiOrganizeNotice?: string
  aiOrganizeError?: string
  saving: boolean
  diagBusy: boolean
  diagError: string
  briefCopied: boolean
  tourOpen: boolean
  railCollapsed: boolean
  graphSectionRef: RefObject<HTMLDivElement | null>
  graphElement: ReactNode
  sourceRailElement: ReactNode
  onDismissTour: () => void
  onCopyStudyBrief: () => void
  onFixSyllabus: () => void
  onOpenReviewForTopic: (topicId: string) => void
  onDiscardEmptyDocument: () => void
  onOpenLesson: (conceptId: string) => void
  onOpenTutor: (opts?: { topicId?: string; conceptId?: string }) => void
  onPickOnGraph: () => void
  onBeginDiagnostic: () => void
  onTogglePrerequisites: () => void
  onOrganizeWithAI?: () => void
}

export function ExtractionNotes({ map }: { map: CourseMap }) {
  const warnings = map.warnings ?? []
  if (!map.needs_ocr && warnings.length === 0) return null
  return (
    <div className="border border-mathua-border bg-mathua-surface p-4" role="status">
      <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">
        Syllabus notes
      </h3>
      {map.needs_ocr ? (
        <p className="mt-2 text-sm text-mathua-red">
          This document has no readable text. It may be a scan or a photograph. Upload a text PDF, DOCX, Markdown or plain text file. You can also add topics yourself.
        </p>
      ) : null}
      {warnings.length > 0 ? (
        <ul className="mt-2 list-disc pl-5 text-sm text-mathua-primary">
          {warnings.map((warning, index) => (
            <li key={`w-${index}`} className="break-words">
              {warning}
            </li>
          ))}
        </ul>
      ) : null}
    </div>
  )
}

export default function CourseOverviewPane({
  map,
  currentDocument,
  courseCode,
  courseTitle,
  institution,
  mapAssisted,
  draftTopics,
  activeTopics,
  mappedTopics,
  unmatchedTopics,
  courseConceptIDs,
  activeConceptId,
  activeConcept,
  activeTopic,
  panelTopic,
  panelConceptId,
  activeLabel,
  activeStateLabel,
  activeCta,
  studyNext,
  examDate,
  dailyMinutes,
  learnedCount,
  inProgressCount,
  dueReviewCount,
  courseProgress,
  showPrerequisites,
  canGroupWithAI = false,
  aiOrganizeBusy = false,
  aiOrganizeNotice = '',
  aiOrganizeError = '',
  saving,
  diagBusy,
  diagError,
  briefCopied,
  tourOpen,
  railCollapsed,
  graphSectionRef,
  graphElement,
  sourceRailElement,
  onDismissTour,
  onCopyStudyBrief,
  onFixSyllabus,
  onOpenReviewForTopic,
  onDiscardEmptyDocument,
  onOpenLesson,
  onOpenTutor,
  onPickOnGraph,
  onBeginDiagnostic,
  onTogglePrerequisites,
  onOrganizeWithAI,
}: CourseOverviewPaneProps) {
  const [graphExpanded, setGraphExpanded] = useState(true)
  if (draftTopics.length === 0) {
    return (
      <div className="mx-auto w-full max-w-4xl px-4 py-6 sm:px-6 space-y-5">
        <CourseTitleStrip
          map={map}
          currentDocument={currentDocument}
          courseCode={courseCode}
          courseTitle={courseTitle}
          institution={institution}
          mapAssisted={mapAssisted}
          onFixSyllabus={onFixSyllabus}
        />
        <EmptyMap
          emptyReason={map.empty_reason}
          needsOcr={map.needs_ocr}
          busy={saving}
          onAddTopics={onFixSyllabus}
          onDiscard={onDiscardEmptyDocument}
        />
        <ExtractionNotes map={map} />
      </div>
    )
  }

  return (
    <div className="flex flex-1 flex-col lg:flex-row lg:items-start min-w-0">
      {/* Main wide Course Canvas */}
      <div className="min-w-0 flex-1 px-4 py-5 sm:px-6 lg:px-8 space-y-5">
        <CourseTitleStrip
          map={map}
          currentDocument={currentDocument}
          courseCode={courseCode}
          courseTitle={courseTitle}
          institution={institution}
          mapAssisted={mapAssisted}
          onFixSyllabus={onFixSyllabus}
        />

        {tourOpen ? (
          <div className="border border-mathua-blue bg-mathua-surface p-4">
            <div className="flex flex-wrap items-start justify-between gap-3">
              <div className="min-w-0">
                <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">
                  First time here
                </p>
                <p className="mt-1 text-sm text-mathua-primary">Four things are enough to start.</p>
              </div>
              <button
                type="button"
                onClick={onDismissTour}
                className="min-h-[38px] shrink-0 border border-mathua-border bg-mathua-bg px-3 font-mono text-xs text-mathua-primary hover:border-mathua-blue"
              >
                Got it
              </button>
            </div>
            <ol className="mt-3 grid gap-2 text-xs text-mathua-muted sm:grid-cols-2">
              <li>
                <span className="text-mathua-primary">1.</span> The Now bar picks your next concept.
              </li>
              <li>
                <span className="text-mathua-primary">2.</span> Start lesson or Socratic Tutor opens it right here.
              </li>
              <li>
                <span className="text-mathua-primary">3.</span> Click any graph node to inspect or jump.
              </li>
              <li>
                <span className="text-mathua-primary">4.</span> Find my level is optional.
              </li>
            </ol>
            <Link
              href="/course-mapper/help"
              className="mt-2 inline-flex min-h-[36px] items-center font-mono text-[10px] text-mathua-blue underline underline-offset-2"
            >
              Open the full guide
            </Link>
          </div>
        ) : null}

        <CourseNowBar
          studyNext={studyNext}
          activeConceptId={activeConceptId}
          activeLabel={activeLabel}
          activeStateLabel={activeStateLabel}
          activeCta={activeCta}
          activeTopic={activeTopic}
          diagBusy={diagBusy}
          diagError={diagError}
          briefCopied={briefCopied}
          onOpenLesson={onOpenLesson}
          onOpenTutor={() =>
            onOpenTutor({
              topicId: activeTopic?.id,
              conceptId: activeConceptId ?? undefined,
            })
          }
          onPickOnGraph={onPickOnGraph}
          onBeginDiagnostic={onBeginDiagnostic}
          onCopyStudyBrief={onCopyStudyBrief}
        />

        {/* Compact Course Goal & Mastery Row (above graph so progress is immediate on mobile) */}
        <div className="space-y-2.5">
          <div className="grid grid-cols-2 gap-2.5 sm:grid-cols-4">
            <div className="border border-mathua-border bg-mathua-surface p-3 min-w-0 col-span-2 sm:col-span-1">
              <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Goal</p>
              <p className="mt-1 text-sm font-medium text-mathua-primary break-words">
                {examDate ? `By ${examDate}` : `${dailyMinutes} min/day`}
              </p>
              <button
                type="button"
                onClick={onFixSyllabus}
                className="mt-1 font-mono text-[10px] text-mathua-blue underline underline-offset-2"
              >
                Adjust goal
              </button>
            </div>
            <div className="border border-mathua-border bg-mathua-surface p-3 min-w-0">
              <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Learned</p>
              <p className="mt-1 text-lg text-mathua-primary">
                {learnedCount}/{courseConceptIDs.length}
              </p>
            </div>
            <div className="border border-mathua-border bg-mathua-surface p-3 min-w-0">
              <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">In progress</p>
              <p className="mt-1 text-lg text-mathua-primary">{inProgressCount}</p>
            </div>
            <div className="border border-mathua-border bg-mathua-surface p-3 min-w-0">
              <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Due review</p>
              <p className="mt-1 text-lg text-mathua-primary">{dueReviewCount}</p>
            </div>
          </div>

          <div
            className="h-2 w-full bg-mathua-border"
            aria-label={`Course progress ${courseProgress}%`}
            role="progressbar"
            aria-valuemin={0}
            aria-valuemax={100}
            aria-valuenow={courseProgress}
          >
            <div
              className="h-2 bg-mathua-blue"
              style={{ width: `${Math.max(0, Math.min(100, courseProgress))}%` }}
            />
          </div>
        </div>

        {unmatchedTopics.length > 0 ? (
          <div className="flex flex-col gap-2 border border-mathua-border bg-mathua-surface px-4 py-3 sm:flex-row sm:items-center sm:justify-between">
            <p className="text-xs text-mathua-secondary">
              {unmatchedTopics.length} line{unmatchedTopics.length === 1 ? '' : 's'} from your syllabus {unmatchedTopics.length === 1 ? 'was' : 'were'} not matched yet. You can clean them up with AI or ignore them.
            </p>
            <button
              type="button"
              onClick={onFixSyllabus}
              className="min-h-[40px] sm:min-h-[34px] shrink-0 border border-mathua-blue bg-mathua-bg px-3 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint"
            >
              Review unmatched
            </button>
          </div>
        ) : null}

        {/* Wide Interactive Course Knowledge Graph (collapsible on mobile for effortless scrolling) */}
        <div ref={graphSectionRef} tabIndex={-1} className="min-w-0 outline-none space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div>
              <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">
                Course map
              </h3>
              <p className="font-mono text-[10px] text-mathua-muted">
                {mappedTopics.length} topics · {courseConceptIDs.length} concepts
              </p>
            </div>
            <div className="flex flex-wrap items-center gap-2">
              {graphExpanded && canGroupWithAI && onOrganizeWithAI ? (
                <button
                  type="button"
                  onClick={onOrganizeWithAI}
                  disabled={aiOrganizeBusy}
                  className="min-h-[38px] sm:min-h-[34px] border border-mathua-blue bg-mathua-blue-faint px-2.5 font-mono text-[10px] text-mathua-blue hover:border-mathua-blue disabled:opacity-50"
                >
                  {aiOrganizeBusy ? 'Organizing with AI...' : 'Group into units with AI'}
                </button>
              ) : null}
              <button
                type="button"
                aria-expanded={graphExpanded}
                onClick={() => setGraphExpanded((v) => !v)}
                className="min-h-[38px] sm:min-h-[34px] border border-mathua-border bg-mathua-surface px-2.5 font-mono text-[10px] text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue"
              >
                {graphExpanded ? 'Hide map' : 'Show map'}
              </button>
              {graphExpanded ? (
                <button
                  type="button"
                  aria-pressed={showPrerequisites}
                  onClick={onTogglePrerequisites}
                  className="min-h-[38px] sm:min-h-[34px] border border-mathua-border bg-mathua-surface px-2.5 font-mono text-[10px] text-mathua-blue hover:border-mathua-blue"
                >
                  {showPrerequisites ? 'Hide prerequisites' : 'Show prerequisites'}
                </button>
              ) : null}
            </div>
          </div>

          {aiOrganizeNotice ? (
            <p className="text-xs text-mathua-blue break-words" role="status">{aiOrganizeNotice}</p>
          ) : null}
          {aiOrganizeError ? (
            <p className="text-xs text-mathua-red break-words" role="alert">{aiOrganizeError}</p>
          ) : null}

          {graphExpanded ? (
            <>
              <div role="region" aria-label="Course knowledge graph" className="overflow-hidden min-w-0">
                {graphElement}
              </div>

              <p className="flex flex-wrap gap-3 font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
                <span className="text-mathua-green">Mastered</span>
                <span className="text-mathua-blue">In progress</span>
                <span className="text-mathua-muted">Not started</span>
                <span>Arrows show prerequisites</span>
              </p>
            </>
          ) : null}
        </div>

        {/* Selected Node Inspector */}
        <div>
          {panelTopic ? (
            <div className="border border-mathua-border bg-mathua-surface p-4">
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="min-w-0 space-y-1">
                  <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
                    Selected concept
                  </p>
                  <h3 className="text-base font-medium text-mathua-primary break-words">
                    {panelTopic.concept_label || panelTopic.name}
                  </h3>
                  {panelTopic.original_name && panelTopic.original_name !== panelTopic.concept_label ? (
                    <p className="text-xs text-mathua-muted break-words">
                      From &ldquo;{panelTopic.original_name}&rdquo;
                    </p>
                  ) : null}
                  <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
                    {!panelTopic.concept_id
                      ? 'Not placed yet'
                      : panelTopic.confidence === 'low'
                        ? 'Placed, check this mapping'
                        : 'Placed in the course'}
                    {panelTopic.parent ? ` · under ${panelTopic.parent}` : ''}
                    {panelTopic.source_location ? ` · ${panelTopic.source_location}` : ''}
                  </p>
                  {panelTopic.rationale ? (
                    <p className="pt-1 text-sm text-mathua-secondary break-words">{panelTopic.rationale}</p>
                  ) : null}
                </div>
                <div className="flex flex-wrap gap-2">
                  {panelConceptId ? (
                    <button
                      type="button"
                      onClick={() => onOpenLesson(panelConceptId)}
                      className="inline-flex min-h-[38px] items-center border border-mathua-blue bg-mathua-bg px-3 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint"
                    >
                      Start this lesson
                    </button>
                  ) : null}
                  <button
                    type="button"
                    onClick={() =>
                      onOpenTutor({
                        topicId: panelTopic.id,
                        conceptId: panelConceptId ?? undefined,
                      })
                    }
                    className="min-h-[38px] border border-mathua-border bg-mathua-bg px-3 font-mono text-xs text-mathua-primary hover:border-mathua-blue"
                  >
                    Tutor this topic
                  </button>
                  <button
                    type="button"
                    onClick={() => onOpenReviewForTopic(panelTopic.id)}
                    className="min-h-[38px] border border-mathua-border bg-mathua-bg px-3 font-mono text-xs text-mathua-blue hover:border-mathua-blue"
                  >
                    Fix this mapping
                  </button>
                </div>
              </div>
            </div>
          ) : activeConcept ? (
            <div className="border border-mathua-border bg-mathua-surface p-4 flex flex-wrap items-center justify-between gap-3">
              <div className="min-w-0">
                <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
                  Prerequisite concept
                </p>
                <h3 className="mt-0.5 text-base font-medium text-mathua-primary break-words">
                  {activeConcept.label}
                </h3>
                <p className="mt-1 text-xs text-mathua-muted break-words">
                  This concept is a prerequisite on the course path, not a syllabus topic. You can still start it.
                </p>
              </div>
              <div className="flex flex-wrap gap-2 shrink-0">
                <button
                  type="button"
                  onClick={() => onOpenLesson(activeConcept.id)}
                  className="inline-flex min-h-[38px] items-center border border-mathua-blue bg-mathua-bg px-3 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint"
                >
                  Start this lesson
                </button>
                <button
                  type="button"
                  onClick={() => onOpenTutor({ conceptId: activeConcept.id })}
                  className="min-h-[38px] border border-mathua-border bg-mathua-bg px-3 font-mono text-xs text-mathua-primary hover:border-mathua-blue"
                >
                  Socratic Tutor
                </button>
              </div>
            </div>
          ) : (
            <div className="border border-mathua-border bg-mathua-surface p-4">
              <p className="text-xs text-mathua-muted">
                Select a node or syllabus topic to inspect its source and start the lesson. The graph is a view of your syllabus, not a second curriculum.
              </p>
            </div>
          )}
        </div>

        <ExtractionNotes map={map} />
      </div>

      {/* Collapsible Sticky Right-Hand Syllabus & Source Rail (desktop) */}
      {!railCollapsed && (
        <aside
          aria-label="Course syllabus rail"
          className="hidden lg:flex lg:sticky lg:top-14 lg:h-[calc(100dvh-3.5rem)] lg:w-[340px] xl:w-[372px] lg:shrink-0 lg:self-start lg:flex-col lg:border-l lg:border-mathua-border lg:bg-mathua-surface lg:overflow-y-auto"
        >
          <div className="p-4 space-y-4">{sourceRailElement}</div>
        </aside>
      )}
    </div>
  )
}

function CourseTitleStrip({
  map,
  currentDocument,
  courseCode,
  courseTitle,
  institution,
  mapAssisted,
  onFixSyllabus,
}: {
  map: CourseMap
  currentDocument?: CourseDocument
  courseCode: string
  courseTitle: string
  institution: string
  mapAssisted: boolean
  onFixSyllabus: () => void
}) {
  return (
    <div className="flex flex-wrap items-start justify-between gap-3 border-b border-mathua-border pb-4">
      <div className="min-w-0">
        {courseCode ? (
          <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">{courseCode}</p>
        ) : null}
        <h2 className="mt-0.5 text-xl font-normal tracking-tight text-mathua-primary break-words">
          {courseTitle}
        </h2>
        <p className="mt-0.5 text-xs text-mathua-muted break-words">
          {[
            institution,
            currentDocument?.filename,
            currentDocument?.page_count ? `${currentDocument.page_count} pages` : '',
            'Private',
          ]
            .filter(Boolean)
            .join(' · ')}
        </p>
      </div>
      <div className="flex flex-wrap items-center gap-2">
        <OriginBadge origin={map.origin} />
        {mapAssisted ? (
          <span className="border border-mathua-blue bg-mathua-blue-faint px-2 py-1 font-mono text-[10px] tracking-wide text-mathua-blue">
            AI-assisted
          </span>
        ) : null}
        <button
          type="button"
          onClick={onFixSyllabus}
          className="min-h-[44px] sm:min-h-[34px] border border-mathua-border bg-mathua-surface px-3.5 font-mono text-xs sm:text-[10px] uppercase tracking-wide text-mathua-primary hover:border-mathua-blue hover:text-mathua-blue"
        >
          Fix syllabus
        </button>
      </div>
    </div>
  )
}
