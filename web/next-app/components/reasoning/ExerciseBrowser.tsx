'use client'

import { useEffect, useMemo, useRef, useState } from 'react'
import Link from 'next/link'
import { Check, ChevronDown, ChevronUp, Close, Search } from '../icons'
import type { ReasoningExercise, ReasoningKind, ReasoningRollup } from '../../lib/api'
import { reasoningKindLabel } from '../../lib/reasoning'
import { DOMAIN_LABELS, DOMAIN_ORDER } from '../../lib/graphDomains'
import {
  STATUS_FILTER_LABEL,
  STATUS_FILTER_SHORT,
  type ExerciseProgressStatus,
  type ReasoningStatusFilter,
} from './types'

interface ExerciseBrowserProps {
  exercises: ReasoningExercise[]
  visible: ReasoningExercise[]
  selectedID: string
  onSelect: (id: string) => void
  searchQuery: string
  onSearchChange: (value: string) => void
  status: ReasoningStatusFilter
  onStatusChange: (next: ReasoningStatusFilter) => void
  domain: string
  onDomainChange: (next: string) => void
  kind: 'all' | ReasoningKind
  onKindChange: (next: 'all' | ReasoningKind) => void
  domainCounts: Record<string, number>
  rollup: Record<string, ReasoningRollup>
  reviewCount: number
  isSampler: boolean
  statusOf: (exerciseID: string) => ExerciseProgressStatus
  onResetToPreview: () => void
  /** Set true inside mobile drawer so only the main desktop list carries the landmark role. */
  isDrawer?: boolean
}

const KIND_OPTIONS: Array<{ value: 'all' | ReasoningKind; label: string }> = [
  { value: 'all', label: 'All types' },
  { value: 'assumption_identification', label: 'Assumptions' },
  { value: 'counterexample_selection', label: 'Counterexample' },
  { value: 'proof_order', label: 'Proof order' },
]

