'use client'

import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import Link from 'next/link'
import Header from '../../components/Header'
import Footer from '../../components/Footer'
import BottomTabs from '../../components/BottomTabs'
import SectionHeader from '../../components/SectionHeader'
import Loading from '../../components/Loading'
import KatexContent from '../../components/KatexContent'
import ProofInput, { proofInitialOrder, proofAnswerForOrder } from '../../components/proof/ProofInput'
import SocraticCoach from '../../components/socratic/SocraticCoach'
import {
  getErrorMessage,
  listReasoningAttempts,
  listReasoningExercises,
  submitReasoningAttempt,
  type ProofSubmission,
  type ReasoningAttemptRes,
  type ReasoningExercise,
  type ReasoningKind,
  type ReasoningRollup,
  type ReasoningSummaryRes,
} from '../../lib/api'
import { useAuthState } from '../../hooks/useAuthState'
import {
  REASONING_KIND_HINT,
  reasoningKindLabel,
  reasoningProofItem,
} from '../../lib/reasoning'
import { DOMAIN_LABELS, DOMAIN_ORDER } from '../../lib/graphDomains'

// The Reasoning Lab.
//
// This surface is deliberately not a study session. An answer writes only a
// reasoning_attempts row: no XP, no mastery, no streak, no review schedule.
// The server never sends the answer key or the explanation of an unattempted
// exercise, so the browser cannot render or store them.

type StatusFilter = 'recommended' | 'review' | 'unsolved' | 'solved' | 'all'

