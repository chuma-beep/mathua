'use client'

import { useEffect, useMemo, useState } from 'react'
import ReasoningLink from '../ReasoningLink'
import {
  getLessonKPs,
  type CourseOrigin,
  type CourseSuggestion,
  type CourseTopic,
} from '../../lib/api'

export interface GraphNodeSummary {
  id: string
  label: string
  domain: string
  prerequisites: string[]
}

export interface TopicRowProps {
  topic: CourseTopic
  origin?: CourseOrigin
  graph: GraphNodeSummary[]
  busy?: boolean
  highlighted?: boolean
  aiBusy?: boolean
  aiActive?: boolean
  aiSuggestions?: CourseSuggestion[]
  aiError?: string
  aiDisposition?: 'match' | 'remove_noise' | 'out_of_curriculum' | ''
  aiDispositionReason?: string
  onChange: (next: CourseTopic) => void
  onAcceptSuggestion?: (topicId: string, conceptId: string) => void | Promise<void>
  onAskAI?: (topic: CourseTopic) => void
  onAddSibling?: (parent?: string) => void
}

function truncateEvidence(raw?: string): string {
  if (!raw) return ''
  const trimmed = raw.trim()
  if (trimmed.length <= 120) return trimmed
  return `${trimmed.slice(0, 117).trimEnd()}...`
}

function KpPicker({
  conceptId,
  selected,
  onChange,
}: {
  conceptId: string
  selected: number[]
  onChange: (next: number[]) => void
}) {
  const [labels, setLabels] = useState<Record<number, string>>({})
  useEffect(() => {
    let live = true
    if (!conceptId) {
      setLabels({})
      return
    }
    getLessonKPs(conceptId)
      .then((res) => {
        if (!live) return
        const next: Record<number, string> = {}
        res.kps.forEach((kp, index) => {
          next[index + 1] = kp.label || `Knowledge point ${index + 1}`
        })
        setLabels(next)
      })
      .catch(() => {
        if (live) setLabels({})
      })
    return () => {
      live = false
    }
  }, [conceptId])

  if (!conceptId) return null
  return (
    <details className="mt-2 min-w-0 border-t border-mathua-border pt-2">
      <summary className="cursor-pointer font-mono text-[10px] uppercase tracking-wide text-mathua-muted hover:text-mathua-blue">
        Knowledge points{selected.length > 0 ? ` (${selected.length} selected)` : ' (all)'}
      </summary>
      <fieldset className="mt-2 min-w-0">
        <legend className="sr-only">Knowledge points</legend>
        <div className="flex flex-col gap-1">
          {[1, 2, 3].map((ordinal) => (
            <label key={ordinal} className="flex min-h-[36px] items-start gap-2 text-xs text-mathua-primary">
              <input
                type="checkbox"
                checked={selected.includes(ordinal)}
                onChange={(event) => {
                  const set = new Set(selected)
                  if (event.target.checked) set.add(ordinal)
                  else set.delete(ordinal)
                  onChange([...set].sort((a, b) => a - b))
                }}
                className="mt-0.5 h-4 w-4 shrink-0"
              />
              <span className="min-w-0 break-words">{labels[ordinal] ?? `Knowledge point ${ordinal}`}</span>
            </label>
          ))}
        </div>
      </fieldset>
    </details>
  )
}

