'use client'

import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import Link from 'next/link'
import Loading from '../../components/Loading'
import { proofInitialOrder, proofAnswerForOrder } from '../../components/proof/ProofInput'
import SocraticCoach from '../../components/socratic/SocraticCoach'
import SocraticStudio, { type SocraticConceptSuggestion } from '../../components/socratic/SocraticStudio'
import ReasoningShell from '../../components/reasoning/ReasoningShell'
import ExerciseBrowser from '../../components/reasoning/ExerciseBrowser'
import ExerciseStage from '../../components/reasoning/ExerciseStage'
import ReasoningProgressView from '../../components/reasoning/ReasoningProgressView'
import type {
  ExerciseProgressStatus,
  ReasoningStatusFilter,
  ReasoningWorkspaceTab,
} from '../../components/reasoning/types'
import {
  getErrorMessage,
  listReasoningAttempts,
  listReasoningExercises,
  submitReasoningAttempt,
  type CreateSocraticSessionRequest,
  type ProofSubmission,
  type ReasoningAttemptRes,
  type ReasoningExercise,
  type ReasoningKind,
  type ReasoningRollup,
  type ReasoningSummaryRes,
} from '../../lib/api'
import { useAuthState } from '../../hooks/useAuthState'
import { reasoningProofItem } from '../../lib/reasoning'
import { DOMAIN_LABELS } from '../../lib/graphDomains'

// The Reasoning Lab.
//
// This surface is deliberately not a study session. An answer writes only a
// reasoning_attempts row: no XP, no mastery, no streak, no review schedule.
// The server never sends the answer key or the explanation of an unattempted
// exercise, so the browser cannot render or store them.

function readParams(): URLSearchParams {
  if (typeof window === 'undefined') return new URLSearchParams()
  return new URLSearchParams(window.location.search)
}