const STATUS_LABEL: Record<StatusFilter, string> = {
  recommended: 'Recommended',
  review: 'Needs review',
  unsolved: 'Unsolved',
  solved: 'Solved',
  all: 'All',
}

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
  const [status, setStatus] = useState<StatusFilter>('recommended')
  const [domain, setDomain] = useState('all')
  // Mobile keeps the same filters behind one bar: three chip groups stacked
  // above the exercise cost a phone more than a screen of scroll.
  const [sheet, setSheet] = useState<null | 'queue' | 'domain' | 'kind'>(null)
  useEffect(() => {
    if (!sheet) return
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setSheet(null)
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [sheet])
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

  // The recommended order arrives with the catalogue: the server ranks it while
  // it filters, so a second request would only re-sign the same 150 exercises.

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
    (exerciseID: string): 'new' | 'retry' | 'due' | 'solved' => {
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
    if (status === 'recommended' && recommendedRank.size > 0) {
      list.sort((a, b) => {
        const ra = recommendedRank.get(a.id) ?? Number.MAX_SAFE_INTEGER
        const rb = recommendedRank.get(b.id) ?? Number.MAX_SAFE_INTEGER
        return ra - rb
      })
    }
    return list
  }, [exercises, domain, filter, conceptFilter, status, rollup, recommendedRank, statusOf])

  const counts = useMemo(() => {
    const out = new Map<string, number>()
    const scoped = exercises.filter((e) => (domain === 'all' ? true : e.domain === domain))
    out.set('all', scoped.length)
    for (const e of scoped) out.set(e.kind, (out.get(e.kind) ?? 0) + 1)
    return out
  }, [exercises, domain])

  const reviewCount = useMemo(
    () => Object.values(rollup).filter((row) => row.needs_review).length,
    [rollup],
  )

  useEffect(() => {
    try {
      const saved = localStorage.getItem('mathua_reasoning_socratic_mode')
      if (saved === '0') setSocraticMode(false)
    } catch {
      /* ignore */
    }
  }, [])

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

  function nextExercise() {
    if (!selected || visible.length === 0) return
    const index = visible.findIndex((e) => e.id === selected.id)
    const rotated = [...visible.slice(index + 1), ...visible.slice(0, index)]
    const next = rotated.find((e) => statusOf(e.id) !== 'solved') ?? rotated[0]
    if (next) selectExercise(next.id)
  }

  const titleFor = (exerciseID: string) =>
    exercises.find((e) => e.id === exerciseID)?.title ?? exerciseID
  const conceptLabelFor = (conceptID: string) =>
    exercises.find((e) => e.concept_id === conceptID)?.concept_label ?? conceptID

  const statusTag = (exerciseID: string) => {
    const tag = statusOf(exerciseID)
    if (tag === 'retry') return 'Retry'
    if (tag === 'due') return 'Due'
    if (tag === 'solved') return 'Solved'
    return 'New'
  }

  return (
    <>
      <Header />
      <main className="mx-auto w-full max-w-6xl px-4 pb-24 pt-24 sm:px-6">
        <SectionHeader label="Reasoning Lab" />
        <p className="max-w-3xl font-mono text-[12px] leading-6 text-mathua-secondary">
          Original exercises in three forms: identify the assumptions, choose the counterexample
          or order the steps of a proof. Answers are recorded for your own review but award no XP,
          move no mastery and do not touch your streak or schedule.
        </p>

        {!loggedIn ? (
          <div className="mt-10 border border-mathua-border bg-mathua-surface p-6">
            <p className="font-mono text-sm text-mathua-primary">
              Sign in to open the Reasoning Lab.
            </p>
            <p className="mt-2 font-mono text-[11px] text-mathua-secondary">
              Reading the catalogue and recording an attempt both require an account, so the
              verdict can appear in your history without becoming learning evidence.
            </p>
            <Link
              href="/login"
              className="mt-4 inline-block border border-mathua-blue px-4 py-2 font-mono text-[11px] text-mathua-blue hover:bg-mathua-blue-faint min-h-[44px]"
            >
              Sign in
            </Link>
          </div>
        ) : loading ? (
          <div className="mt-10">
            <Loading label="LOADING REASONING EXERCISES" />
          </div>
        ) : loadError ? (
          <div role="alert" className="mt-10 border border-mathua-border bg-mathua-surface p-4 font-mono text-xs text-mathua-primary">
            {loadError}
          </div>
        ) : (
          <>
            {isSampler && (
              <div className="mt-8 border border-mathua-border bg-mathua-blue-faint p-4">
                <p className="font-mono text-[11px] leading-5 text-mathua-primary">
                  3 free preview exercises · {lockedTotal} more across 8 domains with Mathua Plus
                </p>
                <Link
                  href="/upgrade"
                  className="mt-3 inline-flex min-h-[44px] items-center border border-mathua-blue px-4 font-mono text-[11px] text-mathua-blue"
                >
                  See what Plus includes
                </Link>
              </div>
            )}

            <div className="mt-8 hidden flex-wrap gap-2 lg:flex" role="group" aria-label="Filter exercises by queue">
              {(Object.keys(STATUS_LABEL) as StatusFilter[]).map((key) => (
                <button
                  key={key}
                  type="button"
                  aria-pressed={status === key}
                  onClick={() => setStatus(key)}
                  className={`min-h-[44px] border px-3 font-mono text-[11px] ${
                    status === key
                      ? 'border-mathua-blue text-mathua-blue'
                      : 'border-mathua-border text-mathua-secondary hover:text-mathua-primary'
                  }`}
                >
                  {STATUS_LABEL[key]}
                  {key === 'review' && reviewCount > 0 ? ` (${reviewCount})` : ''}
                </button>
              ))}
            </div>

            <div className="mt-4 hidden flex-wrap gap-2 lg:flex" role="group" aria-label="Filter exercises by domain">
              <button
                type="button"
                aria-pressed={domain === 'all'}
                onClick={() => setDomain('all')}
                className={`min-h-[44px] border px-3 font-mono text-[11px] ${
                  domain === 'all'
                    ? 'border-mathua-blue text-mathua-blue'
                    : 'border-mathua-border text-mathua-secondary hover:text-mathua-primary'
                }`}
              >
                All domains
              </button>
              {DOMAIN_ORDER.filter((d) => (domainCounts[d] ?? 0) > 0).map((d) => {
                const total = domainCounts[d] ?? 0
                const solved = isSampler
                  ? 0
                  : exercises.filter((e) => e.domain === d && rollup[e.id]?.last_score === 100).length
                return (
                  <button
                    key={d}
                    type="button"
                    aria-pressed={domain === d}
                    onClick={() => setDomain(d)}
                    className={`min-h-[44px] border px-3 font-mono text-[11px] ${
                      domain === d
                        ? 'border-mathua-blue text-mathua-blue'
                        : 'border-mathua-border text-mathua-secondary hover:text-mathua-primary'
                    }`}
                  >
                    {DOMAIN_LABELS[d] ?? d}{' '}
                    <span className="text-mathua-muted">
                      {isSampler ? total : `${solved}/${total}`}
                    </span>
                  </button>
                )
              })}
            </div>

            <div className="mt-4 hidden flex-wrap gap-2 lg:flex" role="group" aria-label="Filter exercises by kind">
              {(['all', 'assumption_identification', 'counterexample_selection', 'proof_order'] as const).map((kind) => (
                <button
                  key={kind}
                  type="button"
                  aria-pressed={filter === kind}
                  onClick={() => setFilter(kind)}
                  className={`min-h-[44px] border px-3 font-mono text-[11px] ${
                    filter === kind
                      ? 'border-mathua-blue text-mathua-blue'
                      : 'border-mathua-border text-mathua-secondary hover:text-mathua-primary'
                  }`}
                >
                  {kind === 'all' ? 'All' : reasoningKindLabel(kind)}{' '}
                  <span className="text-mathua-muted">{counts.get(kind) ?? 0}</span>
                </button>
              ))}
            </div>

            <div className="sticky top-0 z-20 -mx-4 mt-6 border-y border-mathua-border bg-mathua-bg px-4 py-2 lg:hidden">
              <div className="flex gap-2">
                <button
                  type="button"
                  aria-haspopup="dialog"
                  aria-expanded={sheet === 'queue'}
                  onClick={() => setSheet('queue')}
                  className="min-h-[44px] flex-1 border border-mathua-border px-2 font-mono text-[11px] text-mathua-primary"
                >
                  {STATUS_LABEL[status]}
                </button>
                <button
                  type="button"
                  aria-haspopup="dialog"
                  aria-expanded={sheet === 'domain'}
                  onClick={() => setSheet('domain')}
                  className="min-h-[44px] flex-1 border border-mathua-border px-2 font-mono text-[11px] text-mathua-primary"
                >
                  {domain === 'all' ? 'All domains' : (DOMAIN_LABELS[domain] ?? domain)}
                </button>
                <button
                  type="button"
                  aria-haspopup="dialog"
                  aria-expanded={sheet === 'kind'}
                  onClick={() => setSheet('kind')}
                  className="min-h-[44px] flex-1 border border-mathua-border px-2 font-mono text-[11px] text-mathua-primary"
                >
                  {filter === 'all' ? 'All kinds' : reasoningKindLabel(filter)}
                </button>
              </div>
            </div>

            {sheet && (
              <div className="fixed inset-0 z-40 lg:hidden" role="dialog" aria-modal="true" aria-label={`Filter by ${sheet}`}>
                <button
                  type="button"
                  aria-label="Close filters"
                  onClick={() => setSheet(null)}
                  className="absolute inset-0 w-full bg-black/40"
                />
                <div className="absolute inset-x-0 bottom-0 max-h-[70vh] overflow-y-auto border-t border-mathua-border bg-mathua-bg p-4 pb-6">
                  <div className="flex items-center justify-between">
                    <p className="font-mono text-[10px] uppercase tracking-[0.15em] text-mathua-muted">
                      {sheet === 'queue' ? 'Queue' : sheet === 'domain' ? 'Domain' : 'Kind'}
                    </p>
                    <button
                      type="button"
                      onClick={() => setSheet(null)}
                      className="min-h-[44px] px-2 font-mono text-[11px] text-mathua-secondary"
                    >
                      Close
                    </button>
                  </div>
                  <div className="mt-1 space-y-1">
                    {sheet === 'queue' &&
                      (Object.keys(STATUS_LABEL) as StatusFilter[]).map((key) => (
                        <button
                          key={key}
                          type="button"
                          aria-pressed={status === key}
                          onClick={() => {
                            setStatus(key)
                            setSheet(null)
                          }}
                          className={`flex min-h-[44px] w-full items-center justify-between border px-3 font-mono text-[11px] ${
                            status === key
                              ? 'border-mathua-blue text-mathua-blue'
                              : 'border-mathua-border text-mathua-secondary'
                          }`}
                        >
                          <span>{STATUS_LABEL[key]}</span>
                          <span className="text-mathua-muted">
                            {key === 'review' && reviewCount > 0 ? reviewCount : ''}
                          </span>
                        </button>
                      ))}
                    {sheet === 'domain' && (
                      <>
                        <button
                          type="button"
                          aria-pressed={domain === 'all'}
                          onClick={() => {
                            setDomain('all')
                            setSheet(null)
                          }}
                          className={`flex min-h-[44px] w-full items-center justify-between border px-3 font-mono text-[11px] ${
                            domain === 'all'
                              ? 'border-mathua-blue text-mathua-blue'
                              : 'border-mathua-border text-mathua-secondary'
                          }`}
                        >
                          <span>All domains</span>
                        </button>
                        {DOMAIN_ORDER.filter((d) => (domainCounts[d] ?? 0) > 0).map((d) => {
                          const total = domainCounts[d] ?? 0
                          const solved = isSampler
                            ? 0
                            : exercises.filter((e) => e.domain === d && rollup[e.id]?.last_score === 100).length
                          return (
                            <button
                              key={d}
                              type="button"
                              aria-pressed={domain === d}
                              onClick={() => {
                                setDomain(d)
                                setSheet(null)
                              }}
                              className={`flex min-h-[44px] w-full items-center justify-between border px-3 font-mono text-[11px] ${
                                domain === d
                                  ? 'border-mathua-blue text-mathua-blue'
                                  : 'border-mathua-border text-mathua-secondary'
                              }`}
                            >
                              <span>{DOMAIN_LABELS[d] ?? d}</span>
                              <span className="text-mathua-muted">{isSampler ? total : `${solved}/${total}`}</span>
                            </button>
                          )
                        })}
                      </>
                    )}
                    {sheet === 'kind' &&
                      (['all', 'assumption_identification', 'counterexample_selection', 'proof_order'] as const).map((kind) => (
                        <button
                          key={kind}
                          type="button"
                          aria-pressed={filter === kind}
                          onClick={() => {
                            setFilter(kind)
                            setSheet(null)
                          }}
                          className={`flex min-h-[44px] w-full items-center justify-between border px-3 font-mono text-[11px] ${
                            filter === kind
                              ? 'border-mathua-blue text-mathua-blue'
                              : 'border-mathua-border text-mathua-secondary'
                          }`}
                        >
                          <span>{kind === 'all' ? 'All kinds' : reasoningKindLabel(kind)}</span>
                          <span className="text-mathua-muted">{counts.get(kind) ?? 0}</span>
                        </button>
                      ))}
                  </div>
                </div>
              </div>
            )}

            {conceptFilter && (
              <div className="mt-4 flex flex-wrap items-center gap-2 border border-mathua-border bg-mathua-surface px-3 py-2">
                <span className="font-mono text-[11px] text-mathua-primary">
                  Showing exercises for {conceptLabel}
                </span>
                <button
                  type="button"
                  onClick={() => {
                    setConceptFilter('')
                    setConceptLabel('')
                  }}
                  className="min-h-[44px] border border-mathua-border px-3 font-mono text-[11px] text-mathua-secondary hover:text-mathua-primary"
                >
                  Show all
                </button>
              </div>
            )}

            <div className="mt-6 grid gap-6 lg:grid-cols-[minmax(0,22rem)_minmax(0,1fr)]">
              <section aria-label="Selected exercise" className="order-1 min-w-0 lg:order-2">
                {selected && proof ? (
                  <article
                    ref={detailRef}
                    aria-labelledby="reasoning-detail-title"
                    className="scroll-mt-24 border border-mathua-border bg-mathua-surface p-4 sm:p-6"
                  >
                    <p className="font-mono text-[10px] uppercase tracking-[0.15em] text-mathua-muted">
                      {DOMAIN_LABELS[selected.domain] ?? selected.domain} · {reasoningKindLabel(selected.kind)} · {selected.concept_label}
                    </p>
                    <h2
                      id="reasoning-detail-title"
                      ref={headingRef}
                      tabIndex={-1}
                      className="mt-2 font-serif text-2xl leading-tight text-mathua-primary focus:outline-none"
                    >
                      {selected.title}
                    </h2>
                    <p className="mt-1 font-mono text-[10px] text-mathua-secondary">
                      KP {selected.kp_ordinal}: {selected.kp_label}
                    </p>
                    <div className="mt-3 font-mono text-[12px] leading-6 text-mathua-primary">
                      <KatexContent>{selected.prompt}</KatexContent>
                    </div>
                    <p className="mt-2 font-mono text-[11px] leading-5 text-mathua-secondary">
                      {REASONING_KIND_HINT[selected.kind]}
                    </p>
                    <Link
                      href={`/learn?concept=${encodeURIComponent(selected.concept_id)}`}
                      className="mt-2 inline-flex min-h-[44px] items-center font-mono text-[11px] text-mathua-blue underline"
                    >
                      Open {selected.concept_label} in Learn
                    </Link>

                    <div className="mt-5">
                      <ProofInput
                        proof={proof}
                        order={order}
                        onChange={changeOrder}
                        disabled={busy}
                        allowAside={false}
                      />
                    </div>

                    <div className="mt-5 flex flex-wrap items-center gap-2">
                      <button
                        type="button"
                        onClick={submit}
                        disabled={busy || !rawAnswer}
                        className="min-h-[44px] border border-mathua-blue px-4 font-mono text-[11px] text-mathua-blue hover:bg-mathua-blue-faint disabled:cursor-default disabled:opacity-40"
                      >
                        {busy ? 'Checking' : 'Submit answer'}
                      </button>
                      <button
                        type="button"
                        onClick={reset}
                        disabled={busy}
                        className="min-h-[44px] border border-mathua-border px-4 font-mono text-[11px] text-mathua-secondary hover:text-mathua-primary disabled:opacity-40"
                      >
                        Reset
                      </button>
                      {!isSampler && (
                        <button
                          type="button"
                          onClick={() => setSocraticOpen((open) => !open)}
                          aria-expanded={socraticOpen}
                          className={`min-h-[44px] border px-4 font-mono text-[11px] transition-colors ${
                            socraticOpen
                              ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-blue'
                              : 'border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue'
                          }`}
                        >
                          {socraticOpen ? 'Hide Socratic coach' : 'Talk it through'}
                        </button>
                      )}
                      <button
                        type="button"
                        role="switch"
                        aria-checked={socraticMode}
                        onClick={toggleSocraticMode}
                        className="ml-auto min-h-[36px] border border-mathua-border px-3 font-mono text-[10px] uppercase tracking-wide text-mathua-muted hover:border-mathua-blue hover:text-mathua-primary"
                      >
                        Socratic hints: {socraticMode ? 'On' : 'Off'}
                      </button>
                    </div>

                    {submitError && (
                      <p role="alert" className="mt-4 font-mono text-[11px] text-mathua-primary">
                        {submitError}
                      </p>
                    )}

                    {result && (
                      <div
                        ref={resultRef}
                        role="status"
                        aria-live="polite"
                        aria-atomic="true"
                        tabIndex={-1}
                        className="mt-5 border border-mathua-border bg-mathua-bg p-4 focus:outline-none"
                      >
                        <div className="flex flex-wrap items-baseline gap-3">
                          <span className={`font-mono text-[11px] uppercase tracking-[0.12em] ${result.correct ? 'text-mathua-blue' : 'text-mathua-primary'}`}>
                            {result.correct ? 'Correct' : 'Not yet'}
                          </span>
                          <span className="font-mono text-[11px] text-mathua-secondary">
                            {result.score} / 100
                          </span>
                        </div>
                        <div className="mt-2 font-mono text-[11px] leading-5 text-mathua-primary">
                          <KatexContent>{result.feedback}</KatexContent>
                        </div>
                        {result.socratic_hint && !result.correct && (
                          <div className="mt-3 border border-mathua-blue bg-mathua-blue-faint p-3">
                            <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-blue">
                              Guiding question
                            </p>
                            <div className="mt-1 font-mono text-[11px] leading-5 text-mathua-primary">
                              <KatexContent>{result.socratic_hint}</KatexContent>
                            </div>
                          </div>
                        )}
                        {result.explanation && (
                          <div className="mt-3 border-t border-mathua-border pt-3 font-mono text-[11px] leading-5 text-mathua-secondary">
                            <KatexContent>{result.explanation}</KatexContent>
                          </div>
                        )}
                        {result.correct && (
                          <button
                            type="button"
                            onClick={nextExercise}
                            className="mt-4 min-h-[44px] border border-mathua-blue px-4 font-mono text-[11px] text-mathua-blue hover:bg-mathua-blue-faint"
                          >
                            Next exercise
                          </button>
                        )}
                      </div>
                    )}

                    {socraticOpen && !isSampler && (
                      <SocraticCoach
                        surface="reasoning"
                        contextKey={`${selected.id}:${result?.attempt_id ?? 'open'}`}
                        heading="Socratic coach"
                        exerciseId={selected.id}
                        lastSubmission={lastSubmission}
                        onClose={() => setSocraticOpen(false)}
                      />
                    )}

                    <p className="mt-5 border-t border-mathua-border pt-3 font-mono text-[10px] leading-5 text-mathua-muted">
                      Built on {selected.origin.source_title}. {selected.origin.note}
                      {selected.origin.source_url && (
                        <>
                          {' '}
                          <a
                            href={selected.origin.source_url}
                            target="_blank"
                            rel="noreferrer"
                            className="text-mathua-blue underline"
                          >
                            Source
                          </a>
                        </>
                      )}
                    </p>
                  </article>
                ) : (
                  <div className="border border-mathua-border bg-mathua-surface p-6 font-mono text-xs text-mathua-secondary">
                    Choose an exercise from the list.
                  </div>
                )}
              </section>

              <section aria-label="Exercises" className="order-2 space-y-2 lg:order-1">
                {visible.length === 0 ? (
                  isSampler ? (
                    <div className="border border-mathua-border bg-mathua-blue-faint p-4">
                      <p className="font-mono text-[11px] uppercase tracking-[0.12em] text-mathua-blue">
                        Mathua Plus
                      </p>
                      <p className="mt-2 font-mono text-[11px] leading-5 text-mathua-primary">
                        {conceptFilter
                          ? `${conceptLabel || 'This concept'} is part of Mathua Plus.`
                          : domain !== 'all'
                            ? `${DOMAIN_LABELS[domain] ?? domain} has ${domainCounts[domain] ?? 0} drills in Mathua Plus.`
                            : 'This view is part of Mathua Plus.'}
                      </p>
                      <div className="mt-3 flex flex-wrap gap-2">
                        <button
                          type="button"
                          onClick={() => {
                            setDomain('all')
                            setFilter('all')
                            setConceptFilter('')
                            setConceptLabel('')
                            setStatus('all')
                          }}
                          className="min-h-[44px] border border-mathua-blue px-4 font-mono text-[11px] text-mathua-blue hover:bg-mathua-surface"
                        >
                          View the 3 free preview exercises
                        </button>
                        <Link
                          href="/upgrade"
                          className="inline-flex min-h-[44px] items-center border border-mathua-border px-4 font-mono text-[11px] text-mathua-secondary hover:text-mathua-primary"
                        >
                          Compare Free and Plus
                        </Link>
                      </div>
                    </div>
                  ) : (
                    <p className="border border-mathua-border bg-mathua-surface p-4 font-mono text-[11px] text-mathua-secondary">
                      No exercise matches these filters.
                    </p>
                  )
                ) : (
                  visible.map((exercise) => {
                    const active = exercise.id === selectedID
                    const row = rollup[exercise.id]
                    return (
                      <button
                        key={exercise.id}
                        type="button"
                        onClick={() => selectExercise(exercise.id)}
                        aria-current={active ? 'true' : undefined}
                        className={`block w-full border px-3 py-3 text-left focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-mathua-blue ${
                          active
                            ? 'border-mathua-blue bg-mathua-blue-faint'
                            : 'border-mathua-border bg-mathua-surface hover:border-mathua-blue'
                        }`}
                      >
                        <span className="flex items-baseline justify-between gap-2 font-mono text-[10px] uppercase tracking-[0.12em] text-mathua-muted">
                          <span>{DOMAIN_LABELS[exercise.domain] ?? exercise.domain} · {reasoningKindLabel(exercise.kind)}</span>
                          <span className={statusOf(exercise.id) === 'solved' ? 'text-mathua-blue' : 'text-mathua-secondary'}>
                            {statusTag(exercise.id)}
                          </span>
                        </span>
                        <span className="mt-1 block font-serif text-[15px] leading-snug text-mathua-primary">
                          {exercise.title}
                        </span>
                        <span className="mt-1 block font-mono text-[10px] text-mathua-secondary">
                          {exercise.concept_label} · KP {exercise.kp_ordinal}
                          {row && row.attempts > 0 ? ` · best ${row.best_score} / 100` : ''}
                        </span>
                      </button>
                    )
                  })
                )}
              </section>


            </div>

            <section aria-label="Reasoning summary by concept" className="mt-10">
              <h2 className="font-mono text-[11px] uppercase tracking-[0.15em] text-mathua-muted">
                By concept
              </h2>
              {summary.length === 0 ? (
                <p className="mt-3 font-mono text-[11px] text-mathua-secondary">
                  Submit an exercise to start a per-concept summary.
                </p>
              ) : (
                <ul className="mt-3 divide-y divide-mathua-border border border-mathua-border bg-mathua-surface">
                  {summary.map((row) => (
                    <li key={row.concept_id} className="flex flex-wrap items-baseline gap-x-4 gap-y-1 px-4 py-3">
                      <span className="font-mono text-[11px] text-mathua-primary">
                        {conceptLabelFor(row.concept_id)}
                      </span>
                      <span className="font-mono text-[10px] text-mathua-secondary">
                        {row.attempts} {row.attempts === 1 ? 'attempt' : 'attempts'}
                      </span>
                      <span className="font-mono text-[10px] text-mathua-secondary">
                        Best {row.best_score} / 100
                      </span>
                      <span className="ml-auto font-mono text-[10px] text-mathua-muted" title={row.last_attempt}>
                        {row.last_attempt.slice(0, 10)} UTC
                      </span>
                    </li>
                  ))}
                </ul>
              )}
            </section>

            <section aria-label="Recent reasoning attempts" className="mt-10">
              <h2 className="font-mono text-[11px] uppercase tracking-[0.15em] text-mathua-muted">
                Recent attempts
              </h2>
              {historyError && (
                <p role="alert" className="mt-3 font-mono text-[11px] text-mathua-secondary">
                  {historyError}
                </p>
              )}
              {history.length === 0 ? (
                <p className="mt-3 font-mono text-[11px] text-mathua-secondary">
                  No attempts yet. A submitted answer appears here and nowhere in your mastery record.
                </p>
              ) : (
                <ul className="mt-3 divide-y divide-mathua-border border border-mathua-border bg-mathua-surface">
                  {history.slice(0, 10).map((attempt) => (
                    <li key={attempt.attempt_id} className="flex flex-wrap items-baseline gap-x-3 gap-y-1 px-4 py-3">
                      <span className="font-mono text-[11px] text-mathua-primary">
                        {titleFor(attempt.exercise_id)}
                      </span>
                      <span className="font-mono text-[11px] text-mathua-secondary">
                        {attempt.score} / 100
                      </span>
                      <span className={`font-mono text-[10px] uppercase tracking-[0.12em] ${attempt.correct ? 'text-mathua-blue' : 'text-mathua-muted'}`}>
                        {attempt.correct ? 'correct' : 'not yet'}
                      </span>
                      <span className="ml-auto font-mono text-[10px] text-mathua-muted" title={attempt.created_at}>
                        {attempt.created_at.slice(0, 16).replace('T', ' ')} UTC
                      </span>
                      <div className="w-full font-mono text-[10px] leading-5 text-mathua-secondary">
                        <KatexContent>{attempt.feedback}</KatexContent>
                      </div>
                    </li>
                  ))}
                </ul>
              )}
            </section>
          </>
        )}
      </main>
      <Footer />
      <BottomTabs />
    </>
  )
}
