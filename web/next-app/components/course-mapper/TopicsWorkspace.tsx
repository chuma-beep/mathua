'use client'

import { useEffect, useMemo, useRef, useState } from 'react'
import type { CourseDocument, CourseField, CourseMap, CourseMeta, CourseTopic } from '../../lib/api'
import { Close } from '../icons'
import OriginBadge from './OriginBadge'
import PaginationBar from './PaginationBar'
import TopicRow, { type GraphNodeSummary } from './TopicRow'

export type TopicFilterKey = 'all' | 'unplaced' | 'needs_check' | 'confirmed' | 'removed'

export interface TopicsWorkspaceProps {
  map: CourseMap
  meta: CourseMeta
  currentDocument?: CourseDocument
  draftTopics: CourseTopic[]
  graph: GraphNodeSummary[]
  saving: boolean
  saveError: string
  hasUnsavedChanges: boolean
  initialFilter?: TopicFilterKey
  focusedTopicID: string
  onChangeTopic: (index: number, next: CourseTopic) => void
  onAcceptSuggestion: (topicId: string, conceptId: string) => void | Promise<void>
  onAddSibling: (parent?: string) => void
  onAddManualTopic: (name: string) => void | Promise<void>
  onAcceptAllHigh: () => void
  onAcceptAllPlaced: () => void
  onClearAllConfirmations: () => void
  onUpdateMeta: (next: CourseMeta) => void
  onSaveMap: () => void
  onConfirmMap: () => void
  onDeleteDocument: () => void
  onClose: () => void
}

const STATUS_LABEL: Record<string, string> = {
  explicit: 'Explicit',
  inferred: 'Inferred',
  missing: 'Missing',
}

function fieldValue(field: CourseField | undefined): string {
  return field?.value ?? ''
}

function dateInputValue(raw: string): string {
  const value = raw.trim()
  if (/^\d{4}-\d{2}-\d{2}$/.test(value)) return value
  if (!value) return ''
  const direct = new Date(value)
  if (!Number.isNaN(direct.getTime())) {
    return `${direct.getFullYear()}-${String(direct.getMonth() + 1).padStart(2, '0')}-${String(direct.getDate()).padStart(2, '0')}`
  }
  const cleaned = value.replace(/(\d)(st|nd|rd|th)\b/i, '$1')
  const retry = new Date(cleaned)
  if (Number.isNaN(retry.getTime())) return ''
  return `${retry.getFullYear()}-${String(retry.getMonth() + 1).padStart(2, '0')}-${String(retry.getDate()).padStart(2, '0')}`
}

function setField(meta: CourseMeta, key: keyof CourseMeta, value: string): CourseMeta {
  if (key === 'objectives' || key === 'assessment' || key === 'textbooks' || key === 'references') {
    return meta
  }
  return {
    ...meta,
    [key]: { value, status: value.trim() ? 'explicit' : 'missing', source: 'student correction' },
  }
}

function FieldStatus({ field }: { field: CourseField | undefined }) {
  const status = field?.status ?? 'missing'
  const tone = status === 'explicit'
    ? 'border-mathua-green-faint text-mathua-green'
    : status === 'inferred'
      ? 'border-mathua-blue-faint text-mathua-blue'
      : 'border-mathua-border text-mathua-muted'
  return (
    <span className={`inline-flex min-h-[24px] items-center border px-1.5 font-mono text-[10px] uppercase tracking-wide ${tone}`}>
      {STATUS_LABEL[status]}
    </span>
  )
}

function MetaField({
  label,
  field,
  value,
  onChange,
  placeholder,
  type,
}: {
  label: string
  field: CourseField | undefined
  value: string
  onChange: (value: string) => void
  placeholder?: string
  type?: 'text' | 'date'
}) {
  return (
    <label className="block min-w-0">
      <span className="flex flex-wrap items-center gap-2 font-mono text-xs text-mathua-muted">
        {label}
        <FieldStatus field={field} />
      </span>
      <input
        type={type ?? 'text'}
        value={type === 'date' ? dateInputValue(value) : value}
        onChange={(event) => onChange(event.target.value)}
        placeholder={placeholder}
        className="mt-1 min-h-[44px] w-full min-w-0 border border-mathua-border bg-mathua-bg px-3 text-sm text-mathua-primary focus:border-mathua-blue"
      />
    </label>
  )
}

