'use client'

import { useEffect, useMemo, useState } from 'react'
import Link from 'next/link'
import type { CoursePlan } from '../../lib/api'
import PaginationBar from './PaginationBar'

export function SummaryTile({ label, value }: { label: string; value: string }) {
  return (
    <div className="border border-mathua-border bg-mathua-surface p-3 min-w-0">
      <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">{label}</p>
      <p className="mt-1 text-xl text-mathua-primary">{value}</p>
    </div>
  )
}

export function PlanItemRow({
  item,
  onOpenLesson,
  onOpenTutor,
}: {
  item: CoursePlan['items'][number]
  onOpenLesson?: (conceptId: string) => void
  onOpenTutor?: (conceptId: string) => void
}) {
  const kind = item.kind === 'review' ? 'Review' : item.kind === 'practice' ? 'Practice' : 'Learn'
  const blocked = item.prerequisite_status === 'missing_prerequisites'
  const conceptId = item.concept_id || ''

  return (
    <li className="border-b border-mathua-border py-2.5 last:border-b-0 min-w-0">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <div className="min-w-0 flex flex-wrap items-center gap-2">
          {onOpenLesson && conceptId ? (
            <button
              type="button"
              onClick={() => onOpenLesson(conceptId)}
              className="min-w-0 text-left text-sm text-mathua-blue hover:underline break-words"
            >
              {item.title}
            </button>
          ) : (
            <Link href={item.href} className="min-w-0 text-sm text-mathua-blue hover:underline break-words">
              {item.title}
            </Link>
          )}
          {onOpenTutor && conceptId ? (
            <button
              type="button"
              onClick={() => onOpenTutor(conceptId)}
              className="border border-mathua-border bg-mathua-bg px-1.5 py-0.5 font-mono text-[10px] text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue"
            >
              Tutor
            </button>
          ) : null}
        </div>
        <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
          {kind}
          {item.minutes > 0 ? ` ${item.minutes} min` : ''}
          {(item.parts ?? 1) > 1 ? ` · part ${item.part ?? 1}/${item.parts}` : ''}
        </span>
      </div>
      <div className="mt-1 flex flex-wrap gap-2 font-mono text-[10px] text-mathua-muted">
        {item.target_date ? (
          <span>{item.target_date}</span>
        ) : (
          <span>
            Unscheduled{item.unscheduled_reason ? ` · ${item.unscheduled_reason.replaceAll('_', ' ')}` : ''}
          </span>
        )}
        {blocked ? <span className="text-mathua-red">Blocked by prerequisites</span> : null}
        {item.completed_at ? <span className="text-mathua-green">Completed</span> : null}
      </div>
    </li>
  )
}

export function FeasibilityPanel({ plan }: { plan: CoursePlan }) {
  const f = plan.feasibility
  if (!f || !f.status) return null
  const label = f.status.replaceAll('_', ' ')
  const tone =
    f.status === 'infeasible'
      ? 'text-mathua-red'
      : f.status === 'feasible_with_warnings'
        ? 'text-mathua-blue'
        : 'text-mathua-primary'
  return (
    <div className="border border-mathua-border bg-mathua-surface p-4">
      <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">Deadline feasibility</h3>
      <p className={`mt-1.5 text-sm font-medium ${tone}`}>{label}</p>
      <p className="mt-1 text-xs text-mathua-muted">{f.reason}</p>
      <div className="mt-3 grid gap-2 font-mono text-[10px] text-mathua-muted sm:grid-cols-2 lg:grid-cols-4">
        <span>Study days: {f.available_study_days}</span>
        <span>Capacity: {f.capacity_minutes} min</span>
        <span>Required: {f.required_minutes} min</span>
        <span>Unscheduled: {f.unscheduled_minutes} min</span>
      </div>
      {f.warnings && f.warnings.length > 0 ? (
        <ul className="mt-3 list-disc space-y-1 pl-5 text-xs text-mathua-muted">
          {f.warnings.map((warning) => (
            <li key={warning}>{warning.replaceAll('_', ' ')}</li>
          ))}
        </ul>
      ) : null}
    </div>
  )
}

export interface CoursePlanPaneProps {
  plan: CoursePlan
  planError: string
  mergePlanProgress: boolean
  onToggleMergePlanProgress: (next: boolean) => void
  onOpenProgress: () => void
  onOpenLesson: (conceptId: string) => void
  onOpenTutor: (conceptId: string) => void
}

