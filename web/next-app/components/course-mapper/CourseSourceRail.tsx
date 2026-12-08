'use client'

import { useEffect, useMemo, useState } from 'react'
import type { ConceptProgress, CourseSuggestion, CourseTopic } from '../../lib/api'
import { countsAsMastered, masteryState } from '../../lib/progress'
import PaginationBar from './PaginationBar'

interface GraphNodeSummary {
  id: string
  label: string
  domain: string
  prerequisites: string[]
}

export interface CourseUnitGroup {
  name: string
  topics: CourseTopic[]
  total: number
  learned: number
  percent: number
  nextTopic?: CourseTopic
}

export interface CourseSourceRailProps {
  activeTopics: CourseTopic[]
  unmatchedTopics: CourseTopic[]
  courseUnits: CourseUnitGroup[]
  progress: Record<string, ConceptProgress>
  graph: GraphNodeSummary[]
  activeConceptId: string | null
  saving: boolean
  aiBusy: boolean
  aiTopicID: string
  aiSuggestions: CourseSuggestion[]
  aiError: string
  onSelectTopic: (topic: CourseTopic) => void
  onOpenLesson: (conceptId: string) => void
  onAcceptRescue: (topicId: string, conceptId: string) => void
  onPlaceTopic: (topic: CourseTopic, concept: { id: string; label: string }) => void
  onAskAI: (topic: CourseTopic) => void
  onFixTopic: (topic: CourseTopic) => void
  onReviewAllUnplaced: () => void
  embedded?: boolean
}

type RailTab = 'units' | 'all' | 'unplaced'