export default function ReasoningPage() {
  const { loggedIn } = useAuthState()
  const [exercises, setExercises] = useState<ReasoningExercise[]>([])
  const [recommendedIDs, setRecommendedIDs] = useState<string[]>([])
  const [domainCounts, setDomainCounts] = useState<Record<string, number>>({})
  const [lockedTotal, setLockedTotal] = useState(0)
  const [isSampler, setIsSampler] = useState(false)
  const [history, setHistory] = useState<ReasoningAttemptRes[]>([])
  const [summary, setSummary] = useState<ReasoningSummaryRes[]>([])
  const [rollup, setRollup] = useState<Record<string, ReasoningRollup>>({})
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState('')
  const [historyError, setHistoryError] = useState('')

  const [workspaceTab, setWorkspaceTab] = useState<ReasoningWorkspaceTab>('practice')
  const [tutorLaunch, setTutorLaunch] = useState<CreateSocraticSessionRequest | null>(null)
  const [browserCollapsed, setBrowserCollapsed] = useState(false)
  const [mobileBrowserOpen, setMobileBrowserOpen] = useState(false)

  const [searchQuery, setSearchQuery] = useState('')
  const [status, setStatus] = useState<ReasoningStatusFilter>('recommended')
  const [domain, setDomain] = useState('all')
  const [filter, setFilter] = useState<'all' | ReasoningKind>('all')
  const [conceptFilter, setConceptFilter] = useState('')
  const [conceptLabel, setConceptLabel] = useState('')

  const [selectedID, setSelectedID] = useState('')
  const [order, setOrder] = useState<string[]>([])
  const [result, setResult] = useState<ReasoningAttemptRes | null>(null)
  const [lastSubmission, setLastSubmission] = useState<ProofSubmission | undefined>(undefined)
  const [socraticMode, setSocraticMode] = useState(true)
  const [socraticOpen, setSocraticOpen] = useState(false)
  const [busy, setBusy] = useState(false)
  const [submitError, setSubmitError] = useState('')
  const [focusDetail, setFocusDetail] = useState(false)

  const headingRef = useRef<HTMLHeadingElement | null>(null)
  const detailRef = useRef<HTMLElement | null>(null)
  const resultRef = useRef<HTMLDivElement | null>(null)
  const pendingAttemptKey = useRef('')
  const deepLinkApplied = useRef(false)

  useEffect(() => {
    try {
      if (localStorage.getItem('mathua_reasoning_socratic_mode') === '0') {
        setSocraticMode(false)
      }
      if (localStorage.getItem('mathua_reasoning_browser') === 'collapsed') {
        setBrowserCollapsed(true)
      }
    } catch {
      /* ignore */
    }
  }, [])

  useEffect(() => {
    if (!loggedIn) {
      setLoading(false)
      return
    }
    let live = true
    setLoading(true)
    setLoadError('')
    setHistoryError('')
    listReasoningExercises({ mode: 'recommended' })
      .then((res) => {
        if (!live) return
        setExercises(res.exercises)
        setSelectedID((current) => current || res.exercises[0]?.id || '')
        setDomainCounts(res.domain_counts)
        setIsSampler(Boolean(res.is_sampler))
        setLockedTotal(res.locked_total ?? 0)
        setRecommendedIDs(res.recommended_ids ?? res.exercises.map((e) => e.id))
      })
      .catch((err) => {
        if (!live) return
        setLoadError(getErrorMessage(err))
      })
      .finally(() => {
        if (live) setLoading(false)
      })
    listReasoningAttempts()
      .then((next) => {
        if (!live) return
        setHistory(next.attempts)
        setSummary(next.summary)
        setRollup(next.by_exercise)
      })
      .catch((err) => {
        if (live) setHistoryError(getErrorMessage(err))
      })
    return () => {
      live = false
    }
  }, [loggedIn])

  // Deep links: ?exercise= preselects, ?concept= filters, ?domain= filters and
  // ?mode=recommended opens the queue tab. They are read on the first load with
  // exercises available, because the concept label lives on the exercise.
  useEffect(() => {
    if (deepLinkApplied.current || exercises.length === 0) return
    deepLinkApplied.current = true
    const params = readParams()
    const exerciseID = params.get('exercise') ?? ''
    const conceptID = params.get('concept') ?? ''
    const domainParam = params.get('domain') ?? ''
    const tabParam = params.get('tab') ?? ''
    const mapParam = params.get('map') ?? ''
    const topicParam = params.get('topic') ?? ''
    if (tabParam === 'tutor') {
      setWorkspaceTab('tutor')
      if (mapParam) {
        setTutorLaunch({
          surface: 'course_topic',
          map_id: mapParam,
          topic_id: topicParam || undefined,
          concept_id: conceptID || undefined,
        })
      } else if (exerciseID) {
        setTutorLaunch({ surface: 'reasoning', exercise_id: exerciseID })
      } else if (conceptID) {
        setTutorLaunch({ surface: 'concept', concept_id: conceptID })
      }
    } else if (tabParam === 'progress') {
      setWorkspaceTab('progress')
    }
    if (params.get('mode') === 'recommended') setStatus('recommended')
    if (domainParam) setDomain(domainParam)
    if (conceptID) {
      const match = exercises.find((e) => e.concept_id === conceptID)
      setConceptFilter(conceptID)
      setConceptLabel(match?.concept_label ?? conceptID)
    }
    if (exerciseID && exercises.some((e) => e.id === exerciseID)) {
      setSelectedID(exerciseID)
      const picked = exercises.find((e) => e.id === exerciseID)
      if (picked && !domainParam) setDomain(picked.domain)
      setConceptFilter('')
      setConceptLabel('')
    } else if (!exerciseID) {
      const first = conceptID ? exercises.find((e) => e.concept_id === conceptID) : exercises[0]
      setSelectedID(first?.id ?? '')
    }
  }, [exercises])

  const selected = useMemo(
    () => exercises.find((e) => e.id === selectedID) ?? null,
    [exercises, selectedID],
  )
  const proof = useMemo(() => (selected ? reasoningProofItem(selected) : null), [selected])

  useEffect(() => {
    setResult(null)
    setSubmitError('')
    setOrder(proofInitialOrder(selected ? reasoningProofItem(selected) : null))
    pendingAttemptKey.current = ''
  }, [selectedID, selected])

  useEffect(() => {
    if (!focusDetail) return
    headingRef.current?.focus()
    detailRef.current?.scrollIntoView?.({ block: 'start', behavior: 'smooth' })
    setFocusDetail(false)
  }, [selectedID, focusDetail])

  useEffect(() => {
    if (!result) return
    resultRef.current?.focus()
  }, [result])

  const recommendedRank = useMemo(() => {
    const rank = new Map<string, number>()
    recommendedIDs.forEach((id, index) => rank.set(id, index))
    return rank
  }, [recommendedIDs])

  const statusOf = useCallback(
    (exerciseID: string): ExerciseProgressStatus => {
      const row = rollup[exerciseID]
      if (!row || row.attempts === 0) return 'new'
      if (row.last_score < 100) return 'retry'
      if (row.needs_review) return 'due'
      return 'solved'
    },
    [rollup],
  )

  const visible = useMemo(() => {
    let list = exercises.slice()
    if (domain !== 'all') list = list.filter((e) => e.domain === domain)
    if (filter !== 'all') list = list.filter((e) => e.kind === filter)
    if (conceptFilter) list = list.filter((e) => e.concept_id === conceptFilter)
    if (status === 'review') list = list.filter((e) => rollup[e.id]?.needs_review)
    if (status === 'unsolved') list = list.filter((e) => statusOf(e.id) !== 'solved')
    if (status === 'solved') list = list.filter((e) => statusOf(e.id) === 'solved')
    const query = searchQuery.trim().toLowerCase()
    if (query) {
      list = list.filter((e) => {
        const domainText = (DOMAIN_LABELS[e.domain] ?? e.domain).toLowerCase()
        return (
          e.title.toLowerCase().includes(query) ||
          e.concept_label.toLowerCase().includes(query) ||
          (e.kp_label ?? '').toLowerCase().includes(query) ||
          domainText.includes(query)
        )
      })
    }
    if (status === 'recommended' && recommendedRank.size > 0) {
      list.sort((a, b) => {
        const ra = recommendedRank.get(a.id) ?? Number.MAX_SAFE_INTEGER
        const rb = recommendedRank.get(b.id) ?? Number.MAX_SAFE_INTEGER
        return ra - rb
      })
    }
    return list
  }, [exercises, domain, filter, conceptFilter, status, searchQuery, rollup, recommendedRank, statusOf])

  const reviewCount = useMemo(
    () => Object.values(rollup).filter((row) => row.needs_review).length,
    [rollup],
  )

  const solvedCount = useMemo(
    () => exercises.filter((e) => rollup[e.id]?.solved).length,
    [exercises, rollup],
  )

  const tutorConcepts = useMemo<SocraticConceptSuggestion[]>(() => {
    const seen = new Set<string>()
    const out: SocraticConceptSuggestion[] = []
    for (const ex of exercises) {
      if (!ex.concept_id || seen.has(ex.concept_id)) continue
      seen.add(ex.concept_id)
      out.push({
        id: ex.concept_id,
        label: ex.concept_label || ex.concept_id,
        domain: DOMAIN_LABELS[ex.domain] ?? ex.domain,
      })
    }
    return out
  }, [exercises])

  function launchTutorForExercise(exercise: ReasoningExercise) {
    setTutorLaunch({
      surface: 'reasoning',
      exercise_id: exercise.id,
      concept_id: exercise.concept_id,
    })
    setWorkspaceTab('tutor')
  }

  function toggleBrowserCollapsed() {
    setBrowserCollapsed((current) => {
      const next = !current
      try {
        localStorage.setItem('mathua_reasoning_browser', next ? 'collapsed' : 'expanded')
      } catch {
        /* ignore */
      }
      return next
    })
  }

  function toggleSocraticMode() {
    setSocraticMode((current) => {
      const next = !current
      try {
        localStorage.setItem('mathua_reasoning_socratic_mode', next ? '1' : '0')
      } catch {
        /* ignore */
      }
      return next
    })
  }

  function selectExercise(id: string) {
    setMobileBrowserOpen(false)
    setWorkspaceTab('practice')
    if (id === selectedID) return
    setSelectedID(id)
    setSocraticOpen(false)
    setLastSubmission(undefined)
    setFocusDetail(true)
  }

  function changeOrder(next: string[]) {
    pendingAttemptKey.current = ''
    setResult(null)
    setSubmitError('')
    setOrder(next)
  }

  function attemptKey(): string {
    if (pendingAttemptKey.current) return pendingAttemptKey.current
    if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
      pendingAttemptKey.current = crypto.randomUUID()
    } else {
      pendingAttemptKey.current = `${Date.now()}-${Math.random().toString(36).slice(2)}`
    }
    return pendingAttemptKey.current
  }

  const rawAnswer = proofAnswerForOrder(proof, order)

  async function submit() {
    if (!selected || !rawAnswer || busy) return
    let submission: ProofSubmission
    try {
      submission = JSON.parse(rawAnswer) as ProofSubmission
    } catch {
      setSubmitError('This answer could not be read. Change the arrangement and try again.')
      return
    }
    setBusy(true)
    setSubmitError('')
    try {
      setLastSubmission(submission)
      const res = await submitReasoningAttempt(selected.id, submission, attemptKey(), socraticMode)
      pendingAttemptKey.current = ''
      setResult(res)
      const duplicate = history.some((row) => row.attempt_id === res.attempt_id)
      setHistory((prev) =>
        duplicate || prev.some((row) => row.attempt_id === res.attempt_id)
          ? prev
          : [res, ...prev].slice(0, 20),
      )
      if (!duplicate) {
        setSummary((prev) => {
          const next = prev.filter((row) => row.concept_id !== res.concept_id)
          const old = prev.find((row) => row.concept_id === res.concept_id)
          next.push({
            concept_id: res.concept_id,
            attempts: (old?.attempts ?? 0) + 1,
            best_score: Math.max(old?.best_score ?? 0, res.score),
            last_attempt: res.created_at,
          })
          return next.sort((a, b) => b.last_attempt.localeCompare(a.last_attempt))
        })
        setRollup((prev) => {
          const old = prev[res.exercise_id]
          const attempts = (old?.attempts ?? 0) + 1
          return {
            ...prev,
            [res.exercise_id]: {
              attempts,
              best_score: Math.max(old?.best_score ?? 0, res.score),
              last_score: res.score,
              solved: res.score === 100,
              last_attempted_at: res.created_at,
              needs_review: res.score < 100,
            },
          }
        })
      }
    } catch (err) {
      setSubmitError(getErrorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  function reset() {
    pendingAttemptKey.current = ''
    setResult(null)
    setSubmitError('')
    setOrder(proofInitialOrder(proof))
  }

  function prevExercise() {
    if (!selected || visible.length <= 1) return
    const index = visible.findIndex((e) => e.id === selected.id)
    const prevIndex = index <= 0 ? visible.length - 1 : index - 1
    const target = visible[prevIndex]
    if (target) selectExercise(target.id)
  }

  function nextExercise() {
    if (!selected || visible.length === 0) return
    const index = visible.findIndex((e) => e.id === selected.id)
    const rotated = [...visible.slice(index + 1), ...visible.slice(0, index)]
    const next = rotated.find((e) => statusOf(e.id) !== 'solved') ?? rotated[0]
    if (next) selectExercise(next.id)
  }

  function resetToPreview() {
    setDomain('all')
    setFilter('all')
    setConceptFilter('')
    setConceptLabel('')
    setSearchQuery('')
    setStatus('recommended')
  }

  const visibleIndex = selected ? visible.findIndex((e) => e.id === selected.id) : -1
  const positionLabel =
    visibleIndex >= 0 && visible.length > 0 ? `${visibleIndex + 1} of ${visible.length}` : undefined

  const banner =
    loggedIn && !loading && !loadError && (isSampler || conceptFilter) ? (
      <div className="shrink-0 border-b border-mathua-border bg-mathua-blue-faint px-4 py-2 sm:px-5">
        <div className="flex flex-wrap items-center justify-between gap-2 font-mono text-[11px] text-mathua-primary">
          <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
            {isSampler && (
              <span>
                3 free preview exercises · {lockedTotal} more across 8 domains with Mathua Plus
              </span>
            )}
            {conceptFilter && (
              <span>Showing exercises for {conceptLabel || conceptFilter}</span>
            )}
          </div>
          <div className="flex items-center gap-3">
            {conceptFilter && (
              <button
                type="button"
                onClick={() => {
                  setConceptFilter('')
                  setConceptLabel('')
                }}
                className="font-mono text-[11px] text-mathua-blue underline underline-offset-2"
              >
                Show all
              </button>
            )}
            {isSampler && (
              <Link
                href="/settings?tab=billing"
                className="font-mono text-[11px] text-mathua-blue underline underline-offset-2"
              >
                Upgrade to Plus →
              </Link>
            )}
          </div>
        </div>
      </div>
    ) : null

  const browserProps = {
    exercises,
    visible,
    selectedID,
    onSelect: selectExercise,
    searchQuery,
    onSearchChange: setSearchQuery,
    status,
    onStatusChange: setStatus,
    domain,
    onDomainChange: setDomain,
    kind: filter,
    onKindChange: setFilter,
    domainCounts,
    rollup,
    reviewCount,
    isSampler,
    statusOf,
    onResetToPreview: resetToPreview,
  }

  return (
    <ReasoningShell
      activeTab={workspaceTab}
      onSelectTab={setWorkspaceTab}
      solvedCount={solvedCount}
      totalCount={exercises.length}
      isSampler={isSampler}
      lockedTotal={lockedTotal}
      visibleCount={visible.length}
      loggedIn={loggedIn}
      loading={loading}
      browserCollapsed={browserCollapsed}
      onToggleBrowserCollapsed={toggleBrowserCollapsed}
      mobileBrowserOpen={mobileBrowserOpen}
      onMobileBrowserOpenChange={setMobileBrowserOpen}
      mobileBrowserContent={<ExerciseBrowser {...browserProps} isDrawer />}
      banner={banner}
    >
      {!loggedIn ? (
        <div className="min-h-0 flex-1 overflow-y-auto">
          <div className="mx-auto w-full max-w-xl px-4 py-16">
            <div className="border border-mathua-border bg-mathua-surface p-6 space-y-3">
              <p className="font-mono text-sm text-mathua-primary">
                Sign in to open the Reasoning Lab.
              </p>
              <p className="font-mono text-xs leading-relaxed text-mathua-secondary">
                Original exercises in three forms: identify the assumptions, choose the counterexample
                or order the steps of a proof. Reading the catalogue and recording an attempt both
                require an account, so your verdict appears in your history without affecting XP or mastery.
              </p>
              <div className="pt-1">
                <Link
                  href="/login"
                  className="inline-flex min-h-[44px] items-center border border-mathua-blue px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint no-underline"
                >
                  Sign in
                </Link>
              </div>
            </div>
          </div>
        </div>
      ) : loading ? (
        <div className="min-h-0 flex-1 overflow-y-auto">
          <div className="mx-auto w-full max-w-3xl px-4 py-16">
            <Loading label="LOADING REASONING EXERCISES" />
          </div>
        </div>
      ) : loadError ? (
        <div className="min-h-0 flex-1 overflow-y-auto">
          <div className="mx-auto w-full max-w-3xl px-4 py-12">
            <div
              role="alert"
              className="border border-mathua-red bg-mathua-surface p-4 font-mono text-xs text-mathua-red"
            >
              {loadError}
            </div>
          </div>
        </div>
      ) : workspaceTab === 'tutor' ? (
        <SocraticStudio
          launchRequest={tutorLaunch}
          onLaunchConsumed={() => setTutorLaunch(null)}
          suggestedConcepts={tutorConcepts}
        />
      ) : workspaceTab === 'progress' ? (
        <ReasoningProgressView
          exercises={exercises}
          domainCounts={domainCounts}
          rollup={rollup}
          summary={summary}
          history={history}
          historyError={historyError}
          onOpenExercise={(exerciseID) => {
            selectExercise(exerciseID)
          }}
          onFilterDomain={(domainKey) => {
            setDomain(domainKey)
            setConceptFilter('')
            setConceptLabel('')
            setWorkspaceTab('practice')
          }}
          onFilterConcept={(conceptID, label) => {
            setConceptFilter(conceptID)
            setConceptLabel(label)
            setDomain('all')
            setWorkspaceTab('practice')
          }}
        />
      ) : (
        <div className="min-h-0 flex-1 flex flex-col lg:flex-row lg:overflow-hidden">
          {/* Primary exercise stage + optional Socratic reasoning side panel (DOM-first, visual right on desktop) */}
          <div className="min-h-0 min-w-0 flex-1 flex flex-col xl:flex-row lg:order-2 lg:h-full lg:overflow-y-auto xl:overflow-hidden">
            <div
              className={`min-h-0 min-w-0 flex-1 ${
                socraticOpen ? 'xl:h-full xl:overflow-hidden' : 'lg:h-full lg:overflow-hidden'
              }`}
            >
              <ExerciseStage
                exercise={selected}
                proof={proof}
                rollup={selected ? rollup[selected.id] : undefined}
                order={order}
                onChangeOrder={changeOrder}
                canSubmit={Boolean(rawAnswer)}
                busy={busy}
                submitError={submitError}
                result={result}
                socraticMode={socraticMode}
                onToggleSocraticMode={toggleSocraticMode}
                socraticOpen={socraticOpen}
                onToggleSocraticOpen={() => setSocraticOpen((open) => !open)}
                onLaunchTutor={launchTutorForExercise}
                onSubmit={submit}
                onReset={reset}
                onPrev={prevExercise}
                onNext={nextExercise}
                canStep={visible.length > 1}
                positionLabel={positionLabel}
                detailRef={detailRef}
                headingRef={headingRef}
                resultRef={resultRef}
              />
            </div>

            {socraticOpen && selected && (
              <aside
                aria-label="Socratic reasoning"
                className="shrink-0 border-t border-mathua-border bg-mathua-surface xl:w-[24rem] xl:h-full xl:min-h-0 xl:border-t-0 xl:border-l xl:overflow-hidden"
              >
                <SocraticCoach
                  surface="reasoning"
                  contextKey={`reasoning:${selected.id}:${result?.attempt_id ?? 0}`}
                  exerciseId={selected.id}
                  lastSubmission={lastSubmission}
                  variant="panel"
                  onClose={() => setSocraticOpen(false)}
                />
              </aside>
            )}
          </div>

          {/* Independently scrolling left Exercise Browser rail on desktop (DOM-second, visual left on desktop) */}
          {!browserCollapsed && (
            <div className="hidden lg:flex lg:order-1 lg:w-80 lg:shrink-0 lg:h-full lg:min-h-0 lg:overflow-hidden lg:flex-col lg:border-r lg:border-mathua-border">
              <ExerciseBrowser {...browserProps} />
            </div>
          )}
        </div>
      )}
    </ReasoningShell>
  )
}
