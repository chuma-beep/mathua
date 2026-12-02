'use client'

import { useEffect, useMemo, useRef, useState } from 'react'
import Link from 'next/link'
import Header from '../../components/Header'
import Footer from '../../components/Footer'
import BottomTabs from '../../components/BottomTabs'
import SectionHeader from '../../components/SectionHeader'
import Loading from '../../components/Loading'
import ProofInput, { proofInitialOrder, proofAnswerForOrder } from '../../components/proof/ProofInput'
import {
  getErrorMessage,
  listReasoningAttempts,
  listReasoningExercises,
  submitReasoningAttempt,
  type ProofSubmission,
  type ReasoningAttemptRes,
  type ReasoningExercise,
  type ReasoningKind,
  type ReasoningSummaryRes,
} from '../../lib/api'
import { useAuthState } from '../../hooks/useAuthState'
import {
  REASONING_KIND_HINT,
  reasoningKindLabel,
  reasoningProofItem,
} from '../../lib/reasoning'

// The Reasoning Lab.
//
// This surface is deliberately not a study session. It serves a fixed, original
// catalogue mapped to the canonical data-structures-and-algorithms concepts, and
// an answer writes only a reasoning_attempts row: no XP, no mastery, no streak,
// no review schedule. The server never sends the answer key, so the browser
// cannot render or store it.

