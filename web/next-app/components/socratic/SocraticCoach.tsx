'use client'

import { useCallback, useEffect, useState } from 'react'
import Link from 'next/link'
import KatexContent from '../KatexContent'
import AIModelButton from '../ai/AIModelButton'
import { Close, Lightbulb } from '../icons'
import {
  getErrorMessage,
  requestSocraticTurn,
  type ProofSubmission,
  type SocraticSuggestedAction,
  type SocraticTurn,
} from '../../lib/api'

interface SocraticCoachProps {
  surface: 'reasoning' | 'course_topic'
  contextKey: string
  heading?: string
  exerciseId?: string
  lastSubmission?: ProofSubmission
  mapId?: string
  topicId?: string
  conceptId?: string
  variant?: 'inline' | 'panel'
  onClose?: () => void
}

export default function SocraticCoach({
  surface,
  contextKey,
  heading = 'Socratic reasoning',
  exerciseId,
  lastSubmission,
  mapId,
  topicId,
  conceptId,
  variant = 'inline',
  onClose,
}: SocraticCoachProps) {
  const [turns, setTurns] = useState<SocraticTurn[]>([])
  const [input, setInput] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [turnCount, setTurnCount] = useState(0)
  const [maxTurns, setMaxTurns] = useState(6)
  const [usedAI, setUsedAI] = useState<boolean | null>(null)
  const [usingUserModel, setUsingUserModel] = useState(false)
  const [action, setAction] = useState<SocraticSuggestedAction | null>(null)

  const sendTurn = useCallback(
    async (userMessage: string, priorTurns: SocraticTurn[]) => {
      setBusy(true)
      setError('')
      const trimmed = userMessage.trim()
      const nextHistory = trimmed
        ? [...priorTurns, { role: 'user' as const, content: trimmed }]
        : priorTurns
      if (trimmed) {
        setTurns(nextHistory)
        setInput('')
      }
      try {
        const res = await requestSocraticTurn({
          surface,
          exercise_id: exerciseId,
          last_submission: lastSubmission,
          map_id: mapId,
          topic_id: topicId,
          concept_id: conceptId,
          message: trimmed || undefined,
          history: priorTurns,
        })
        setTurnCount(res.turn)
        setMaxTurns(res.max_turns)
        setUsedAI(res.used_ai)
        setUsingUserModel(Boolean(res.using_user_model))
        setAction(res.suggested_action ?? null)
        setTurns([...nextHistory, { role: 'assistant', content: res.reply }])
      } catch (err) {
        setError(getErrorMessage(err))
      } finally {
        setBusy(false)
      }
    },
    [conceptId, exerciseId, lastSubmission, mapId, surface, topicId],
  )

  useEffect(() => {
    setTurns([])
    setInput('')
    setError('')
    setTurnCount(0)
    setUsedAI(null)
    setUsingUserModel(false)
    setAction(null)
    void sendTurn('', [])
  }, [contextKey, sendTurn])

  const limitReached = turnCount >= maxTurns && maxTurns > 0

  const isPanel = variant === 'panel'

  return (
    <div
      data-testid="socratic-coach"
      className={
        isPanel
          ? 'flex h-full min-h-0 flex-col bg-mathua-surface p-4 gap-3 min-w-0'
          : 'mt-4 border border-mathua-blue bg-mathua-surface p-4 space-y-3 min-w-0'
      }
    >
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-mathua-border pb-2.5">
        <div className="flex flex-wrap items-center gap-2 min-w-0">
          <span aria-hidden="true" className="text-mathua-blue inline-flex items-center">
            <Lightbulb size={15} isAnimated={false} />
          </span>
          <span className="font-mono text-xs uppercase tracking-wide text-mathua-blue">
            {heading}
          </span>
          {turnCount > 0 && usedAI !== false && (
            <span className="font-mono text-[10px] text-mathua-muted">
              Turn {turnCount} of {maxTurns}
            </span>
          )}
          {usedAI && usingUserModel && (
            <span className="border border-mathua-border bg-mathua-code px-1.5 py-0.5 font-mono text-[10px] text-mathua-secondary">
              Using your model
            </span>
          )}
        </div>
        <div className="flex items-center gap-2">
          <AIModelButton taskKey="reasoning_coach" taskLabel="Socratic Reasoning" compact />
          <button
            type="button"
            disabled={busy}
            onClick={() => {
              setTurns([])
              setTurnCount(0)
              void sendTurn('', [])
            }}
            className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted hover:text-mathua-blue disabled:opacity-40"
          >
            Reset
          </button>
          {onClose && (
            <button
              type="button"
              onClick={onClose}
              aria-label="Close Socratic reasoning"
              className="inline-flex h-7 w-7 items-center justify-center text-mathua-muted hover:text-mathua-primary"
            >
              <Close size={14} isAnimated={false} />
            </button>
          )}
        </div>
      </div>

      <div
        className={
          isPanel
            ? 'min-h-0 flex-1 max-h-72 xl:max-h-none overflow-y-auto space-y-2.5 pr-1'
            : 'space-y-2.5 max-h-72 overflow-y-auto pr-1'
        }
        aria-live="polite"
      >
        {turns.map((item, idx) => (
          <div
            key={idx}
            className={
              item.role === 'assistant'
                ? 'border border-mathua-border bg-mathua-code px-3 py-2 text-xs text-mathua-primary leading-relaxed'
                : 'border border-mathua-border bg-mathua-bg px-3 py-2 text-xs text-mathua-secondary leading-relaxed'
            }
          >
            <p className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted mb-1">
              {item.role === 'assistant' ? 'Socratic reasoning' : 'You'}
            </p>
            <KatexContent>{item.content}</KatexContent>
          </div>
        ))}
        {busy && (
          <p className="font-mono text-[11px] text-mathua-muted">Thinking through a question...</p>
        )}
      </div>

      {error && (
        <p role="alert" className="font-mono text-[11px] text-mathua-red">
          {error}
        </p>
      )}

      {usedAI === false && !error ? (
        <div className="flex flex-wrap items-center justify-between gap-2 border border-mathua-border bg-mathua-bg px-3 py-2">
          <p className="font-mono text-[11px] text-mathua-muted">
            Showing built-in Socratic guidance. Connect your own model right here or manage providers in{' '}
            <Link
              href="/settings?tab=connections#setting-byok-keys"
              className="text-mathua-blue underline underline-offset-2"
            >
              Settings → Connections &amp; AI
            </Link>
            .
          </p>
          <AIModelButton
            taskKey="reasoning_coach"
            taskLabel="Socratic Reasoning"
            compact
            onChanged={(sel) => {
              if (sel.connection && usedAI === false) {
                void sendTurn('', [])
              }
            }}
          />
        </div>
      ) : !limitReached ? (
        <form
          onSubmit={(event) => {
            event.preventDefault()
            if (!input.trim() || busy) return
            void sendTurn(input, turns)
          }}
          className="flex flex-col sm:flex-row gap-2"
        >
          <input
            type="text"
            value={input}
            onChange={(event) => setInput(event.target.value)}
            disabled={busy}
            maxLength={1000}
            placeholder="Share your reasoning or guess..."
            aria-label="Reply to Socratic reasoning"
            className="min-h-[44px] w-full sm:flex-1 sm:min-h-[40px] min-w-0 border border-mathua-border bg-mathua-bg px-3 font-mono text-sm sm:text-xs text-mathua-primary placeholder:text-mathua-muted focus:border-mathua-blue focus:outline-none disabled:opacity-50"
          />
          <button
            type="submit"
            disabled={busy || !input.trim()}
            className="min-h-[44px] sm:min-h-[40px] shrink-0 border border-mathua-blue px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint disabled:opacity-40"
          >
            Send
          </button>
        </form>
      ) : (
        <p className="font-mono text-[11px] text-mathua-secondary">
          Turn limit reached for this round. Try updating your answer or click Reset to start a fresh thread.
        </p>
      )}

      {action && (
        <div className="border-t border-mathua-border pt-2.5">
          <Link
            href={action.href}
            className="inline-flex min-h-[36px] items-center font-mono text-xs text-mathua-blue hover:underline"
          >
            {action.label} →
          </Link>
        </div>
      )}
    </div>
  )
}
