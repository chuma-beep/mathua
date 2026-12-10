'use client'

import { useEffect, useState } from 'react'
import Link from 'next/link'
import AppShell from '../../components/app-shell'
import SectionHeader from '../../components/SectionHeader'
import Footer from '../../components/Footer'
import Loading from '../../components/Loading'
import { askAgent, getConfig, listByokKeys, type AgentAnswer, type AgentCitation } from '../../lib/api'
import { isLoggedIn } from '../../lib/auth'

const maxQuestion = 2000

/**
 * Where a passage sits, in the learner's words. `page` is the PDF page and is
 * 0 when the file does not paginate, in which case the section ordinal is the
 * only honest locator.
 */
function askError(e: unknown): string {
  const message = e instanceof Error ? e.message : ''
  if (message.includes('capability not available')) {
    return 'The assistant needs Mathua Plus. Open the upgrade page to see plans.'
  }
  return message || 'The assistant could not answer.'
}

function placeLabel(citation: AgentCitation): string {
  if (citation.page > 0) return `page ${citation.page}`
  return `section ${citation.ordinal}`
}

export default function AgentPage() {
  const [restricted, setRestricted] = useState(false)
  const [loading, setLoading] = useState(true)
  const [enabled, setEnabled] = useState(false)
  const [question, setQuestion] = useState('')
  const [asking, setAsking] = useState(false)
  const [answer, setAnswer] = useState<AgentAnswer | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    if (!isLoggedIn()) {
      setRestricted(true)
      setLoading(false)
      return
    }
    getConfig()
      .then(async cfg => {
        if (cfg?.agent_enabled === true) {
          setEnabled(true)
          return
        }
        if (cfg?.byok_enabled && cfg?.documents_enabled && cfg?.extractions_enabled) {
          try {
            const byok = await listByokKeys()
            setEnabled(byok.keys.length > 0)
            return
          } catch {
            // Fall through to disabled.
          }
        }
        setEnabled(false)
      })
      .catch(() => setEnabled(false))
      .finally(() => setLoading(false))
  }, [])

  const ask = async (event: React.FormEvent) => {
    event.preventDefault()
    const text = question.trim()
    if (!text || asking) return
    setAsking(true)
    setError('')
    setAnswer(null)
    try {
      setAnswer(await askAgent(text))
    } catch (e) {
      setError(askError(e))
    } finally {
      setAsking(false)
    }
  }

  if (restricted) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 py-20 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-20 text-center overflow-x-hidden min-w-0">
          <p className="font-mono text-xs text-mathua-secondary mb-4">The assistant reads your own documents, so it needs an account.</p>
          <Link href="/login" className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-6 py-2 font-mono text-xs min-h-[36px] inline-flex items-center justify-center">Sign in</Link>
        </div>
        <Footer />
      </AppShell>
    )
  }

  if (loading) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 text-center overflow-x-hidden min-w-0">
          <Loading label="LOADING THE ASSISTANT" />
        </div>
        <Footer />
      </AppShell>
    )
  }

  return (
    <AppShell>
      <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 overflow-x-hidden min-w-0">
        <section className="pt-8 min-w-0">
          <div className="max-w-2xl mx-auto mt-6 sm:mt-10 w-full min-w-0">
            <SectionHeader label="Document Q&A" title="Ask your own documents" />
            <p className="text-mathua-secondary text-sm text-center mt-2 mb-8">
              Answers come only from files you imported and read. Every answer names the passages it used.
            </p>

            {!enabled ? (
              <div className="bg-mathua-surface border border-mathua-border rounded-none p-4 sm:p-6 w-full min-w-0">
                <p className="font-mono text-sm text-mathua-primary">The assistant is not enabled here.</p>
                <p className="text-mathua-muted text-xs mt-2">
                  This deployment has no model configured, or the document library is off. Nothing is sent anywhere.
                </p>
              </div>
            ) : (
              <>
                <form onSubmit={ask} className="bg-mathua-surface border border-mathua-border rounded-none p-4 sm:p-6 w-full min-w-0">
                  <label htmlFor="agent-question" className="font-mono text-sm text-mathua-primary">
                    Your question
                  </label>
                  <p className="text-mathua-muted text-xs mt-1">
                    Ask about a topic, a deadline or a section of a syllabus you imported.
                  </p>
                  <textarea
                    id="agent-question"
                    value={question}
                    onChange={event => setQuestion(event.target.value.slice(0, maxQuestion))}
                    rows={3}
                    maxLength={maxQuestion}
                    placeholder="Which week covers limits?"
                    className="mt-3 w-full min-w-0 bg-transparent border border-mathua-border px-3 py-2 font-mono text-sm text-mathua-primary focus:border-mathua-blue focus:outline-none resize-y"
                  />
                  <div className="mt-3 flex flex-wrap items-center justify-between gap-3">
                    <span className="font-mono text-[10px] text-mathua-muted">
                      {question.length} / {maxQuestion}
                    </span>
                    <button
                      type="submit"
                      disabled={asking || question.trim() === ''}
                      className="min-h-[44px] border border-mathua-blue px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint disabled:opacity-50"
                    >
                      {asking ? 'Reading…' : 'Ask'}
                    </button>
                  </div>
                </form>

                <div role="status" aria-live="polite" className="min-h-[24px] mt-3">
                  {error ? <p className="font-mono text-[11px] text-mathua-red break-words">{error}</p> : null}
                </div>

                {answer ? (
                  <div className="bg-mathua-surface border border-mathua-border rounded-none p-4 sm:p-6 w-full min-w-0">
                    <p className="font-mono text-sm text-mathua-primary">Answer</p>
                    <p className="text-mathua-primary text-sm mt-2 whitespace-pre-wrap break-words">{answer.answer}</p>
                    {answer.truncated ? (
                      <p className="font-mono text-[10px] text-mathua-muted mt-2">
                        Some passages were left out because the answer had to stay within a size limit.
                      </p>
                    ) : null}

                    <div className="mt-4 border-t border-mathua-border pt-3">
                      <span className="font-mono text-[11px] text-mathua-primary">Passages used</span>
                      {answer.citations.length === 0 ? (
                        <p className="font-mono text-[11px] text-mathua-muted mt-2">No passage was used for this answer.</p>
                      ) : (
                        <ul className="mt-2 space-y-2">
                          {answer.citations.map(citation => (
                            <li
                              key={`${citation.document_id}:${citation.extraction_version}:${citation.ordinal}`}
                              className="border border-mathua-border p-2 min-w-0"
                            >
                              <p className="font-mono text-[11px] text-mathua-primary break-words">
                                {citation.document_name}
                              </p>
                              <p className="font-mono text-[10px] text-mathua-muted mt-0.5 break-words">
                                {placeLabel(citation)}
                                {citation.heading ? ` · ${citation.heading}` : ''} · text v{citation.extraction_version}
                              </p>
                            </li>
                          ))}
                        </ul>
                      )}
                    </div>
                  </div>
                ) : null}

                <p className="text-mathua-muted text-[11px] mt-4 px-1">
                  The assistant only reads. It cannot change your plan, a course map, a concept or a prerequisite,
                  and it cannot import or delete a file.
                </p>
              </>
            )}

            <div className="mt-6 flex flex-wrap items-center justify-between gap-3 font-mono text-[11px] text-mathua-muted">
              <Link href="/documents" className="text-mathua-blue hover:text-mathua-blue-hover">Your documents</Link>
              <span>
                Looking for step-by-step math coaching?{' '}
                <Link href="/reasoning" className="text-mathua-blue hover:text-mathua-blue-hover">
                  Open Socratic Reasoning Lab
                </Link>
              </span>
            </div>
          </div>
        </section>
      </div>
      <Footer />
    </AppShell>
  )
}
