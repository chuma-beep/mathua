'use client'

import { useEffect, useMemo, useRef, useState } from 'react'
import Link from 'next/link'
import type { CourseDocument, CourseField, CourseMap, CourseMeta, CourseSuggestion, CourseTopic } from '../../lib/api'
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
  aiBusy?: boolean
  aiTopicID?: string
  aiSuggestions?: CourseSuggestion[]
  aiError?: string
  aiDisposition?: 'match' | 'remove_noise' | 'out_of_curriculum' | ''
  aiDispositionReason?: string
  aiBatchBusy?: 'audit' | 'resolve' | 'reanalyze' | 'undo' | null
  aiBatchNotice?: string
  aiBatchError?: string
  canUndoAIChanges?: boolean
  onChangeTopic: (index: number, next: CourseTopic) => void
  onAcceptSuggestion: (topicId: string, conceptId: string) => void | Promise<void>
  onAskAI?: (topic: CourseTopic) => void
  onAuditSyllabusWithAI?: () => void | Promise<void>
  onResolveUnplacedWithAI?: () => void | Promise<void>
  onReanalyzeWithAI?: (preserveConfirmed: boolean) => void | Promise<void>
  onUndoAIChanges?: () => void | Promise<void>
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

function parseAIProvenance(diagnostics?: string[]): {
  usedAI: boolean
  provider: string
  model: string
  fallbackReason: string
  skippedHighConf: number
} {
  const list = diagnostics ?? []
  let usedAI = false
  let provider = ''
  let model = ''
  let fallbackReason = ''
  let skippedHighConf = 0
  for (const line of list) {
    if (line === 'extractor=ai_v2' || line === 'mapper=ai_v2') usedAI = true
    else if (line.startsWith('ai_provider=')) provider = line.slice('ai_provider='.length)
    else if (line.startsWith('ai_model=')) model = line.slice('ai_model='.length)
    else if (line.startsWith('ai_extract=fallback:')) fallbackReason = line.slice('ai_extract=fallback:'.length)
    else if (line.startsWith('ai_skipped_high_conf=')) skippedHighConf = Number(line.slice('ai_skipped_high_conf='.length)) || 0
  }
  return { usedAI, provider, model, fallbackReason, skippedHighConf }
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
  aiBusy,
  aiTopicID,
  aiSuggestions,
  aiError,
  aiDisposition,
  aiDispositionReason,
  aiBatchBusy,
  aiBatchNotice,
  aiBatchError,
  canUndoAIChanges,
  onChangeTopic,
  onAcceptSuggestion,
  onAskAI,
  onAuditSyllabusWithAI,
  onResolveUnplacedWithAI,
  onReanalyzeWithAI,
  onUndoAIChanges,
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
  const [preserveConfirmed, setPreserveConfirmed] = useState(true)
  const detailsRef = useRef<HTMLDetailsElement | null>(null)
  const aiStatus = useMemo(() => parseAIProvenance(map.diagnostics), [map.diagnostics])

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
      <div className="lg:sticky lg:top-14 z-20 border border-mathua-border bg-mathua-bg px-4 py-3 space-y-3">
        <div className="flex flex-nowrap items-start justify-between gap-3">
          <div className="min-w-0 flex-1">
            <div className="flex flex-wrap items-center gap-2">
              <h2 className="text-sm font-medium text-mathua-primary">Review syllabus topics</h2>
              <OriginBadge origin={map.origin} />
              {hasUnsavedChanges ? (
                <span data-testid="unsaved-changes-badge" className="border border-mathua-blue-faint px-1.5 py-0.5 font-mono text-[10px] text-mathua-blue">
                  Unsaved changes
                </span>
              ) : null}
            </div>
            <p className="mt-0.5 font-mono text-[10px] text-mathua-muted break-words">
              {currentDocument?.filename ?? 'Uploaded syllabus'} · {counts.confirmed + counts.needs_check} matched · {counts.unplaced} unplaced
            </p>
          </div>

          <button
            type="button"
            onClick={onClose}
            aria-label="Close"
            title="Close"
            className="inline-flex h-10 w-10 sm:h-9 sm:w-9 shrink-0 items-center justify-center border border-mathua-border bg-mathua-surface text-mathua-muted hover:border-mathua-blue hover:text-mathua-primary"
          >
            <Close size={16} />
          </button>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={onConfirmMap}
            disabled={saving}
            className="min-h-[44px] sm:min-h-[38px] w-full sm:w-auto border border-mathua-blue bg-mathua-blue px-4 font-mono text-xs text-white hover:bg-mathua-blue-hover disabled:opacity-50"
          >
            Confirm & build plan
          </button>
          <button
            type="button"
            onClick={onSaveMap}
            disabled={saving}
            className={`min-h-[44px] sm:min-h-[38px] flex-1 sm:flex-none border px-3 font-mono text-xs disabled:opacity-50 ${
              hasUnsavedChanges
                ? 'border-mathua-blue text-mathua-blue'
                : 'border-mathua-border text-mathua-primary hover:border-mathua-blue'
            }`}
          >
            {saving ? 'Saving...' : 'Save draft'}
          </button>
          <button
            type="button"
            onClick={jumpToDetails}
            className="min-h-[44px] sm:min-h-[38px] flex-1 sm:flex-none border border-mathua-border px-3 font-mono text-xs text-mathua-muted hover:border-mathua-blue hover:text-mathua-blue"
          >
            Course details
          </button>
        </div>
      </div>

      {saveError ? (
        <p className="mt-3 border border-mathua-red-faint bg-mathua-surface px-3 py-2 text-sm text-mathua-red" role="alert">
          {saveError}
        </p>
      ) : null}

      <div
        className="mt-3 border border-mathua-border bg-mathua-surface px-3.5 py-3"
        data-testid="topics-ai-bar"
      >
        <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
          <div className="min-w-0">
            <div className="flex flex-wrap items-center gap-2">
              <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
                AI cleanup
              </span>
              {aiStatus.usedAI || aiStatus.provider ? (
                <span className="border border-mathua-blue-faint px-1.5 py-0.5 font-mono text-[10px] text-mathua-blue">
                  {aiStatus.provider
                    ? aiStatus.model
                      ? `${aiStatus.provider} (${aiStatus.model})`
                      : aiStatus.provider
                    : 'AI-assisted'}
                </span>
              ) : (
                <span className="border border-mathua-border px-1.5 py-0.5 font-mono text-[10px] text-mathua-muted">
                  Standard parser
                </span>
              )}
              {aiStatus.fallbackReason ? (
                <span className="border border-mathua-red-faint px-1.5 py-0.5 font-mono text-[10px] text-mathua-red">
                  AI fallback: {aiStatus.fallbackReason}
                </span>
              ) : null}
            </div>
            <p className="mt-1 text-xs text-mathua-muted">
              {aiStatus.fallbackReason === 'timeout'
                ? 'Your AI model timed out during upload. Tap Clean up syllabus with AI to retry.'
                : aiStatus.fallbackReason
                  ? 'Initial AI cleanup fell back to the standard parser. Check your model in the top bar or retry below.'
                  : 'Removes non-study lines, splits combined topics and matches unplaced lines automatically. Confirmed topics stay untouched.'}
            </p>
          </div>

          <div className="flex flex-col gap-2 sm:flex-row sm:flex-wrap sm:items-center">
            {onAuditSyllabusWithAI && counts.all - counts.confirmed - counts.removed > 0 ? (
              <button
                type="button"
                disabled={saving || Boolean(aiBatchBusy) || Boolean(aiBusy)}
                onClick={() => void onAuditSyllabusWithAI()}
                className="min-h-[44px] sm:min-h-[36px] w-full sm:w-auto border border-mathua-blue bg-mathua-blue px-3.5 font-mono text-xs sm:text-[11px] text-white hover:bg-mathua-blue-hover disabled:opacity-50"
              >
                {aiBatchBusy === 'audit' ? 'Cleaning syllabus...' : 'Clean up syllabus with AI'}
              </button>
            ) : null}
            {(onResolveUnplacedWithAI && counts.unplaced > 0) || (onReanalyzeWithAI && currentDocument) ? (
              <details className="w-full sm:w-auto">
                <summary className="inline-flex min-h-[44px] sm:min-h-[36px] w-full sm:w-auto cursor-pointer list-none items-center justify-center border border-mathua-border bg-mathua-bg px-3 font-mono text-[11px] text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue">
                  More AI options
                </summary>
                <div className="mt-2 flex flex-wrap items-center gap-2 border border-mathua-border bg-mathua-bg p-2.5">
                  {onResolveUnplacedWithAI && counts.unplaced > 0 ? (
                    <button
                      type="button"
                      disabled={saving || Boolean(aiBatchBusy) || Boolean(aiBusy)}
                      onClick={() => void onResolveUnplacedWithAI()}
                      className="min-h-[40px] sm:min-h-[34px] border border-mathua-blue bg-mathua-surface px-3 font-mono text-[11px] text-mathua-blue hover:bg-mathua-blue-faint disabled:opacity-50"
                    >
                      {aiBatchBusy === 'resolve'
                        ? 'Matching unplaced...'
                        : `Match unplaced only (${counts.unplaced})`}
                    </button>
                  ) : null}
                  {onReanalyzeWithAI && currentDocument ? (
                    <>
                      <button
                        type="button"
                        disabled={saving || Boolean(aiBatchBusy) || Boolean(aiBusy)}
                        onClick={() => void onReanalyzeWithAI(preserveConfirmed)}
                        className="min-h-[40px] sm:min-h-[34px] border border-mathua-border bg-mathua-surface px-3 font-mono text-[11px] text-mathua-primary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-50"
                      >
                        {aiBatchBusy === 'reanalyze' ? 'Re-reading file...' : 'Re-analyze syllabus with AI'}
                      </button>
                      {counts.confirmed > 0 ? (
                        <label className="inline-flex min-h-[36px] items-center gap-1.5 font-mono text-[10px] text-mathua-muted">
                          <input
                            type="checkbox"
                            checked={preserveConfirmed}
                            onChange={(event) => setPreserveConfirmed(event.target.checked)}
                            className="h-4 w-4"
                          />
                          Keep confirmed ({counts.confirmed})
                        </label>
                      ) : null}
                    </>
                  ) : null}
                </div>
              </details>
            ) : null}
          </div>
        </div>

        {aiBatchNotice ? (
          <div className="mt-2.5 flex flex-wrap items-center justify-between gap-2 border-t border-mathua-border pt-2.5" role="status">
            <p className="text-xs text-mathua-blue">{aiBatchNotice}</p>
            {canUndoAIChanges && onUndoAIChanges ? (
              <button
                type="button"
                disabled={saving || Boolean(aiBatchBusy)}
                onClick={() => void onUndoAIChanges()}
                className="min-h-[36px] sm:min-h-[30px] border border-mathua-border bg-mathua-bg px-3 font-mono text-[10px] text-mathua-primary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-50"
              >
                {aiBatchBusy === 'undo' ? 'Undoing...' : 'Undo AI changes'}
              </button>
            ) : null}
          </div>
        ) : null}
        {aiBatchError ? (
          <p className="mt-2 border-t border-mathua-border pt-2 text-xs text-mathua-red" role="alert">
            {aiBatchError}{' '}
            <Link href="/settings?section=ai" className="underline underline-offset-2 text-mathua-blue">
              Configure AI models
            </Link>
          </p>
        ) : null}
      </div>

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

          <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
            <label className="block w-full min-w-0 sm:w-64">
              <span className="sr-only">Search topics</span>
              <input
                type="search"
                value={query}
                onChange={(event) => setQuery(event.target.value)}
                placeholder="Search topics, concepts or units..."
                aria-label="Search topics"
                className="min-h-[44px] sm:min-h-[36px] w-full min-w-0 border border-mathua-border bg-mathua-bg px-3 text-base sm:text-xs text-mathua-primary focus:border-mathua-blue"
              />
            </label>
            {unitNames.length >= 2 ? (
              <button
                type="button"
                aria-pressed={groupByUnit}
                onClick={() => setGroupByUnit((v) => !v)}
                className={`min-h-[44px] sm:min-h-[36px] w-full sm:w-auto shrink-0 border px-2.5 font-mono text-[10px] ${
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
            <div className="flex flex-wrap items-center gap-2" aria-label="Bulk mapping actions">
              <button
                type="button"
                onClick={onAcceptAllPlaced}
                className="min-h-[40px] sm:min-h-[34px] border border-mathua-blue px-3 font-mono text-[11px] sm:text-[10px] text-mathua-blue hover:bg-mathua-blue-faint"
              >
                Accept all
              </button>
              <details>
                <summary className="inline-flex min-h-[40px] sm:min-h-[34px] cursor-pointer list-none items-center border border-mathua-border px-2.5 font-mono text-[10px] text-mathua-muted hover:border-mathua-blue hover:text-mathua-primary">
                  More actions
                </summary>
                <div className="mt-2 flex flex-wrap gap-1.5">
                  <button
                    type="button"
                    onClick={onAcceptAllHigh}
                    className="min-h-[36px] border border-mathua-border px-2.5 font-mono text-[10px] text-mathua-primary hover:border-mathua-blue"
                  >
                    Accept high confidence only
                  </button>
                  <button
                    type="button"
                    onClick={onClearAllConfirmations}
                    className="min-h-[36px] border border-mathua-border px-2.5 font-mono text-[10px] text-mathua-muted hover:border-mathua-red hover:text-mathua-red"
                  >
                    Clear confirmations
                  </button>
                </div>
              </details>
            </div>
            <p className="font-mono text-[10px] text-mathua-muted">
              Unplaced lines stay out of your study plan until you match them.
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
                    busy={saving || Boolean(aiBatchBusy)}
                    highlighted={focusedTopicID !== '' && topic.id === focusedTopicID}
                    aiBusy={aiBusy}
                    aiActive={aiTopicID === topic.id}
                    aiSuggestions={aiSuggestions}
                    aiError={aiError}
                    aiDisposition={aiDisposition}
                    aiDispositionReason={aiDispositionReason}
                    onChange={(next) => onChangeTopic(index, next)}
                    onAcceptSuggestion={onAcceptSuggestion}
                    onAskAI={onAskAI}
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
                busy={saving || Boolean(aiBatchBusy)}
                highlighted={focusedTopicID !== '' && topic.id === focusedTopicID}
                aiBusy={aiBusy}
                aiActive={aiTopicID === topic.id}
                aiSuggestions={aiSuggestions}
                aiError={aiError}
                aiDisposition={aiDisposition}
                aiDispositionReason={aiDispositionReason}
                onChange={(next) => onChangeTopic(index, next)}
                onAcceptSuggestion={onAcceptSuggestion}
                onAskAI={onAskAI}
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
