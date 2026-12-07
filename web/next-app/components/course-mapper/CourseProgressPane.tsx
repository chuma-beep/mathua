'use client'

import { useState } from 'react'
import Link from 'next/link'
import type { CourseDashboard, CoursePlan } from '../../lib/api'
import { FeasibilityPanel, PlanItemRow, SummaryTile } from './CoursePlanPane'
import PaginationBar from './PaginationBar'

const PLAN_BUCKETS = ['Today', 'Overdue', 'Upcoming', 'Due review', 'Blocked', 'Unscheduled', 'Completed'] as const
type PlanBucketName = (typeof PLAN_BUCKETS)[number]

function todayISO(now = new Date()): string {
  const year = now.getFullYear()
  const month = String(now.getMonth() + 1).padStart(2, '0')
  const day = String(now.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

function bucketFor(item: CoursePlan['items'][number], today: string): PlanBucketName {
  if (item.completed_at) return 'Completed'
  if (item.prerequisite_status === 'missing_prerequisites') return 'Blocked'
  if (item.kind === 'review') return 'Due review'
  if (!item.target_date) return 'Unscheduled'
  if (item.target_date < today) return 'Overdue'
  if (item.target_date === today) return 'Today'
  return 'Upcoming'
}

function PlanBucket({
  title,
  items,
  empty,
  onOpenLesson,
  onOpenTutor,
}: {
  title: string
  items: CoursePlan['items']
  empty?: string
  onOpenLesson: (conceptId: string) => void
  onOpenTutor: (conceptId: string) => void
}) {
  const [page, setPage] = useState(1)
  const pageSize = 6
  const totalPages = Math.max(1, Math.ceil(items.length / pageSize))
  const safePage = Math.min(page, totalPages)
  const pageItems = items.slice((safePage - 1) * pageSize, safePage * pageSize)

  return (
    <div className="border border-mathua-border bg-mathua-surface p-4 min-w-0">
      <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">
        {title} <span className="text-mathua-muted">({items.length})</span>
      </h3>
      {items.length === 0 ? (
        <p className="mt-2 text-xs text-mathua-muted">{empty ?? 'Nothing here.'}</p>
      ) : (
        <>
          <ul className="mt-2">
            {pageItems.map((item) => (
              <PlanItemRow
                key={`${item.id}-${item.part ?? 1}`}
                item={item}
                onOpenLesson={onOpenLesson}
                onOpenTutor={onOpenTutor}
              />
            ))}
          </ul>
          <PaginationBar
            page={safePage}
            pageSize={pageSize}
            total={items.length}
            onPageChange={setPage}
            compact
            itemLabel={title.toLowerCase()}
          />
        </>
      )}
    </div>
  )
}

export interface CourseProgressPaneProps {
  courseTitle: string
  dashboard: CourseDashboard
  activePlan: CoursePlan | null
  mergePlanProgress: boolean
  planError: string
  diagBusy: boolean
  saving: boolean
  onFixSyllabus: () => void
  onReplan: () => void
  onBuildPlan: () => void
  onDeleteCourse: () => void
  onOpenLesson: (conceptId: string) => void
  onOpenTutor: (conceptId: string) => void
}

export default function CourseProgressPane({
  courseTitle,
  dashboard,
  activePlan,
  mergePlanProgress,
  planError,
  diagBusy,
  saving,
  onFixSyllabus,
  onReplan,
  onBuildPlan,
  onDeleteCourse,
  onOpenLesson,
  onOpenTutor,
}: CourseProgressPaneProps) {
  return (
    <div className="space-y-4 min-w-0">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="min-w-0">
          <h2 className="text-lg font-normal text-mathua-primary break-words">Progress</h2>
          <p className="mt-1 font-mono text-[10px] text-mathua-muted">
            {courseTitle || 'Your course'} · {dashboard.unmatched.length} not placed line
            {dashboard.unmatched.length === 1 ? '' : 's'}
          </p>
        </div>
        <div className="flex flex-wrap gap-2">
          <button
            type="button"
            onClick={onFixSyllabus}
            className="min-h-[38px] border border-mathua-border bg-mathua-surface px-3 font-mono text-xs text-mathua-primary hover:border-mathua-blue"
          >
            Fix syllabus
          </button>
          <button
            type="button"
            onClick={onReplan}
            disabled={diagBusy}
            className="min-h-[38px] border border-mathua-blue bg-mathua-surface px-3 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint disabled:opacity-50"
          >
            {diagBusy ? 'Replanning...' : 'Replan'}
          </button>
          <button
            type="button"
            onClick={onDeleteCourse}
            disabled={saving}
            className="min-h-[38px] border border-mathua-red-faint bg-mathua-surface px-3 font-mono text-xs text-mathua-red hover:bg-mathua-surface-elevated disabled:opacity-50"
          >
            Delete
          </button>
        </div>
      </div>

      {planError ? (
        <p className="text-sm text-mathua-red" role="alert">
          {planError}
        </p>
      ) : null}

      <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        <SummaryTile label="Coverage" value={`${dashboard.readiness.coverage_percent}%`} />
        <SummaryTile label="Mastery" value={`${dashboard.readiness.mastery_percent}%`} />
        <SummaryTile label="Retention" value={`${dashboard.readiness.retention_percent}%`} />
        <SummaryTile label="Due reviews" value={`${dashboard.due_reviews}`} />
      </div>

      {dashboard.diagnostic?.completed_at ? (
        <div className="border border-mathua-border bg-mathua-surface p-4">
          <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">Diagnostic</h3>
          <p className="mt-2 text-sm text-mathua-primary">
            Completed {new Date(dashboard.diagnostic.completed_at).toLocaleDateString()}. Its result is stored with this course map; coverage and mastery above use your current evidence.
          </p>
        </div>
      ) : null}

      <div className="border border-mathua-border bg-mathua-surface p-4">
        <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">
          Readiness evidence
        </h3>
        <p className="mt-2 text-sm text-mathua-primary">{dashboard.readiness.evidence}</p>
        <p className="mt-1 text-xs text-mathua-muted">
          Level: {dashboard.readiness.level.replaceAll('_', ' ')}.{' '}
          {dashboard.readiness.evidence_sufficient
            ? 'There is enough evidence to describe this course.'
            : 'There is not yet enough evidence for a confident readiness description.'}
        </p>
      </div>

      {dashboard.weak_prerequisites.length > 0 ? (
        <div className="border border-mathua-border bg-mathua-surface p-4">
          <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">
            Weak prerequisites
          </h3>
          <ul className="mt-2 flex flex-wrap gap-2">
            {dashboard.weak_prerequisites.map((c) => (
              <li
                key={c.id}
                className="flex items-center gap-2 border border-mathua-border bg-mathua-bg px-2.5 py-1.5 text-xs text-mathua-primary"
              >
                <Link href={`/learn?concept=${encodeURIComponent(c.id)}`} className="text-mathua-blue hover:underline">
                  {c.label}
                </Link>
                <span className="font-mono text-[10px] text-mathua-muted">{c.status}</span>
                <button
                  type="button"
                  onClick={() => onOpenTutor(c.id)}
                  className="border border-mathua-border px-1.5 py-0.5 font-mono text-[10px] text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue"
                >
                  Tutor
                </button>
              </li>
            ))}
          </ul>
        </div>
      ) : null}

      {dashboard.unmatched.length > 0 ? (
        <div className="border border-mathua-border bg-mathua-surface p-4">
          <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">Not placed</h3>
          <ul className="mt-2 flex flex-wrap gap-2">
            {dashboard.unmatched.map((t) => (
              <li
                key={t.id}
                className="border border-mathua-border bg-mathua-bg px-2 py-1 text-xs text-mathua-primary break-words"
              >
                {t.name}
              </li>
            ))}
          </ul>
          <p className="mt-2 text-xs text-mathua-muted">
            These are visible on purpose. They are not counted as covered and are not forced into a concept.
          </p>
        </div>
      ) : null}

      {activePlan && !mergePlanProgress ? <FeasibilityPanel plan={activePlan} /> : null}

      {activePlan ? (
        <div className="grid gap-4 lg:grid-cols-2">
          {PLAN_BUCKETS.map((name) => (
            <PlanBucket
              key={name}
              title={name}
              items={activePlan.items.filter((item) => bucketFor(item, todayISO()) === name)}
              empty={
                name === 'Due review'
                  ? 'No review is due.'
                  : name === 'Unscheduled'
                    ? 'Every active item has a date.'
                    : name === 'Overdue'
                      ? 'Nothing is overdue.'
                      : 'Nothing here.'
              }
              onOpenLesson={onOpenLesson}
              onOpenTutor={onOpenTutor}
            />
          ))}
        </div>
      ) : (
        <div className="border border-mathua-border bg-mathua-surface p-4">
          <p className="text-sm text-mathua-primary">No study plan exists yet.</p>
          <button
            type="button"
            onClick={onBuildPlan}
            disabled={diagBusy}
            className="mt-3 min-h-[40px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue disabled:opacity-50"
          >
            {diagBusy ? 'Building...' : 'Build the plan'}
          </button>
        </div>
      )}
    </div>
  )
}
