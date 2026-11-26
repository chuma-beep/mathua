'use client'

import { useState, useEffect, useRef } from 'react'
import Link from 'next/link'
import { toast } from 'sonner'
import KatexContent from '../../components/KatexContent'
import Loading from '../../components/Loading'
import SectionHeader from '../../components/SectionHeader'
import BriefingCard, { REVIEW_BRIEFING } from '../../components/BriefingCard'
import ReportButton from '../../components/ReportButton'
import { getErrorStatus, proofOrderSubmission, startReviewSession, submitReviewAnswer, type ProofItem } from '../../lib/api'
import { formatForGradingType, type AnswerFormat } from '../../lib/answerFormat'
import ChoiceOptions from '../../components/ChoiceOptions'
import ProofOrderInput from '../../components/proof/ProofOrderInput'
import { stemWithoutChoices } from '../../lib/choices'
import SubmitErrorBlock, { toSubmitError, type SubmitError } from '../../components/SubmitErrorBlock'
import XPAdjustmentNote from '../../components/XPAdjustmentNote'
import XPTaskSummary from '../../components/XPTaskSummary'
import { MathAnswerInput, type MathFocusHandle } from '@/components/math/MathInput'
import { focusClearOfTabs } from '../../lib/focusClearOfTabs'

type Phase = 'loading' | 'intro' | 'run' | 'done'