export default function TopicRow({
  topic,
  origin,
  graph,
  busy,
  highlighted,
  aiBusy,
  aiActive,
  aiSuggestions,
  aiError,
  aiDisposition,
  aiDispositionReason,
  onChange,
  onAcceptSuggestion,
  onAskAI,
  onAddSibling,
}: TopicRowProps) {
  const [query, setQuery] = useState('')
  const [searching, setSearching] = useState(false)

  const searchResults = useMemo(() => {
    const q = query.trim().toLowerCase()
    if (!q) return []
    return graph
      .filter(
        (node) =>
          node.label.toLowerCase().includes(q)
          || node.domain.toLowerCase().includes(q)
          || node.id.toLowerCase().includes(q),
      )
      .slice(0, 12)
  }, [graph, query])

  const rescueCandidates = useMemo(
    () => (topic.suggested ?? []).slice(0, 3),
    [topic.suggested],
  )

  const supportingNodes = useMemo(() => {
    const rescueIds = new Set(rescueCandidates.map((c) => c.concept_id))
    const byId = new Map(graph.map((node) => [node.id, node]))
    return (topic.supporting ?? [])
      .filter((id) => !rescueIds.has(id))
      .map((id) => byId.get(id))
      .filter((node): node is GraphNodeSummary => !!node)
      .slice(0, 3)
  }, [graph, topic.supporting, rescueCandidates])

  const selectConcept = (node: { id: string; label: string }) => {
    onChange({
      ...topic,
      concept_id: node.id,
      concept_label: node.label,
      confidence: 'medium',
      status: 'confirmed',
      student_confirmed: true,
      kp_ordinals: [],
      suggested: [],
    })
    setQuery('')
    setSearching(false)
  }

  const evidenceLine = truncateEvidence(topic.evidence)
  const isOutOfCurriculum = !topic.concept_id
    && topic.status !== 'rejected'
    && Boolean(topic.rationale?.startsWith('Outside Mathua curriculum:'))
  const unplacedBadge = isOutOfCurriculum
    ? 'Outside curriculum'
    : rescueCandidates.length > 0
      ? `Unplaced, ${rescueCandidates.length} candidate${rescueCandidates.length === 1 ? '' : 's'}`
      : 'Unplaced'

  const statusBadge = topic.status === 'rejected'
    ? 'Removed from course'
    : topic.concept_id
      ? topic.status === 'confirmed'
        ? 'Confirmed'
        : topic.confidence === 'low'
          ? 'Check this mapping'
          : 'Placed'
      : unplacedBadge

  const statusTone = topic.status === 'rejected'
    ? 'border-mathua-red-faint text-mathua-red'
    : !topic.concept_id
      ? rescueCandidates.length > 0
        ? 'border-mathua-blue-faint text-mathua-blue'
        : 'border-mathua-border text-mathua-muted'
      : topic.status === 'confirmed'
        ? 'border-mathua-green-faint text-mathua-green'
        : topic.confidence === 'low'
          ? 'border-mathua-blue-faint text-mathua-blue'
          : 'border-mathua-border text-mathua-primary'

  return (
    <div
      data-topic-id={topic.id}
      className={`border bg-mathua-surface p-3 min-w-0 transition-colors ${
        highlighted
          ? 'border-mathua-blue ring-1 ring-mathua-blue'
          : topic.status === 'rejected'
            ? 'border-mathua-border opacity-75'
            : 'border-mathua-border'
      }`}
    >
      <div className="flex flex-col gap-2 sm:flex-row sm:items-end sm:justify-between">
        <label className="min-w-0 flex-1">
          <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Syllabus topic</span>
          <input
            value={topic.name}
            onChange={(event) => onChange({ ...topic, name: event.target.value })}
            className="mt-1 min-h-[44px] w-full min-w-0 border border-mathua-border bg-mathua-bg px-3 text-sm text-mathua-primary focus:border-mathua-blue"
          />
        </label>
        <div className="flex shrink-0 gap-2">
          <button
            type="button"
            onClick={() => onChange({ ...topic, status: topic.status === 'rejected' ? 'suggested' : 'rejected' })}
            className="min-h-[44px] flex-1 sm:flex-none border border-mathua-border px-3 font-mono text-xs text-mathua-muted hover:border-mathua-red hover:text-mathua-red"
          >
            {topic.status === 'rejected' ? 'Restore' : 'Remove'}
          </button>
        </div>
      </div>

      <div className="mt-2 flex flex-wrap items-center gap-2 font-mono text-[10px] text-mathua-muted">
        <span className={`border px-1.5 py-0.5 tracking-wide ${statusTone}`}>
          {statusBadge}
        </span>
        {topic.concept_id && topic.confidence && topic.confidence !== 'unmatched' ? (
          <span className="border border-mathua-border px-1.5 py-0.5 uppercase tracking-wide">
            {topic.confidence} confidence
          </span>
        ) : null}
        {(origin === 'mentions' || (topic.mentions ?? 0) > 0) && (topic.mentions ?? 0) > 0 ? (
          <span className="border border-mathua-border px-1.5 py-0.5 tracking-wide">
            {topic.mentions} mention{topic.mentions === 1 ? '' : 's'}
          </span>
        ) : null}
        {topic.parent ? <span className="min-w-0 break-words">Under {topic.parent}</span> : null}
        {topic.source_location ? <span className="min-w-0 break-words">{topic.source_location}</span> : null}
        {topic.status === 'rejected' ? <span className="text-mathua-red">Excluded from the plan</span> : null}
      </div>

      {evidenceLine ? (
        <p className="mt-1 font-mono text-[11px] text-mathua-muted break-words" data-testid="topic-evidence">
          Evidence: {evidenceLine}
        </p>
      ) : null}
      {topic.rationale ? <p className="mt-1 text-xs text-mathua-muted break-words">{topic.rationale}</p> : null}
      {topic.concept_id ? <ReasoningLink conceptId={topic.concept_id} /> : null}

      {topic.concept_id ? (
        <div className="mt-2 flex flex-wrap items-center justify-between gap-2">
          <div className="min-w-0">
            <p className="text-sm text-mathua-primary break-words">{topic.concept_label || topic.concept_id}</p>
          </div>
          <div className="flex flex-wrap gap-2">
            {topic.status !== 'confirmed' && topic.status !== 'rejected' ? (
              <button
                type="button"
                onClick={() => onChange({ ...topic, status: 'confirmed', student_confirmed: true })}
                className="min-h-[44px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue hover:border-mathua-blue"
              >
                Confirm mapping
              </button>
            ) : null}
            <button
              type="button"
              onClick={() => setSearching(true)}
              className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-blue hover:border-mathua-blue"
            >
              Change
            </button>
          </div>
        </div>
      ) : (
        <div className="mt-2">
          {rescueCandidates.length > 0 ? (
            <div className="mb-2" data-testid="rescue-candidates">
              <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
                Found in this section
              </p>
              <div className="mt-1 flex flex-wrap gap-2">
                {rescueCandidates.map((cand) => (
                  <div
                    key={cand.concept_id}
                    className="flex items-center gap-2 border border-mathua-border bg-mathua-bg px-2.5 py-1.5"
                  >
                    <div className="min-w-0">
                      <span className="block text-xs text-mathua-primary break-words">
                        {cand.concept_label}
                      </span>
                      {cand.mentions ? (
                        <span className="block font-mono text-[10px] text-mathua-muted">
                          {cand.mentions} mention{cand.mentions === 1 ? '' : 's'}
                        </span>
                      ) : null}
                    </div>
                    <button
                      type="button"
                      disabled={busy}
                      onClick={() => {
                        if (onAcceptSuggestion) {
                          void onAcceptSuggestion(topic.id, cand.concept_id)
                        } else {
                          selectConcept({ id: cand.concept_id, label: cand.concept_label })
                        }
                      }}
                      className="min-h-[36px] shrink-0 border border-mathua-blue px-2.5 font-mono text-[10px] text-mathua-blue disabled:opacity-50"
                    >
                      Accept
                    </button>
                  </div>
                ))}
              </div>
            </div>
          ) : null}

          <div className="flex flex-wrap items-center gap-2">
            <button
              type="button"
              onClick={() => setSearching(true)}
              className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-blue hover:border-mathua-blue"
            >
              Choose a concept
            </button>
            {onAskAI && topic.status !== 'rejected' ? (
              <button
                type="button"
                disabled={busy || aiBusy}
                onClick={() => onAskAI(topic)}
                className="min-h-[44px] border border-mathua-blue bg-mathua-bg px-3 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint disabled:opacity-50"
              >
                {aiBusy && aiActive ? 'Asking AI...' : 'Ask AI for a match'}
              </button>
            ) : null}
          </div>

          {aiActive && ((aiSuggestions && aiSuggestions.length > 0) || aiError || aiDisposition === 'remove_noise' || aiDisposition === 'out_of_curriculum') ? (
            <div className="mt-2 border border-mathua-border bg-mathua-bg p-2.5" role="status" aria-live="polite">
              {aiDisposition === 'remove_noise' ? (
                <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                  <div className="min-w-0">
                    <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-red">AI flagged as non-syllabus noise</p>
                    <p className="mt-0.5 text-xs text-mathua-muted break-words">
                      {aiDispositionReason || 'This line looks like administrative or boilerplate text rather than a teachable math topic.'}
                    </p>
                  </div>
                  <button
                    type="button"
                    disabled={busy}
                    onClick={() =>
                      onChange({
                        ...topic,
                        status: 'rejected',
                        student_confirmed: false,
                        rationale: `AI cleanup: ${aiDispositionReason || 'Administrative or non-syllabus line.'}`,
                      })
                    }
                    className="min-h-[36px] shrink-0 border border-mathua-red px-2.5 font-mono text-[10px] text-mathua-red hover:bg-mathua-red-faint disabled:opacity-50"
                  >
                    Remove line
                  </button>
                </div>
              ) : null}
              {aiDisposition === 'out_of_curriculum' ? (
                <div>
                  <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Outside Mathua curriculum</p>
                  <p className="mt-0.5 text-xs text-mathua-muted break-words">
                    {aiDispositionReason || 'This looks like a genuine math topic that is not yet in Mathua\'s curriculum.'}
                  </p>
                </div>
              ) : null}
              {aiError ? <p className="text-xs text-mathua-muted break-words">{aiError}</p> : null}
              {aiSuggestions && aiSuggestions.length > 0 ? (
                <>
                  <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">AI suggestions (review to apply)</p>
                  <ul className="mt-1.5 space-y-1.5">
                    {aiSuggestions.map((suggestion) => (
                      <li key={suggestion.concept_id} className="flex flex-col gap-1 border border-mathua-border bg-mathua-surface p-2 sm:flex-row sm:items-center sm:justify-between">
                        <div className="min-w-0">
                          <p className="text-xs text-mathua-primary break-words">{suggestion.concept_label}</p>
                          <p className="mt-0.5 text-[11px] text-mathua-muted break-words">{suggestion.reason}</p>
                        </div>
                        <button
                          type="button"
                          disabled={busy}
                          onClick={() =>
                            onChange({
                              ...topic,
                              concept_id: suggestion.concept_id,
                              concept_label: suggestion.concept_label,
                              confidence: 'medium',
                              rationale: suggestion.reason,
                              status: 'suggested',
                              student_confirmed: false,
                              kp_ordinals: [],
                              suggested: [],
                            })
                          }
                          className="min-h-[36px] shrink-0 border border-mathua-blue px-2.5 font-mono text-[10px] text-mathua-blue hover:bg-mathua-blue-faint disabled:opacity-50"
                        >
                          Use suggestion
                        </button>
                      </li>
                    ))}
                  </ul>
                </>
              ) : null}
            </div>
          ) : null}

          {supportingNodes.length > 0 ? (
            <div className="mt-2">
              <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Suggested concepts</p>
              <div className="mt-1 flex flex-wrap gap-2">
                {supportingNodes.map((node) => (
                  <button
                    key={node.id}
                    type="button"
                    onClick={() => selectConcept(node)}
                    className="min-h-[44px] border border-mathua-border px-3 text-left hover:border-mathua-blue"
                  >
                    <span className="block text-sm text-mathua-primary break-words">{node.label}</span>
                    <span className="block font-mono text-[10px] text-mathua-muted break-words">{node.domain.replaceAll('_', ' ')}</span>
                  </button>
                ))}
              </div>
              <p className="mt-1 text-xs text-mathua-muted">Choose a concept, search or leave this line out.</p>
            </div>
          ) : null}
        </div>
      )}

      {topic.concept_id || onAddSibling ? (
        <details className="mt-2.5 border-t border-mathua-border pt-2">
          <summary className="cursor-pointer font-mono text-[10px] uppercase tracking-wide text-mathua-muted hover:text-mathua-blue">
            More options
          </summary>
          <div className="mt-2 space-y-2">
            {onAddSibling ? (
              <button
                type="button"
                onClick={() => onAddSibling(topic.parent)}
                className="min-h-[40px] border border-mathua-border px-3 font-mono text-xs text-mathua-muted hover:border-mathua-blue hover:text-mathua-blue"
              >
                Add related topic below
              </button>
            ) : null}
            {topic.concept_id ? (
              <KpPicker
                conceptId={topic.concept_id}
                selected={topic.kp_ordinals ?? []}
                onChange={(kp_ordinals) => onChange({ ...topic, kp_ordinals })}
              />
            ) : null}
          </div>
        </details>
      ) : null}

      {searching ? (
        <div className="mt-2 border-t border-mathua-border pt-2">
          <label className="block">
            <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Search the canonical curriculum</span>
            <input
              autoFocus
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Search by concept name or topic"
              className="mt-1 min-h-[44px] w-full min-w-0 border border-mathua-border bg-mathua-bg px-3 text-sm text-mathua-primary focus:border-mathua-blue"
            />
          </label>
          {searchResults.length > 0 ? (
            <ul className="mt-2 max-h-56 overflow-y-auto border border-mathua-border">
              {searchResults.map((node) => (
                <li key={node.id} className="border-b border-mathua-border last:border-b-0">
                  <button
                    type="button"
                    onClick={() => selectConcept(node)}
                    className="flex min-h-[44px] w-full flex-col items-start px-3 py-2 text-left hover:bg-mathua-surface-highlight"
                  >
                    <span className="text-sm text-mathua-primary break-words">{node.label}</span>
                    <span className="font-mono text-[10px] text-mathua-muted break-words">{node.domain.replaceAll('_', ' ')}</span>
                  </button>
                </li>
              ))}
            </ul>
          ) : query ? (
            <p className="mt-2 text-xs text-mathua-muted">No concept matches that text. Leave this line out rather than forcing it.</p>
          ) : null}
          <div className="mt-2 flex flex-wrap gap-2">
            <button
              type="button"
              onClick={() => {
                onChange({
                  ...topic,
                  concept_id: undefined,
                  concept_label: undefined,
                  kp_ordinals: [],
                  confidence: 'unmatched',
                  status: 'unmatched',
                  student_confirmed: false,
                })
                setSearching(false)
              }}
              className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-muted hover:border-mathua-blue"
            >
              Leave it out
            </button>
            <button
              type="button"
              onClick={() => setSearching(false)}
              className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-muted"
            >
              Cancel
            </button>
          </div>
        </div>
      ) : null}
    </div>
  )
}