export default function ExerciseBrowser({
  exercises,
  visible,
  selectedID,
  onSelect,
  searchQuery,
  onSearchChange,
  status,
  onStatusChange,
  domain,
  onDomainChange,
  kind,
  onKindChange,
  domainCounts,
  rollup,
  reviewCount,
  isSampler,
  statusOf,
  onResetToPreview,
  isDrawer = false,
}: ExerciseBrowserProps) {
  const [domainMenuOpen, setDomainMenuOpen] = useState(false)
  const domainMenuRef = useRef<HTMLDivElement | null>(null)

  useEffect(() => {
    if (!domainMenuOpen) return
    const handleOutside = (event: MouseEvent) => {
      if (domainMenuRef.current && !domainMenuRef.current.contains(event.target as Node)) {
        setDomainMenuOpen(false)
      }
    }
    const handleKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setDomainMenuOpen(false)
    }
    document.addEventListener('mousedown', handleOutside)
    window.addEventListener('keydown', handleKey)
    return () => {
      document.removeEventListener('mousedown', handleOutside)
      window.removeEventListener('keydown', handleKey)
    }
  }, [domainMenuOpen])

  const domainOptions = useMemo(() => {
    return DOMAIN_ORDER.filter((key) => (domainCounts[key] ?? 0) > 0).map((key) => {
      const total = domainCounts[key] ?? 0
      const solved = exercises.filter((e) => e.domain === key && rollup[e.id]?.solved).length
      const unlocked = exercises.some((e) => e.domain === key)
      return {
        key,
        label: DOMAIN_LABELS[key] ?? key,
        total,
        solved,
        unlocked,
      }
    })
  }, [domainCounts, exercises, rollup])

  const kindCounts = useMemo(() => {
    const scoped = exercises.filter((e) => (domain === 'all' ? true : e.domain === domain))
    const map = new Map<string, number>()
    map.set('all', scoped.length)
    for (const item of scoped) {
      map.set(item.kind, (map.get(item.kind) ?? 0) + 1)
    }
    return map
  }, [exercises, domain])

  const activeDomainLabel =
    domain === 'all' ? 'All domains' : (DOMAIN_LABELS[domain] ?? domain)

  const lockedSelectedDomainCount =
    domain !== 'all' && !exercises.some((e) => e.domain === domain)
      ? (domainCounts[domain] ?? 0)
      : 0

  const statusTag = (exerciseID: string): { label: string; tone: string } => {
    const tag = statusOf(exerciseID)
    if (tag === 'solved') {
      return {
        label: 'Solved',
        tone: 'border-mathua-green text-mathua-green bg-mathua-bg',
      }
    }
    if (tag === 'retry') {
      return {
        label: 'Retry',
        tone: 'border-mathua-red text-mathua-red bg-mathua-bg',
      }
    }
    if (tag === 'due') {
      return {
        label: 'Due',
        tone: 'border-mathua-blue text-mathua-blue bg-mathua-bg',
      }
    }
    return {
      label: 'New',
      tone: 'border-mathua-border text-mathua-muted bg-mathua-bg',
    }
  }

  const Wrapper = isDrawer ? 'div' : 'section'

  return (
    <Wrapper
      {...(isDrawer ? {} : { 'aria-label': 'Exercises' })}
      className="flex flex-1 h-full min-h-0 flex-col bg-mathua-surface overflow-hidden"
    >
      {/* Sticky filter header */}
      <div className="shrink-0 border-b border-mathua-border p-3 space-y-2.5">
        {/* Search */}
        <div className="relative">
          <span
            aria-hidden="true"
            className="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-mathua-muted"
          >
            <Search size={14} isAnimated={false} />
          </span>
          <input
            type="search"
            value={searchQuery}
            onChange={(event) => onSearchChange(event.target.value)}
            placeholder={`Search ${exercises.length} exercises...`}
            aria-label="Search exercises"
            className="min-h-[44px] sm:min-h-0 sm:h-9 w-full border border-mathua-border bg-mathua-bg pl-8 pr-8 font-mono text-sm sm:text-xs text-mathua-primary placeholder:text-mathua-muted focus:border-mathua-blue focus:outline-none"
          />
          {searchQuery && (
            <button
              type="button"
              onClick={() => onSearchChange('')}
              aria-label="Clear exercise search"
              className="absolute right-1.5 top-1/2 -translate-y-1/2 flex h-6 w-6 items-center justify-center text-mathua-muted hover:text-mathua-primary"
            >
              <Close size={13} isAnimated={false} />
            </button>
          )}
        </div>

        {/* Queue segmented strip */}
        <div
          role="group"
          aria-label="Exercise queue"
          className="grid grid-cols-5 border border-mathua-border bg-mathua-bg p-0.5"
        >
          {(['recommended', 'review', 'unsolved', 'solved', 'all'] as const).map((key) => {
            const active = status === key
            const title =
              key === 'review' && reviewCount > 0
                ? `${STATUS_FILTER_LABEL[key]} (${reviewCount})`
                : STATUS_FILTER_LABEL[key]
            return (
              <button
                key={key}
                type="button"
                title={title}
                aria-label={title}
                aria-pressed={active}
                onClick={() => onStatusChange(key)}
                className={`h-8 px-1 font-mono text-[10px] transition-colors truncate ${
                  active
                    ? 'bg-mathua-blue-faint text-mathua-blue'
                    : 'text-mathua-secondary hover:text-mathua-primary'
                }`}
              >
                {STATUS_FILTER_SHORT[key]}
                {key === 'review' && reviewCount > 0 ? ` (${reviewCount})` : ''}
              </button>
            )
          })}
        </div>

        {/* Domain dropdown + Kind select side by side */}
        <div className="grid grid-cols-2 gap-2">
          <div ref={domainMenuRef} className="relative min-w-0">
            <button
              type="button"
              aria-label={`Domain filter: ${activeDomainLabel}`}
              aria-expanded={domainMenuOpen}
              aria-haspopup="listbox"
              onClick={() => setDomainMenuOpen((open) => !open)}
              className={`flex h-9 w-full items-center justify-between gap-1.5 border px-2.5 font-mono text-[11px] transition-colors ${
                domain !== 'all'
                  ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-blue'
                  : 'border-mathua-border bg-mathua-bg text-mathua-secondary hover:border-mathua-blue hover:text-mathua-primary'
              }`}
            >
              <span className="truncate">{activeDomainLabel}</span>
              <span aria-hidden="true" className="shrink-0 text-mathua-muted">
                {domainMenuOpen ? (
                  <ChevronUp size={13} isAnimated={false} />
                ) : (
                  <ChevronDown size={13} isAnimated={false} />
                )}
              </span>
            </button>

            {domainMenuOpen && (
              <div
                role="listbox"
                aria-label="Filter by domain"
                className="absolute left-0 z-30 mt-1 max-h-72 w-64 max-w-[calc(88vw-1.5rem)] overflow-y-auto border border-mathua-border bg-mathua-surface p-1 shadow-sm"
              >
                <button
                  type="button"
                  onClick={() => {
                    onDomainChange('all')
                    setDomainMenuOpen(false)
                  }}
                  className={`flex w-full items-center justify-between gap-2 px-2.5 py-2 text-left font-mono text-[11px] ${
                    domain === 'all'
                      ? 'bg-mathua-blue-faint text-mathua-blue'
                      : 'text-mathua-secondary hover:bg-mathua-bg hover:text-mathua-primary'
                  }`}
                >
                  <span className="truncate">All domains</span>
                  <span className="shrink-0 text-[10px] text-mathua-muted">
                    {Object.values(domainCounts).reduce((sum, n) => sum + n, 0) || exercises.length}
                  </span>
                </button>
                {domainOptions.map((item) => {
                  const active = domain === item.key
                  return (
                    <button
                      key={item.key}
                      type="button"
                      onClick={() => {
                        onDomainChange(item.key)
                        setDomainMenuOpen(false)
                      }}
                      className={`flex w-full items-center justify-between gap-2 px-2.5 py-2 text-left font-mono text-[11px] ${
                        active
                          ? 'bg-mathua-blue-faint text-mathua-blue'
                          : 'text-mathua-secondary hover:bg-mathua-bg hover:text-mathua-primary'
                      }`}
                    >
                      <span className="truncate">{item.label}</span>
                      <span className="shrink-0 text-[10px] text-mathua-muted">
                        {isSampler ? (item.unlocked ? `${item.total}` : `${item.total} · Plus`) : `${item.solved}/${item.total}`}
                      </span>
                    </button>
                  )
                })}
              </div>
            )}
          </div>

          <select
            aria-label="Filter by exercise type"
            value={kind}
            onChange={(event) => onKindChange(event.target.value as 'all' | ReasoningKind)}
            className={`min-h-[44px] sm:min-h-0 sm:h-9 w-full min-w-0 border px-2 font-mono text-sm sm:text-[11px] focus:border-mathua-blue focus:outline-none ${
              kind !== 'all'
                ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-blue'
                : 'border-mathua-border bg-mathua-bg text-mathua-secondary'
            }`}
          >
            {KIND_OPTIONS.map((opt) => (
              <option key={opt.value} value={opt.value}>
                {opt.label} ({kindCounts.get(opt.value) ?? 0})
              </option>
            ))}
          </select>
        </div>

        {/* Result count + quick clear */}
        <div className="flex items-center justify-between gap-2 font-mono text-[10px] text-mathua-muted">
          <span>
            {visible.length === exercises.length
              ? `${visible.length} exercises`
              : `Showing ${visible.length} of ${exercises.length}`}
          </span>
          {(domain !== 'all' || kind !== 'all' || searchQuery || status !== 'recommended') && (
            <button
              type="button"
              onClick={() => {
                onDomainChange('all')
                onKindChange('all')
                onSearchChange('')
                onStatusChange('recommended')
              }}
              className="text-mathua-blue hover:underline"
            >
              Reset filters
            </button>
          )}
        </div>
      </div>

      {/* Scrollable exercise list */}
      <div className="min-h-0 flex-1 overflow-y-auto p-2 space-y-1">
        {visible.length === 0 ? (
          lockedSelectedDomainCount > 0 ? (
            <div className="m-1 border border-mathua-border bg-mathua-bg p-3.5 space-y-2.5">
              <p className="font-mono text-xs text-mathua-primary">
                {DOMAIN_LABELS[domain] ?? domain} has {lockedSelectedDomainCount} drills in Mathua Plus.
              </p>
              <p className="font-mono text-[11px] leading-relaxed text-mathua-secondary">
                Your Free account includes the 3 preview exercises across three domains.
              </p>
              <div className="flex flex-wrap items-center gap-2 pt-1">
                <button
                  type="button"
                  onClick={onResetToPreview}
                  className="border border-mathua-border bg-mathua-surface px-2.5 py-1.5 font-mono text-[11px] text-mathua-primary hover:border-mathua-blue hover:text-mathua-blue"
                >
                  View the 3 free preview exercises
                </button>
                <Link
                  href="/settings?tab=billing"
                  className="inline-flex items-center font-mono text-[11px] text-mathua-blue underline underline-offset-2"
                >
                  Upgrade to Plus
                </Link>
              </div>
            </div>
          ) : (
            <div className="m-1 border border-mathua-border bg-mathua-bg p-4 text-center space-y-2">
              <p className="font-mono text-xs text-mathua-secondary">
                No exercise matches these filters.
              </p>
              <button
                type="button"
                onClick={() => {
                  onDomainChange('all')
                  onKindChange('all')
                  onSearchChange('')
                  onStatusChange('all')
                }}
                className="font-mono text-[11px] text-mathua-blue hover:underline"
              >
                Show all exercises
              </button>
            </div>
          )
        ) : (
          visible.map((exercise) => {
            const active = exercise.id === selectedID
            const badge = statusTag(exercise.id)
            const isSolved = statusOf(exercise.id) === 'solved'
            return (
              <button
                key={exercise.id}
                type="button"
                onClick={() => onSelect(exercise.id)}
                aria-current={active ? 'true' : undefined}
                className={`w-full border px-3 py-2.5 text-left transition-colors ${
                  active
                    ? 'border-mathua-blue bg-mathua-blue-faint'
                    : 'border-transparent bg-mathua-surface hover:border-mathua-border hover:bg-mathua-bg'
                }`}
              >
                <div className="flex items-start justify-between gap-2">
                  <span
                    className={`text-xs leading-snug line-clamp-2 ${
                      active ? 'font-medium text-mathua-primary' : 'text-mathua-primary'
                    }`}
                  >
                    {exercise.title}
                  </span>
                  <span
                    className={`shrink-0 inline-flex items-center gap-1 border px-1.5 py-0.5 font-mono text-[9px] uppercase tracking-wider ${badge.tone}`}
                  >
                    {isSolved && <Check size={9} isAnimated={false} />}
                    <span>{badge.label}</span>
                  </span>
                </div>
                <p className="mt-1 truncate font-mono text-[10px] text-mathua-muted">
                  {exercise.concept_label} · {reasoningKindLabel(exercise.kind)}
                </p>
              </button>
            )
          })
        )}
      </div>
    </Wrapper>
  )
}