// Due-review runner: each run pulls only concepts whose memory is fading
// (POST /api/reviews/session → /api/reviews/answer). Self-contained so the
// review page only mounts it.
export default function ReviewHost() {
  const [phase, setPhase] = useState<Phase>('intro')
  const [loading, setLoading] = useState(false)

  const reviewSessionId = useRef('')
  const reviewInputRef = useRef<MathFocusHandle | null>(null)
  const reviewShownAt = useRef<number | null>(null)
  const reviewConceptId = useRef('')
  const reviewGradingType = useRef('')
  const reviewAttemptId = useRef('')

  const [reviewQuestion, setReviewQuestion] = useState('')
  const [reviewConceptName, setReviewConceptName] = useState('')
  const [reviewConcept, setReviewConcept] = useState('')
  const [reviewCount, setReviewCount] = useState(0)
  const [reviewAnswerInput, setReviewAnswerInput] = useState('')
  const [reviewProof, setReviewProof] = useState<ProofItem | null>(null)
  const [reviewOrder, setReviewOrder] = useState<string[]>([])
  const [reviewLastResult, setReviewLastResult] = useState<{ correct: boolean; feedback: string; explanation?: string; diagnosis?: string; xp?: number; xpAdjustment?: number; xpNote?: string; xpSource?: string; score?: number } | null>(null)
  const [reviewAccuracy, setReviewAccuracy] = useState({ correct: 0, total: 0 })
  const [reviewXp, setReviewXp] = useState(0)
  const [reviewAnswerXp, setReviewAnswerXp] = useState(0)
  const [reviewAdjustment, setReviewAdjustment] = useState(0)
  const [reviewAdjustmentNote, setReviewAdjustmentNote] = useState('')
  const [reviewAdjustmentSource, setReviewAdjustmentSource] = useState('')
  const [submitError, setSubmitError] = useState<SubmitError | null>(null)
  const [finished, setFinished] = useState(false)
  const [empty, setEmpty] = useState(false)
  const [answerFormat, setAnswerFormat] = useState<AnswerFormat>(() => formatForGradingType())
  // Next question staged from the submit response, revealed by goNext(),
  // never fetched. Cleared on advance, so double-press is a no-op.
  const pendingReviewNext = useRef<{
    question: string
    conceptId: string
    conceptName: string
    attemptId: string
    gradingType: string
    proof: ProofItem | null
  } | null>(null)

  async function startReview() {
    setPhase('loading')
    setLoading(true)
    try {
      const res = await startReviewSession()
      if (!res.question) {
        setEmpty(true)
        setPhase('done')
        return
      }
      reviewSessionId.current = res.session_id
      setReviewQuestion(res.question.question)
      reviewConceptId.current = res.question.concept_id
      setReviewConceptName(res.question.concept_name)
      setReviewConcept(res.question.concept_id)
      reviewAttemptId.current = res.question.attempt_id ?? ''
      reviewShownAt.current = Date.now()
      setAnswerFormat(formatForGradingType(res.question.grading_type))
    reviewGradingType.current = res.question.grading_type
      setReviewCount(1)
      setReviewAccuracy({ correct: 0, total: 0 })
      setReviewXp(0)
      setReviewAnswerXp(0)
      setReviewAdjustment(0)
      setReviewAdjustmentNote('')
      setReviewAdjustmentSource('')
      setReviewLastResult(null)
      applyProofQuestion(res.question.proof ?? null)
      setEmpty(false)
      pendingReviewNext.current = null
      setSubmitError(null)
      setFinished(false)
      setPhase('run')
    } catch {
      toast.error('Review failed to start, try again.')
      setPhase('intro')
    } finally {
      setLoading(false)
    }
  }

  // A proof question is answered by ordering its steps, so the answer field is
  // never empty and Check is live from the first render. The payload is the
  // public statements only; the key never reaches this component.
  function applyProofQuestion(proof: ProofItem | null) {
    setReviewProof(proof)
    if (!proof?.steps?.length) {
      setReviewOrder([])
      setReviewAnswerInput('')
      return
    }
    const ids = proof.steps.map(step => step.id)
    setReviewOrder(ids)
    setReviewAnswerInput(proofOrderSubmission(ids))
  }

  // The review starts from the intro screen, not on mount, timing and
  // question reveal begin at Start, so the briefing costs nothing.
  useEffect(() => {
    if (phase === 'run' && !reviewLastResult && reviewQuestion) reviewInputRef.current?.focus()
  }, [phase, reviewLastResult, reviewQuestion])

  async function submitReviewFn() {
    if (!reviewAnswerInput.trim()) return
    setLoading(true)
    setSubmitError(null)
    try {
      const answer = reviewAnswerInput.trim()
      const elapsed = Math.max(0.5, (Date.now() - (reviewShownAt.current ?? Date.now())) / 1000)
      const data = await submitReviewAnswer(reviewSessionId.current, answer, elapsed, reviewAttemptId.current)
      // Grader unavailable: never counts as a miss; ask the student to retry.
      if (data.result?.ungraded) {
        setSubmitError({ message: 'Grading is temporarily unavailable, please try again.' })
        setLoading(false)
        return
      }
      const correct = data.result?.correct || false
      const feedback = data.result?.feedback || (correct ? 'Correct!' : 'Not quite.')
      const xp = data.result?.xp ?? 0
      const xpAdjustment = data.result?.xp_adjustment ?? 0
      setReviewAccuracy(prev => ({ correct: prev.correct + (correct ? 1 : 0), total: prev.total + 1 }))
      setReviewXp(prev => prev + xp + xpAdjustment)
      setReviewAnswerXp(prev => prev + xp)
      setReviewAdjustment(prev => prev + xpAdjustment)
      if (data.result?.xp_note) setReviewAdjustmentNote(data.result.xp_note)
      if (data.result?.xp_source) setReviewAdjustmentSource(data.result.xp_source)
      setReviewLastResult({ correct, feedback, explanation: data.result?.explanation, diagnosis: data.result?.diagnosis, xp, xpAdjustment, xpNote: data.result?.xp_note, xpSource: data.result?.xp_source, score: data.result?.score })
      if (data.done) {
        setFinished(true)
        setTimeout(() => {
          setPhase('done')
          setLoading(false)
        }, 800)
        return
      }
      // Manual advance: stage the prefetched next question, reveal on Next.
      pendingReviewNext.current = {
        question: data.next_question.question,
        conceptId: data.next_question.concept_id,
        conceptName: data.next_question.concept_name,
        attemptId: data.next_question.attempt_id ?? '',
        gradingType: data.next_question.grading_type ?? '',
        proof: data.next_question.proof ?? null,
      }
      setLoading(false)
    } catch (e) {
      // A 409 means the server no longer has this run. A retry cannot help:
      // the answer was not recorded, and the only way forward is a fresh run.
      if (getErrorStatus(e) === 409) {
        setSubmitError({
          headline: 'This review session is no longer active.',
          message: 'The server did not record this answer. Restart the review to continue.',
          status: 409,
        })
        setLoading(false)
        return
      }
      setSubmitError(toSubmitError(e, 'Failed to submit review answer.'))
      setLoading(false)
    }
  }

  function applyReviewQuestion(question: string, cid: string, name: string, attemptId: string, gradingType: string, proof: ProofItem | null) {
    setReviewQuestion(question)
    reviewConceptId.current = cid
    reviewShownAt.current = Date.now()
    setReviewConceptName(name)
    setReviewConcept(cid)
    reviewAttemptId.current = attemptId
    setAnswerFormat(formatForGradingType(gradingType))
    reviewGradingType.current = gradingType
    setReviewCount(prev => prev + 1)
    setReviewLastResult(null)
    applyProofQuestion(proof)
    setSubmitError(null)
  }

  function restartReview() {
    setSubmitError(null)
    setFinished(false)
    setEmpty(false)
    void startReview()
  }

  function goNext() {
    const staged = pendingReviewNext.current
    if (!staged) return
    pendingReviewNext.current = null
    applyReviewQuestion(staged.question, staged.conceptId, staged.conceptName, staged.attemptId, staged.gradingType, staged.proof)
  }

  if (phase === 'intro') {
    return (
      <>
        <SectionHeader label="Review" title="Due for review" />
        <div className="max-w-2xl mx-auto min-w-0 overflow-hidden px-2 sm:px-0">
          <BriefingCard eyebrow="Before you start" items={REVIEW_BRIEFING} />
          <div className="mt-6 text-center">
            <button
              type="button"
              onClick={() => { void startReview() }}
              disabled={loading}
              className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-8 font-medium text-sm disabled:opacity-50"
            >
              Start review →
            </button>
          </div>
        </div>
      </>
    )
  }

  if (phase === 'loading') {
    return (
      <div className="py-20 text-center">
        <Loading label="LOADING REVIEW" />
      </div>
    )
  }

  if (phase === 'done') {
    return (
      <div className="max-w-2xl mx-auto text-center">
        {empty ? (
          <>
            <SectionHeader label="Review" title="All caught up" />
            <p className="font-mono text-sm text-mathua-secondary mt-4">Nothing is due for review right now. New reviews appear here as memories fade.</p>
            <div className="mt-6 flex gap-3 justify-center">
              {/* A review run is a Learn sub-mode that has finished. Sending
                  the learner into the reference library at that point is the
                  exact confusion this app is trying to avoid, so both exits go
                  back to doing. */}
              <Link href="/learn" className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-8 text-sm inline-flex items-center">Answer more questions →</Link>
              <Link href="/profile" className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none h-12 px-8 text-sm inline-flex items-center">Back to Profile →</Link>
            </div>
          </>
        ) : (
          <>
            <SectionHeader label="Review complete" title={`${reviewAccuracy.correct}/${reviewAccuracy.total} correct`} />
            <p className="font-mono text-sm text-mathua-secondary mt-4">Reviews record progress like practice{reviewXp !== 0 ? ` · ${reviewXp > 0 ? '+' : ''}${reviewXp} XP this run` : ''}.</p>
            <XPTaskSummary
              answerXP={reviewAnswerXp}
              adjustment={reviewAdjustment}
              note={reviewAdjustmentNote}
              source={reviewAdjustmentSource}
              className="mt-4 text-left"
            />
            <div className="mt-6 flex gap-3 justify-center">
              <button type="button" onClick={restartReview} className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-8 text-sm">Review again →</button>
              <Link href="/profile" className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none h-12 px-8 text-sm inline-flex items-center">Back to Profile →</Link>
            </div>
            <div className="mt-3 text-center">
              <Link href="/history" className="font-mono text-xs text-mathua-muted hover:text-mathua-primary">Every question you&apos;ve answered →</Link>
            </div>
          </>
        )}
      </div>
    )
  }

  return (
    <>
      <SectionHeader label={`Review question ${reviewCount}`} title={reviewConceptName} />
      <div className="max-w-2xl mx-auto min-w-0 overflow-hidden px-2 sm:px-0">
        <div className="mb-4 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs font-mono text-mathua-muted justify-center">
          <span className={reviewAccuracy.correct / Math.max(reviewAccuracy.total, 1) >= 0.7 ? 'text-mathua-green' : ''}>{reviewAccuracy.correct}/{reviewAccuracy.total} correct</span>
          {reviewXp !== 0 ? <span className={reviewXp > 0 ? 'text-yellow-400' : 'text-mathua-red'}>{reviewXp > 0 ? '+' : ''}{reviewXp} XP</span> : null}
          {reviewConcept ? (
            <Link href={`/learn?concept=${encodeURIComponent(reviewConcept)}`} className="text-mathua-blue hover:underline">
              Read the lesson →
            </Link>
          ) : null}
        </div>
        <div className={`bg-mathua-surface border rounded-none p-4 sm:p-6 mb-6 transition-colors w-full max-w-full min-w-0 overflow-hidden ${reviewLastResult ? (reviewLastResult.correct ? 'border-mathua-green-faint' : 'border-mathua-red-faint') : 'border-mathua-border'}`}>
          <div className="bg-mathua-code border border-mathua-border rounded-none p-4 sm:p-6 text-center mb-4">
            <KatexContent className="text-mathua-primary text-lg font-mono font-light whitespace-pre-wrap break-words">{reviewProof ? reviewProof.prompt : stemWithoutChoices(reviewQuestion)}</KatexContent>
          </div>
          {!reviewProof ? <ChoiceOptions question={reviewQuestion} value={reviewAnswerInput} onPick={setReviewAnswerInput} disabled={loading} /> : null}
          {!reviewLastResult ? (
            <>
              <form onSubmit={e => { e.preventDefault(); void submitReviewFn() }} className={`flex gap-3 min-w-0 ${reviewProof ? 'flex-col' : 'flex-col sm:flex-row'}`}>
                {reviewProof ? (
                  <ProofOrderInput
                    steps={reviewProof.steps ?? []}
                    order={reviewOrder}
                    onChange={ids => { setReviewOrder(ids); setReviewAnswerInput(proofOrderSubmission(ids)) }}
                    disabled={loading}
                  />
                ) : (
                  <>
                    <label htmlFor="review-answer" className="sr-only">Your answer</label>
                    <MathAnswerInput
                      id="review-answer"
                      value={reviewAnswerInput}
                      onChange={setReviewAnswerInput}
                      onSubmit={() => void submitReviewFn()}
                      gradingType={reviewGradingType.current}
                      conceptId={reviewConceptId.current}
                      disabled={loading}
                      status={reviewLastResult ? (reviewLastResult.correct ? 'correct' : 'incorrect') : 'default'}
                      inputMode={answerFormat.inputMode}
                      placeholder="Your answer..."
                      className="sm:flex-1"
                      focusRef={reviewInputRef}
                    />
                  </>
                )}
                <button type="submit" disabled={!reviewAnswerInput.trim() || loading} className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-6 font-medium text-sm disabled:opacity-50 shrink-0 w-auto self-end sm:self-auto">Check Answer</button>
              </form>
              {!reviewProof ? (
                <div className="mt-2 flex items-center justify-between gap-2">
                  <p className="font-mono text-[11px] text-mathua-muted">{answerFormat.hint}</p>
                </div>
              ) : null}
              <div className="mt-2 flex justify-end">
                <ReportButton
                  key={`rev-${reviewCount}-${reviewAttemptId.current || reviewQuestion}`}
                  conceptId={reviewConceptId.current}
                  kind="question"
                  question={reviewQuestion}
                  source="review"
                  sessionId={reviewSessionId.current}
                  attemptId={reviewAttemptId.current}
                  answerGiven={reviewAnswerInput}
                  gradingType={reviewGradingType.current}
                  answerHint={answerFormat.hint}
                  answerInputMode={answerFormat.inputMode}
                />
              </div>
            </>
          ) : (
            <div className="animate-fadeIn">
              <p className={`text-base font-medium mb-2 text-center ${reviewLastResult.correct ? 'text-mathua-green' : 'text-mathua-red'}`}>{reviewLastResult.correct ? '✓ Correct!' : '✗ Not quite'}</p>
              {reviewProof && reviewLastResult.score !== undefined ? (
                <p className="mb-2 text-center font-mono text-xs text-mathua-secondary">Score: {Math.round(reviewLastResult.score * 100)} / 100</p>
              ) : null}
              {reviewProof ? (
                <KatexContent className="text-mathua-secondary text-sm text-left whitespace-pre-wrap">{reviewLastResult.feedback}</KatexContent>
              ) : null}
              {/* The explanation is the solution for this instance and is the
                  body of the result; `feedback` is the grader's verdict token
                  ("Incorrect"), so showing it above the working is noise. Fall
                  back to it only when there is no explanation at all. */}
              {reviewLastResult.explanation ? (
                <KatexContent className="text-mathua-secondary text-sm text-left whitespace-pre-wrap">{reviewLastResult.explanation}</KatexContent>
              ) : (
                <KatexContent className="text-mathua-secondary text-sm">{reviewLastResult.feedback}</KatexContent>
              )}
              {/* Names the mistake when it is certain; empty otherwise. */}
              {reviewLastResult.diagnosis && (
                <p className="mt-2 text-center font-mono text-[11px] text-mathua-muted">{reviewLastResult.diagnosis}</p>
              )}
              {reviewConcept ? (
                <p className="mt-3 text-center">
                  <Link href={`/learn?concept=${encodeURIComponent(reviewConcept)}`} className="font-mono text-[11px] text-mathua-blue hover:underline">
                    Read the lesson →
                  </Link>
                </p>
              ) : null}
              <XPAdjustmentNote
                adjustment={reviewLastResult.xpAdjustment}
                note={reviewLastResult.xpNote}
                source={reviewLastResult.xpSource}
                className="mt-3 text-center"
              />
            </div>
          )}
        </div>

        {submitError ? (
          <div className="mb-6">
            <SubmitErrorBlock
              error={submitError}
              onRetry={() => { void submitReviewFn() }}
              onRestart={restartReview}
              restartLabel="Restart review"
              retrying={loading}
            />
          </div>
        ) : reviewLastResult && !finished ? (
          <div className="mb-6 text-center">
            <button
              type="button"
              ref={focusClearOfTabs}
              onClick={goNext}
              className="clear-of-tabs border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint rounded-none h-12 px-8 font-medium text-sm shrink-0"
            >
              Next →
            </button>
          </div>
        ) : reviewLastResult && finished ? (
          <div className="mb-6 text-center text-mathua-muted text-xs font-mono">
            Wrapping up…
          </div>
        ) : null}
      </div>
    </>
  )
}