function MetaList({ label, fields }: { label: string; fields?: CourseField[] | null }) {
  const items = Array.isArray(fields) ? fields : []
  return (
    <div className="min-w-0">
      <p className="font-mono text-xs text-mathua-muted">{label}</p>
      {items.length === 0 ? (
        <p className="mt-1 text-xs text-mathua-muted">Not stated in the document.</p>
      ) : (
        <ul className="mt-1 list-disc pl-5 text-sm text-mathua-primary">
          {items.map((field, i) => (
            <li key={`${field.value}-${i}`} className="break-words">{field.value}</li>
          ))}
        </ul>
      )}
    </div>
  )
}

function ExtractionNotes({ map }: { map: CourseMap }) {
  const warnings = map.warnings ?? []
  const diagnostics = map.diagnostics ?? []
  if (!map.needs_ocr && warnings.length === 0 && diagnostics.length === 0) return null
  return (
    <div className="mt-4 border border-mathua-border bg-mathua-bg p-4" role="status">
      <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">What the extraction could not do</h3>
      {map.needs_ocr ? (
        <p className="mt-2 text-sm text-mathua-red">
          This document has no readable text. It may be a scan or a photograph. Upload a text PDF, DOCX, Markdown or plain text file, or add topics yourself.
        </p>
      ) : null}
      {warnings.length > 0 ? (
        <ul className="mt-2 list-disc pl-5 text-sm text-mathua-primary">
          {warnings.map((warning, index) => <li key={`w-${index}`} className="break-words">{warning}</li>)}
        </ul>
      ) : null}
      {diagnostics.length > 0 ? (
        <details className="mt-2">
          <summary className="cursor-pointer font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Extraction details</summary>
          <ul className="mt-1 list-disc pl-5 font-mono text-[10px] text-mathua-muted">
            {diagnostics.map((line, index) => <li key={`d-${index}`} className="break-words">{line}</li>)}
          </ul>
        </details>
      ) : null}
    </div>
  )
}

