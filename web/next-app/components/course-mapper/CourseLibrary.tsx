'use client'

import { useEffect, useMemo, useState } from 'react'
import type { CourseDocument, CourseMapSummary } from '../../lib/api'
import OriginBadge from './OriginBadge'
import PaginationBar from './PaginationBar'

type LibraryFilter = 'all' | 'active' | 'needs_review' | 'empty'
type LibrarySort = 'recent' | 'exam' | 'progress' | 'title'
type LibraryView = 'grid' | 'list'

export interface CourseLibraryProps {
  maps: CourseMapSummary[]
  documents: CourseDocument[]
  saving: boolean
  onOpenMap: (mapId: string) => void
  onFixMap: (mapId: string) => void
  onDeleteDocument: (docId: string, label: string) => void
  onRetryFailed: (docId: string) => void
  onDeleteFailed: (docId: string) => void
  onOpenUpload: (droppedFile?: File) => void
}

function examBadge(raw?: string): { text: string; urgent: boolean } {
  const val = (raw ?? '').trim()
  if (!val) return { text: 'No exam date', urgent: false }
  const parsed = new Date(val)
  if (Number.isNaN(parsed.getTime())) return { text: `Exam ${val}`, urgent: false }
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const target = new Date(parsed)
  target.setHours(0, 0, 0, 0)
  const diffDays = Math.round((target.getTime() - today.getTime()) / (1000 * 60 * 60 * 24))
  if (diffDays < 0) return { text: 'Exam passed', urgent: false }
  if (diffDays === 0) return { text: 'Exam today', urgent: true }
  if (diffDays === 1) return { text: 'Exam tomorrow', urgent: true }
  if (diffDays <= 14) return { text: `Exam in ${diffDays}d`, urgent: true }
  return { text: `Exam ${val}`, urgent: false }
}

function examSortTime(raw?: string): number {
  const val = (raw ?? '').trim()
  if (!val) return Number.POSITIVE_INFINITY
  const parsed = new Date(val)
  return Number.isNaN(parsed.getTime()) ? Number.POSITIVE_INFINITY : parsed.getTime()
}

function mapCategory(entry: CourseMapSummary): Exclude<LibraryFilter, 'all'> {
  if (entry.origin === 'empty' || (entry.topic_count !== undefined && entry.topic_count === 0)) {
    return 'empty'
  }
  if (entry.status !== 'confirmed' || (entry.unplaced_count ?? 0) > 0 || (entry.needs_check_count ?? 0) > 0) {
    return 'needs_review'
  }
  return 'active'
}

function progressRatio(entry: CourseMapSummary): { percent: number; label: string } {
  const concepts = entry.concept_count ?? 0
  const mastered = entry.mastered_count ?? 0
  const topics = entry.topic_count ?? 0
  const mapped = entry.mapped_count ?? 0
  if (concepts > 0) {
    const percent = Math.round((mastered / concepts) * 100)
    return { percent, label: `${mastered}/${concepts} mastered` }
  }
  if (topics > 0) {
    const percent = Math.round((mapped / topics) * 100)
    return { percent, label: `${mapped}/${topics} placed` }
  }
  return { percent: 0, label: 'No topics yet' }
}

