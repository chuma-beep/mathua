'use client'

import { useEffect, useMemo, useRef, useState } from 'react'
import dynamic from 'next/dynamic'
import Link from 'next/link'
import AppShell from '../../components/app-shell'
import Footer from '../../components/Footer'
import SectionHeader from '../../components/SectionHeader'
import Loading from '../../components/Loading'
import LearnStepper from '../../components/LearnStepper'
import ProofInput, { proofAnswerForOrder, proofInitialOrder } from '../../components/proof/ProofInput'
import { MathAnswerInput } from '../../components/math/MathInput'
import { useAuthState } from '../../hooks/useAuthState'
import { useTheme } from '../../hooks/useTheme'
import {
  buildCourseMapperPlan,
  confirmCourseMap,
  deleteCourseDocument,
  getCourseMap,
  getCourseMapperDashboard,
  getEntitlements,
  getErrorMessage,
  getErrorStatus,
  getGraph,
  getLessonKPs,
  getProgress,
  listCourseMapper,
  resumeGoalDiagnostic,
  retryCourseDocument,
  startCourseMapperDiagnostic,
  submitGoalAnswer,
  suggestCourseTopic,
  updateCourseMap,
  uploadCourseDocument,
  type CourseDashboard,
  type CourseDocument,
  type CourseField,
  type CourseMap,
  type CourseMeta,
  type CoursePlan,
  type CourseSuggestion,
  type CourseTopic,
  type ConceptProgress,
  type Entitlement,
  type GoalDiagAnswerRes,
  type GoalDiagStartRes,
  type ProofItem,
} from '../../lib/api'
import { getUserInfo } from '../../lib/auth'
import { countsAsMastered, masteryState } from '../../lib/progress'
import type { GraphStatus } from '../../lib/graphStatus'

const ConceptGraphFlow = dynamic(() => import('../../components/ConceptGraphFlow'), {
  ssr: false,
  loading: () => <div className="flex h-[320px] items-center justify-center border border-mathua-border bg-mathua-surface"><Loading label="Drawing the course graph" /></div>,
})

// Course Mapper turns a private course outline into a reviewable map, a
// diagnostic scope and a prerequisite-aware plan. It is a Mathua Plus surface:
// the server refuses every route without the course_mapper capability, and this
// page explains that without pretending to be a pricing page or a checkout.
//
// The uploaded document is never shown as a public file. The page renders the
// extracted structure, including explicit/inferred/missing provenance, so a
// learner can see exactly what came from the syllabus and what the mapper
// guessed. Lines that were not placed stay visible.

type Stage = 'home' | 'overview' | 'review' | 'diagnostic' | 'plan' | 'dashboard'

const STAGE_LABEL: Record<Stage, string> = {
  home: 'Your courses',
  overview: 'Course',
  review: 'Fix syllabus',
  diagnostic: 'Find your level',
  plan: 'Plan and progress',
  dashboard: 'Progress',
}

const STATUS_LABEL: Record<string, string> = {
  explicit: 'Explicit',
  inferred: 'Inferred',
  missing: 'Missing',
}