export default function TopicsWorkspace({
  map,
  meta,
  currentDocument,
  draftTopics,
  graph,
  saving,
  saveError,
  hasUnsavedChanges,
  initialFilter = 'all',
  focusedTopicID,
  onChangeTopic,
  onAcceptSuggestion,
  onAddSibling,
  onAddManualTopic,
  onAcceptAllHigh,
  onAcceptAllPlaced,
  onClearAllConfirmations,
  onUpdateMeta,
  onSaveMap,
  onConfirmMap,
  onDeleteDocument,
  onClose,
}: TopicsWorkspaceProps) {
  const [query, setQuery] = useState('')
  const [filter, setFilter] = useState<TopicFilterKey>(initialFilter)
  const [groupByUnit, setGroupByUnit] = useState(false)
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(15)
  const [newTopic, setNewTopic] = useState('')
  const detailsRef = useRef<HTMLDetailsElement | null>(null)

  useEffect(() => {
    setFilter(initialFilter)
  }, [initialFilter])

  const counts = useMemo(() => {
    let unplaced = 0
    let needsCheck = 0
    let confirmed = 0
    let removed = 0
    for (const t of draftTopics) {
      if (t.status === 'rejected') removed++
      else if (!t.concept_id) unplaced++
      else if (t.status === 'confirmed') confirmed++
      else needsCheck++
    }
    return { all: draftTopics.length, unplaced, needs_check: needsCheck, confirmed, removed }
  }, [draftTopics])

  const unitNames = useMemo(() => {
    const names = new Set<string>()
    for (const t of draftTopics) {
      if (t.parent?.trim()) names.add(t.parent.trim())
    }
    return [...names]
  }, [draftTopics])

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return draftTopics
      .map((topic, index) => ({ topic, index }))
      .filter(({ topic }) => {
        if (filter === 'removed' && topic.status !== 'rejected') return false
        if (filter !== 'all' && filter !== 'removed') {
          if (topic.status === 'rejected') return false
          if (filter === 'unplaced' && topic.concept_id) return false
          if (filter === 'confirmed' && (!topic.concept_id || topic.status !== 'confirmed')) return false
          if (filter === 'needs_check' && (!topic.concept_id || topic.status === 'confirmed')) return false
        }
        if (!q) return true
        return [topic.name, topic.concept_label, topic.parent, topic.evidence, topic.source_location]
          .filter(Boolean)
          .join(' ')
          .toLowerCase()
          .includes(q)
      })
  }, [draftTopics, filter, query])

  useEffect(() => {
    setPage(1)
  }, [query, filter, pageSize])

  // Auto-jump to the exact page holding a focused topic when arriving from Fix this line.
  useEffect(() => {
    if (!focusedTopicID || pageSize <= 0) return
    const pos = filtered.findIndex((item) => item.topic.id === focusedTopicID)
    if (pos >= 0) {
      const targetPage = Math.floor(pos / pageSize) + 1
      setPage(targetPage)
    }
  }, [focusedTopicID, filtered, pageSize])

  useEffect(() => {
    if (!focusedTopicID) return
    const frame = window.requestAnimationFrame(() => {
      const selector = `[data-topic-id="${typeof CSS !== 'undefined' && CSS.escape ? CSS.escape(focusedTopicID) : focusedTopicID}"]`
      const el = document.querySelector(selector)
      if (el && typeof (el as HTMLElement).scrollIntoView === 'function') {
        ;(el as HTMLElement).scrollIntoView({ behavior: 'smooth', block: 'center' })
      }
    })
    return () => window.cancelAnimationFrame(frame)
  }, [focusedTopicID, page])

  const effectiveSize = pageSize > 0 ? pageSize : Math.max(1, filtered.length)
  const totalPages = Math.max(1, Math.ceil(filtered.length / effectiveSize))
  const safePage = Math.min(page, totalPages)
  const pageItems = filtered.slice((safePage - 1) * effectiveSize, safePage * effectiveSize)

  const groupedPageItems = useMemo(() => {
    if (!groupByUnit) return null
    const mapGroups = new Map<string, typeof pageItems>()
    for (const item of pageItems) {
      const key = item.topic.parent?.trim() || 'General topics'
      const arr = mapGroups.get(key) ?? []
      arr.push(item)
      mapGroups.set(key, arr)
    }
    return [...mapGroups.entries()]
  }, [groupByUnit, pageItems])

  const jumpToDetails = () => {
    if (detailsRef.current) {
      detailsRef.current.open = true
      detailsRef.current.scrollIntoView({ behavior: 'smooth', block: 'start' })
    }
  }

  return (
    <section aria-label="Fix syllabus" data-testid="topics-workspace" className="mt-4 min-w-0">
      <div className="sticky top-12 sm:top-14 z-20 border border-mathua-border bg-mathua-bg px-4 py-3 space-y-3">
        <div className="flex flex-nowrap items-start justify-between gap-3">
          <div className="min-w-0 flex-1">
            <div className="flex flex-wrap items-center gap-2">
              <h2 className="text-sm text-mathua-primary">Fix syllabus details</h2>
              <OriginBadge origin={map.origin} />
              {hasUnsavedChanges ? (
                <span data-testid="unsaved-changes-badge" className="border border-mathua-blue-faint px-1.5 py-0.5 font-mono text-[10px] text-mathua-blue">
                  Unsaved changes
                </span>
              ) : null}
            </div>
            <p className="mt-0.5 font-mono text-[10px] text-mathua-muted break-words">
              {currentDocument?.filename ?? 'Uploaded document'} · {map.status} · {draftTopics.length} topics
            </p>
          </div>

          <button
            type="button"
            onClick={onClose}
            aria-label="Close"
            title="Close"
            className="inline-flex h-9 w-9 shrink-0 items-center justify-center border border-mathua-border bg-mathua-surface text-mathua-muted hover:border-mathua-blue hover:text-mathua-primary"
          >
            <Close size={16} />
          </button>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={jumpToDetails}
            className="min-h-[38px] border border-mathua-border px-3 font-mono text-xs text-mathua-muted hover:border-mathua-blue hover:text-mathua-blue"
          >
            Course details
          </button>
          <button
            type="button"
            onClick={onSaveMap}
            disabled={saving}
            className="min-h-[38px] border border-mathua-border px-3 font-mono text-xs text-mathua-primary disabled:opacity-50"
          >
            {saving ? 'Saving...' : 'Save map'}
          </button>
          <button
            type="button"
            onClick={onConfirmMap}
            disabled={saving}
            className="min-h-[38px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue disabled:opacity-50"
          >
            Use confident matches
          </button>
        </div>
      </div>

      {saveError ? (
        <p className="mt-3 border border-mathua-red-faint bg-mathua-surface px-3 py-2 text-sm text-mathua-red" role="alert">
          {saveError}
        </p>
      ) : null}

      <div className="mt-4 border border-mathua-border bg-mathua-surface p-3">
        <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
          <div className="flex flex-wrap gap-1.5" role="group" aria-label="Filter topics">
            {(
              [
                ['all', `All (${counts.all})`],
                ['unplaced', `Unplaced (${counts.unplaced})`],
                ['needs_check', `Needs check (${counts.needs_check})`],
                ['confirmed', `Confirmed (${counts.confirmed})`],
                ['removed', `Removed (${counts.removed})`],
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

          <div className="flex flex-wrap items-center gap-2">
            <label className="min-w-0 flex-1 sm:flex-none">
              <span className="sr-only">Search topics</span>
              <input
                type="search"
                value={query}
                onChange={(event) => setQuery(event.target.value)}
                placeholder="Search topics, concepts or units..."
                aria-label="Search topics"
                className="min-h-[36px] w-full min-w-[190px] border border-mathua-border bg-mathua-bg px-3 text-xs text-mathua-primary focus:border-mathua-blue sm:w-64"
              />
            </label>
            {unitNames.length >= 2 ? (
              <button
                type="button"
                aria-pressed={groupByUnit}
                onClick={() => setGroupByUnit((v) => !v)}
                className={`min-h-[36px] border px-2.5 font-mono text-[10px] ${
                  groupByUnit
                    ? 'border-mathua-blue text-mathua-blue'
                    : 'border-mathua-border text-mathua-muted hover:text-mathua-primary'
                }`}
              >
                Group by unit
              </button>
            ) : null}
          </div>
        </div>

        {draftTopics.length > 0 ? (
          <div className="mt-3 flex flex-wrap items-center justify-between gap-2 border-t border-mathua-border pt-2.5">
            <div className="flex flex-wrap gap-1.5" aria-label="Bulk mapping actions">
              <button
                type="button"
                onClick={onAcceptAllHigh}
                className="min-h-[34px] border border-mathua-blue px-2.5 font-mono text-[10px] text-mathua-blue"
              >
                Accept all high confidence
              </button>
              <button
                type="button"
                onClick={onAcceptAllPlaced}
                className="min-h-[34px] border border-mathua-border px-2.5 font-mono text-[10px] text-mathua-primary hover:border-mathua-blue"
              >
                Accept all
              </button>
              <button
                type="button"
                onClick={onClearAllConfirmations}
                className="min-h-[34px] border border-mathua-border px-2.5 font-mono text-[10px] text-mathua-muted hover:border-mathua-blue"
              >
                Clear all
              </button>
            </div>
            <p className="font-mono text-[10px] text-mathua-muted">
              Lines that are not placed stay visible; they are never forced into a concept.
            </p>
          </div>
        ) : null}
      </div>

      <div className="mt-3 space-y-3">
        {pageItems.length === 0 && draftTopics.length > 0 ? (
          <div className="border border-mathua-border bg-mathua-surface p-5 text-center">
            <p className="text-sm text-mathua-primary">No topics match this search or filter.</p>
            <button
              type="button"
              onClick={() => {
                setQuery('')
                setFilter('all')
              }}
              className="mt-3 min-h-[38px] border border-mathua-border px-3 font-mono text-xs text-mathua-blue"
            >
              Clear filters
            </button>
          </div>
        ) : groupedPageItems ? (
          groupedPageItems.map(([unitName, items]) => (
            <details key={unitName} open className="border border-mathua-border bg-mathua-bg p-3">
              <summary className="cursor-pointer font-mono text-xs uppercase tracking-wide text-mathua-blue">
                {unitName} ({items.length})
              </summary>
              <div className="mt-3 grid gap-3">
                {items.map(({ topic, index }) => (
                  <TopicRow
                    key={topic.id || `${index}-${topic.name}`}
                    topic={topic}
                    origin={map.origin}
                    graph={graph}
                    busy={saving}
                    highlighted={focusedTopicID !== '' && topic.id === focusedTopicID}
                    onChange={(next) => onChangeTopic(index, next)}
                    onAcceptSuggestion={onAcceptSuggestion}
                    onAddSibling={onAddSibling}
                  />
                ))}
              </div>
            </details>
          ))
        ) : (
          <div className="grid gap-3">
            {pageItems.map(({ topic, index }) => (
              <TopicRow
                key={topic.id || `${index}-${topic.name}`}
                topic={topic}
                origin={map.origin}
                graph={graph}
                busy={saving}
                highlighted={focusedTopicID !== '' && topic.id === focusedTopicID}
                onChange={(next) => onChangeTopic(index, next)}
                onAcceptSuggestion={onAcceptSuggestion}
                onAddSibling={onAddSibling}
              />
            ))}
          </div>
        )}
      </div>

      <PaginationBar
        page={safePage}
        pageSize={pageSize}
        total={filtered.length}
        onPageChange={setPage}
        pageSizes={[15, 30, 0]}
        onPageSizeChange={(next) => {
          setPageSize(next)
          setPage(1)
        }}
        itemLabel="topics"
      />

      <div className="mt-4 flex flex-col gap-2 sm:flex-row">
        <label className="min-w-0 flex-1">
          <span className="sr-only">Add a topic</span>
          <input
            value={newTopic}
            onChange={(event) => setNewTopic(event.target.value)}
            placeholder="Add a topic that the extraction missed"
            className="min-h-[44px] w-full min-w-0 border border-mathua-border bg-mathua-bg px-3 text-sm text-mathua-primary focus:border-mathua-blue"
          />
        </label>
        <button
          type="button"
          onClick={async () => {
            const trimmed = newTopic.trim()
            if (!trimmed) return
            await onAddManualTopic(trimmed)
            setNewTopic('')
          }}
          className="min-h-[44px] border border-mathua-border px-4 font-mono text-xs text-mathua-primary hover:border-mathua-blue"
        >
          Add topic
        </button>
      </div>

      <details
        ref={detailsRef}
        open={!focusedTopicID}
        className="mt-6 border border-mathua-border bg-mathua-surface p-4"
      >
        <summary className="cursor-pointer font-mono text-xs uppercase tracking-wide text-mathua-blue">
          Course details, goal and extraction notes
        </summary>
        <ExtractionNotes map={map} />
        <div className="mt-4 grid gap-4 sm:grid-cols-2 min-w-0">
          <MetaField label="Course title" field={meta.title} value={fieldValue(meta.title)} onChange={(value) => onUpdateMeta(setField(meta, 'title', value))} />
          <MetaField label="Course code" field={meta.course_code} value={fieldValue(meta.course_code)} onChange={(value) => onUpdateMeta(setField(meta, 'course_code', value))} />
          <MetaField label="Institution" field={meta.institution} value={fieldValue(meta.institution)} onChange={(value) => onUpdateMeta(setField(meta, 'institution', value))} />
          <MetaField label="Department" field={meta.department} value={fieldValue(meta.department)} onChange={(value) => onUpdateMeta(setField(meta, 'department', value))} />
          <MetaField label="Instructor" field={meta.instructor} value={fieldValue(meta.instructor)} onChange={(value) => onUpdateMeta(setField(meta, 'instructor', value))} />
          <MetaField label="Semester" field={meta.semester} value={fieldValue(meta.semester)} onChange={(value) => onUpdateMeta(setField(meta, 'semester', value))} />
          <MetaField label="Exam date" field={meta.exam_date} value={fieldValue(meta.exam_date)} onChange={(value) => onUpdateMeta(setField(meta, 'exam_date', value))} placeholder="YYYY-MM-DD" type="date" />
          <label className="block min-w-0">
            <span className="font-mono text-xs text-mathua-muted">Daily study minutes</span>
            <input
              type="number"
              min={15}
              max={240}
              value={meta.daily_minutes}
              onChange={(event) => onUpdateMeta({ ...meta, daily_minutes: Number(event.target.value) || 30 })}
              className="mt-1 min-h-[44px] w-full min-w-0 border border-mathua-border bg-mathua-bg px-3 text-sm text-mathua-primary focus:border-mathua-blue"
            />
          </label>
        </div>
        <div className="mt-4 grid gap-4 sm:grid-cols-2 min-w-0">
          <MetaList label="Learning objectives" fields={meta.objectives} />
          <MetaList label="Assessment" fields={meta.assessment} />
        </div>
        {meta.assessment_items?.length ? (
          <div className="mt-4 border border-mathua-border bg-mathua-bg p-4">
            <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">Assessment weights and dates</h3>
            <ul className="mt-2 divide-y divide-mathua-border">
              {meta.assessment_items.map((item, index) => (
                <li key={`${item.name}-${index}`} className="flex flex-wrap items-baseline justify-between gap-2 py-2 text-sm text-mathua-primary">
                  <span className="min-w-0 break-words">{item.name}</span>
                  <span className="font-mono text-[10px] text-mathua-muted break-words">
                    {[item.weight, item.date].filter(Boolean).join(' · ') || 'No weight or date stated'}
                  </span>
                </li>
              ))}
            </ul>
          </div>
        ) : null}
        <div className="mt-4 grid gap-4 sm:grid-cols-2 min-w-0">
          <MetaList label="Prerequisites stated" fields={meta.prerequisites ?? []} />
          <div className="min-w-0">
            <p className="font-mono text-xs text-mathua-muted">Weekly schedule</p>
            {meta.schedule?.length ? (
              <ul className="mt-1 list-disc pl-5 text-sm text-mathua-primary">
                {meta.schedule.map((item, index) => (
                  <li key={`${item.topic}-${index}`} className="break-words">
                    {[item.week ? `Week ${item.week}` : '', item.date, item.topic].filter(Boolean).join(' · ')}
                  </li>
                ))}
              </ul>
            ) : (
              <p className="mt-1 text-xs text-mathua-muted">No dated schedule was found.</p>
            )}
          </div>
        </div>
        <div className="mt-4 flex justify-end border-t border-mathua-border pt-3">
          <button
            type="button"
            onClick={onDeleteDocument}
            disabled={saving}
            className="min-h-[40px] border border-mathua-red-faint px-3 font-mono text-xs text-mathua-red disabled:opacity-50"
          >
            Delete course document
          </button>
        </div>
      </details>
    </section>
  )
}