export default function ReasoningPage() {
  const { loggedIn } = useAuthState()
  const [exercises, setExercises] = useState<ReasoningExercise[]>([])
  const [history, setHistory] = useState<ReasoningAttemptRes[]>([])
  const [summary, setSummary] = useState<ReasoningSummaryRes[]>([])
  const [loading, setLoading] = useState(true)
  const [loadError, setLoadError] = useState('')
  const [requiresPlus, setRequiresPlus] = useState(false)
  const [historyError, setHistoryError] = useState('')
  const [filter, setFilter] = useState<'all' | ReasoningKind>('all')
  const [selectedID, setSelectedID] = useState('')
  const [order, setOrder] = useState<string[]>([])
  const [result, setResult] = useState<ReasoningAttemptRes | null>(null)
  const [busy, setBusy] = useState(false)
  const [submitError, setSubmitError] = useState('')
  const [focusDetail, setFocusDetail] = useState(false)
  const headingRef = useRef<HTMLHeadingElement | null>(null)
  const detailRef = useRef<HTMLElement | null>(null)
  const resultRef = useRef<HTMLDivElement | null>(null)
  const pendingAttemptKey = useRef('')

  useEffect(() => {
    if (!loggedIn) {
      setLoading(false)
      return
    }
    let live = true
    setLoading(true)
    setLoadError('')
    setHistoryError('')
    setRequiresPlus(false)
    listReasoningExercises()
      .then((nextExercises) => {
        if (!live) return
        setExercises(nextExercises)
        setSelectedID((current) => current || nextExercises[0]?.id || '')
      })
      .catch((err) => {
        if (!live) return
        if ((err as { status?: number }).status === 403) {
          setRequiresPlus(true)
          return
        }
        setLoadError(getErrorMessage(err))
      })
      .finally(() => {
        if (live) setLoading(false)
      })
    // History is a separate request: a history failure must not hide the
    // exercises, which is the part the learner came to use.
    listReasoningAttempts()
      .then((nextHistory) => {
        if (!live) return
        setHistory(nextHistory.attempts)
        setSummary(nextHistory.summary)
      })
      .catch((err) => {
        if (live) setHistoryError(getErrorMessage(err))
      })
    return () => {
      live = false
    }
  }, [loggedIn])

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

  function selectExercise(id: string) {
    if (id === selectedID) return
    setSelectedID(id)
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

  const visible = useMemo(
    () => (filter === 'all' ? exercises : exercises.filter((e) => e.kind === filter)),
    [exercises, filter],
  )
  const counts = useMemo(() => {
    const out = new Map<string, number>()
    out.set('all', exercises.length)
    for (const e of exercises) out.set(e.kind, (out.get(e.kind) ?? 0) + 1)
    return out
  }, [exercises])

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
      const res = await submitReasoningAttempt(selected.id, submission, attemptKey())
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

  const titleFor = (exerciseID: string) =>
    exercises.find((e) => e.id === exerciseID)?.title ?? exerciseID
  const conceptLabelFor = (conceptID: string) =>
    exercises.find((e) => e.concept_id === conceptID)?.concept_label ?? conceptID

  return (
    <>
      <Header />
      <main className="mx-auto w-full max-w-6xl px-4 pb-24 pt-24 sm:px-6">
        <SectionHeader
          label="Reasoning Lab"
          title="Data structures and algorithms, by argument"
        />
        <p className="max-w-3xl font-mono text-[12px] leading-6 text-mathua-secondary">
          A catalogue of original exercises in three forms: identify the assumptions, choose the
          counterexample or order the steps of a proof. Each one is mapped to a current DSA
          concept. Answers here are recorded for your own review but award no XP, move no mastery
          and do not touch your streak or schedule.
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
        ) : requiresPlus ? (
          <div className="mt-10 max-w-2xl border border-mathua-border bg-mathua-surface p-4">
            <p className="text-sm text-mathua-primary">The Reasoning Lab is a Mathua Plus capability.</p>
            <p className="mt-2 text-sm text-mathua-muted">
              Your account keeps the complete free learning loop. Reasoning Lab adds original assumption, counterexample and proof-order exercises with a recorded history and no XP or mastery side effects.
            </p>
            <p className="mt-2 text-sm text-mathua-muted">
              Approved contributors receive every Plus capability without a subscription. Billing is not open in this build.
            </p>
            <div className="mt-4 flex flex-wrap gap-3">
              <Link href="/upgrade" className="inline-flex min-h-[44px] items-center border border-mathua-blue px-4 font-mono text-xs text-mathua-blue">
                About Mathua Plus
              </Link>
              <Link href="/learn" className="inline-flex min-h-[44px] items-center border border-mathua-border px-4 font-mono text-xs text-mathua-primary">
                Continue learning
              </Link>
            </div>
          </div>
        ) : loadError ? (
          <div role="alert" className="mt-10 border border-mathua-border bg-mathua-surface p-4 font-mono text-xs text-mathua-primary">
            {loadError}
          </div>
        ) : (
          <>
            <div className="mt-6 flex flex-wrap gap-2" role="group" aria-label="Filter exercises by kind">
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

            <div className="mt-6 grid gap-6 lg:grid-cols-[minmax(0,20rem)_minmax(0,1fr)]">
              <section aria-label="Selected exercise" className="order-1 min-w-0 lg:order-2">
                {selected && proof ? (
                  <article
                    ref={detailRef}
                    aria-labelledby="reasoning-detail-title"
                    className="scroll-mt-24 border border-mathua-border bg-mathua-surface p-4 sm:p-6"
                  >
                    <p className="font-mono text-[10px] uppercase tracking-[0.15em] text-mathua-muted">
                      {reasoningKindLabel(selected.kind)} · {selected.concept_label}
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
                    <p className="mt-3 font-mono text-[12px] leading-6 text-mathua-primary">
                      {selected.prompt}
                    </p>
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
                        <p className="mt-2 font-mono text-[11px] leading-5 text-mathua-primary">
                          {result.feedback}
                        </p>
                      </div>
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
                {visible.map((exercise) => {
                  const active = exercise.id === selectedID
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
                      <span className="block font-mono text-[10px] uppercase tracking-[0.12em] text-mathua-muted">
                        {reasoningKindLabel(exercise.kind)}
                      </span>
                      <span className="mt-1 block font-serif text-[15px] leading-snug text-mathua-primary">
                        {exercise.title}
                      </span>
                      <span className="mt-1 block font-mono text-[10px] text-mathua-secondary">
                        {exercise.concept_label} · KP {exercise.kp_ordinal}
                      </span>
                    </button>
                  )
                })}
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
                      <p className="w-full font-mono text-[10px] leading-5 text-mathua-secondary">
                        {attempt.feedback}
                      </p>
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