export default function CourseSourceRail({
  activeTopics,
  unmatchedTopics,
  courseUnits,
  progress,
  graph,
  activeConceptId,
  saving,
  aiBusy,
  aiTopicID,
  aiSuggestions,
  aiError,
  onSelectTopic,
  onOpenLesson,
  onAcceptRescue,
  onPlaceTopic,
  onAskAI,
  onFixTopic,
  onReviewAllUnplaced,
  embedded = false,
}: CourseSourceRailProps) {
  const [collapsed, setCollapsed] = useState(false)
  const [tab, setTab] = useState<RailTab>(courseUnits.length > 0 ? 'units' : 'all')
  const [query, setQuery] = useState('')
  const [page, setPage] = useState(1)
  const [expandedUnit, setExpandedUnit] = useState<string>('')
  const [showAllUnitItems, setShowAllUnitItems] = useState<Record<string, boolean>>({})

  useEffect(() => {
    setPage(1)
  }, [tab, query])

  const graphById = useMemo(() => new Map(graph.map((node) => [node.id, node])), [graph])

  const filteredTopics = useMemo(() => {
    const q = query.trim().toLowerCase()
    const base = tab === 'unplaced' ? unmatchedTopics : activeTopics
    if (!q) return base
    return base.filter((topic) =>
      [topic.name, topic.concept_label, topic.parent, topic.source_location]
        .filter(Boolean)
        .join(' ')
        .toLowerCase()
        .includes(q),
    )
  }, [activeTopics, unmatchedTopics, tab, query])

  const filteredUnits = useMemo(() => {
    const q = query.trim().toLowerCase()
    if (!q) return courseUnits
    return courseUnits.filter(
      (unit) =>
        unit.name.toLowerCase().includes(q)
        || unit.topics.some((t) =>
          [t.name, t.concept_label].filter(Boolean).join(' ').toLowerCase().includes(q),
        ),
    )
  }, [courseUnits, query])

  const pageSize = tab === 'unplaced' ? 5 : tab === 'units' ? 6 : 10
  const totalCount = tab === 'units' ? filteredUnits.length : filteredTopics.length
  const totalPages = Math.max(1, Math.ceil(totalCount / pageSize))
  const safePage = Math.min(page, totalPages)
  const pageTopics = filteredTopics.slice((safePage - 1) * pageSize, safePage * pageSize)
  const pageUnits = filteredUnits.slice((safePage - 1) * pageSize, safePage * pageSize)

  if (!embedded && collapsed) {
    return (
      <div className="shrink-0 border border-mathua-border bg-mathua-surface p-2 lg:w-12">
        <button
          type="button"
          onClick={() => setCollapsed(false)}
          className="min-h-[40px] w-full font-mono text-[10px] uppercase tracking-wide text-mathua-blue"
          aria-label="Expand course outline rail"
        >
          <span className="lg:hidden">Show course outline ({activeTopics.length})</span>
          <span className="hidden lg:inline">→</span>
        </button>
      </div>
    )
  }

  return (
    <aside
      aria-label="Course outline rail"
      className={
        embedded
          ? 'flex w-full flex-col min-w-0'
          : 'flex w-full shrink-0 flex-col border border-mathua-border bg-mathua-surface p-3 lg:w-[320px] xl:w-[340px] min-w-0'
      }
    >
      <div className="flex items-center justify-between gap-2 border-b border-mathua-border pb-2">
        <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">Course units</h3>
        {!embedded ? (
          <button
            type="button"
            onClick={() => setCollapsed(true)}
            className="min-h-[32px] border border-mathua-border px-2 font-mono text-[10px] text-mathua-muted hover:text-mathua-primary"
            aria-label="Collapse course outline rail"
          >
            Hide
          </button>
        ) : null}
      </div>

      <div className="mt-2 flex flex-wrap gap-1" role="tablist" aria-label="Course outline views">
        {courseUnits.length > 0 ? (
          <button
            type="button"
            role="tab"
            aria-selected={tab === 'units'}
            onClick={() => setTab('units')}
            className={`min-h-[34px] flex-1 border px-2 font-mono text-[10px] ${
              tab === 'units' ? 'border-mathua-blue text-mathua-blue' : 'border-mathua-border text-mathua-muted'
            }`}
          >
            Units ({courseUnits.length})
          </button>
        ) : null}
        <button
          type="button"
          role="tab"
          aria-selected={tab === 'all'}
          onClick={() => setTab('all')}
          className={`min-h-[34px] flex-1 border px-2 font-mono text-[10px] ${
            tab === 'all' ? 'border-mathua-blue text-mathua-blue' : 'border-mathua-border text-mathua-muted'
          }`}
        >
          Topics ({activeTopics.length})
        </button>
        {unmatchedTopics.length > 0 ? (
          <button
            type="button"
            role="tab"
            aria-selected={tab === 'unplaced'}
            onClick={() => setTab('unplaced')}
            className={`min-h-[34px] flex-1 border px-2 font-mono text-[10px] ${
              tab === 'unplaced' ? 'border-mathua-blue text-mathua-blue' : 'border-mathua-border text-mathua-muted'
            }`}
          >
            Not placed ({unmatchedTopics.length})
          </button>
        ) : null}
      </div>

      <div className="mt-2">
        <label className="block">
          <span className="sr-only">Search course topics</span>
          <input
            type="search"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Filter topics or units..."
            aria-label="Filter topics or units"
            className="min-h-[44px] sm:min-h-[36px] w-full border border-mathua-border bg-mathua-bg px-2.5 text-sm sm:text-xs text-mathua-primary focus:border-mathua-blue"
          />
        </label>
      </div>

      <div className="mt-3 flex-1 space-y-2 min-w-0">
        {tab === 'units' ? (
          pageUnits.length === 0 ? (
            <p className="py-3 text-xs text-mathua-muted">No units match that search.</p>
          ) : (
            <>
              <p className="font-mono text-[10px] text-mathua-muted">
                {courseUnits.length} unit{courseUnits.length === 1 ? '' : 's'} from the syllabus
              </p>
              {pageUnits.map((unit) => {
                const isOpen = expandedUnit === unit.name || pageUnits.length === 1
                return (
                  <article key={unit.name} className="border border-mathua-border bg-mathua-bg p-2.5 min-w-0">
                    <button
                      type="button"
                      aria-expanded={isOpen}
                      onClick={() => setExpandedUnit(isOpen ? '' : unit.name)}
                      className="flex w-full items-start justify-between gap-2 text-left"
                    >
                      <span className="text-xs text-mathua-primary break-words">{unit.name}</span>
                      <span className="shrink-0 font-mono text-[10px] text-mathua-muted">
                        {unit.learned}/{unit.total} {isOpen ? '▴' : '▾'}
                      </span>
                    </button>
                    <div className="mt-1.5 h-1 w-full bg-mathua-border" aria-hidden="true">
                      <div className="h-1 bg-mathua-blue" style={{ width: `${unit.percent}%` }} />
                    </div>
                    <div className="mt-2 flex items-center justify-between gap-2">
                      <span className="truncate font-mono text-[10px] text-mathua-muted">
                        {unit.nextTopic?.concept_label || unit.nextTopic?.name || 'No mapped topic'}
                      </span>
                      {unit.nextTopic?.concept_id ? (
                        <button
                          type="button"
                          onClick={() => onOpenLesson(unit.nextTopic!.concept_id as string)}
                          className="min-h-[30px] shrink-0 border border-mathua-border px-2 font-mono text-[10px] text-mathua-blue hover:border-mathua-blue"
                        >
                          {unit.learned === unit.total ? 'Review' : 'Study next'}
                        </button>
                      ) : null}
                    </div>
                    {isOpen ? (() => {
                      // Group duplicate concept mappings inside a unit so
                      // repeated syllabus lines never produce a long wall of
                      // identical concept names in the left rail.
                      const grouped: { topic: CourseTopic; count: number }[] = []
                      const seenIdx = new Map<string, number>()
                      for (const topic of unit.topics) {
                        const key = topic.concept_id || `raw:${topic.id}`
                        const idx = seenIdx.get(key)
                        if (idx !== undefined) {
                          grouped[idx].count += 1
                        } else {
                          seenIdx.set(key, grouped.length)
                          grouped.push({ topic, count: 1 })
                        }
                      }
                      const showAll = showAllUnitItems[unit.name] === true
                      const visible = showAll ? grouped : grouped.slice(0, 10)
                      return (
                        <div className="mt-2 border-t border-mathua-border pt-1">
                          <ul className="divide-y divide-mathua-border">
                            {visible.map(({ topic, count }) => {
                              const mastered = topic.concept_id ? countsAsMastered(progress[topic.concept_id]) : false
                              const selected = topic.concept_id && topic.concept_id === activeConceptId
                              return (
                                <li key={topic.id} className="py-1.5">
                                  <button
                                    type="button"
                                    onClick={() => onSelectTopic(topic)}
                                    className={`flex w-full items-center justify-between gap-2 text-left text-xs ${
                                      selected ? 'text-mathua-blue' : 'text-mathua-primary hover:text-mathua-blue'
                                    }`}
                                  >
                                    <span className="truncate">
                                      {topic.concept_label || topic.name}
                                      {count > 1 ? ` (×${count})` : ''}
                                    </span>
                                    <span className={`shrink-0 font-mono text-[10px] ${mastered ? 'text-mathua-green' : 'text-mathua-muted'}`}>
                                      {mastered ? 'Done' : 'Open'}
                                    </span>
                                  </button>
                                </li>
                              )
                            })}
                          </ul>
                          {grouped.length > 10 ? (
                            <button
                              type="button"
                              onClick={() =>
                                setShowAllUnitItems((current) => ({ ...current, [unit.name]: !showAll }))
                              }
                              className="mt-1.5 w-full border border-mathua-border py-1 font-mono text-[10px] text-mathua-blue hover:border-mathua-blue"
                            >
                              {showAll ? 'Show fewer' : `Show all ${grouped.length} concepts`}
                            </button>
                          ) : null}
                        </div>
                      )
                    })() : null}
                  </article>
                )
              })}
            </>
          )
        ) : tab === 'all' ? (
          pageTopics.length === 0 ? (
            <p className="py-3 text-xs text-mathua-muted">No topics match that search.</p>
          ) : (
            <ul className="divide-y divide-mathua-border border border-mathua-border bg-mathua-bg">
              {pageTopics.map((topic) => {
                const state = topic.concept_id ? masteryState(progress[topic.concept_id]) : null
                const selected = topic.concept_id && topic.concept_id === activeConceptId
                return (
                  <li key={topic.id} className="px-2.5 py-2">
                    <button
                      type="button"
                      onClick={() => onSelectTopic(topic)}
                      className="flex min-h-[38px] w-full flex-col items-start text-left"
                    >
                      <span className={`text-xs break-words ${selected ? 'text-mathua-blue' : 'text-mathua-primary'}`}>
                        {topic.concept_label || topic.name}
                      </span>
                      <span className="mt-0.5 font-mono text-[10px] text-mathua-muted break-words">
                        {!topic.concept_id
                          ? 'Not placed'
                          : state === 'mastered'
                            ? 'Mastered'
                            : topic.status === 'confirmed'
                              ? 'Placed'
                              : 'Placed, check mapping'}
                        {topic.parent ? ` · ${topic.parent}` : ''}
                      </span>
                    </button>
                  </li>
                )
              })}
            </ul>
          )
        ) : (
          <div className="space-y-2">
            <div className="flex items-center justify-between gap-2">
              <p className="text-xs text-mathua-muted">Unmatched lines stay out of the plan until placed.</p>
              <button
                type="button"
                onClick={onReviewAllUnplaced}
                className="shrink-0 font-mono text-[10px] text-mathua-blue underline underline-offset-2"
              >
                Open in Topics
              </button>
            </div>
            {pageTopics.length === 0 ? (
              <p className="py-3 text-xs text-mathua-muted">No unplaced lines match that search.</p>
            ) : (
              <ul className="divide-y divide-mathua-border border border-mathua-border bg-mathua-bg">
                {pageTopics.map((topic) => {
                  const rescue = (topic.suggested ?? []).slice(0, 3)
                  const closest = (topic.supporting ?? [])
                    .map((id) => graphById.get(id))
                    .filter((node): node is GraphNodeSummary => !!node)
                    .slice(0, 3)
                  return (
                    <li key={topic.id} className="p-2.5">
                      <p className="text-xs text-mathua-primary break-words">{topic.name}</p>
                      <p className="mt-0.5 text-[11px] text-mathua-muted break-words">
                        {rescue.length > 0
                          ? `Unplaced, ${rescue.length} candidate${rescue.length === 1 ? '' : 's'} found in this section.`
                          : 'We could not match this line to a concept.'}
                      </p>
                      {rescue.length > 0 ? (
                        <div className="mt-1.5 flex flex-wrap gap-1.5">
                          {rescue.map((cand) => (
                            <button
                              key={cand.concept_id}
                              type="button"
                              disabled={saving}
                              onClick={() => onAcceptRescue(topic.id, cand.concept_id)}
                              className="min-h-[32px] border border-mathua-blue px-2 text-left text-[11px] text-mathua-primary disabled:opacity-50"
                            >
                              Accept {cand.concept_label}
                            </button>
                          ))}
                        </div>
                      ) : null}
                      {closest.length > 0 ? (
                        <div className="mt-1.5 flex flex-wrap gap-1.5">
                          {closest.map((node) => (
                            <button
                              key={node.id}
                              type="button"
                              disabled={saving}
                              onClick={() => onPlaceTopic(topic, node)}
                              className="min-h-[32px] border border-mathua-border px-2 text-left text-[11px] text-mathua-primary hover:border-mathua-blue disabled:opacity-50"
                            >
                              Use {node.label}
                            </button>
                          ))}
                        </div>
                      ) : null}
                      <div className="mt-2 flex flex-wrap items-center gap-2">
                        <button
                          type="button"
                          disabled={saving || aiBusy}
                          onClick={() => onAskAI(topic)}
                          className="min-h-[32px] border border-mathua-border px-2 font-mono text-[10px] text-mathua-blue hover:border-mathua-blue disabled:opacity-50"
                        >
                          {aiBusy && aiTopicID === topic.id ? 'Asking...' : 'Ask AI for a better match'}
                        </button>
                        <button
                          type="button"
                          onClick={() => onFixTopic(topic)}
                          className="min-h-[32px] font-mono text-[10px] text-mathua-blue underline underline-offset-2"
                        >
                          Fix this line
                        </button>
                      </div>
                      {aiTopicID === topic.id && (aiSuggestions.length > 0 || aiError) ? (
                        <div className="mt-2 border-t border-mathua-border pt-2" role="status" aria-live="polite">
                          {aiError ? <p className="text-xs text-mathua-muted break-words">{aiError}</p> : null}
                          {aiSuggestions.length > 0 ? (
                            <>
                              <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">AI suggestions</p>
                              <ul className="mt-1 space-y-1.5">
                                {aiSuggestions.map((suggestion) => (
                                  <li key={suggestion.concept_id}>
                                    <button
                                      type="button"
                                      disabled={saving}
                                      onClick={() => {
                                        const node = graphById.get(suggestion.concept_id)
                                        if (node) onPlaceTopic(topic, node)
                                      }}
                                      className="min-h-[32px] w-full border border-mathua-border px-2 text-left text-xs text-mathua-primary hover:border-mathua-blue disabled:opacity-50"
                                    >
                                      Use {suggestion.concept_label}
                                    </button>
                                    <p className="mt-0.5 text-[11px] text-mathua-muted break-words">{suggestion.reason}</p>
                                  </li>
                                ))}
                              </ul>
                            </>
                          ) : null}
                        </div>
                      ) : null}
                    </li>
                  )
                })}
              </ul>
            )}
          </div>
        )}
      </div>

      <PaginationBar
        page={safePage}
        pageSize={pageSize}
        total={totalCount}
        onPageChange={setPage}
        compact
        itemLabel={tab === 'units' ? 'units' : 'topics'}
      />
    </aside>
  )
}
