'use client'

import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import Link from 'next/link'
import KatexContent from '../KatexContent'
import AIModelButton from '../ai/AIModelButton'
import { Close, Lightbulb, Plus, Search } from '../icons'
import SkillMapRail from './SkillMapRail'
import {
  createSocraticSession,
  deleteSocraticSession,
  getErrorMessage,
  getSocraticSession,
  listSocraticSessions,
  sendSocraticSessionTurn,
  type CreateSocraticSessionRequest,
  type SocraticSessionPhase,
  type SocraticSessionSummary,
  type SocraticSessionView,
} from '../../lib/api'

export interface SocraticConceptSuggestion {
  id: string
  label: string
  domain?: string
}

interface SocraticStudioProps {
  /** Optional immediate launch request (e.g. from a Reasoning exercise or Course Mapper topic). */
  launchRequest?: CreateSocraticSessionRequest | null
  onLaunchConsumed?: () => void
  /** Optional suggested Mathua concepts to pick from in the launcher. */
  suggestedConcepts?: SocraticConceptSuggestion[]
  /** Optional header action (e.g. Close when rendered inside Course Mapper overlay). */
  onClose?: () => void
  /** Optional link to open the studio inside /reasoning. */
  fullPageHref?: string
  /** Set true inside a fixed-viewport overlay (like Course Mapper modal). */
  contained?: boolean
}

const PHASE_STEPS: Array<{ key: SocraticSessionPhase; label: string }> = [
  { key: 'diagnostic', label: 'Diagnostic' },
  { key: 'skill_map', label: 'Skill Map' },
  { key: 'teaching', label: 'Teaching' },
  { key: 'final_assessment', label: 'Final Exam' },
]

const MOVE_BADGE: Record<string, string> = {
  diagnostic: 'Diagnostic',
  skill_map: 'Skill Map',
  probe: 'Probing',
  expose_contradiction: 'Check reasoning',
  devils_advocate: "Devil's advocate",
  explain_and_retest: 'Explain + re-test',
  spaced_review: 'Spaced review',
  final_assessment: 'Final assessment',
  summary: 'Summary',
}

function phaseIndex(phase: SocraticSessionPhase): number {
  if (phase === 'diagnostic') return 0
  if (phase === 'skill_map') return 1
  if (phase === 'teaching' || phase === 'spaced_review') return 2
  if (phase === 'final_assessment' || phase === 'completed') return 3
  return 0
}