function todayISO(now = new Date()): string {
  const year = now.getFullYear()
  const month = String(now.getMonth() + 1).padStart(2, '0')
  const day = String(now.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

function dateInputValue(raw: string): string {
  const value = raw.trim()
  if (/^\d{4}-\d{2}-\d{2}$/.test(value)) return value
  if (!value) return ''
  const direct = new Date(value)
  if (!Number.isNaN(direct.getTime())) return todayISO(direct)
  const cleaned = value.replace(/(\d)(st|nd|rd|th)\b/i, '$1')
  const retry = new Date(cleaned)
  return Number.isNaN(retry.getTime()) ? '' : todayISO(retry)
}

function newPlanKey(): string {
  try {
    if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') return crypto.randomUUID()
  } catch {
    // fall through to the time-based key
  }
  return `${Date.now()}-${Math.random().toString(36).slice(2)}`
}

const PLAN_BUCKETS = ['Today', 'Overdue', 'Upcoming', 'Due review', 'Blocked', 'Unscheduled', 'Completed'] as const
type PlanBucketName = (typeof PLAN_BUCKETS)[number]

function bucketFor(item: CoursePlan['items'][number], today: string): PlanBucketName {
  if (item.completed_at) return 'Completed'
  if (item.prerequisite_status === 'missing_prerequisites') return 'Blocked'
  if (item.kind === 'review') return 'Due review'
  if (!item.target_date) return 'Unscheduled'
  if (item.target_date < today) return 'Overdue'
  if (item.target_date === today) return 'Today'
  return 'Upcoming'
}

function fieldValue(field: CourseField | undefined): string {
  return field?.value ?? ''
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
    <fieldset className="mt-2 min-w-0">
      <legend className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Knowledge points</legend>
      <div className="mt-1 flex flex-col gap-1">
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
  )
}

function TopicEditor({
  topic,
  graph,
  onChange,
}: {
  topic: CourseTopic
  graph: { id: string; label: string; domain: string; prerequisites: string[] }[]
  onChange: (next: CourseTopic) => void
}) {
  const [query, setQuery] = useState('')
  const [searching, setSearching] = useState(false)
  const suggestions = useMemo(() => {
    const q = query.trim().toLowerCase()
    if (!q) return []
    return graph
      .filter((node) => node.label.toLowerCase().includes(q) || node.domain.toLowerCase().includes(q) || node.id.toLowerCase().includes(q))
      .slice(0, 12)
  }, [graph, query])

  // The mapper already ranks close canonical concepts. Make those suggestions
  // actionable instead of printing raw concept ids at the learner.
  const supportingNodes = useMemo(() => {
    const byId = new Map(graph.map((node) => [node.id, node]))
    return (topic.supporting ?? [])
      .map((id) => byId.get(id))
      .filter((node): node is { id: string; label: string; domain: string; prerequisites: string[] } => !!node)
      .slice(0, 4)
  }, [graph, topic.supporting])

  const selectConcept = (node: { id: string; label: string }) => {
    onChange({
      ...topic,
      concept_id: node.id,
      concept_label: node.label,
      confidence: 'medium',
      status: 'confirmed',
      student_confirmed: true,
      kp_ordinals: [],
    })
    setQuery('')
    setSearching(false)
  }

  return (
    <div className="border border-mathua-border bg-mathua-surface p-3 min-w-0">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <label className="min-w-0 flex-1">
          <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Topic</span>
          <input
            value={topic.name}
            onChange={(event) => onChange({ ...topic, name: event.target.value })}
            className="mt-1 min-h-[44px] w-full min-w-0 border border-mathua-border bg-mathua-bg px-3 text-sm text-mathua-primary focus:border-mathua-blue"
          />
        </label>
        <button
          type="button"
          onClick={() => onChange({ ...topic, status: topic.status === 'rejected' ? 'suggested' : 'rejected' })}
          className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-muted hover:border-mathua-red hover:text-mathua-red"
        >
          {topic.status === 'rejected' ? 'Restore' : 'Remove'}
        </button>
      </div>
      <div className="mt-2 flex flex-wrap items-center gap-2 font-mono text-[10px] text-mathua-muted">
        <span className="border border-mathua-border px-1.5 py-0.5 tracking-wide">
          {topic.status === 'rejected'
            ? 'Removed from course'
            : topic.concept_id
              ? topic.confidence === 'low' ? 'Check this mapping' : 'Placed'
              : 'Not placed'}
        </span>
        {topic.parent ? <span className="min-w-0 break-words">Under {topic.parent}</span> : null}
        {topic.source_location ? <span className="min-w-0 break-words">{topic.source_location}</span> : null}
        {topic.status === 'rejected' ? <span className="text-mathua-red">Excluded from the plan</span> : null}
      </div>
      {topic.rationale ? <p className="mt-1 text-xs text-mathua-muted break-words">{topic.rationale}</p> : null}
      {topic.concept_id ? (
        <div className="mt-2 flex flex-wrap items-center justify-between gap-2">
          <div className="min-w-0">
            <p className="text-sm text-mathua-primary break-words">{topic.concept_label || topic.concept_id}</p>
          </div>
          <div className="flex flex-wrap gap-2">
            {topic.status !== 'confirmed' && topic.status !== 'rejected' && topic.confidence === 'low' ? (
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
          <button
            type="button"
            onClick={() => setSearching(true)}
            className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-blue hover:border-mathua-blue"
          >
            Choose a concept
          </button>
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
      {topic.concept_id ? (
        <KpPicker
          conceptId={topic.concept_id}
          selected={topic.kp_ordinals ?? []}
          onChange={(kp_ordinals) => onChange({ ...topic, kp_ordinals })}
        />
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
          {suggestions.length > 0 ? (
            <ul className="mt-2 max-h-56 overflow-y-auto border border-mathua-border">
              {suggestions.map((node) => (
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

function PlanItemRow({ item }: { item: CoursePlan['items'][number] }) {
  const kind = item.kind === 'review' ? 'Review' : item.kind === 'practice' ? 'Practice' : 'Learn'
  const blocked = item.prerequisite_status === 'missing_prerequisites'
  return (
    <li className="border-b border-mathua-border py-2 last:border-b-0 min-w-0">
      <div className="flex flex-wrap items-baseline justify-between gap-2">
        <Link href={item.href} className="min-w-0 text-sm text-mathua-blue hover:underline break-words">
          {item.title}
        </Link>
        <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
          {kind}{item.minutes > 0 ? ` ${item.minutes} min` : ''}{(item.parts ?? 1) > 1 ? ` · part ${item.part ?? 1}/${item.parts}` : ''}
        </span>
      </div>
      <div className="mt-1 flex flex-wrap gap-2 font-mono text-[10px] text-mathua-muted">
        {item.target_date ? <span>{item.target_date}</span> : <span>Unscheduled{item.unscheduled_reason ? ` · ${item.unscheduled_reason.replaceAll('_', ' ')}` : ''}</span>}
        {blocked ? <span className="text-mathua-red">Blocked by prerequisites</span> : null}
        {item.completed_at ? <span className="text-mathua-green">Completed</span> : null}
      </div>
    </li>
  )
}

export default function CourseMapperPage() {
  const { loggedIn } = useAuthState()
  const { theme } = useTheme()
  const [entitlement, setEntitlement] = useState<Entitlement | null>(null)
  const [entLoading, setEntLoading] = useState(true)
  const [entError, setEntError] = useState('')
  const [upgrade, setUpgrade] = useState(false)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [documents, setDocuments] = useState<CourseDocument[]>([])
  const [maps, setMaps] = useState<Array<{ id: string; document_id: string; status: string; daily_minutes: number }>>([])
  const [selectedMapID, setSelectedMapID] = useState('')
  const [map, setMap] = useState<CourseMap | null>(null)
  const [draftTopics, setDraftTopics] = useState<CourseTopic[]>([])
  const [meta, setMeta] = useState<CourseMeta | null>(null)
  const [graph, setGraph] = useState<{ id: string; label: string; domain: string; prerequisites: string[] }[]>([])
  const [stage, setStage] = useState<Stage>('home')
  const [mergePlanProgress, setMergePlanProgress] = useState(true)
  const [lessonConceptId, setLessonConceptId] = useState('')
  const [tourOpen, setTourOpen] = useState(false)
  const [selectedTopic, setSelectedTopic] = useState<CourseTopic | null>(null)
  const [selectedGraphConceptId, setSelectedGraphConceptId] = useState<string | null>(null)
  const [showPrerequisites, setShowPrerequisites] = useState(true)
  const [progress, setProgress] = useState<Record<string, ConceptProgress>>({})
  const [saving, setSaving] = useState(false)
  const [saveError, setSaveError] = useState('')
  const [aiTopicID, setAiTopicID] = useState('')
  const [aiSuggestions, setAiSuggestions] = useState<CourseSuggestion[]>([])
  const [aiError, setAiError] = useState('')
  const [aiBusy, setAiBusy] = useState(false)
  const [file, setFile] = useState<File | null>(null)
  const [goalExamDate, setGoalExamDate] = useState('')
  const [goalMinutes, setGoalMinutes] = useState('30')
  const [uploading, setUploading] = useState(false)
  const [uploadError, setUploadError] = useState('')
  const [newTopic, setNewTopic] = useState('')
  const [dashboard, setDashboard] = useState<CourseDashboard | null>(null)
  const [plan, setPlan] = useState<CoursePlan | null>(null)
  const [planError, setPlanError] = useState('')
  const [diagBusy, setDiagBusy] = useState(false)
  const [diagError, setDiagError] = useState('')
  const [diagSession, setDiagSession] = useState('')
  const [diagQuestion, setDiagQuestion] = useState<(GoalDiagStartRes & { map_id?: string }) | null>(null)
  const [diagAnswer, setDiagAnswer] = useState('')
  const [diagProofOrder, setDiagProofOrder] = useState<string[]>([])
  const [diagStartedAt, setDiagStartedAt] = useState(0)
  const [diagProgress, setDiagProgress] = useState<GoalDiagStartRes['progress'] | null>(null)
  const [diagDone, setDiagDone] = useState(false)
  const [resumeSession, setResumeSession] = useState('')
  const [announcement, setAnnouncement] = useState('')
  const [limits, setLimits] = useState<{ max_bytes: number; max_pages: number }>({ max_bytes: 12 << 20, max_pages: 200 })
  const fileInput = useRef<HTMLInputElement | null>(null)
  const graphSection = useRef<HTMLDivElement | null>(null)
  const stageHeading = useRef<HTMLHeadingElement | null>(null)
  const firstStage = useRef(true)
  const planKey = useRef('')

  useEffect(() => {
    try {
      const saved = localStorage.getItem('mathua_course_mapper_map')
      if (saved) setSelectedMapID(saved)
    } catch {
      // ignore storage failures
    }
  }, [])

  useEffect(() => {
    try {
      const saved = localStorage.getItem('mathua_course_merge_plan_progress')
      if (saved !== null) setMergePlanProgress(saved !== '0')
    } catch {
      // ignore storage failures
    }
  }, [])

  useEffect(() => {
    if (!map) return
    try {
      if (localStorage.getItem('mathua_course_tour_done') !== '1') setTourOpen(true)
    } catch {
      setTourOpen(true)
    }
  }, [map])

  useEffect(() => {
    if (firstStage.current) {
      firstStage.current = false
      return
    }
    stageHeading.current?.focus()
  }, [stage])

  useEffect(() => {
    if (!loggedIn) {
      setEntLoading(false)
      return
    }
    let live = true
    setEntLoading(true)
    setEntError('')
    getEntitlements()
      .then((next) => {
        if (!live) return
        setEntitlement(next)
        if (!next.capabilities.includes('course_mapper')) {
          setUpgrade(true)
          setEntLoading(false)
          return
        }
        return listCourseMapper()
          .then((res) => {
            if (!live) return
            setDocuments(res.documents)
            setMaps(res.maps)
            if (res.limits) setLimits(res.limits)
            if (res.maps.length > 0) {
              setSelectedMapID((current) => current || res.maps[0].id)
            }
          })
          .catch((err) => {
            if (!live) return
            if (getErrorStatus(err) === 403) setUpgrade(true)
            else setError(getErrorMessage(err))
          })
          .finally(() => {
            if (live) setEntLoading(false)
          })
      })
      .catch((err) => {
        if (!live) return
        setEntError(getErrorMessage(err))
        setEntLoading(false)
      })
    return () => {
      live = false
    }
  }, [loggedIn])

  useEffect(() => {
    if (!loggedIn || upgrade || !selectedMapID) return
    let live = true
    setLoading(true)
    setError('')
    Promise.all([
      getCourseMap(selectedMapID),
      getCourseMapperDashboard(selectedMapID, todayISO()),
      getGraph(),
    ])
      .then(([nextMap, nextDashboard, nextGraph]) => {
        if (!live) return
        setMap(nextMap)
        setDraftTopics(nextMap.topics)
        setMeta(nextMap.meta)
        setDashboard(nextDashboard)
        setPlan(nextDashboard.plan ?? null)
        setGraph(nextGraph.nodes)
        setSelectedTopic(null)
        setSelectedGraphConceptId(null)
        setAiTopicID('')
        setAiSuggestions([])
        setAiError('')
        setShowPrerequisites(true)
        // A selected course opens as a workspace, not as a hidden list row.
        // An explicit later navigation (Syllabus, Check, Plan) is preserved.
        setStage((current) => (current === 'home' || current === 'overview' ? 'overview' : current))
        setSelectedMapID(nextMap.id)
        planKey.current = ''
        try {
          setResumeSession(localStorage.getItem(`mathua_course_mapper_diag_${nextMap.id}`) ?? '')
        } catch {
          setResumeSession('')
        }
        try {
          localStorage.setItem('mathua_course_mapper_map', nextMap.id)
        } catch {
          // ignore storage failures
        }
      })
      .catch((err) => {
        if (!live) return
        if (getErrorStatus(err) === 404) {
          setMap(null)
          setSelectedTopic(null)
          setStage('home')
        } else if (getErrorStatus(err) === 403) {
          setUpgrade(true)
        } else {
          setError(getErrorMessage(err))
        }
      })
      .finally(() => {
        if (live) setLoading(false)
      })
    return () => {
      live = false
    }
  }, [loggedIn, selectedMapID, upgrade])

  useEffect(() => {
    if (!loggedIn) return
    const studentID = getUserInfo()?.student_id
    if (!studentID) return
    let live = true
    getProgress(studentID)
      .then((next) => {
        if (live) setProgress(next)
      })
      .catch(() => {
        // Progress is an enhancement. The graph still works without it.
      })
    return () => {
      live = false
    }
  }, [loggedIn, selectedMapID])

  const canUse = entitlement?.capabilities.includes('course_mapper') ?? false
  const activePlan = dashboard?.plan ?? plan

  const refreshList = async () => {
    const res = await listCourseMapper()
    setDocuments(res.documents)
    setMaps(res.maps)
    if (res.limits) setLimits(res.limits)
    return res
  }

  const openLesson = (id: string) => {
    if (!id) return
    setLessonConceptId(id)
    setAnnouncement('Lesson opened in the course workspace.')
  }

  const dismissTour = () => {
    setTourOpen(false)
    try { localStorage.setItem('mathua_course_tour_done', '1') } catch { /* ignore */ }
  }

  const openMap = (id: string) => {
    setSelectedMapID(id)
    setSelectedTopic(null)
    setSelectedGraphConceptId(null)
    setAiTopicID('')
    setAiSuggestions([])
    setAiError('')
    setShowPrerequisites(true)
    setStage('overview')
    setAnnouncement('Opening course overview.')
    try {
      localStorage.setItem('mathua_course_mapper_map', id)
    } catch {
      // ignore storage failures
    }
  }

  const upload = async () => {
    if (!file) {
      setUploadError('Choose a PDF or DOCX file first.')
      return
    }
    setUploading(true)
    setUploadError('')
    setNotice('')
    try {
      const res = await uploadCourseDocument(file)
      let nextMap = res.map
      const minutes = Math.min(240, Math.max(15, Number(goalMinutes) || res.map.meta.daily_minutes || 30))
      if (goalExamDate || minutes !== res.map.meta.daily_minutes) {
        const nextMeta: CourseMeta = {
          ...res.map.meta,
          daily_minutes: minutes,
          exam_date: goalExamDate
            ? { value: goalExamDate, status: 'explicit', source: 'your goal' }
            : res.map.meta.exam_date,
        }
        try {
          nextMap = await updateCourseMap(res.map.id, {
            meta: nextMeta,
            daily_minutes: minutes,
            topics: res.map.topics,
          })
        } catch {
          setError('The course was extracted, but your goal could not be saved. You can set it in the syllabus.')
        }
      }
      setDocuments((current) => [res.document, ...current.filter((d) => d.id !== res.document.id)])
      setMaps((current) => [{ id: nextMap.id, document_id: nextMap.document_id, status: nextMap.status, daily_minutes: nextMap.meta.daily_minutes }, ...current.filter((m) => m.id !== nextMap.id)])
      setMap(nextMap)
      setDraftTopics(nextMap.topics)
      setMeta(nextMap.meta)
      setPlan(null)
      setDashboard(null)
      setSelectedMapID(nextMap.id)
      planKey.current = ''
      setSelectedTopic(null)
      setSelectedGraphConceptId(null)
      setAiTopicID('')
      setAiSuggestions([])
      setAiError('')
      setShowPrerequisites(true)
      setStage('overview')
      setNotice('The course outline was extracted. The graph shows what could be placed in the curriculum.')
      setAnnouncement('Course outline extracted. The course graph is ready.')
      setFile(null)
      if (fileInput.current) fileInput.current.value = ''
      try {
        localStorage.setItem('mathua_course_mapper_map', nextMap.id)
      } catch {
        // ignore
      }
    } catch (err) {
      setUploadError(getErrorMessage(err))
      try {
        await refreshList()
      } catch {
        // the original error is the useful one
      }
    } finally {
      setUploading(false)
    }
  }

  const saveMap = async (): Promise<CourseMap | null> => {
    if (!map || !meta) return null
    setSaving(true)
    setSaveError('')
    try {
      const saved = await updateCourseMap(map.id, {
        meta,
        daily_minutes: meta.daily_minutes,
        topics: draftTopics,
      })
      setMap(saved)
      setDraftTopics(saved.topics)
      setMeta(saved.meta)
      setPlan(null)
      setDashboard(null)
      setNotice('The map was saved. Nothing has been added to your mastery or XP.')
      setAnnouncement('Course map saved.')
      return saved
    } catch (err) {
      setSaveError(getErrorMessage(err))
      return null
    } finally {
      setSaving(false)
    }
  }

  // A not-placed line can be put on the course without opening the whole
  // syllabus drawer. This is an explicit choice by the learner, so it is the
  // one place where a suggestion becomes confirmed without another click.
  const placeNotPlacedTopic = async (topic: CourseTopic, concept: { id: string; label: string }) => {
    if (!map || !meta || saving) return
    const before = draftTopics
    const nextTopics = draftTopics.map((entry) => (entry.id === topic.id
      ? {
          ...entry,
          concept_id: concept.id,
          concept_label: concept.label,
          confidence: 'medium' as const,
          status: 'confirmed' as const,
          student_confirmed: true,
          kp_ordinals: [],
        }
      : entry))
    setDraftTopics(nextTopics)
    setSaving(true)
    setError('')
    try {
      const saved = await updateCourseMap(map.id, { meta, daily_minutes: meta.daily_minutes, topics: nextTopics })
      setMap(saved)
      setDraftTopics(saved.topics)
      setMeta(saved.meta)
      setSelectedTopic(null)
      setSelectedGraphConceptId(concept.id)
      setAiTopicID('')
      setAiSuggestions([])
      setAiError('')
      setNotice(`“${topic.name}” is now placed as ${concept.label}.`)
      setAnnouncement(`Not placed line ${topic.name} is now placed as ${concept.label}.`)
    } catch (err) {
      setDraftTopics(before)
      setError(getErrorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  // AI is a suggestion layer, never the mapper. The server shortlists
  // canonical candidates first; this call only asks which of those candidates
  // best matches the line. The learner still chooses.
  const askAIForMatch = async (topic: CourseTopic) => {
    if (!map || aiBusy) return
    setAiTopicID(topic.id)
    setAiSuggestions([])
    setAiError('')
    setAiBusy(true)
    try {
      const res = await suggestCourseTopic(map.id, topic.id)
      if (res.suggestions.length > 0) {
        setAiSuggestions(res.suggestions)
        setAnnouncement(`AI suggested ${res.suggestions.length} concepts for ${topic.name}.`)
        return
      }
      const messages: Record<string, string> = {
        disabled: 'AI suggestions are unavailable right now. Use a closest concept or fix the line.',
        no_candidates: 'There were no close concepts to ask about. Fix the line or leave it out.',
        failed: 'The AI suggestion could not be loaded. The closest concepts still work.',
        no_match: 'The AI did not find a better match. Use a closest concept or fix the line.',
        already_placed: 'This line is already placed.',
      }
      setAiError(messages[res.reason ?? 'no_match'] ?? messages.no_match)
    } catch (err) {
      setAiError(getErrorMessage(err))
    } finally {
      setAiBusy(false)
    }
  }

  const confirm = async () => {
    const saved = await saveMap()
    if (!saved) return
    setSaving(true)
    setSaveError('')
    try {
      const confirmed = await confirmCourseMap(saved.id)
      setMap(confirmed)
      setDraftTopics(confirmed.topics)
      setMeta(confirmed.meta)
      setPlan(null)
      setDashboard(null)
      setStage('overview')
      setNotice('The map is confirmed. The course graph is ready; the diagnostic will check what you already know without awarding XP or mastery.')
      setAnnouncement('Course map confirmed. The course overview is ready.')
    } catch (err) {
      setSaveError(getErrorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  const startDiagnostic = async () => {
    if (!map) return
    setDiagBusy(true)
    setDiagError('')
    setDiagDone(false)
    try {
      const res = await startCourseMapperDiagnostic(map.id)
      if (res.done) {
        setDiagDone(true)
        setDiagSession(res.session_id)
        setDiagProgress(res.progress ?? null)
        setAnnouncement('No diagnostic question was needed. You can build the plan.')
        return
      }
      setDiagSession(res.session_id)
      if (map) {
        try {
          localStorage.setItem(`mathua_course_mapper_diag_${map.id}`, res.session_id)
        } catch {
          // ignore storage failures
        }
      }
      setDiagQuestion(res)
      setDiagProgress(res.progress ?? null)
      setDiagAnswer('')
      setDiagProofOrder(proofInitialOrder(res.proof))
      setDiagStartedAt(Date.now())
      setAnnouncement('Diagnostic started. Answer at your own pace.')
    } catch (err) {
      setDiagError(getErrorMessage(err))
    } finally {
      setDiagBusy(false)
    }
  }

  const finishPlan = async (sessionID?: string, freshKey = false) => {
    if (!map) return
    setDiagBusy(true)
    setPlanError('')
    try {
      const intentional = freshKey || (!!sessionID && !!plan)
      if (intentional || !planKey.current) planKey.current = newPlanKey()
      const built = await buildCourseMapperPlan(map.id, {
        daily_minutes: meta?.daily_minutes ?? 30,
        exam_date: dateInputValue(fieldValue(meta?.exam_date)),
        session_id: sessionID,
        reason: sessionID ? 'diagnostic' : freshKey || plan ? 'replan' : 'initial',
        idempotency_key: planKey.current,
        today: todayISO(),
      })
      setPlan(built)
      if (map) {
        try {
          localStorage.removeItem(`mathua_course_mapper_diag_${map.id}`)
        } catch {
          // ignore
        }
      }
      setResumeSession('')
      setStage('plan')
      setNotice('The plan uses your confirmed map, the prerequisite graph and the evidence you already have.')
      setAnnouncement('Study plan built.')
      const dash = await getCourseMapperDashboard(map.id, todayISO())
      setDashboard(dash)
    } catch (err) {
      setPlanError(getErrorMessage(err))
    } finally {
      setDiagBusy(false)
    }
  }

  const resumeDiagnostic = async () => {
    if (!resumeSession) return
    setDiagBusy(true)
    setDiagError('')
    try {
      const res = await resumeGoalDiagnostic(resumeSession)
      setDiagSession(res.session_id)
      if (res.done) {
        setDiagDone(true)
        setDiagProgress(res.progress ?? null)
        setDiagQuestion(null)
        return
      }
      setDiagQuestion({
        session_id: res.session_id,
        map_id: map?.id,
        concept_id: res.concept_id,
        concept_name: res.concept_name,
        question: res.question,
        grading_type: res.grading_type,
        proof: res.proof,
        answer_hint: res.answer_hint,
        answer_input_mode: res.answer_input_mode,
        progress: res.progress,
      })
      setDiagProgress(res.progress ?? null)
      setDiagAnswer('')
      setDiagProofOrder(proofInitialOrder(res.proof))
      setDiagStartedAt(Date.now())
      setAnnouncement('Diagnostic resumed.')
    } catch (err) {
      setDiagError(getErrorMessage(err))
    } finally {
      setDiagBusy(false)
    }
  }

  const submitDiagnostic = async () => {
    if (!diagQuestion?.concept_id || !diagSession) return
    const answer = diagQuestion.proof
      ? proofAnswerForOrder(diagQuestion.proof, diagProofOrder)
      : diagAnswer.trim()
    if (!answer) {
      setDiagError('Choose an answer before checking it.')
      return
    }
    setDiagBusy(true)
    setDiagError('')
    try {
      const elapsed = Math.max(0.5, (Date.now() - diagStartedAt) / 1000)
      const res: GoalDiagAnswerRes = await submitGoalAnswer(diagSession, diagQuestion.concept_id, answer, elapsed)
      if (res.done) {
        setDiagDone(true)
        setDiagProgress(res.progress ?? null)
        setDiagQuestion(null)
        setAnnouncement('Diagnostic complete. Building the plan.')
        await finishPlan(diagSession)
        return
      }
      setDiagQuestion({
        session_id: diagSession,
        map_id: map?.id,
        concept_id: res.concept_id,
        concept_name: res.concept_name,
        question: res.question,
        grading_type: res.grading_type,
        proof: res.proof,
        answer_hint: res.answer_hint,
        answer_input_mode: res.answer_input_mode,
        progress: res.progress,
      })
      setDiagProgress(res.progress ?? null)
      setDiagAnswer('')
      setDiagProofOrder(proofInitialOrder(res.proof))
      setDiagStartedAt(Date.now())
      setAnnouncement('Next diagnostic question.')
    } catch (err) {
      setDiagError(getErrorMessage(err))
    } finally {
      setDiagBusy(false)
    }
  }

  const deleteCurrentDocument = async () => {
    if (!map) return
    const ok = window.confirm('Delete this course document, its map and its plan? This cannot be undone.')
    if (!ok) return
    setSaving(true)
    setSaveError('')
    try {
      await deleteCourseDocument(map.document_id)
      setMap(null)
      setDraftTopics([])
      setMeta(null)
      setPlan(null)
      setDashboard(null)
      setSelectedTopic(null)
      setAiTopicID('')
      setAiSuggestions([])
      setAiError('')
      setSelectedMapID('')
      planKey.current = ''
      setStage('home')
      setNotice('The course document and its derived records were deleted.')
      setAnnouncement('Course document deleted.')
      try {
        localStorage.removeItem('mathua_course_mapper_map')
      } catch {
        // ignore
      }
      await refreshList()
    } catch (err) {
      setSaveError(getErrorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  const retryFailed = async (id: string) => {
    setSaving(true)
    setUploadError('')
    try {
      const res = await retryCourseDocument(id)
      setDocuments((current) => current.map((d) => d.id === id ? res.document : d))
      setMap(res.map)
      setDraftTopics(res.map.topics)
      setMeta(res.map.meta)
      setPlan(null)
      setDashboard(null)
      setSelectedMapID(res.map.id)
      setSelectedTopic(null)
      setAiTopicID('')
      setAiSuggestions([])
      setAiError('')
      setStage('overview')
      setNotice('The document was extracted on retry. The course graph is ready.')
      setAnnouncement('Document extracted. The course graph is ready.')
      try {
        localStorage.setItem('mathua_course_mapper_map', res.map.id)
      } catch {
        // ignore
      }
    } catch (err) {
      setUploadError(getErrorMessage(err))
    } finally {
      setSaving(false)
    }
  }

  const deleteFailed = async (id: string) => {
    if (!window.confirm('Delete this failed upload?')) return
    setSaving(true)
    try {
      await deleteCourseDocument(id)
      setDocuments((current) => current.filter((d) => d.id !== id))
      setNotice('The failed upload was deleted.')
    } catch (err) {
      setUploadError(getErrorMessage(err))
    } finally {
      setSaving(false)
    }
  }



  const currentDocument = documents.find((doc) => doc.id === map?.document_id)
  const courseTitle = fieldValue(meta?.title) || currentDocument?.filename || 'Your course'
  const courseCode = fieldValue(meta?.course_code)
  const institution = fieldValue(meta?.institution)
  const examDate = fieldValue(meta?.exam_date) || plan?.exam_date || ''
  const dailyMinutes = meta?.daily_minutes || plan?.daily_minutes || 30
  const mappedTopics = draftTopics.filter((topic) => topic.concept_id && topic.status !== 'rejected')
  const courseConceptIDs = useMemo(
    () => [...new Set(mappedTopics.flatMap((topic) => (topic.concept_id ? [topic.concept_id] : [])))],
    [mappedTopics],
  )
  // The course graph shows the syllabus concepts first. Prerequisites are
  // context, not homework, so they stay behind a toggle instead of turning a
  // short syllabus into dozens of extra nodes.
  const courseGraphWithPrereqs = useMemo(() => {
    const byId = new Map(graph.map((concept) => [concept.id, concept]))
    const keep = new Set<string>()
    const visit = (id: string) => {
      if (keep.has(id)) return
      const concept = byId.get(id)
      if (!concept) return
      keep.add(id)
      for (const prerequisite of concept.prerequisites) visit(prerequisite)
    }
    for (const id of courseConceptIDs) visit(id)
    return graph.filter((concept) => keep.has(concept.id))
  }, [graph, courseConceptIDs])
  const coursePrerequisiteIDs = useMemo(
    () => courseGraphWithPrereqs.filter((concept) => !courseConceptIDs.includes(concept.id)).map((concept) => concept.id),
    [courseGraphWithPrereqs, courseConceptIDs],
  )
  const courseGraphConcepts = useMemo(
    () => (showPrerequisites ? courseGraphWithPrereqs : graph.filter((concept) => courseConceptIDs.includes(concept.id))),
    [graph, courseConceptIDs, courseGraphWithPrereqs, showPrerequisites],
  )
  const courseConceptStatuses = useMemo(() => {
    const statuses: Record<string, GraphStatus> = {}
    for (const concept of courseGraphWithPrereqs) {
      statuses[concept.id] = masteryState(progress[concept.id])
    }
    return statuses
  }, [courseGraphWithPrereqs, progress])
  // The graph is a study workspace, not a mapping report. The current node is
  // the first course concept the learner has not learned yet. If they click a
  // different node, that selection wins until they clear it.
  const currentTopic = mappedTopics.find((topic) => topic.concept_id && !countsAsMastered(progress[topic.concept_id])) ?? mappedTopics[0] ?? null
  const activeConceptId = selectedGraphConceptId ?? selectedTopic?.concept_id ?? currentTopic?.concept_id ?? null
  const activeTopic = mappedTopics.find((topic) => topic.concept_id === activeConceptId) ?? null
  const activeConcept = courseGraphWithPrereqs.find((concept) => concept.id === activeConceptId) ?? null
  const activeLabel = activeConcept?.label || activeTopic?.concept_label || activeTopic?.name || 'Choose a concept'
  const lessonConcept = courseGraphWithPrereqs.find((concept) => concept.id === lessonConceptId) ?? null
  const lessonTitle = lessonConcept?.label || lessonConceptId
  const activeState = masteryState(activeConceptId ? progress[activeConceptId] : undefined)
  const activeCta = activeState === 'mastered' || activeState === 'decaying'
    ? 'Review concept'
    : activeState === 'learning' || activeState === 'practicing'
      ? 'Continue lesson'
      : 'Start lesson'
  const panelTopic = selectedTopic ?? activeTopic
  const panelConceptId = panelTopic?.concept_id || activeConceptId
  const activeStateLabel = activeState === 'mastered'
    ? 'Mastered'
    : activeState === 'decaying'
      ? 'Due for review'
      : activeState === 'learning' || activeState === 'practicing'
        ? 'In progress'
        : 'Not started'
  const unmatchedTopics = draftTopics.filter((topic) => !topic.concept_id && topic.status !== 'rejected')
  const activeTopics = draftTopics.filter((topic) => topic.status !== 'rejected')
  const notPlacedSuggestions = (topic: CourseTopic) => {
    const byId = new Map(graph.map((node) => [node.id, node]))
    return (topic.supporting ?? [])
      .map((id) => byId.get(id))
      .filter((node): node is { id: string; label: string; domain: string; prerequisites: string[] } => !!node)
      .slice(0, 3)
  }
  // The fork's Study queue puts due reviews before new plan work. This course
  // page has one course, but the order is the same: review, then the next
  // scheduled topic, then the current node as the fallback.
  const duePlanItem = plan?.items.find((item) => !item.completed_at && item.kind === 'review') ?? null
  const nextPlanItem = plan?.items.find((item) => !item.completed_at && item.kind !== 'review') ?? null
  const studyNext = duePlanItem
    ? { kind: 'review' as const, title: duePlanItem.title, detail: `Due review · ${duePlanItem.minutes} min`, action: 'Review', conceptId: duePlanItem.concept_id }
    : nextPlanItem
      ? { kind: 'plan' as const, title: nextPlanItem.title, detail: `Next in plan${nextPlanItem.target_date ? ` · ${nextPlanItem.target_date}` : ' · unscheduled'}${nextPlanItem.part ? ` · part ${nextPlanItem.part}/${nextPlanItem.parts ?? nextPlanItem.part}` : ''}`, action: 'Start', conceptId: nextPlanItem.concept_id }
      : activeConceptId
        ? { kind: 'concept' as const, title: activeLabel, detail: activeStateLabel, action: activeCta === 'Start lesson' ? 'Start' : activeCta, conceptId: activeConceptId }
        : null
  const courseUnits = useMemo(() => {
    const groups = new Map<string, CourseTopic[]>()
    for (const topic of activeTopics) {
      if (!topic.concept_id) continue
      const key = topic.parent?.trim() || 'Course topics'
      const list = groups.get(key) ?? []
      list.push(topic)
      groups.set(key, list)
    }
    return [...groups.entries()].map(([name, topics]) => {
      const ids = [...new Set(topics.map((topic) => topic.concept_id as string))]
      const learned = ids.filter((id) => countsAsMastered(progress[id])).length
      const nextTopic = topics.find((topic) => topic.concept_id && !countsAsMastered(progress[topic.concept_id])) ?? topics[0]
      return { name, topics, total: ids.length, learned, nextTopic, percent: ids.length ? Math.round((learned / ids.length) * 100) : 0 }
    })
  }, [activeTopics, progress])
  const learnedCount = courseConceptIDs.filter((id) => countsAsMastered(progress[id])).length
  const inProgressCount = courseConceptIDs.filter((id) => {
    const state = masteryState(progress[id])
    return state === 'learning' || state === 'practicing'
  }).length
  const dueReviewCount = courseConceptIDs.filter((id) => masteryState(progress[id]) === 'decaying').length
  const courseProgress = courseConceptIDs.length > 0 ? Math.round((learnedCount / courseConceptIDs.length) * 100) : 0
  const beginDiagnostic = async () => {
    if (!map || diagBusy) return
    setDiagBusy(true)
    setDiagError('')
    try {
      if (map.status !== 'confirmed') {
        // Starting the check places the confident mappings. The server keeps
        // every low-confidence topic suggested, so it cannot be silently
        // confirmed or counted in the diagnostic.
        const confirmed = await confirmCourseMap(map.id)
        setMap(confirmed)
        setDraftTopics(confirmed.topics)
        setMeta(confirmed.meta)
      }
      setStage('diagnostic')
      await startDiagnostic()
    } catch (err) {
      setDiagError(getErrorMessage(err))
    } finally {
      setDiagBusy(false)
    }
  }

  const selectGraphConcept = (id: string | null) => {
    setSelectedGraphConceptId(id)
    setSelectedTopic(id ? mappedTopics.find((topic) => topic.concept_id === id) ?? null : null)
  }

  const pickOnGraph = () => {
    setAnnouncement('Select a concept in the graph to open its lesson.')
    graphSection.current?.scrollIntoView({ behavior: 'smooth', block: 'start' })
    graphSection.current?.focus({ preventScroll: true })
  }

  const togglePrerequisites = () => {
    const next = !showPrerequisites
    setShowPrerequisites(next)
    if (!next && selectedGraphConceptId && !courseConceptIDs.includes(selectedGraphConceptId)) {
      setSelectedGraphConceptId(null)
      setSelectedTopic(null)
    }
    setAnnouncement(next ? 'Prerequisite concepts are shown.' : 'Showing course concepts only.')
  }

  if (!loggedIn) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 overflow-x-hidden min-w-0">
          <section className="pt-8 min-w-0 overflow-hidden">
            <SectionHeader label="Mathua Plus" title="Course Mapper" />
            <div className="mt-6 max-w-2xl border border-mathua-border bg-mathua-surface p-4">
              <p className="text-sm text-mathua-primary">Sign in to map a course outline.</p>
              <p className="mt-1 text-sm text-mathua-muted">Course Mapper is a private workspace for your own syllabus. It never publishes the document or adds it to the shared curriculum.</p>
              <Link href="/login" className="mt-4 inline-flex min-h-[44px] items-center border border-mathua-blue px-4 font-mono text-xs text-mathua-blue">
                Sign in
              </Link>
            </div>
          </section>
        </div>
        <Footer />
      </AppShell>
    )
  }

  if (entLoading) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 overflow-x-hidden min-w-0">
          <section className="pt-8 min-w-0 overflow-hidden">
            <SectionHeader label="Mathua Plus" title="Course Mapper" />
            <div className="mt-6">
              <Loading label="Checking your plan and course documents" />
            </div>
          </section>
        </div>
        <Footer />
      </AppShell>
    )
  }

  if (entError) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 overflow-x-hidden min-w-0">
          <section className="pt-8 min-w-0 overflow-hidden">
            <SectionHeader label="Mathua Plus" title="Course Mapper" />
            <div className="mt-6 max-w-2xl border border-mathua-red-faint bg-mathua-surface p-4" role="alert">
              <p className="text-sm text-mathua-primary">Could not check your plan.</p>
              <p className="mt-1 font-mono text-xs text-mathua-muted">{entError}</p>
              <button type="button" onClick={() => window.location.reload()} className="mt-3 min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-primary">
                Try again
              </button>
            </div>
          </section>
        </div>
        <Footer />
      </AppShell>
    )
  }

  if (upgrade || !canUse) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 overflow-x-hidden min-w-0">
          <section className="pt-8 min-w-0 overflow-hidden">
            <SectionHeader label="Mathua Plus" title="Course Mapper" />
            <div className="mt-6 max-w-2xl border border-mathua-border bg-mathua-surface p-4">
              <p className="text-sm text-mathua-primary">Course Mapper is a Mathua Plus capability.</p>
              <p className="mt-2 text-sm text-mathua-muted">
                Your account keeps the complete free learning loop: lessons, practice, mastery, review, quizzes, diagnostics and history. Course Mapper adds private syllabus upload, concept mapping and a deadline-aware course plan.
              </p>
              <p className="mt-2 text-sm text-mathua-muted">
                Approved contributors receive every Plus capability without a subscription. Billing is not open in this build, so this page cannot sell a plan or take a payment.
              </p>
              <div className="mt-4 flex flex-wrap gap-3">
                <Link href="/upgrade" className="inline-flex min-h-[44px] items-center border border-mathua-blue px-4 font-mono text-xs text-mathua-blue">
                  About Mathua Plus
                </Link>
                <Link href="/learn" className="inline-flex min-h-[44px] items-center border border-mathua-border px-4 font-mono text-xs text-mathua-primary">
                  Continue learning
                </Link>
                <Link href="/profile" className="inline-flex min-h-[44px] items-center border border-mathua-border px-4 font-mono text-xs text-mathua-primary">
                  Profile
                </Link>
              </div>
            </div>
          </section>
        </div>
        <Footer />
      </AppShell>
    )
  }

  return (
    <AppShell>
      <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 overflow-x-hidden min-w-0">
        <section className="pt-8 min-w-0 overflow-hidden">
          <SectionHeader label="Course workspace" title={stage === 'home' ? 'Your courses' : 'Course workspace'} />
          <p className="mt-3 max-w-3xl text-sm text-mathua-muted">
            Upload your own course outline. Open its knowledge graph and start the next lesson; take a short diagnostic if you want a starting point. The original file stays private; the shared curriculum is never changed.
          </p>
          {map && tourOpen && stage === 'overview' ? (
            <div className="mt-4 border border-mathua-blue bg-mathua-surface p-4">
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="min-w-0">
                  <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">First time here</p>
                  <p className="mt-1 text-sm text-mathua-primary">Four things are enough to start.</p>
                </div>
                <button type="button" onClick={dismissTour} className="min-h-[44px] shrink-0 border border-mathua-border px-3 font-mono text-xs text-mathua-primary">Got it</button>
              </div>
              <ol className="mt-3 grid gap-2 text-sm text-mathua-muted sm:grid-cols-2">
                <li><span className="text-mathua-primary">1.</span> The Now card picks one concept.</li>
                <li><span className="text-mathua-primary">2.</span> Start lesson opens it here.</li>
                <li><span className="text-mathua-primary">3.</span> Click any node to choose another.</li>
                <li><span className="text-mathua-primary">4.</span> Find my level is optional.</li>
              </ol>
              <Link href="/course-mapper/help" className="mt-3 inline-flex min-h-[44px] items-center font-mono text-[10px] text-mathua-blue underline underline-offset-2">Open the full guide</Link>
            </div>
          ) : null}
          <p className="sr-only" role="status" aria-live="polite">{announcement}</p>
          {notice ? <p className="mt-3 border border-mathua-green-faint bg-mathua-surface px-3 py-2 text-sm text-mathua-primary" role="status">{notice}</p> : null}
          {error ? <p className="mt-3 border border-mathua-red-faint bg-mathua-surface px-3 py-2 text-sm text-mathua-red" role="alert">{error}</p> : null}
          {upgrade ? null : null}

          <div className="mt-6 flex flex-wrap gap-2" aria-label="Course sections">
            <button type="button" onClick={() => setStage('home')} className={`min-h-[44px] border px-3 font-mono text-xs ${stage === 'home' ? 'border-mathua-blue text-mathua-blue' : 'border-mathua-border text-mathua-muted'}`} aria-current={stage === 'home' ? 'page' : undefined}>Courses</button>
            {map ? <button type="button" onClick={() => setStage('overview')} className={`min-h-[44px] border px-3 font-mono text-xs ${stage === 'overview' ? 'border-mathua-blue text-mathua-blue' : 'border-mathua-border text-mathua-muted'}`} aria-current={stage === 'overview' ? 'page' : undefined}>Course</button> : null}
            {plan ? <button type="button" onClick={() => setStage('plan')} className={`min-h-[44px] border px-3 font-mono text-xs ${stage === 'plan' ? 'border-mathua-blue text-mathua-blue' : 'border-mathua-border text-mathua-muted'}`} aria-current={stage === 'plan' ? 'page' : undefined}>{mergePlanProgress ? 'Plan & progress' : 'Plan'}</button> : null}
            {plan && !mergePlanProgress ? <button type="button" onClick={() => setStage('dashboard')} className={`min-h-[44px] border px-3 font-mono text-xs ${stage === 'dashboard' ? 'border-mathua-blue text-mathua-blue' : 'border-mathua-border text-mathua-muted'}`} aria-current={stage === 'dashboard' ? 'page' : undefined}>Progress</button> : null}
            <Link href="/course-mapper/help" className="inline-flex min-h-[44px] items-center border border-mathua-border px-3 font-mono text-xs text-mathua-muted hover:text-mathua-blue">Help</Link>
          </div>
          <h2 ref={stageHeading} tabIndex={-1} className="mt-4 font-mono text-xs uppercase tracking-wide text-mathua-blue outline-none">{STAGE_LABEL[stage]}</h2>

          {loading ? <div className="mt-6"><Loading label="Loading your course" /></div> : null}

          {stage === 'home' && !loading ? (
            <div className="mt-6 grid gap-6 lg:grid-cols-[1.1fr_0.9fr] min-w-0">
              <div className="min-w-0 border border-mathua-border bg-mathua-surface p-4">
                <h2 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">Your courses</h2>
                {maps.length === 0 ? (
                  <p className="mt-3 text-sm text-mathua-muted">No course outline is mapped yet. Upload one to start.</p>
                ) : (
                  <ul className="mt-3 divide-y divide-mathua-border">
                    {maps.map((entry) => {
                      const doc = documents.find((d) => d.id === entry.document_id)
                      return (
                        <li key={entry.id} className="py-3">
                          <button
                            type="button"
                            onClick={() => openMap(entry.id)}
                            className="flex min-h-[44px] w-full flex-col items-start text-left"
                          >
                            <span className="text-sm text-mathua-primary break-words">{doc?.filename ?? entry.document_id}</span>
                            <span className="mt-1 font-mono text-[10px] uppercase tracking-wide text-mathua-muted">{entry.status} · {entry.daily_minutes} min per day</span>
                          </button>
                          {doc?.status === 'failed' ? <p className="mt-1 font-mono text-[10px] text-mathua-red break-words">{doc.error}</p> : null}
                        </li>
                      )
                    })}
                  </ul>
                )}
              </div>
              <div className="min-w-0 border border-mathua-border bg-mathua-surface p-4">
                <h2 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">Failed uploads</h2>
                {documents.filter((d) => d.status === 'failed').length === 0 ? (
                  <p className="mt-3 text-sm text-mathua-muted">No failed uploads.</p>
                ) : (
                  <ul className="mt-3 divide-y divide-mathua-border">
                    {documents.filter((d) => d.status === 'failed').map((doc) => (
                      <li key={doc.id} className="py-3">
                        <p className="text-sm text-mathua-primary break-words">{doc.filename}</p>
                        <p className="mt-1 font-mono text-[10px] text-mathua-red break-words">{doc.error}</p>
                        <div className="mt-2 flex flex-wrap gap-2">
                          <button type="button" onClick={() => retryFailed(doc.id)} disabled={saving} className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-blue disabled:opacity-50">Retry</button>
                          <button type="button" onClick={() => deleteFailed(doc.id)} disabled={saving} className="min-h-[44px] border border-mathua-red-faint px-3 font-mono text-xs text-mathua-red disabled:opacity-50">Delete</button>
                        </div>
                      </li>
                    ))}
                  </ul>
                )}
              </div>
              <div className="min-w-0 border border-mathua-border bg-mathua-surface p-4">
                <h2 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">Add a course outline</h2>
                <p className="mt-2 text-sm text-mathua-muted">PDF or DOCX. The server checks the bytes, not the filename. Encrypted and macro-enabled files are refused.</p>
                <label className="mt-3 block">
                  <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Course document</span>
                  <input
                    ref={fileInput}
                    type="file"
                    accept="application/pdf,application/vnd.openxmlformats-officedocument.wordprocessingml.document,.pdf,.docx"
                    onChange={(event) => setFile(event.target.files?.[0] ?? null)}
                    className="mt-1 block min-h-[44px] w-full min-w-0 border border-mathua-border bg-mathua-bg px-3 py-2 text-sm text-mathua-primary file:mr-3 file:border-0 file:bg-transparent file:font-mono file:text-xs file:text-mathua-blue"
                  />
                </label>
                {file ? <p className="mt-2 font-mono text-[10px] text-mathua-muted break-all">{file.name} · {Math.ceil(file.size / 1024)} KB</p> : null}
                <div className="mt-3 grid gap-3 sm:grid-cols-2">
                  <label className="block">
                    <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Exam date (optional)</span>
                    <input
                      type="date"
                      value={goalExamDate}
                      onChange={(event) => setGoalExamDate(event.target.value)}
                      className="mt-1 block min-h-[44px] w-full min-w-0 border border-mathua-border bg-mathua-bg px-3 py-2 text-sm text-mathua-primary"
                    />
                  </label>
                  <label className="block">
                    <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Minutes per day</span>
                    <input
                      type="number"
                      min={15}
                      max={240}
                      value={goalMinutes}
                      onChange={(event) => setGoalMinutes(event.target.value)}
                      className="mt-1 block min-h-[44px] w-full min-w-0 border border-mathua-border bg-mathua-bg px-3 py-2 text-sm text-mathua-primary"
                    />
                  </label>
                </div>
                <p className="mt-2 font-mono text-[10px] text-mathua-muted">Optional. You can change both later.</p>
                {uploadError ? <p className="mt-2 text-sm text-mathua-red" role="alert">{uploadError}</p> : null}
                <button
                  type="button"
                  onClick={upload}
                  disabled={uploading}
                  className="mt-3 inline-flex min-h-[44px] items-center border border-mathua-blue px-4 font-mono text-xs text-mathua-blue disabled:opacity-50"
                >
                  {uploading ? 'Extracting...' : 'Upload and extract'}
                </button>
                {uploading ? <p className="mt-2 font-mono text-[10px] text-mathua-muted" role="status">Reading the document and extracting its structure. Keep this page open.</p> : null}
                <p className="mt-4 font-mono text-[10px] text-mathua-muted">Limits: {courseMapperLimitText(limits)}. The file is stored privately for your account and can be deleted.</p>
              </div>
            </div>
          ) : null}

          {stage === 'overview' && map && meta ? (
            <div className="mt-6 min-w-0">
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="min-w-0">
                  <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">{courseCode || 'Course'}</p>
                  <h2 className="mt-1 text-xl text-mathua-primary break-words">{courseTitle}</h2>
                  <p className="mt-1 text-sm text-mathua-muted break-words">
                    {[institution, currentDocument?.filename, currentDocument?.page_count ? `${currentDocument.page_count} pages` : ''].filter(Boolean).join(' · ')}
                  </p>
                </div>
                <div className="flex flex-wrap items-center gap-2">
                  <span className="border border-mathua-border px-2 py-1 font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Private</span>
                  <button type="button" onClick={() => setStage('review')} className="min-h-[36px] border border-mathua-border px-2 font-mono text-[10px] uppercase tracking-wide text-mathua-muted hover:border-mathua-blue hover:text-mathua-blue">Fix syllabus</button>
                </div>
              </div>

              {studyNext ? (
                <div className="mt-4 flex flex-col gap-3 border border-mathua-border bg-mathua-surface p-4 sm:flex-row sm:items-center sm:justify-between">
                  <div className="min-w-0">
                    <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Study next</p>
                    <p className="mt-1 text-base text-mathua-primary break-words">{studyNext.title}</p>
                    <p className="mt-1 text-sm text-mathua-muted break-words">{studyNext.detail}</p>
                  </div>
                  {studyNext.kind === 'review' ? (
                    <Link href="/review" className="min-h-[44px] shrink-0 border border-mathua-blue px-4 font-mono text-xs text-mathua-blue inline-flex items-center">Review</Link>
                  ) : (
                    <button type="button" onClick={() => openLesson(studyNext.conceptId)} className="min-h-[44px] shrink-0 border border-mathua-blue px-4 font-mono text-xs text-mathua-blue">{studyNext.action}</button>
                  )}
                </div>
              ) : null}

              <div className="mt-4 flex flex-col gap-3 border border-mathua-blue bg-mathua-surface p-4 sm:flex-row sm:items-center sm:justify-between">
                <div className="min-w-0">
                  <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Now</p>
                  <p className="mt-1 text-lg text-mathua-primary break-words">{activeLabel}</p>
                  <p className="mt-1 text-sm text-mathua-muted break-words">
                    {activeStateLabel}
                    {activeTopic?.source_location ? ` · ${activeTopic.source_location}` : ''}
                    {activeTopic?.parent ? ` · under ${activeTopic.parent}` : ''}
                  </p>
                  {activeTopic?.status === 'suggested' && activeTopic.confidence === 'low' ? (
                    <p className="mt-1 text-xs text-mathua-muted break-words">This mapping needs a quick check. You can still start the lesson.</p>
                  ) : null}
                </div>
                <div className="flex shrink-0 flex-col gap-2 sm:flex-row">
                  {activeConceptId ? (
                    <button type="button" onClick={() => openLesson(activeConceptId)} className="min-h-[44px] border border-mathua-blue px-4 font-mono text-xs text-mathua-blue">
                      {activeCta}
                    </button>
                  ) : (
                    <button type="button" onClick={pickOnGraph} className="min-h-[44px] border border-mathua-blue px-4 font-mono text-xs text-mathua-blue">
                      Pick a node
                    </button>
                  )}
                  <button type="button" onClick={pickOnGraph} className="min-h-[44px] border border-mathua-border px-4 font-mono text-xs text-mathua-primary">
                    Choose another node
                  </button>
                </div>
              </div>
              <div className="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1">
                <button type="button" onClick={beginDiagnostic} disabled={diagBusy} className="min-h-[44px] font-mono text-[10px] text-mathua-blue underline underline-offset-2 disabled:opacity-50">
                  {diagBusy ? 'Finding your level...' : 'Not sure? Find my level'}
                </button>
                <p className="text-xs text-mathua-muted break-words">The check awards no XP. It places the mappings we could confirm; low-confidence topics stay suggested until you confirm them.</p>
              </div>
              {diagError ? <p className="mt-2 text-sm text-mathua-red" role="alert">{diagError}</p> : null}

              <div ref={graphSection} tabIndex={-1} className="mt-4 min-w-0 outline-none">
                <div className="min-w-0">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">Course knowledge graph</h3>
                    <div className="flex flex-wrap items-center gap-2">
                      <p className="font-mono text-[10px] text-mathua-muted">{mappedTopics.length} topics · {courseConceptIDs.length} concepts · {unmatchedTopics.length} not placed</p>
                      <button
                        type="button"
                        aria-pressed={showPrerequisites}
                        onClick={togglePrerequisites}
                        className="min-h-[36px] border border-mathua-border px-2 font-mono text-[10px] text-mathua-blue hover:border-mathua-blue"
                      >
                        {showPrerequisites ? 'Hide prerequisites' : 'Show prerequisites'}
                      </button>
                    </div>
                  </div>
                  <div className="mt-2" role="region" aria-label="Course knowledge graph">
                    <ConceptGraphFlow
                      concepts={courseGraphConcepts}
                      conceptStatuses={courseConceptStatuses}
                      onPathNodes={courseConceptIDs}
                      contextIds={coursePrerequisiteIDs}
                      theme={theme}
                      selectedId={activeConceptId}
                      onSelectionChange={selectGraphConcept}
                      onLearn={openLesson}
                    />
                  </div>
                  <p className="mt-2 text-xs text-mathua-muted break-words">
                    {showPrerequisites
                      ? 'Showing this course and the prerequisites it depends on. Muted, dashed nodes are context, not topics in your course. Select a node, then choose Learn here to open its lesson.'
                      : 'Showing only the concepts in this course. Turn on Show prerequisites to see what the course depends on. Select a node, then choose Learn here to open its lesson.'}
                    {' '}Repeated syllabus topics share one concept node; the topic list keeps every source line.
                  </p>
                  <p className="mt-2 flex flex-wrap gap-3 font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
                    <span style={{ color: '#10b981' }}>Mastered</span>
                    <span style={{ color: '#f59e0b' }}>In progress</span>
                    <span style={{ color: '#71717a' }}>Not started</span>
                    <span>Prerequisite context (muted)</span>
                    <span>Arrows show prerequisites</span>
                  </p>
                  {courseUnits.length > 0 ? (
                    <div className="mt-4">
                      <div className="flex flex-wrap items-baseline justify-between gap-2">
                        <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">Course units</h3>
                        <p className="font-mono text-[10px] text-mathua-muted">{courseUnits.length} unit{courseUnits.length === 1 ? '' : 's'} from the syllabus</p>
                      </div>
                      <div className="mt-2 grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
                        {courseUnits.map((unit) => (
                          <article key={unit.name} className="border border-mathua-border bg-mathua-surface p-3 min-w-0">
                            <p className="text-sm text-mathua-primary break-words">{unit.name}</p>
                            <p className="mt-1 font-mono text-[10px] text-mathua-muted">{unit.learned}/{unit.total} learned</p>
                            <div className="mt-2 h-1.5 w-full bg-mathua-border" aria-hidden="true">
                              <div className="h-1.5 bg-mathua-blue" style={{ width: `${unit.percent}%` }} />
                            </div>
                            <div className="mt-2 flex flex-wrap items-center justify-between gap-2">
                              <p className="font-mono text-[10px] text-mathua-muted break-words">{unit.nextTopic?.concept_label || unit.nextTopic?.name || 'No mapped topic'}</p>
                              {unit.nextTopic?.concept_id ? (
                                <button type="button" onClick={() => openLesson(unit.nextTopic.concept_id as string)} className="min-h-[36px] border border-mathua-border px-2 font-mono text-[10px] text-mathua-blue">
                                  {unit.learned === unit.total ? 'Review' : 'Study next'}
                                </button>
                              ) : null}
                            </div>
                          </article>
                        ))}
                      </div>
                    </div>
                  ) : null}
                  <details className="mt-3 border border-mathua-border bg-mathua-surface p-3">
                    <summary className="cursor-pointer font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Topic list ({activeTopics.length})</summary>
                    <ul className="mt-2 divide-y divide-mathua-border">
                      {activeTopics.map((topic) => (
                        <li key={topic.id} className="py-2">
                          <button type="button" onClick={() => { setSelectedTopic(topic); setSelectedGraphConceptId(topic.concept_id ?? null) }} className="flex min-h-[44px] w-full flex-col items-start text-left">
                            <span className="text-sm text-mathua-primary break-words">{topic.concept_label || topic.name}</span>
                            <span className="font-mono text-[10px] text-mathua-muted break-words">
                              {topic.status === 'rejected'
                                ? 'Removed'
                                : topic.concept_id
                                  ? topic.status === 'confirmed' ? 'Placed' : 'Placed — check mapping'
                                  : 'Not placed'}
                              {topic.parent ? ` · under ${topic.parent}` : ''}
                            </span>
                          </button>
                        </li>
                      ))}
                    </ul>
                  </details>
                </div>

                <aside className="mt-4 grid gap-4 lg:grid-cols-2">
                  {panelTopic ? (
                    <div className="border border-mathua-border bg-mathua-surface p-4">
                      <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Selected concept</p>
                      <h3 className="mt-1 text-base text-mathua-primary break-words">{panelTopic.concept_label || panelTopic.name}</h3>
                      {panelTopic.original_name && panelTopic.original_name !== panelTopic.concept_label ? (
                        <p className="mt-1 text-xs text-mathua-muted break-words">From “{panelTopic.original_name}”</p>
                      ) : null}
                      <p className="mt-2 font-mono text-[10px] uppercase tracking-wide text-mathua-muted">
                        {!panelTopic.concept_id
                          ? 'Not placed yet'
                          : panelTopic.confidence === 'low' ? 'Placed — check this mapping' : 'Placed in the course'}
                      </p>
                      {panelTopic.parent ? <p className="mt-2 text-xs text-mathua-muted break-words">Under {panelTopic.parent}</p> : null}
                      {panelTopic.source_location ? <p className="mt-1 text-xs text-mathua-muted break-words">{panelTopic.source_location}</p> : null}
                      {panelTopic.rationale ? <p className="mt-2 text-sm text-mathua-primary break-words">{panelTopic.rationale}</p> : null}
                      {panelConceptId ? (
                        <button type="button" onClick={() => openLesson(panelConceptId)} className="mt-3 inline-flex min-h-[44px] items-center border border-mathua-blue px-3 font-mono text-xs text-mathua-blue">
                          Start this lesson
                        </button>
                      ) : null}
                      <button type="button" onClick={() => setStage('review')} className="mt-3 min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-blue">Fix this mapping</button>
                    </div>
                  ) : activeConcept ? (
                    <div className="border border-mathua-border bg-mathua-surface p-4">
                      <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Prerequisite concept</p>
                      <h3 className="mt-1 text-base text-mathua-primary break-words">{activeConcept.label}</h3>
                      <p className="mt-2 text-sm text-mathua-muted break-words">This concept is a prerequisite on the course path, not a syllabus topic. You can still start it.</p>
                      <button type="button" onClick={() => openLesson(activeConcept.id)} className="mt-3 inline-flex min-h-[44px] items-center border border-mathua-blue px-3 font-mono text-xs text-mathua-blue">
                        Start this lesson
                      </button>
                    </div>
                  ) : (
                    <div className="border border-mathua-border bg-mathua-surface p-4">
                      <p className="text-sm text-mathua-muted">Select a node to see the concept, its source and why it was mapped. The graph is a view of the syllabus, not a second curriculum.</p>
                    </div>
                  )}
                  {unmatchedTopics.length > 0 ? (
                    <details className="mt-3 border border-mathua-border bg-mathua-surface p-4">
                      <summary className="cursor-pointer font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Not placed ({unmatchedTopics.length})</summary>
                      <p className="mt-2 text-xs text-mathua-muted">These lines were not matched to a concept. They stay out of the plan. Choose a suggestion or fix the line.</p>
                      <ul className="mt-2 divide-y divide-mathua-border">
                        {unmatchedTopics.map((topic) => {
                          const suggestions = notPlacedSuggestions(topic)
                          return (
                            <li key={topic.id} className="py-3">
                              <p className="text-sm text-mathua-primary break-words">{topic.name}</p>
                              <p className="mt-1 text-xs text-mathua-muted break-words">We could not match this line to a concept.</p>
                              {suggestions.length > 0 ? (
                                <div className="mt-2">
                                  <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Closest concepts</p>
                                  <div className="mt-1 flex flex-wrap gap-2">
                                    {suggestions.map((node) => (
                                      <button
                                        key={node.id}
                                        type="button"
                                        onClick={() => placeNotPlacedTopic(topic, node)}
                                        disabled={saving}
                                        className="min-h-[40px] border border-mathua-border px-2 text-left text-xs text-mathua-primary hover:border-mathua-blue disabled:opacity-50"
                                      >
                                        Use {node.label}
                                      </button>
                                    ))}
                                  </div>
                                </div>
                              ) : (
                                <p className="mt-2 text-xs text-mathua-muted">No close concept was found.</p>
                              )}
                              <button
                                type="button"
                                onClick={() => askAIForMatch(topic)}
                                disabled={saving || aiBusy}
                                className="mt-2 min-h-[40px] border border-mathua-border px-2 font-mono text-[10px] text-mathua-blue hover:border-mathua-blue disabled:opacity-50"
                              >
                                {aiBusy && aiTopicID === topic.id ? 'Asking…' : 'Ask AI for a better match'}
                              </button>
                              {aiTopicID === topic.id && (aiSuggestions.length > 0 || aiError) ? (
                                <div className="mt-2 border-t border-mathua-border pt-2" role="status" aria-live="polite">
                                  {aiError ? <p className="text-xs text-mathua-muted break-words">{aiError}</p> : null}
                                  {aiSuggestions.length > 0 ? (
                                    <>
                                      <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">AI suggestions</p>
                                      <ul className="mt-1 space-y-2">
                                        {aiSuggestions.map((suggestion) => (
                                          <li key={suggestion.concept_id}>
                                            <button
                                              type="button"
                                              onClick={() => {
                                                const concept = graph.find((node) => node.id === suggestion.concept_id)
                                                if (concept) placeNotPlacedTopic(topic, concept)
                                              }}
                                              disabled={saving}
                                              className="min-h-[40px] w-full border border-mathua-border px-2 text-left text-xs text-mathua-primary hover:border-mathua-blue disabled:opacity-50"
                                            >
                                              Use {suggestion.concept_label}
                                            </button>
                                            <p className="mt-1 text-xs text-mathua-muted break-words">{suggestion.reason}</p>
                                          </li>
                                        ))}
                                      </ul>
                                    </>
                                  ) : null}
                                </div>
                              ) : null}
                              <button
                                type="button"
                                onClick={() => { setSelectedTopic(topic); setStage('review') }}
                                className="mt-2 min-h-[40px] font-mono text-[10px] text-mathua-blue underline underline-offset-2"
                              >
                                Fix this line
                              </button>
                            </li>
                          )
                        })}
                      </ul>
                    </details>
                  ) : null}
                </aside>
                <div className="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                  <div className="border border-mathua-border bg-mathua-surface p-3 min-w-0">
                    <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Your goal</p>
                    <p className="mt-1 text-lg text-mathua-primary break-words">{examDate ? `Ready by ${examDate}` : 'No deadline yet'}</p>
                    <p className="mt-1 text-xs text-mathua-muted">{dailyMinutes} minutes per day · {activeTopics.length} topics</p>
                    <button type="button" onClick={() => setStage('review')} className="mt-2 min-h-[44px] font-mono text-[10px] text-mathua-blue underline underline-offset-2">Adjust goal or fix a mapping</button>
                  </div>
                  <SummaryTile label="Learned" value={`${learnedCount}/${courseConceptIDs.length}`} />
                  <SummaryTile label="In progress" value={`${inProgressCount}`} />
                  <SummaryTile label="Due review" value={`${dueReviewCount}`} />
                </div>
                <div className="mt-3 h-2 w-full bg-mathua-border" aria-label={`Course progress ${courseProgress}%`} role="progressbar" aria-valuemin={0} aria-valuemax={100} aria-valuenow={courseProgress}>
                  <div className="h-2 bg-mathua-blue" style={{ width: `${Math.max(0, Math.min(100, courseProgress))}%` }} />
                </div>
              </div>
            </div>
          ) : null}

          {stage === 'review' && map && meta ? (
            <div className="fixed inset-0 z-50 overflow-y-auto overscroll-contain bg-black/40" role="dialog" aria-modal="true" aria-label="Fix syllabus">
              <div className="ml-auto min-h-full w-full max-w-4xl border-l border-mathua-border bg-mathua-bg shadow-xl">
                <div className="sticky top-0 z-10 flex items-center justify-between gap-3 border-b border-mathua-border bg-mathua-bg px-4 py-3">
                  <div className="min-w-0">
                    <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Optional</p>
                    <h2 className="text-sm text-mathua-primary">Fix syllabus details</h2>
                    <p className="text-sm text-mathua-muted">Fix the syllabus, the goal or a mapping. Nothing here blocks studying.</p>
                  </div>
                  <button type="button" onClick={() => setStage('overview')} className="min-h-[44px] shrink-0 border border-mathua-border px-3 font-mono text-xs text-mathua-primary">Close</button>
                </div>
                <div className="p-4 min-w-0">
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="min-w-0">
                  <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">{fieldValue(meta.course_code) || 'Syllabus'}</p>
                  <h2 className="mt-1 text-lg text-mathua-primary break-words">{fieldValue(meta.title) || 'Untitled course'}</h2>
                  <p className="mt-1 font-mono text-[10px] text-mathua-muted break-words">{currentDocument?.filename ?? 'Uploaded document'} · {map.status}</p>
                </div>
                <div className="flex flex-wrap gap-2">
                  <button type="button" onClick={saveMap} disabled={saving} className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-primary disabled:opacity-50">{saving ? 'Saving...' : 'Save map'}</button>
                  <button type="button" onClick={confirm} disabled={saving} className="min-h-[44px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue disabled:opacity-50">Use confident matches</button>
                  <button type="button" onClick={deleteCurrentDocument} disabled={saving} className="min-h-[44px] border border-mathua-red-faint px-3 font-mono text-xs text-mathua-red disabled:opacity-50">Delete</button>
                </div>
              </div>
              {saveError ? <p className="mt-3 border border-mathua-red-faint bg-mathua-surface px-3 py-2 text-sm text-mathua-red" role="alert">{saveError}</p> : null}
              <ExtractionNotes map={map} />
              <div className="mt-5 grid gap-4 sm:grid-cols-2 min-w-0">
                <MetaField label="Course title" field={meta.title} value={fieldValue(meta.title)} onChange={(value) => setMeta(setField(meta, 'title', value))} />
                <MetaField label="Course code" field={meta.course_code} value={fieldValue(meta.course_code)} onChange={(value) => setMeta(setField(meta, 'course_code', value))} />
                <MetaField label="Institution" field={meta.institution} value={fieldValue(meta.institution)} onChange={(value) => setMeta(setField(meta, 'institution', value))} />
                <MetaField label="Department" field={meta.department} value={fieldValue(meta.department)} onChange={(value) => setMeta(setField(meta, 'department', value))} />
                <MetaField label="Instructor" field={meta.instructor} value={fieldValue(meta.instructor)} onChange={(value) => setMeta(setField(meta, 'instructor', value))} />
                <MetaField label="Semester" field={meta.semester} value={fieldValue(meta.semester)} onChange={(value) => setMeta(setField(meta, 'semester', value))} />
                <MetaField label="Exam date" field={meta.exam_date} value={fieldValue(meta.exam_date)} onChange={(value) => setMeta(setField(meta, 'exam_date', value))} placeholder="YYYY-MM-DD" type="date" />
                <label className="block min-w-0">
                  <span className="font-mono text-xs text-mathua-muted">Daily study minutes</span>
                  <input
                    type="number"
                    min={15}
                    max={240}
                    value={meta.daily_minutes}
                    onChange={(event) => setMeta({ ...meta, daily_minutes: Number(event.target.value) || 30 })}
                    className="mt-1 min-h-[44px] w-full min-w-0 border border-mathua-border bg-mathua-bg px-3 text-sm text-mathua-primary focus:border-mathua-blue"
                  />
                </label>
              </div>
              <div className="mt-4 grid gap-4 sm:grid-cols-2 min-w-0">
                <MetaList label="Learning objectives" fields={meta.objectives} />
                <MetaList label="Assessment" fields={meta.assessment} />
              </div>
              {meta.assessment_items?.length ? (
                <div className="mt-4 border border-mathua-border bg-mathua-surface p-4">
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
              <div className="mt-6">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">Topics and mappings ({draftTopics.length})</h3>
                  <p className="font-mono text-[10px] text-mathua-muted">Lines that are not placed stay visible; they are never forced into a concept.</p>
                </div>
                <div className="mt-3 grid gap-3">
                  {draftTopics.map((topic, index) => (
                    <TopicEditor
                      key={topic.id || `${index}-${topic.name}`}
                      topic={topic}
                      graph={graph}
                      onChange={(next) => setDraftTopics((current) => current.map((t, i) => (i === index ? next : t)))}
                    />
                  ))}
                </div>
                <div className="mt-3 flex flex-col gap-2 sm:flex-row">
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
                    onClick={() => {
                      if (!newTopic.trim()) return
                      setDraftTopics((current) => [
                        ...current,
                        {
                          id: `manual-${Date.now()}`,
                          original_name: newTopic.trim(),
                          name: newTopic.trim(),
                          source_location: 'student addition',
                          confidence: 'unmatched',
                          rationale: 'Added by the learner.',
                          status: 'unmatched',
                          student_confirmed: false,
                        },
                      ])
                      setNewTopic('')
                    }}
                    className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-primary"
                  >
                    Add topic
                  </button>
                </div>
              </div>
                </div>
              </div>
            </div>
          ) : null}

          {stage === 'diagnostic' && map ? (
            <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-2 sm:p-4" role="dialog" aria-modal="true" aria-label="Find your level">
              <div className="max-h-full w-full max-w-2xl overflow-y-auto border border-mathua-border bg-mathua-bg shadow-xl">
                <div className="sticky top-0 z-10 flex items-center justify-between gap-3 border-b border-mathua-border bg-mathua-bg px-4 py-3">
                  <p className="text-sm text-mathua-primary">Find your level</p>
                  <button type="button" onClick={() => setStage('overview')} className="min-h-[44px] shrink-0 border border-mathua-border px-3 font-mono text-xs text-mathua-primary">Close</button>
                </div>
                <div className="p-4">
              <div className="border border-mathua-border bg-mathua-surface p-4">
                <h2 className="text-lg text-mathua-primary">Placement check</h2>
                <p className="mt-2 text-sm text-mathua-muted">This uses the same diagnostic engine as the rest of Mathua. It can save and resume, awards no XP or mastery and skips concepts where your evidence is already strong.</p>
                {diagError ? <p className="mt-3 text-sm text-mathua-red" role="alert">{diagError}</p> : null}
                {diagDone ? (
                  <div className="mt-4">
                    <p className="text-sm text-mathua-primary">The diagnostic is complete.</p>
                    <p className="mt-1 text-sm text-mathua-muted">The plan uses the evidence from this run. It will not silently reassess every mastered concept.</p>
                    <button type="button" onClick={() => finishPlan(diagSession)} disabled={diagBusy} className="mt-3 min-h-[44px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue disabled:opacity-50">{diagBusy ? 'Building...' : 'Build the plan'}</button>
                  </div>
                ) : diagQuestion ? (
                  <div className="mt-4">
                    <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">{diagQuestion.concept_name ?? diagQuestion.concept_id}</p>
                    <p className="mt-2 whitespace-pre-wrap text-sm text-mathua-primary break-words">{diagQuestion.question}</p>
                    {diagQuestion.answer_hint ? <p className="mt-2 font-mono text-[10px] text-mathua-muted">{diagQuestion.answer_hint}</p> : null}
                    <div className="mt-3">
                      {diagQuestion.proof ? (
                        <ProofInput
                          proof={diagQuestion.proof as ProofItem}
                          order={diagProofOrder}
                          onChange={setDiagProofOrder}
                          disabled={diagBusy}
                        />
                      ) : (
                        <MathAnswerInput
                          id="course-mapper-diagnostic-answer"
                          value={diagAnswer}
                          onChange={setDiagAnswer}
                          onSubmit={submitDiagnostic}
                          gradingType={diagQuestion.grading_type ?? 'numeric'}
                          conceptId={diagQuestion.concept_id ?? ''}
                          inputMode={diagQuestion.answer_input_mode}
                          disabled={diagBusy}
                          ariaLabel="Diagnostic answer"
                          placeholder="Your answer"
                        />
                      )}
                    </div>
                    <div className="mt-3 flex flex-wrap gap-2">
                      <button type="button" onClick={submitDiagnostic} disabled={diagBusy} className="min-h-[44px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue disabled:opacity-50">{diagBusy ? 'Checking...' : 'Check answer'}</button>
                      <button type="button" onClick={() => finishPlan()} disabled={diagBusy} className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-muted disabled:opacity-50">Skip the diagnostic</button>
                    </div>
                    {diagProgress ? <p className="mt-3 font-mono text-[10px] text-mathua-muted">Question {diagProgress.answered} of an estimated {diagProgress.estimated_total}. This is a budget, not a promise.</p> : null}
                  </div>
                ) : (
                  <div className="mt-4 flex flex-wrap gap-2">
                    {resumeSession ? <button type="button" onClick={resumeDiagnostic} disabled={diagBusy} className="min-h-[44px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue disabled:opacity-50">Resume saved diagnostic</button> : null}
                    <button type="button" onClick={beginDiagnostic} disabled={diagBusy} className="min-h-[44px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue disabled:opacity-50">{diagBusy ? 'Starting...' : 'Start the diagnostic'}</button>
                  </div>
                )}
              </div>
                </div>
              </div>
            </div>
          ) : null}

          {stage === 'plan' && plan ? (
            <div className="mt-6 min-w-0">
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div>
                  <h2 className="text-lg text-mathua-primary">Plan</h2>
                  <p className="mt-1 font-mono text-[10px] text-mathua-muted">Revision {plan.revision} · {plan.daily_minutes} min per day{plan.exam_date ? ` · exam ${plan.exam_date}` : ' · no exam date'}</p>
                </div>
                <div className="flex flex-wrap items-center gap-2">
                  <label className="flex min-h-[44px] items-center gap-2 border border-mathua-border px-3 font-mono text-[10px] text-mathua-muted">
                    <input
                      type="checkbox"
                      checked={mergePlanProgress}
                      onChange={(event) => {
                        const next = event.target.checked
                        setMergePlanProgress(next)
                        try { localStorage.setItem('mathua_course_merge_plan_progress', next ? '1' : '0') } catch { /* ignore */ }
                      }}
                    />
                    Show progress here
                  </label>
                  {!mergePlanProgress ? <button type="button" onClick={() => setStage('dashboard')} className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-primary">Open progress</button> : null}
                </div>
              </div>
              {planError ? <p className="mt-3 text-sm text-mathua-red" role="alert">{planError}</p> : null}
              <div className="mt-4 grid gap-3 sm:grid-cols-3 lg:grid-cols-6">
                <SummaryTile label="Items" value={`${plan.summary.total_items}`} />
                <SummaryTile label="Scheduled minutes" value={`${plan.summary.estimated_minutes}`} />
                <SummaryTile label="Unscheduled" value={`${plan.summary.unscheduled_items ?? 0}`} />
                <SummaryTile label="In progress" value={`${plan.summary.in_progress_items ?? 0}`} />
                <SummaryTile label="Due review" value={`${plan.summary.review_items}`} />
                <SummaryTile label="Blocked" value={`${plan.summary.blocked_items}`} />
              </div>
              <FeasibilityPanel plan={plan} />
              {!mergePlanProgress ? (
                <div className="mt-4 border border-mathua-border bg-mathua-surface p-4">
                  <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">Sequence</h3>
                  <ul className="mt-2">{plan.items.map((item) => <PlanItemRow key={item.id} item={item} />)}</ul>
                </div>
              ) : null}
              <p className="mt-3 text-xs text-mathua-muted">The order follows the prerequisite graph, then your evidence. Lines that are not placed are not silently dropped; they remain visible in the course.</p>
            </div>
          ) : null}

          {(stage === 'dashboard' || (stage === 'plan' && mergePlanProgress)) && map && dashboard ? (
            <div className="mt-6 min-w-0">
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="min-w-0">
                  <h2 className="text-lg text-mathua-primary break-words">Progress</h2>
                  <p className="mt-1 font-mono text-[10px] text-mathua-muted">{fieldValue(meta?.title) || 'Your course'} · {dashboard.unmatched.length} not placed line{dashboard.unmatched.length === 1 ? '' : 's'}</p>
                </div>
                <div className="flex flex-wrap gap-2">
                  <button type="button" onClick={() => setStage('review')} className="min-h-[44px] border border-mathua-border px-3 font-mono text-xs text-mathua-primary">Fix syllabus</button>
                  <button type="button" onClick={() => finishPlan(undefined, true)} disabled={diagBusy} className="min-h-[44px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue disabled:opacity-50">{diagBusy ? 'Replanning...' : 'Replan'}</button>
                  <button type="button" onClick={deleteCurrentDocument} disabled={saving} className="min-h-[44px] border border-mathua-red-faint px-3 font-mono text-xs text-mathua-red disabled:opacity-50">Delete</button>
                </div>
              </div>
              {planError ? <p className="mt-3 text-sm text-mathua-red" role="alert">{planError}</p> : null}
              <div className="mt-4 grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                <SummaryTile label="Coverage" value={`${dashboard.readiness.coverage_percent}%`} />
                <SummaryTile label="Mastery" value={`${dashboard.readiness.mastery_percent}%`} />
                <SummaryTile label="Retention" value={`${dashboard.readiness.retention_percent}%`} />
                <SummaryTile label="Due reviews" value={`${dashboard.due_reviews}`} />
              </div>
              {dashboard.diagnostic?.completed_at ? (
                <div className="mt-4 border border-mathua-border bg-mathua-surface p-4">
                  <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">Diagnostic</h3>
                  <p className="mt-2 text-sm text-mathua-primary">Completed {new Date(dashboard.diagnostic.completed_at).toLocaleDateString()}. Its result is stored with this course map; coverage and mastery above use your current evidence.</p>
                </div>
              ) : null}
              <div className="mt-4 border border-mathua-border bg-mathua-surface p-4">
                <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">Readiness evidence</h3>
                <p className="mt-2 text-sm text-mathua-primary">{dashboard.readiness.evidence}</p>
                <p className="mt-1 text-xs text-mathua-muted">Level: {dashboard.readiness.level.replaceAll('_', ' ')}. {dashboard.readiness.evidence_sufficient ? 'There is enough evidence to describe this course.' : 'There is not yet enough evidence for a confident readiness description.'}</p>
              </div>
              {dashboard.weak_prerequisites.length > 0 ? (
                <div className="mt-4 border border-mathua-border bg-mathua-surface p-4">
                  <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">Weak prerequisites</h3>
                  <ul className="mt-2 flex flex-wrap gap-2">
                    {dashboard.weak_prerequisites.map((c) => (
                      <li key={c.id} className="border border-mathua-border px-2 py-1 text-xs text-mathua-primary">
                        <Link href={`/learn?concept=${encodeURIComponent(c.id)}`} className="text-mathua-blue hover:underline">{c.label}</Link>
                        <span className="ml-2 font-mono text-[10px] text-mathua-muted">{c.status}</span>
                      </li>
                    ))}
                  </ul>
                </div>
              ) : null}
              {dashboard.unmatched.length > 0 ? (
                <div className="mt-4 border border-mathua-border bg-mathua-surface p-4">
                  <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">Not placed</h3>
                  <ul className="mt-2 flex flex-wrap gap-2">
                    {dashboard.unmatched.map((t) => <li key={t.id} className="border border-mathua-border px-2 py-1 text-xs text-mathua-primary break-words">{t.name}</li>)}
                  </ul>
                  <p className="mt-2 text-xs text-mathua-muted">These are visible on purpose. They are not counted as covered and are not forced into a concept.</p>
                </div>
              ) : null}
              {activePlan && !mergePlanProgress ? <FeasibilityPanel plan={activePlan} /> : null}
              {activePlan ? (
                <div className="mt-4 grid gap-4 lg:grid-cols-2">
                  {PLAN_BUCKETS.map((name) => (
                    <PlanBucket
                      key={name}
                      title={name}
                      items={activePlan.items.filter((item) => bucketFor(item, todayISO()) === name)}
                      empty={name === 'Due review' ? 'No review is due.' : name === 'Unscheduled' ? 'Every active item has a date.' : name === 'Overdue' ? 'Nothing is overdue.' : 'Nothing here.'}
                    />
                  ))}
                </div>
              ) : (
                <div className="mt-4 border border-mathua-border bg-mathua-surface p-4">
                  <p className="text-sm text-mathua-primary">No study plan exists yet.</p>
                  <button type="button" onClick={() => finishPlan()} disabled={diagBusy} className="mt-3 min-h-[44px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue disabled:opacity-50">{diagBusy ? 'Building...' : 'Build the plan'}</button>
                </div>
              )}
            </div>
          ) : null}
        </section>
        {lessonConceptId ? (
          <div className="fixed inset-0 z-[60] flex flex-col bg-mathua-bg" role="dialog" aria-modal="true" aria-label="Lesson workspace" data-testid="course-lesson-panel">
            <div className="sticky top-0 z-10 flex flex-wrap items-center justify-between gap-2 border-b border-mathua-border bg-mathua-bg px-4 py-2">
              <div className="min-w-0">
                <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">Lesson</p>
                <p className="text-sm text-mathua-primary break-words">{lessonTitle}</p>
              </div>
              <div className="flex flex-wrap gap-2">
                <Link href={`/learn?concept=${encodeURIComponent(lessonConceptId)}`} className="inline-flex min-h-[44px] items-center border border-mathua-border px-3 font-mono text-xs text-mathua-primary">Open full page</Link>
                <button type="button" onClick={() => setLessonConceptId('')} className="min-h-[44px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue">Close lesson</button>
              </div>
            </div>
            <div className="flex-1 overflow-y-auto">
              <div className="mx-auto max-w-3xl px-4 py-4">
                <LearnStepper key={lessonConceptId} conceptId={lessonConceptId} />
              </div>
            </div>
          </div>
        ) : null}
      </div>
      <Footer />
    </AppShell>
  )
}

function ExtractionNotes({ map }: { map: CourseMap }) {
  const warnings = map.warnings ?? []
  const diagnostics = map.diagnostics ?? []
  if (!map.needs_ocr && warnings.length === 0 && diagnostics.length === 0) return null
  return (
    <div className="mt-4 border border-mathua-border bg-mathua-surface p-4" role="status">
      <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">What the extraction could not do</h3>
      {map.needs_ocr ? (
        <p className="mt-2 text-sm text-mathua-red">
          This document looks like a scan. OCR is required before its topics can be read. Upload a text PDF or DOCX.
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

function MetaList({ label, fields }: { label: string; fields?: CourseField[] | null }) {
  // A saved map can predate a field or carry JSON null for an empty list. The
  // API is typed as an array, but the browser must not crash on an old row.
  const items = Array.isArray(fields) ? fields : []
  return (
    <div className="min-w-0">
      <p className="font-mono text-xs text-mathua-muted">{label}</p>
      {items.length === 0 ? <p className="mt-1 text-xs text-mathua-muted">Not stated in the document.</p> : (
        <ul className="mt-1 list-disc pl-5 text-sm text-mathua-primary">
          {items.map((field, i) => <li key={`${field.value}-${i}`} className="break-words">{field.value}</li>)}
        </ul>
      )}
    </div>
  )
}

function SummaryTile({ label, value }: { label: string; value: string }) {
  return (
    <div className="border border-mathua-border bg-mathua-surface p-3 min-w-0">
      <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">{label}</p>
      <p className="mt-1 text-xl text-mathua-primary">{value}</p>
    </div>
  )
}

function PlanBucket({ title, items, empty }: { title: string; items: CoursePlan['items']; empty?: string }) {
  return (
    <div className="border border-mathua-border bg-mathua-surface p-4 min-w-0">
      <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">{title} <span className="text-mathua-muted">({items.length})</span></h3>
      {items.length === 0 ? <p className="mt-2 text-xs text-mathua-muted">{empty ?? 'Nothing here.'}</p> : <ul className="mt-2">{items.map((item) => <PlanItemRow key={`${item.id}-${item.part ?? 1}`} item={item} />)}</ul>}
    </div>
  )
}

function FeasibilityPanel({ plan }: { plan: CoursePlan }) {
  const f = plan.feasibility
  if (!f || !f.status) return null
  const label = f.status.replaceAll('_', ' ')
  const tone = f.status === 'infeasible' ? 'text-mathua-red' : f.status === 'feasible_with_warnings' ? 'text-mathua-blue' : 'text-mathua-primary'
  return (
    <div className="mt-4 border border-mathua-border bg-mathua-surface p-4">
      <h3 className="font-mono text-xs uppercase tracking-wide text-mathua-muted">Deadline feasibility</h3>
      <p className={`mt-2 text-sm ${tone}`}>{label}</p>
      <p className="mt-1 text-xs text-mathua-muted">{f.reason}</p>
      <div className="mt-3 grid gap-2 font-mono text-[10px] text-mathua-muted sm:grid-cols-2 lg:grid-cols-4">
        <span>Study days: {f.available_study_days}</span>
        <span>Capacity: {f.capacity_minutes} min</span>
        <span>Required: {f.required_minutes} min</span>
        <span>Unscheduled: {f.unscheduled_minutes} min</span>
      </div>
      {f.warnings && f.warnings.length > 0 ? (
        <ul className="mt-3 list-disc space-y-1 pl-5 text-xs text-mathua-muted">
          {f.warnings.map((warning) => <li key={warning}>{warning.replaceAll('_', ' ')}</li>)}
        </ul>
      ) : null}
    </div>
  )
}

function courseMapperLimitText(limits: { max_bytes: number; max_pages: number }): string {
  const mb = Math.max(1, Math.round(limits.max_bytes / (1024 * 1024)))
  return `PDF or DOCX, up to ${mb} MB, up to ${limits.max_pages} pages or sections`
}
