'use client'

import { Suspense, useCallback, useEffect, useState } from 'react'
import Link from 'next/link'
import { useSearchParams } from 'next/navigation'
import AppShell from '@/components/app-shell'
import { useAuthState } from '@/hooks/useAuthState'
import {
  getErrorMessage,
  getMyMessageThread,
  listMyMessages,
  replyMyMessageThread,
  type DirectMessage,
  type DirectThread,
} from '@/lib/api'

function fmtStamp(value?: string): string {
  if (!value) return ''
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return value
  return d.toLocaleString(undefined, {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function LearnerMessagesContent() {
  const params = useSearchParams()
  const initialId = params.get('id') ?? ''
  const { loggedIn } = useAuthState()

  const [threads, setThreads] = useState<DirectThread[] | null>(null)
  const [selectedId, setSelectedId] = useState(initialId)
  const [activeThread, setActiveThread] = useState<DirectThread | null>(null)
  const [messages, setMessages] = useState<DirectMessage[]>([])
  const [replyBody, setReplyBody] = useState('')
  const [error, setError] = useState('')
  const [sending, setSending] = useState(false)

  const loadThreads = useCallback(async () => {
    try {
      const res = await listMyMessages()
      setThreads(res.threads)
      setError('')
    } catch (e) {
      setError(getErrorMessage(e))
    }
  }, [])

  const loadThread = useCallback(async (threadId: string) => {
    if (!threadId) {
      setActiveThread(null)
      setMessages([])
      return
    }
    try {
      const res = await getMyMessageThread(threadId)
      setActiveThread(res.thread)
      setMessages(res.messages)
      setError('')
      setThreads(prev =>
        prev
          ? prev.map(t => (t.id === res.thread.id ? { ...t, student_unread: 0 } : t))
          : prev,
      )
      window.dispatchEvent(new Event('notifications-changed'))
    } catch (e) {
      setError(getErrorMessage(e))
    }
  }, [])

  useEffect(() => {
    if (!loggedIn) return
    void loadThreads()
  }, [loggedIn, loadThreads])

  useEffect(() => {
    if (initialId) setSelectedId(initialId)
  }, [initialId])

  useEffect(() => {
    if (!loggedIn) return
    if (selectedId) {
      void loadThread(selectedId)
    } else if (threads && threads.length > 0 && !activeThread) {
      setSelectedId(threads[0].id)
    }
  }, [loggedIn, selectedId, threads, activeThread, loadThread])

  async function handleReply(e: React.FormEvent) {
    e.preventDefault()
    if (!activeThread || !replyBody.trim()) return
    setSending(true)
    setError('')
    try {
      const res = await replyMyMessageThread(activeThread.id, replyBody.trim())
      setActiveThread(res.thread)
      setMessages(res.messages)
      setReplyBody('')
      void loadThreads()
    } catch (err) {
      setError(getErrorMessage(err))
    } finally {
      setSending(false)
    }
  }

  return (
    <AppShell>
      <main className="mx-auto w-full max-w-5xl min-w-0 px-4 py-8 sm:px-6">
        <div className="mb-6 flex flex-wrap items-end justify-between gap-3 border-b border-mathua-border pb-4">
          <div>
            <p className="font-mono text-[10px] uppercase tracking-[0.2em] text-mathua-muted">Inbox</p>
            <h1 className="mt-1 font-mono text-xl text-mathua-primary">Messages</h1>
          </div>
          <Link href="/notifications" className="font-mono text-xs text-mathua-secondary hover:text-mathua-blue">
            ← Notifications
          </Link>
        </div>

        {!loggedIn ? (
          <div className="border border-mathua-border bg-mathua-surface p-5 font-mono text-xs text-mathua-secondary">
            <p>Sign in to read messages from the Mathua team.</p>
            <Link href="/login" className="mt-3 inline-block border border-mathua-blue px-3 py-1.5 text-mathua-blue hover:bg-mathua-blue-faint">
              Sign in
            </Link>
          </div>
        ) : (
          <>
            {error && (
              <p role="alert" className="mb-4 border border-mathua-red bg-mathua-surface p-3 font-mono text-xs text-mathua-red">
                {error}
              </p>
            )}

            {threads === null && !error ? (
              <p className="font-mono text-xs text-mathua-muted">Loading messages…</p>
            ) : threads !== null && threads.length === 0 ? (
              <div className="border border-mathua-border bg-mathua-surface p-6 font-mono text-xs text-mathua-muted">
                No direct messages yet. When the Mathua team sends you a message, it will appear here and you can reply directly.
              </div>
            ) : (
              <div className="grid grid-cols-1 gap-4 md:grid-cols-12">
                <section className="border border-mathua-border bg-mathua-surface md:col-span-4">
                  <ul className="divide-y divide-mathua-border">
                    {(threads ?? []).map(t => {
                      const selected = t.id === selectedId
                      return (
                        <li key={t.id}>
                          <button
                            type="button"
                            onClick={() => setSelectedId(t.id)}
                            className={`block w-full p-3.5 text-left transition-colors ${
                              selected ? 'bg-mathua-blue-faint' : 'hover:bg-mathua-surface-elevated'
                            }`}
                          >
                            <div className="flex items-center justify-between gap-2">
                              <span className="flex min-w-0 items-center gap-2 font-mono text-xs text-mathua-primary">
                                {t.student_unread > 0 && (
                                  <span className="h-2 w-2 shrink-0 rounded-full bg-mathua-blue" aria-label="Unread message" />
                                )}
                                <span className="truncate">{t.subject}</span>
                              </span>
                            </div>
                            <div className="mt-1 flex items-center justify-between gap-2 font-mono text-[10px] text-mathua-muted">
                              <span>{t.status === 'closed' ? 'Closed' : 'Open'}</span>
                              <span>{fmtStamp(t.last_message_at)}</span>
                            </div>
                            {t.last_preview && (
                              <p className="mt-1 truncate text-xs text-mathua-muted">{t.last_preview}</p>
                            )}
                          </button>
                        </li>
                      )
                    })}
                  </ul>
                </section>

                <section className="flex min-h-[380px] flex-col border border-mathua-border bg-mathua-surface md:col-span-8">
                  {!activeThread ? (
                    <div className="flex flex-1 items-center justify-center p-6 font-mono text-xs text-mathua-muted">
                      Select a conversation to view messages.
                    </div>
                  ) : (
                    <>
                      <header className="flex items-center justify-between gap-2 border-b border-mathua-border p-4">
                        <h2 className="font-mono text-sm text-mathua-primary">{activeThread.subject}</h2>
                        <span className="border border-mathua-border px-2 py-0.5 font-mono text-[10px] uppercase text-mathua-muted">
                          {activeThread.status}
                        </span>
                      </header>

                      <div className="flex-1 space-y-3 overflow-y-auto p-4">
                        {messages.map(m => {
                          const fromTeam = m.sender_role === 'admin'
                          return (
                            <div
                              key={m.id}
                              className={`border p-3.5 ${
                                fromTeam
                                  ? 'border-mathua-blue bg-mathua-bg'
                                  : 'border-mathua-border bg-mathua-surface-elevated'
                              }`}
                            >
                              <div className="flex items-center justify-between gap-2 font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                                <span className={fromTeam ? 'text-mathua-blue' : 'text-mathua-primary'}>
                                  {fromTeam ? 'Mathua team' : 'You'}
                                </span>
                                <time dateTime={m.created_at}>{fmtStamp(m.created_at)}</time>
                              </div>
                              <p className="mt-2 whitespace-pre-wrap text-sm leading-relaxed text-mathua-primary">
                                {m.body}
                              </p>
                            </div>
                          )
                        })}
                      </div>

                      {activeThread.status === 'open' ? (
                        <form onSubmit={handleReply} className="border-t border-mathua-border p-4 space-y-3">
                          <label htmlFor="learner-reply-body" className="sr-only">Your reply</label>
                          <textarea
                            id="learner-reply-body"
                            rows={3}
                            maxLength={4000}
                            value={replyBody}
                            onChange={e => setReplyBody(e.target.value)}
                            placeholder="Write a reply to the Mathua team…"
                            className="w-full border border-mathua-border bg-mathua-bg p-3 text-sm text-mathua-primary placeholder:text-mathua-muted focus:border-mathua-blue focus:outline-none"
                          />
                          <div className="flex justify-end">
                            <button
                              type="submit"
                              disabled={sending || !replyBody.trim()}
                              className="h-9 border border-mathua-blue bg-mathua-blue-faint px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-blue hover:text-white disabled:opacity-50"
                            >
                              {sending ? 'Sending…' : 'Send reply'}
                            </button>
                          </div>
                        </form>
                      ) : (
                        <p className="border-t border-mathua-border p-4 font-mono text-xs text-mathua-muted">
                          This conversation is closed.
                        </p>
                      )}
                    </>
                  )}
                </section>
              </div>
            )}
          </>
        )}
      </main>
    </AppShell>
  )
}

export default function LearnerMessagesPage() {
  return (
    <Suspense fallback={<AppShell><main className="p-8 font-mono text-xs text-mathua-muted">Loading messages…</main></AppShell>}>
      <LearnerMessagesContent />
    </Suspense>
  )
}