export default function CoursePlanPane({
  plan,
  planError,
  mergePlanProgress,
  onToggleMergePlanProgress,
  onOpenProgress,
  onOpenLesson,
  onOpenTutor,
}: CoursePlanPaneProps) {
  const [query, setQuery] = useState('')
  const [kindFilter, setKindFilter] = useState<'all' | 'learn' | 'practice' | 'review' | 'blocked'>('all')
  const [page, setPage] = useState(1)
  const pageSize = 15

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return plan.items.filter((item) => {
      if (kindFilter === 'blocked' && item.prerequisite_status !== 'missing_prerequisites') return false
      if (kindFilter !== 'all' && kindFilter !== 'blocked' && item.kind !== kindFilter) return false
      if (!q) return true
      return item.title.toLowerCase().includes(q)
    })
  }, [plan.items, query, kindFilter])

  useEffect(() => {
    setPage(1)
  }, [query, kindFilter])

  const totalPages = Math.max(1, Math.ceil(filtered.length / pageSize))
  const safePage = Math.min(page, totalPages)
  const pageItems = filtered.slice((safePage - 1) * pageSize, safePage * pageSize)

  return (
    <div className="space-y-4 min-w-0">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="text-lg font-normal text-mathua-primary">Plan</h2>
          <p className="mt-1 font-mono text-[10px] text-mathua-muted">
            Revision {plan.revision} · {plan.daily_minutes} min per day
            {plan.exam_date ? ` · exam ${plan.exam_date}` : ' · no exam date'}
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <label className="flex min-h-[38px] items-center gap-2 border border-mathua-border bg-mathua-surface px-3 font-mono text-[10px] text-mathua-muted">
            <input
              type="checkbox"
              checked={mergePlanProgress}
              onChange={(event) => onToggleMergePlanProgress(event.target.checked)}
            />
            Show progress here
          </label>
          {!mergePlanProgress ? (
            <button
              type="button"
              onClick={onOpenProgress}
              className="min-h-[38px] border border-mathua-border bg-mathua-surface px-3 font-mono text-xs text-mathua-primary hover:border-mathua-blue"
            >
              Open progress
            </button>
          ) : null}
        </div>
      </div>

      {planError ? (
        <p className="text-sm text-mathua-red" role="alert">
          {planError}
        </p>
      ) : null}

      <div className="grid gap-3 sm:grid-cols-3 lg:grid-cols-6">
        <SummaryTile label="Items" value={`${plan.summary.total_items}`} />
        <SummaryTile label="Scheduled minutes" value={`${plan.summary.estimated_minutes}`} />
        <SummaryTile label="Unscheduled" value={`${plan.summary.unscheduled_items ?? 0}`} />
        <SummaryTile label="In progress" value={`${plan.summary.in_progress_items ?? 0}`} />
        <SummaryTile label="Due review" value={`${plan.summary.review_items}`} />
        <SummaryTile label="Blocked" value={`${plan.summary.blocked_items}`} />
      </div>

      <FeasibilityPanel plan={plan} />

      {!mergePlanProgress ? (
        <div className="border border-mathua-border bg-mathua-surface p-4">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">
              Sequence ({filtered.length})
            </h3>
            <div className="flex flex-wrap items-center gap-1.5">
              {(['all', 'learn', 'practice', 'review', 'blocked'] as const).map((k) => (
                <button
                  key={k}
                  type="button"
                  aria-pressed={kindFilter === k}
                  onClick={() => setKindFilter(k)}
                  className={`min-h-[30px] border px-2 font-mono text-[10px] uppercase ${
                    kindFilter === k
                      ? 'border-mathua-blue text-mathua-blue'
                      : 'border-mathua-border text-mathua-muted'
                  }`}
                >
                  {k}
                </button>
              ))}
              <input
                type="search"
                value={query}
                onChange={(event) => setQuery(event.target.value)}
                placeholder="Filter sequence..."
                aria-label="Filter study sequence"
                className="min-h-[44px] sm:min-h-[34px] w-full sm:w-48 min-w-0 border border-mathua-border bg-mathua-bg px-2.5 text-base sm:text-xs text-mathua-primary focus:border-mathua-blue"
              />
            </div>
          </div>
          {pageItems.length === 0 ? (
            <p className="mt-3 text-xs text-mathua-muted">No plan items match that filter.</p>
          ) : (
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
          )}
          <PaginationBar
            page={safePage}
            pageSize={pageSize}
            total={filtered.length}
            onPageChange={setPage}
            itemLabel="items"
          />
        </div>
      ) : null}

      <p className="text-xs text-mathua-muted">
        The order follows the prerequisite graph, then your evidence. Lines that are not placed are not silently dropped; they remain visible in the course.
      </p>
    </div>
  )
}