export default function CourseLibrary({
  maps,
  documents,
  saving,
  onOpenMap,
  onFixMap,
  onDeleteDocument,
  onRetryFailed,
  onDeleteFailed,
  onOpenUpload,
}: CourseLibraryProps) {
  const [query, setQuery] = useState('')
  const [filter, setFilter] = useState<LibraryFilter>('all')
  const [sort, setSort] = useState<LibrarySort>('recent')
  const [view, setView] = useState<LibraryView>('grid')
  const [page, setPage] = useState(1)
  const [dropActive, setDropActive] = useState(false)

  useEffect(() => {
    try {
      const saved = localStorage.getItem('mathua_course_library_view')
      if (saved === 'grid' || saved === 'list') setView(saved)
    } catch {
      // ignore storage failures
    }
  }, [])

  const switchView = (next: LibraryView) => {
    setView(next)
    setPage(1)
    try {
      localStorage.setItem('mathua_course_library_view', next)
    } catch {
      // ignore
    }
  }

  const docById = useMemo(() => new Map(documents.map((doc) => [doc.id, doc])), [documents])
  const failedDocs = useMemo(() => documents.filter((doc) => doc.status === 'failed'), [documents])

  const counts = useMemo(() => {
    let active = 0
    let needsReview = 0
    let empty = 0
    for (const m of maps) {
      const cat = mapCategory(m)
      if (cat === 'active') active++
      else if (cat === 'needs_review') needsReview++
      else empty++
    }
    return { all: maps.length, active, needs_review: needsReview, empty }
  }, [maps])

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    const list = maps.filter((entry) => {
      if (filter !== 'all' && mapCategory(entry) !== filter) return false
      if (!q) return true
      const doc = docById.get(entry.document_id)
      const haystack = [
        entry.title,
        entry.course_code,
        entry.institution,
        doc?.filename,
        entry.origin,
      ]
        .filter(Boolean)
        .join(' ')
        .toLowerCase()
      return haystack.includes(q)
    })

    const sorted = [...list]
    sorted.sort((a, b) => {
      if (sort === 'exam') {
        return examSortTime(a.exam_date) - examSortTime(b.exam_date)
      }
      if (sort === 'progress') {
        return progressRatio(b).percent - progressRatio(a).percent
      }
      if (sort === 'title') {
        const aTitle = (a.title || docById.get(a.document_id)?.filename || a.id).toLowerCase()
        const bTitle = (b.title || docById.get(b.document_id)?.filename || b.id).toLowerCase()
        return aTitle.localeCompare(bTitle)
      }
      const aTime = Date.parse(a.updated_at || a.created_at || '') || 0
      const bTime = Date.parse(b.updated_at || b.created_at || '') || 0
      return bTime - aTime
    })
    return sorted
  }, [maps, docById, filter, query, sort])

  // Reset to page 1 when search or filters change.
  useEffect(() => {
    setPage(1)
  }, [query, filter, sort])

  const showCreateTile = view === 'grid' && page === 1 && filter === 'all' && query.trim() === ''
  const pageSize = view === 'grid' ? 8 : 12
  const totalPages = Math.max(1, Math.ceil(filtered.length / pageSize))
  const safePage = Math.min(page, totalPages)
  const pageItems = filtered.slice((safePage - 1) * pageSize, safePage * pageSize)

  const continueCourse = useMemo(
    () => maps.find((m) => mapCategory(m) !== 'empty') ?? null,
    [maps],
  )
  const continueDoc = continueCourse ? docById.get(continueCourse.document_id) : undefined

  return (
    <div className="mt-6 min-w-0 space-y-5">
      {failedDocs.length > 0 ? (
        <details className="border border-mathua-red-faint bg-mathua-surface p-3" open>
          <summary className="cursor-pointer font-mono text-xs uppercase tracking-wide text-mathua-red">
            Failed uploads ({failedDocs.length})
          </summary>
          <ul className="mt-2 divide-y divide-mathua-border">
            {failedDocs.map((doc) => (
              <li key={doc.id} className="flex flex-wrap items-center justify-between gap-2 py-2">
                <div className="min-w-0 flex-1">
                  <p className="text-sm text-mathua-primary break-words">{doc.filename}</p>
                  <p className="font-mono text-[10px] text-mathua-red break-words">{doc.error}</p>
                </div>
                <div className="flex flex-wrap gap-2">
                  <button
                    type="button"
                    onClick={() => onRetryFailed(doc.id)}
                    disabled={saving}
                    className="min-h-[36px] border border-mathua-border px-3 font-mono text-[10px] text-mathua-blue disabled:opacity-50"
                  >
                    Retry
                  </button>
                  <button
                    type="button"
                    onClick={() => onDeleteFailed(doc.id)}
                    disabled={saving}
                    className="min-h-[36px] border border-mathua-red-faint px-3 font-mono text-[10px] text-mathua-red disabled:opacity-50"
                  >
                    Delete
                  </button>
                </div>
              </li>
            ))}
          </ul>
        </details>
      ) : null}

      {continueCourse ? (
        <div className="flex flex-col gap-3 border border-mathua-blue bg-mathua-surface p-4 sm:flex-row sm:items-center sm:justify-between">
          <div className="min-w-0">
            <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Jump back in</p>
            <p className="mt-1 text-base text-mathua-primary break-words">
              {continueCourse.course_code ? `${continueCourse.course_code} · ` : ''}
              {continueCourse.title || continueDoc?.filename || continueCourse.document_id}
            </p>
            <p className="mt-0.5 font-mono text-[10px] text-mathua-muted">
              {progressRatio(continueCourse).label}
              {continueCourse.due_reviews ? ` · ${continueCourse.due_reviews} due review` : ''}
              {continueCourse.exam_date ? ` · ${examBadge(continueCourse.exam_date).text}` : ''}
            </p>
          </div>
          <button
            type="button"
            onClick={() => onOpenMap(continueCourse.id)}
            className="min-h-[44px] shrink-0 border border-mathua-blue px-4 font-mono text-xs text-mathua-blue"
          >
            Continue course →
          </button>
        </div>
      ) : null}

      <div className="flex flex-col gap-3 border border-mathua-border bg-mathua-surface p-3 lg:flex-row lg:items-center lg:justify-between">
        <div className="flex flex-wrap items-center gap-1.5" role="group" aria-label="Filter courses">
          {(
            [
              ['all', `All (${counts.all})`],
              ['active', `Active (${counts.active})`],
              ['needs_review', `Needs review (${counts.needs_review})`],
              ['empty', `Empty (${counts.empty})`],
            ] as const
          ).map(([key, label]) => (
            <button
              key={key}
              type="button"
              aria-pressed={filter === key}
              onClick={() => setFilter(key)}
              className={`min-h-[36px] border px-2.5 font-mono text-[10px] ${
                filter === key
                  ? 'border-mathua-blue text-mathua-blue'
                  : 'border-mathua-border text-mathua-muted hover:text-mathua-primary'
              }`}
            >
              {label}
            </button>
          ))}
        </div>

        <div className="flex flex-col gap-2 sm:flex-row sm:flex-wrap sm:items-center">
          <label className="block w-full min-w-0 sm:w-56">
            <span className="sr-only">Search courses</span>
            <input
              type="search"
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Search courses..."
              aria-label="Search courses"
              className="min-h-[44px] sm:min-h-[36px] w-full min-w-0 border border-mathua-border bg-mathua-bg px-3 text-base sm:text-xs text-mathua-primary focus:border-mathua-blue"
            />
          </label>
          <div className="flex flex-wrap items-center gap-2">
            <label className="inline-flex min-w-0 flex-1 sm:flex-none items-center gap-1.5 font-mono text-[10px] text-mathua-muted">
              <span className="sr-only">Sort courses</span>
              <select
                aria-label="Sort courses"
                value={sort}
                onChange={(event) => setSort(event.target.value as LibrarySort)}
                className="min-h-[44px] sm:min-h-[36px] w-full sm:w-auto border border-mathua-border bg-mathua-bg px-2.5 font-mono text-sm sm:text-[10px] text-mathua-primary"
              >
                <option value="recent">Recent</option>
                <option value="exam">Exam soonest</option>
                <option value="progress">Most progress</option>
                <option value="title">Title A-Z</option>
              </select>
            </label>
            <div className="inline-flex shrink-0" role="group" aria-label="Course layout">
              <button
                type="button"
                aria-pressed={view === 'grid'}
                onClick={() => switchView('grid')}
                className={`min-h-[44px] sm:min-h-[36px] border px-2.5 font-mono text-[10px] ${
                  view === 'grid' ? 'border-mathua-blue text-mathua-blue' : 'border-mathua-border text-mathua-muted'
                }`}
              >
                Grid
              </button>
              <button
                type="button"
                aria-pressed={view === 'list'}
                onClick={() => switchView('list')}
                className={`min-h-[44px] sm:min-h-[36px] border border-l-0 px-2.5 font-mono text-[10px] ${
                  view === 'list' ? 'border-mathua-blue text-mathua-blue' : 'border-mathua-border text-mathua-muted'
                }`}
              >
                List
              </button>
            </div>
            <button
              type="button"
              onClick={() => onOpenUpload()}
              className="min-h-[44px] sm:min-h-[36px] shrink-0 border border-mathua-blue px-3 font-mono text-xs text-mathua-blue"
            >
              + Add course
            </button>
          </div>
        </div>
      </div>

      {view === 'grid' ? (
        <div className="flex flex-wrap gap-4" data-testid="course-card-deck">
          {showCreateTile ? (
            <button
              type="button"
              onClick={() => onOpenUpload()}
              onDragOver={(event) => {
                event.preventDefault()
                setDropActive(true)
              }}
              onDragLeave={() => setDropActive(false)}
              onDrop={(event) => {
                event.preventDefault()
                setDropActive(false)
                const dropped = event.dataTransfer.files?.[0]
                onOpenUpload(dropped)
              }}
              className={`flex min-h-[208px] w-full flex-col items-center justify-center border border-dashed p-5 text-center transition-colors sm:w-[calc(50%-0.5rem)] lg:w-[calc(33.333%-0.67rem)] ${
                dropActive
                  ? 'border-mathua-blue bg-mathua-surface'
                  : 'border-mathua-border bg-mathua-bg hover:border-mathua-blue'
              }`}
            >
              <span className="flex h-10 w-10 items-center justify-center border border-mathua-blue font-mono text-lg text-mathua-blue">
                +
              </span>
              <span className="mt-3 text-sm text-mathua-primary">Add a new course</span>
              <span className="mt-1 font-mono text-[10px] text-mathua-muted">
                Drop PDF, DOCX, Markdown or plain text
              </span>
            </button>
          ) : null}

          {pageItems.length === 0 ? (
            <div className="w-full border border-mathua-border bg-mathua-surface p-6 text-center">
              <p className="text-sm text-mathua-primary">No courses match your search or filter.</p>
              <button
                type="button"
                onClick={() => {
                  setQuery('')
                  setFilter('all')
                }}
                className="mt-3 min-h-[40px] border border-mathua-border px-3 font-mono text-xs text-mathua-blue"
              >
                Clear filters
              </button>
            </div>
          ) : (
            pageItems.map((entry) => {
              const doc = docById.get(entry.document_id)
              const displayTitle = entry.title || doc?.filename || entry.document_id
              const subtitle = [entry.institution, entry.title && doc?.filename ? doc.filename : '']
                .filter(Boolean)
                .join(' · ')
              const prog = progressRatio(entry)
              const exam = examBadge(entry.exam_date)
              const cat = mapCategory(entry)
              const ctaLabel = cat === 'empty' ? 'Add topics' : cat === 'needs_review' ? 'Review' : 'Open'

              return (
                <article
                  key={entry.id}
                  className="flex min-h-[208px] w-full flex-col justify-between border border-mathua-border bg-mathua-surface p-4 transition-colors hover:border-mathua-blue sm:w-[calc(50%-0.5rem)] lg:w-[calc(33.333%-0.67rem)] min-w-0"
                >
                  <div className="min-w-0">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div className="flex flex-wrap items-center gap-1.5 min-w-0">
                        <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">
                          {entry.course_code || 'Course'}
                        </span>
                        <OriginBadge origin={entry.origin} />
                      </div>
                      <div className="flex items-center gap-1.5">
                        <button
                          type="button"
                          onClick={() => onFixMap(entry.id)}
                          className="min-h-[30px] border border-mathua-border px-2 font-mono text-[10px] text-mathua-muted hover:border-mathua-blue hover:text-mathua-blue"
                        >
                          Fix
                        </button>
                        <button
                          type="button"
                          disabled={saving}
                          onClick={() => onDeleteDocument(entry.document_id, displayTitle)}
                          className="min-h-[30px] border border-mathua-border px-2 font-mono text-[10px] text-mathua-muted hover:border-mathua-red hover:text-mathua-red disabled:opacity-40"
                        >
                          Delete
                        </button>
                      </div>
                    </div>

                    <button
                      type="button"
                      onClick={() => onOpenMap(entry.id)}
                      className="mt-3 block w-full text-left focus:outline-none"
                    >
                      <h3 className="line-clamp-2 text-base text-mathua-primary hover:text-mathua-blue break-words">
                        {displayTitle}
                      </h3>
                      {subtitle ? (
                        <p className="mt-1 truncate text-xs text-mathua-muted">{subtitle}</p>
                      ) : null}
                    </button>
                  </div>

                  <div className="mt-4">
                    <div className="flex items-center justify-between gap-2 font-mono text-[10px] text-mathua-muted">
                      <span>{prog.label}</span>
                      {(entry.unplaced_count ?? 0) > 0 ? (
                        <span className="text-mathua-blue">{entry.unplaced_count} unplaced</span>
                      ) : entry.due_reviews ? (
                        <span className="text-mathua-amber">{entry.due_reviews} due</span>
                      ) : (
                        <span>{entry.daily_minutes} min/day</span>
                      )}
                    </div>
                    <div className="mt-1.5 h-1.5 w-full bg-mathua-border" aria-hidden="true">
                      <div
                        className="h-1.5 bg-mathua-blue"
                        style={{ width: `${Math.max(0, Math.min(100, prog.percent))}%` }}
                      />
                    </div>
                    <div className="mt-3 flex items-center justify-between gap-2 border-t border-mathua-border pt-2.5">
                      <span className={`font-mono text-[10px] ${exam.urgent ? 'text-mathua-blue' : 'text-mathua-muted'}`}>
                        {exam.text}
                      </span>
                      <button
                        type="button"
                        onClick={() => onOpenMap(entry.id)}
                        className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue hover:underline"
                      >
                        {ctaLabel} →
                      </button>
                    </div>
                  </div>
                </article>
              )
            })
          )}
        </div>
      ) : (
        <div className="border border-mathua-border bg-mathua-surface" data-testid="course-list-table">
          {pageItems.length === 0 ? (
            <div className="p-6 text-center">
              <p className="text-sm text-mathua-primary">No courses match your search or filter.</p>
            </div>
          ) : (
            <ul className="divide-y divide-mathua-border">
              {pageItems.map((entry) => {
                const doc = docById.get(entry.document_id)
                const displayTitle = entry.title || doc?.filename || entry.document_id
                const prog = progressRatio(entry)
                const exam = examBadge(entry.exam_date)
                return (
                  <li
                    key={entry.id}
                    className="flex flex-col gap-2 px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
                  >
                    <button
                      type="button"
                      onClick={() => onOpenMap(entry.id)}
                      className="flex min-h-[44px] min-w-0 flex-1 flex-col items-start text-left"
                    >
                      <span className="flex flex-wrap items-center gap-2">
                        {entry.course_code ? (
                          <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">
                            {entry.course_code}
                          </span>
                        ) : null}
                        <span className="text-sm text-mathua-primary hover:text-mathua-blue break-words">
                          {displayTitle}
                        </span>
                      </span>
                      <span className="mt-1 flex flex-wrap items-center gap-2 font-mono text-[10px] text-mathua-muted">
                        <span>{entry.status}</span>
                        <span>·</span>
                        <span>{prog.label}</span>
                        <span>·</span>
                        <span>{exam.text}</span>
                        <OriginBadge origin={entry.origin} />
                      </span>
                    </button>
                    <div className="flex shrink-0 items-center gap-2">
                      <button
                        type="button"
                        onClick={() => onOpenMap(entry.id)}
                        className="min-h-[36px] border border-mathua-blue px-3 font-mono text-[10px] text-mathua-blue"
                      >
                        Open
                      </button>
                      <button
                        type="button"
                        onClick={() => onFixMap(entry.id)}
                        className="min-h-[36px] border border-mathua-border px-2.5 font-mono text-[10px] text-mathua-muted hover:text-mathua-primary"
                      >
                        Fix
                      </button>
                      <button
                        type="button"
                        disabled={saving}
                        onClick={() => onDeleteDocument(entry.document_id, displayTitle)}
                        className="min-h-[36px] border border-mathua-border px-2.5 font-mono text-[10px] text-mathua-muted hover:border-mathua-red hover:text-mathua-red disabled:opacity-40"
                      >
                        Delete
                      </button>
                    </div>
                  </li>
                )
              })}
            </ul>
          )}
        </div>
      )}

      <PaginationBar
        page={safePage}
        pageSize={pageSize}
        total={filtered.length}
        onPageChange={setPage}
        itemLabel="courses"
      />
    </div>
  )
}