export default function SocraticStudio({
  launchRequest,
  onLaunchConsumed,
  suggestedConcepts = [],
  onClose,
  fullPageHref,
  contained = false,
}: SocraticStudioProps) {
  const [sessions, setSessions] = useState<SocraticSessionSummary[]>([])
  const [loadingList, setLoadingList] = useState(true)
  const [activeSession, setActiveSession] = useState<SocraticSessionView | null>(null)
  const [viewMode, setViewMode] = useState<'launcher' | 'session'>('launcher')
  const [mobileMapOpen, setMobileMapOpen] = useState(false)

  // Launcher form state
  const [customTopic, setCustomTopic] = useState('')
  const [conceptQuery, setConceptQuery] = useState('')
  const [targetLevel, setTargetLevel] = useState<4 | 5>(4)
  const [resumeOpen, setResumeOpen] = useState(false)
  const [resumeBlock, setResumeBlock] = useState('')

  // Active turn state
  const [reply, setReply] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const threadEndRef = useRef<HTMLDivElement | null>(null)
  const launchKeyRef = useRef('')

  const refreshList = useCallback(async () => {
    try {
      const res = await listSocraticSessions()
      setSessions(res.sessions ?? [])
    } catch {
      /* handled on interaction */
    } finally {
      setLoadingList(false)
    }
  }, [])

  useEffect(() => {
    void refreshList()
  }, [refreshList])

  const startSession = useCallback(
    async (req: CreateSocraticSessionRequest) => {
      setBusy(true)
      setError('')
      try {
        const created = await createSocraticSession(req)
        setActiveSession(created)
        setViewMode('session')
        setCustomTopic('')
        setResumeBlock('')
        setResumeOpen(false)
        void refreshList()
      } catch (err) {
        setError(getErrorMessage(err))
      } finally {
        setBusy(false)
      }
    },
    [refreshList],
  )

  useEffect(() => {
    if (!launchRequest) return
    const key = JSON.stringify(launchRequest)
    if (key === launchKeyRef.current) return
    launchKeyRef.current = key
    void startSession(launchRequest).finally(() => {
      onLaunchConsumed?.()
    })
  }, [launchRequest, onLaunchConsumed, startSession])

  useEffect(() => {
    threadEndRef.current?.scrollIntoView?.({ behavior: 'smooth', block: 'end' })
  }, [activeSession?.turns.length])

  async function openExistingSession(id: string) {
    setBusy(true)
    setError('')
    try {
      const loaded = await getSocraticSession(id)
      setActiveSession(loaded)
      setViewMode('session')
    } catch (err) {
      setError(getErrorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  async function handleDeleteSession(id: string) {
    setError('')
    try {
      await deleteSocraticSession(id)
      setSessions((prev) => prev.filter((item) => item.id !== id))
      if (activeSession?.id === id) {
        setActiveSession(null)
        setViewMode('launcher')
      }
    } catch (err) {
      setError(getErrorMessage(err))
    }
  }

  async function sendTurn(payload: {
    message?: string
    command?:
      | 'harder'
      | 'easier'
      | 'just_tell_me'
      | 'focus'
      | 'set_target_level'
      | 'start_teaching'
      | 'show_progress'
    focus_subskill?: string
    target_level?: 4 | 5
  }) {
    if (!activeSession || busy) return
    setBusy(true)
    setError('')
    try {
      const updated = await sendSocraticSessionTurn(activeSession.id, payload)
      setActiveSession(updated)
      setReply('')
      void refreshList()
    } catch (err) {
      setError(getErrorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  const filteredConcepts = useMemo(() => {
    const q = conceptQuery.trim().toLowerCase()
    const base = suggestedConcepts.slice(0, 60)
    if (!q) return base.slice(0, 12)
    return suggestedConcepts
      .filter(
        (c) =>
          c.label.toLowerCase().includes(q) ||
          c.id.toLowerCase().includes(q) ||
          (c.domain ?? '').toLowerCase().includes(q),
      )
      .slice(0, 12)
  }, [suggestedConcepts, conceptQuery])

  // Launcher view: pick a concept, custom topic, saved session or pasted state block
  if (viewMode === 'launcher' || !activeSession) {
    return (
      <div className="min-h-0 flex-1 overflow-y-auto bg-mathua-bg">
        <div className="mx-auto w-full max-w-4xl px-4 py-6 sm:px-8 sm:py-8 space-y-6">
          <div className="border-b border-mathua-border pb-4 space-y-3">
            <div className="flex flex-nowrap items-start justify-between gap-3">
              <div className="min-w-0 flex-1 space-y-1">
                <div className="flex items-center gap-2 text-mathua-blue">
                  <Lightbulb size={16} isAnimated={false} />
                  <span className="font-mono text-xs uppercase tracking-wider">
                    Socratic Tutor Studio
                  </span>
                </div>
                <h2 className="text-xl sm:text-2xl font-normal tracking-tight text-mathua-primary">
                  Master any topic through strict Socratic questioning
                </h2>
              </div>
              {onClose && (
                <button
                  type="button"
                  onClick={onClose}
                  aria-label="Close Socratic Tutor"
                  title="Close"
                  className="inline-flex h-9 w-9 shrink-0 items-center justify-center border border-mathua-border bg-mathua-surface text-mathua-secondary hover:border-mathua-blue hover:text-mathua-primary"
                >
                  <Close size={15} />
                </button>
              )}
            </div>
            <div className="flex flex-wrap items-end justify-between gap-3">
              <p className="max-w-2xl text-xs leading-relaxed text-mathua-secondary">
                Starts with a 3-4 question diagnostic, builds a live 0-5 subskill map, probes your
                reasoning one question at a time with devil&apos;s advocate checks and spaced
                review, and ends with a mixed final assessment. Runs on your own connected AI model
                first.
              </p>
              <div className="flex flex-wrap items-center gap-2 shrink-0">
                <AIModelButton taskKey="socratic_tutor" taskLabel="Socratic Tutor" compact />
                {fullPageHref && (
                  <Link
                    href={fullPageHref}
                    className="inline-flex h-8 items-center border border-mathua-border bg-mathua-surface px-3 font-mono text-xs text-mathua-primary no-underline hover:border-mathua-blue"
                  >
                    Open in Reasoning Lab →
                  </Link>
                )}
              </div>
            </div>
          </div>

          {error && (
            <div
              role="alert"
              className="border border-mathua-red bg-mathua-surface p-3.5 font-mono text-xs text-mathua-red"
            >
              {error}
            </div>
          )}

          {/* Start a new session */}
          <section className="border border-mathua-border bg-mathua-surface p-5 space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <h3 className="font-mono text-xs uppercase tracking-wider text-mathua-primary">
                Start a new tutoring session
              </h3>
              <div className="flex items-center gap-2">
                <span className="font-mono text-[10px] text-mathua-muted">Mastery target</span>
                <div className="flex border border-mathua-border bg-mathua-bg p-0.5">
                  <button
                    type="button"
                    onClick={() => setTargetLevel(4)}
                    className={`px-2.5 py-1 font-mono text-[10px] ${
                      targetLevel === 4
                        ? 'bg-mathua-blue-faint text-mathua-blue'
                        : 'text-mathua-secondary'
                    }`}
                  >
                    4/5 Independent
                  </button>
                  <button
                    type="button"
                    onClick={() => setTargetLevel(5)}
                    className={`px-2.5 py-1 font-mono text-[10px] ${
                      targetLevel === 5
                        ? 'bg-mathua-blue-faint text-mathua-blue'
                        : 'text-mathua-secondary'
                    }`}
                  >
                    5/5 Full mastery
                  </button>
                </div>
              </div>
            </div>

            <form
              onSubmit={(event) => {
                event.preventDefault()
                if (!customTopic.trim() || busy) return
                void startSession({
                  surface: 'custom',
                  custom_topic: customTopic.trim(),
                  target_level: targetLevel,
                })
              }}
              className="flex flex-col sm:flex-row gap-2"
            >
              <input
                type="text"
                value={customTopic}
                onChange={(event) => setCustomTopic(event.target.value)}
                disabled={busy}
                maxLength={160}
                placeholder="Type any topic to master (e.g. Intermediate Value Theorem, Eigenvalues, Dynamic programming)..."
                aria-label="Topic to master with Socratic Tutor"
                className="min-h-[44px] h-11 w-full sm:flex-1 min-w-0 border border-mathua-border bg-mathua-bg px-3.5 font-mono text-sm sm:text-xs text-mathua-primary placeholder:text-mathua-muted focus:border-mathua-blue focus:outline-none"
              />
              <button
                type="submit"
                disabled={busy || !customTopic.trim()}
                className="inline-flex min-h-[44px] h-11 shrink-0 items-center justify-center gap-1.5 border border-mathua-blue bg-mathua-blue px-5 font-mono text-xs text-mathua-surface hover:bg-mathua-primary hover:border-mathua-primary disabled:opacity-40"
              >
                <Plus size={14} isAnimated={false} />
                <span>{busy ? 'Starting...' : 'Start diagnostic'}</span>
              </button>
            </form>

            {/* Quick pick from Mathua concepts */}
            {suggestedConcepts.length > 0 && (
              <div className="border-t border-mathua-border pt-4 space-y-3">
                <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
                  <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                    Or pick a Mathua concept (seeded with real Knowledge Points and prerequisites)
                  </p>
                  <div className="relative w-full sm:w-64">
                    <span
                      aria-hidden="true"
                      className="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 text-mathua-muted"
                    >
                      <Search size={13} isAnimated={false} />
                    </span>
                    <input
                      type="search"
                      value={conceptQuery}
                      onChange={(event) => setConceptQuery(event.target.value)}
                      placeholder="Filter concepts..."
                      aria-label="Filter Mathua concepts"
                      className="min-h-[44px] sm:min-h-0 sm:h-9 w-full border border-mathua-border bg-mathua-bg pl-8 pr-2.5 font-mono text-sm sm:text-[11px] text-mathua-primary placeholder:text-mathua-muted focus:border-mathua-blue focus:outline-none"
                    />
                  </div>
                </div>
                <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2">
                  {filteredConcepts.map((c) => (
                    <button
                      key={c.id}
                      type="button"
                      disabled={busy}
                      onClick={() =>
                        void startSession({
                          surface: 'concept',
                          concept_id: c.id,
                          target_level: targetLevel,
                        })
                      }
                      className="border border-mathua-border bg-mathua-bg px-3 py-2.5 text-left transition-colors hover:border-mathua-blue disabled:opacity-50"
                    >
                      <p className="truncate text-xs text-mathua-primary">{c.label}</p>
                      {c.domain && (
                        <p className="mt-0.5 truncate font-mono text-[10px] text-mathua-muted">
                          {c.domain}
                        </p>
                      )}
                    </button>
                  ))}
                </div>
              </div>
            )}

            {/* Portable state block resume */}
            <div className="border-t border-mathua-border pt-3">
              <button
                type="button"
                onClick={() => setResumeOpen((v) => !v)}
                className="font-mono text-[11px] text-mathua-blue hover:underline"
              >
                {resumeOpen ? 'Hide resume block' : 'Resume from a pasted state block'}
              </button>
              {resumeOpen && (
                <div className="mt-2.5 space-y-2">
                  <textarea
                    rows={4}
                    value={resumeBlock}
                    onChange={(event) => setResumeBlock(event.target.value)}
                    placeholder="Paste a saved MATHUA-SOCRATIC-STATE block or Jane Street socratic-tutor skill map here..."
                    className="w-full border border-mathua-border bg-mathua-bg p-3 font-mono text-xs text-mathua-primary placeholder:text-mathua-muted focus:border-mathua-blue focus:outline-none"
                  />
                  <button
                    type="button"
                    disabled={busy || !resumeBlock.trim()}
                    onClick={() =>
                      void startSession({
                        surface: 'custom',
                        resume_state: resumeBlock.trim(),
                        target_level: targetLevel,
                      })
                    }
                    className="h-9 border border-mathua-blue bg-mathua-blue-faint px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-bg disabled:opacity-40"
                  >
                    Restore and resume
                  </button>
                </div>
              )}
            </div>
          </section>

          {/* Persisted sessions */}
          <section className="space-y-3">
            <h3 className="font-mono text-xs uppercase tracking-wider text-mathua-primary">
              Your tutoring sessions
            </h3>
            {loadingList ? (
              <p className="font-mono text-xs text-mathua-muted">Loading saved sessions...</p>
            ) : sessions.length === 0 ? (
              <div className="border border-mathua-border bg-mathua-surface p-5 font-mono text-xs text-mathua-secondary">
                No saved Socratic sessions yet. Start one above or launch from any Reasoning drill
                or Course Mapper topic.
              </div>
            ) : (
              <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                {sessions.map((item) => (
                  <div
                    key={item.id}
                    className="border border-mathua-border bg-mathua-surface p-4 flex flex-col justify-between gap-3"
                  >
                    <div className="space-y-1.5">
                      <div className="flex items-start justify-between gap-2">
                        <button
                          type="button"
                          onClick={() => void openExistingSession(item.id)}
                          className="text-left text-sm font-medium text-mathua-primary hover:text-mathua-blue"
                        >
                          {item.topic_title}
                        </button>
                        <span className="shrink-0 border border-mathua-border bg-mathua-bg px-2 py-0.5 font-mono text-[10px] uppercase text-mathua-secondary">
                          {item.phase.replace('_', ' ')}
                        </span>
                      </div>
                      <div className="flex items-center justify-between gap-2 font-mono text-[11px] text-mathua-muted">
                        <span>
                          {item.overall_percent}% mastery · target {item.target_level}/5
                        </span>
                        <span>{item.subskill_count} subskills</span>
                      </div>
                      <div className="h-1.5 w-full bg-mathua-bg overflow-hidden">
                        <div
                          className="h-full bg-mathua-blue"
                          style={{ width: `${item.overall_percent}%` }}
                        />
                      </div>
                    </div>
                    <div className="flex items-center justify-between gap-2 border-t border-mathua-border pt-2.5">
                      <button
                        type="button"
                        onClick={() => void openExistingSession(item.id)}
                        className="font-mono text-xs text-mathua-blue hover:underline"
                      >
                        Resume session →
                      </button>
                      <button
                        type="button"
                        onClick={() => void handleDeleteSession(item.id)}
                        className="font-mono text-[11px] text-mathua-muted hover:text-mathua-red"
                      >
                        Delete
                      </button>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </section>
        </div>
      </div>
    )
  }

  // Active Socratic Tutoring Room (left SkillMapRail + right Tutoring Dialogue)
  const currentStepIdx = phaseIndex(activeSession.phase)
  const activeSubskill = activeSession.subskills.find(
    (s) => s.id === activeSession.active_subskill_id,
  )

  return (
    <div
      className={
        contained
          ? 'min-h-0 flex-1 flex flex-col lg:flex-row lg:overflow-hidden bg-mathua-bg'
          : 'flex-1 flex flex-col lg:flex-row lg:items-start bg-mathua-bg min-w-0'
      }
    >
      {/* Left Skill Map rail (desktop) */}
      <div
        className={
          contained
            ? 'hidden lg:flex lg:w-80 lg:shrink-0 lg:h-full lg:min-h-0 lg:overflow-hidden lg:flex-col lg:border-r lg:border-mathua-border'
            : 'hidden lg:flex lg:sticky lg:top-14 lg:h-[calc(100dvh-3.5rem)] lg:w-80 lg:shrink-0 lg:self-start lg:overflow-hidden lg:flex-col lg:border-r lg:border-mathua-border'
        }
      >
        <SkillMapRail
          session={activeSession}
          busy={busy}
          onSelectSubskill={(id) => void sendTurn({ command: 'focus', focus_subskill: id })}
          onChangeTargetLevel={(lvl) =>
            void sendTurn({ command: 'set_target_level', target_level: lvl })
          }
          onNewSession={() => setViewMode('launcher')}
          onShowSessions={() => setViewMode('launcher')}
          sessionCount={sessions.length}
        />
      </div>

      {/* Right Tutoring Room */}
      <div
        className={
          contained
            ? 'min-h-0 min-w-0 flex-1 flex flex-col lg:h-full lg:overflow-hidden'
            : 'min-w-0 flex-1 flex flex-col min-h-[calc(100dvh-6rem)] lg:min-h-[calc(100dvh-3.5rem)]'
        }
      >
        {/* Session top bar */}
        <div className="shrink-0 border-b border-mathua-border bg-mathua-surface px-3.5 py-2.5 sm:px-6 sm:py-3 space-y-2">
          <div className="flex flex-nowrap items-start justify-between gap-2">
            <div className="min-w-0 flex-1">
              <div className="flex flex-wrap items-center gap-1.5 sm:gap-2">
                <h2 className="truncate text-sm sm:text-lg font-normal text-mathua-primary">
                  {activeSession.topic_title}
                </h2>
                {activeSession.used_ai && activeSession.using_user_model && (
                  <span className="border border-mathua-border bg-mathua-bg px-1.5 py-0.5 font-mono text-[10px] text-mathua-secondary">
                    Using your model{activeSession.provider ? ` (${activeSession.provider})` : ''}
                  </span>
                )}
                {activeSession.difficulty_bias !== 0 && (
                  <span className="border border-mathua-blue bg-mathua-blue-faint px-1.5 py-0.5 font-mono text-[10px] text-mathua-blue">
                    {activeSession.difficulty_bias > 0
                      ? `Harder +${activeSession.difficulty_bias}`
                      : `Easier ${activeSession.difficulty_bias}`}
                  </span>
                )}
              </div>
              {activeSubskill && (
                <p className="mt-0.5 truncate font-mono text-[10px] sm:text-[11px] text-mathua-muted">
                  Focus: {activeSubskill.title} ({activeSubskill.level}/{activeSession.target_level})
                </p>
              )}
            </div>

            <div className="flex flex-nowrap items-center gap-1.5 shrink-0">
              <AIModelButton taskKey="socratic_tutor" taskLabel="Socratic Tutor" compact />
              <button
                type="button"
                onClick={() => setMobileMapOpen((v) => !v)}
                className="lg:hidden h-8 border border-mathua-border bg-mathua-bg px-2.5 font-mono text-[11px] text-mathua-primary"
              >
                Map ({activeSession.overall_percent}%)
              </button>
              {fullPageHref && (
                <Link
                  href={fullPageHref}
                  className="hidden sm:inline-flex h-8 items-center border border-mathua-border bg-mathua-bg px-2.5 font-mono text-[11px] text-mathua-secondary no-underline hover:border-mathua-blue hover:text-mathua-blue"
                >
                  Open full view →
                </Link>
              )}
              {onClose && (
                <button
                  type="button"
                  onClick={onClose}
                  aria-label="Close Socratic Tutor"
                  title="Close"
                  className="inline-flex h-8 w-8 shrink-0 items-center justify-center border border-mathua-border bg-mathua-bg text-mathua-secondary hover:border-mathua-blue hover:text-mathua-primary"
                >
                  <Close size={15} />
                </button>
              )}
            </div>
          </div>

          {/* Compact mobile phase indicator (< sm) */}
          <div className="flex sm:hidden items-center justify-between gap-2 font-mono text-[10px] uppercase tracking-wider">
            <span className="border border-mathua-blue bg-mathua-blue-faint px-2 py-0.5 text-mathua-blue">
              Step {currentStepIdx + 1}/4 · {PHASE_STEPS[currentStepIdx]?.label}
            </span>
            {activeSession.phase === 'spaced_review' && (
              <span className="text-mathua-blue">Spaced review</span>
            )}
          </div>

          {/* Full 4-stage phase stepper (sm+) */}
          <div className="hidden sm:flex flex-wrap items-center gap-2 font-mono text-[10px] uppercase tracking-wider">
            {PHASE_STEPS.map((step, idx) => {
              const active = idx === currentStepIdx
              const done = idx < currentStepIdx || activeSession.phase === 'completed'
              return (
                <div key={step.key} className="flex items-center gap-2">
                  <span
                    className={`px-2 py-0.5 border ${
                      active
                        ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-blue'
                        : done
                          ? 'border-mathua-green bg-mathua-bg text-mathua-green'
                          : 'border-mathua-border bg-mathua-bg text-mathua-muted'
                    }`}
                  >
                    {idx + 1}. {step.label}
                  </span>
                  {idx < PHASE_STEPS.length - 1 && (
                    <span aria-hidden="true" className="text-mathua-muted">
                      →
                    </span>
                  )}
                </div>
              )
            })}
            {activeSession.phase === 'spaced_review' && (
              <span className="border border-mathua-blue bg-mathua-blue-faint px-2 py-0.5 text-mathua-blue">
                Spaced review check
              </span>
            )}
          </div>
        </div>

        {/* Collapsible mobile Skill Map panel */}
        {mobileMapOpen && (
          <div className="lg:hidden max-h-80 overflow-y-auto border-b border-mathua-border">
            <SkillMapRail
              session={activeSession}
              busy={busy}
              onSelectSubskill={(id) => {
                setMobileMapOpen(false)
                void sendTurn({ command: 'focus', focus_subskill: id })
              }}
              onChangeTargetLevel={(lvl) =>
                void sendTurn({ command: 'set_target_level', target_level: lvl })
              }
              onNewSession={() => {
                setMobileMapOpen(false)
                setViewMode('launcher')
              }}
              onShowSessions={() => {
                setMobileMapOpen(false)
                setViewMode('launcher')
              }}
              sessionCount={sessions.length}
            />
          </div>
        )}

        {/* Scrollable dialogue thread */}
        <div
          aria-live="polite"
          className={
            contained
              ? 'min-h-0 flex-1 overflow-y-auto px-4 py-6 sm:px-8'
              : 'flex-1 px-4 py-6 sm:px-8'
          }
        >
          <div className="mx-auto w-full max-w-3xl space-y-4">
            {activeSession.phase === 'skill_map' && (
              <div className="border border-mathua-blue bg-mathua-blue-faint p-4 flex flex-wrap items-center justify-between gap-3">
                <p className="font-mono text-xs text-mathua-primary">
                  Diagnostic complete. Review your initial 0-5 Skill Map, click any subskill to
                  override focus or begin teaching now.
                </p>
                <button
                  type="button"
                  disabled={busy}
                  onClick={() => void sendTurn({ command: 'start_teaching' })}
                  className="h-9 shrink-0 border border-mathua-blue bg-mathua-blue px-4 font-mono text-xs text-mathua-surface hover:bg-mathua-primary"
                >
                  Start teaching →
                </button>
              </div>
            )}

            {activeSession.phase === 'completed' && (
              <div className="border border-mathua-green bg-mathua-surface p-5 space-y-2.5">
                <p className="font-mono text-xs uppercase tracking-wider text-mathua-green">
                  Mastery assessment passed · {activeSession.overall_percent}%
                </p>
                {activeSession.weakest_areas && activeSession.weakest_areas.length > 0 && (
                  <div className="space-y-1">
                    <p className="font-mono text-[11px] text-mathua-muted">Areas to keep sharp:</p>
                    <ul className="list-disc pl-5 text-xs text-mathua-secondary space-y-1">
                      {activeSession.weakest_areas.map((area, idx) => (
                        <li key={idx}>{area}</li>
                      ))}
                    </ul>
                  </div>
                )}
              </div>
            )}

            {activeSession.turns.map((turn, idx) => {
              const isAssistant = turn.role === 'assistant'
              const badge = turn.move ? MOVE_BADGE[turn.move] : undefined
              return (
                <div
                  key={idx}
                  className={`border p-4 space-y-2 ${
                    isAssistant
                      ? 'border-mathua-border bg-mathua-surface'
                      : 'border-mathua-border bg-mathua-code'
                  }`}
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <span className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                      {isAssistant ? 'Socratic Tutor' : 'You'}
                    </span>
                    <div className="flex items-center gap-1.5">
                      {isAssistant && badge && (
                        <span className="border border-mathua-border bg-mathua-bg px-1.5 py-0.5 font-mono text-[10px] text-mathua-secondary">
                          {badge}
                        </span>
                      )}
                      {isAssistant && turn.assessment && turn.assessment !== 'neutral' && (
                        <span
                          className={`border px-1.5 py-0.5 font-mono text-[10px] uppercase ${
                            turn.assessment === 'correct'
                              ? 'border-mathua-green text-mathua-green bg-mathua-bg'
                              : 'border-mathua-border text-mathua-secondary bg-mathua-bg'
                          }`}
                        >
                          {turn.assessment}
                        </span>
                      )}
                    </div>
                  </div>
                  <div className="overflow-x-auto whitespace-pre-wrap text-sm leading-relaxed text-mathua-primary">
                    <KatexContent>{turn.content}</KatexContent>
                  </div>
                </div>
              )
            })}

            {busy && (
              <p className="font-mono text-xs text-mathua-muted">
                Evaluating your reasoning and preparing the next question...
              </p>
            )}

            {error && (
              <div
                role="alert"
                className="border border-mathua-red bg-mathua-surface p-3 font-mono text-xs text-mathua-red"
              >
                {error}
              </div>
            )}

            <div ref={threadEndRef} />
          </div>
        </div>

        {/* Docked composer with single-row scrollable quick commands */}
        <div className="sticky bottom-0 z-10 shrink-0 border-t border-mathua-border bg-mathua-surface px-3.5 pt-2.5 pb-[calc(0.625rem+env(safe-area-inset-bottom))] sm:px-8 sm:py-3">
          <div className="mx-auto w-full max-w-3xl space-y-2">
            {!activeSession.used_ai && (
              <p className="font-mono text-[11px] text-mathua-muted">
                Running with built-in prompts. To evaluate your answers live with your own AI model,
                connect a key in{' '}
                <Link
                  href="/settings?tab=connections#setting-byok-keys"
                  className="text-mathua-blue underline underline-offset-2"
                >
                  Settings → Connections &amp; AI
                </Link>
                .
              </p>
            )}

            <div className="flex items-center gap-1.5 overflow-x-auto pb-0.5">
              <button
                type="button"
                disabled={busy}
                onClick={() => void sendTurn({ command: 'harder' })}
                className="h-8 shrink-0 whitespace-nowrap border border-mathua-border bg-mathua-bg px-2.5 font-mono text-[10px] text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-40"
              >
                Harder
              </button>
              <button
                type="button"
                disabled={busy}
                onClick={() => void sendTurn({ command: 'easier' })}
                className="h-8 shrink-0 whitespace-nowrap border border-mathua-border bg-mathua-bg px-2.5 font-mono text-[10px] text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-40"
              >
                Easier
              </button>
              <button
                type="button"
                disabled={busy}
                onClick={() => void sendTurn({ command: 'just_tell_me' })}
                className="h-8 shrink-0 whitespace-nowrap border border-mathua-border bg-mathua-bg px-2.5 font-mono text-[10px] text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-40"
              >
                Just tell me
              </button>
              <button
                type="button"
                disabled={busy}
                onClick={() => void sendTurn({ command: 'show_progress' })}
                className="h-8 shrink-0 whitespace-nowrap border border-mathua-border bg-mathua-bg px-2.5 font-mono text-[10px] text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-40"
              >
                Show progress
              </button>
            </div>

            <form
              onSubmit={(event) => {
                event.preventDefault()
                if (!reply.trim() || busy) return
                void sendTurn({ message: reply.trim() })
              }}
              className="flex items-end gap-2"
            >
              <textarea
                rows={2}
                value={reply}
                onChange={(event) => setReply(event.target.value)}
                onKeyDown={(event) => {
                  if (event.key === 'Enter' && !event.shiftKey) {
                    event.preventDefault()
                    if (reply.trim() && !busy) {
                      void sendTurn({ message: reply.trim() })
                    }
                  }
                }}
                disabled={busy}
                maxLength={1500}
                placeholder="Explain your reasoning..."
                aria-label="Reply to Socratic Tutor"
                className="min-h-[48px] min-w-0 flex-1 resize-none border border-mathua-border bg-mathua-bg px-3 py-2.5 font-mono text-sm sm:text-xs text-mathua-primary placeholder:text-mathua-muted focus:border-mathua-blue focus:outline-none disabled:opacity-50"
              />
              <button
                type="submit"
                disabled={busy || !reply.trim()}
                className="min-h-[44px] shrink-0 border border-mathua-blue bg-mathua-blue px-4 sm:px-5 font-mono text-xs text-mathua-surface hover:bg-mathua-primary hover:border-mathua-primary disabled:opacity-40"
              >
                Send
              </button>
            </form>
          </div>
        </div>
      </div>
    </div>
  )
}
