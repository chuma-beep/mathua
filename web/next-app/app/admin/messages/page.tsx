'use client'

import AdminShell from '@/components/admin/AdminShell'
import { Suspense, useCallback, useEffect, useState } from 'react'
import Link from 'next/link'
import { useSearchParams } from 'next/navigation'
import SectionHeader from '../../../components/SectionHeader'
import { useAdminMe } from '../../../hooks/useAdminMe'
import {
  getAdminMessageThread,
  getErrorMessage,
  listAdminMessages,
  replyAdminMessageThread,
  setAdminMessageThreadStatus,
  type DirectMessage,
  type DirectThread,
} from '../../../lib/api'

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

function learnerLabel(thread: DirectThread): string {
  return thread.student_name || thread.student_username || thread.student_email || thread.student_id
}

function AdminMessagesInbox() {
  const params = useSearchParams()
  const initialThreadId = params.get('id') ?? ''
  const { isStaff } = useAdminMe()

  const [statusFilter, setStatusFilter] = useState<'open' | 'closed' | 'all'>('open')
  const [query, setQuery] = useState('')
  const [threads, setThreads] = useState<DirectThread[] | null>(null)
  const [unreadThreads, setUnreadThreads] = useState(0)
  const [selectedId, setSelectedId] = useState(initialThreadId)
  const [activeThread, setActiveThread] = useState<DirectThread | null>(null)
  const [messages, setMessages] = useState<DirectMessage[]>([])
  const [replyBody, setReplyBody] = useState('')
  const [sendEmail, setSendEmail] = useState(true)
  const [listError, setListError] = useState('')
  const [threadError, setThreadError] = useState('')
  const [busy, setBusy] = useState(false)
  const [statusBusy, setStatusBusy] = useState(false)

  const loadThreads = useCallback(
    async (status: 'open' | 'closed' | 'all', q: string) => {
      try {
        const res = await listAdminMessages({ status, q })
        setThreads(res.threads)
        setUnreadThreads(res.unread_threads)
        setListError('')
      } catch (e) {
        setListError(getErrorMessage(e))
      }
    },
    [],
  )

  const loadThread = useCallback(async (threadId: string) => {
    if (!threadId) {
      setActiveThread(null)
      setMessages([])
      return
    }
    try {
      const res = await getAdminMessageThread(threadId)
      setActiveThread(res.thread)
      setMessages(res.messages)
      setThreadError('')
      setThreads(prev =>
        prev
          ? prev.map(t => (t.id === res.thread.id ? { ...t, admin_unread: 0 } : t))
          : prev,
      )
      window.dispatchEvent(new Event('admin-messages-changed'))
    } catch (e) {
      setThreadError(getErrorMessage(e))
    }
  }, [])

  useEffect(() => {
    void loadThreads(statusFilter, query)
  }, [statusFilter, query, loadThreads])

  useEffect(() => {
    if (initialThreadId) {
      setSelectedId(initialThreadId)
      setStatusFilter('all')
    }
  }, [initialThreadId])

  useEffect(() => {
    if (selectedId) {
      void loadThread(selectedId)
    } else if (threads && threads.length > 0 && !activeThread) {
      setSelectedId(threads[0].id)
    }
  }, [selectedId, threads, activeThread, loadThread])

  async function handleSendReply(e: React.FormEvent) {
    e.preventDefault()
    if (!activeThread || !replyBody.trim()) return
    setBusy(true)
    setThreadError('')
    try {
      const res = await replyAdminMessageThread(activeThread.id, replyBody.trim(), sendEmail)
      setActiveThread(res.thread)
      setMessages(res.messages)
      setReplyBody('')
      void loadThreads(statusFilter, query)
    } catch (err) {
      setThreadError(getErrorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  async function handleToggleStatus() {
    if (!activeThread) return
    const next = activeThread.status === 'open' ? 'closed' : 'open'
    setStatusBusy(true)
    setThreadError('')
    try {
      const res = await setAdminMessageThreadStatus(activeThread.id, next)
      setActiveThread(res.thread)
      void loadThreads(statusFilter, query)
    } catch (err) {
      setThreadError(getErrorMessage(err))
    } finally {
      setStatusBusy(false)
    }
  }

  return (
    <AdminShell>
      <main className="mx-auto w-full max-w-[1200px] min-w-0 px-4 sm:px-6 py-8 sm:py-12 overflow-x-hidden">
        <SectionHeader label="Administration" title="Messages" />
        <p className="-mt-3 mb-6 font-mono text-[11px] text-mathua-muted">
          Two-way conversations with individual learners. Start a new thread from{' '}
          <Link href="/admin/users" className="text-mathua-secondary hover:text-mathua-blue hover:underline">/admin/users</Link>.
          {unreadThreads > 0 ? ` ${unreadThreads} unread ${unreadThreads === 1 ? 'thread' : 'threads'}.` : ''}
        </p>

        {!isStaff && (
          <p role="status" className="mb-4 border border-mathua-border bg-mathua-surface p-4 font-mono text-xs text-mathua-secondary">
            This area needs an administrator role.
          </p>
        )}

        <div className="mb-4 flex flex-wrap items-center gap-2">
          {(['open', 'closed', 'all'] as const).map(tab => (
            <button
              key={tab}
              type="button"
              onClick={() => setStatusFilter(tab)}
              className={`h-9 border px-3 font-mono text-xs uppercase tracking-wider ${
                statusFilter === tab
                  ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-blue'
                  : 'border-mathua-border bg-mathua-surface text-mathua-secondary hover:text-mathua-primary'
              }`}
            >
              {tab}
            </button>
          ))}
          <input
            type="search"
            value={query}
            onChange={e => setQuery(e.target.value)}
            aria-label="Search conversations"
            placeholder="Search subject, name, email or username…"
            className="h-9 min-w-[200px] flex-1 border border-mathua-border bg-mathua-surface px-3 font-mono text-xs text-mathua-primary placeholder:text-mathua-muted focus:border-mathua-blue focus:outline-none"
          />
        </div>

        {listError && (
          <p role="alert" className="mb-4 border border-mathua-red bg-mathua-surface p-4 font-mono text-xs text-mathua-red">
            {listError}
          </p>
        )}

        <div className="grid grid-cols-1 gap-4 lg:grid-cols-12">
          <section className="border border-mathua-border bg-mathua-surface lg:col-span-5">
            {threads === null && !listError ? (
              <p className="p-4 font-mono text-xs text-mathua-muted">Loading conversations…</p>
            ) : threads !== null && threads.length === 0 ? (
              <div className="p-5 font-mono text-xs text-mathua-muted">
                <p>No conversations match this filter.</p>
                <p className="mt-2">
                  Open{' '}
                  <Link href="/admin/users" className="text-mathua-blue hover:underline">
                    Users
                  </Link>{' '}
                  and click Message on any registered account to start one.
                </p>
              </div>
            ) : (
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
                            {t.admin_unread > 0 && (
                              <span
                                className="h-2 w-2 shrink-0 rounded-full bg-mathua-blue"
                                aria-label="Unread learner reply"
                              />
                            )}
                            <span className="truncate">{learnerLabel(t)}</span>
                          </span>
                          <span className="shrink-0 font-mono text-[10px] text-mathua-muted">
                            {fmtStamp(t.last_message_at)}
                          </span>
                        </div>
                        <div className="mt-1 flex items-center justify-between gap-2">
                          <p className="truncate font-mono text-[11px] text-mathua-secondary">{t.subject}</p>
                          <span className="shrink-0 border border-mathua-border px-1.5 py-0.5 font-mono text-[9px] uppercase text-mathua-muted">
                            {t.status}
                          </span>
                        </div>
                        {t.last_preview && (
                          <p className="mt-1 truncate text-xs text-mathua-muted">{t.last_preview}</p>
                        )}
                      </button>
                    </li>
                  )
                })}
              </ul>
            )}
          </section>

          <section className="flex min-h-[420px] flex-col border border-mathua-border bg-mathua-surface lg:col-span-7">
            {threadError && (
              <p role="alert" className="m-4 border border-mathua-red bg-mathua-bg p-3 font-mono text-xs text-mathua-red">
                {threadError}
              </p>
            )}

            {!activeThread ? (
              <div className="flex flex-1 items-center justify-center p-6 font-mono text-xs text-mathua-muted">
                Select a conversation to read and reply.
              </div>
            ) : (
              <>
                <header className="flex flex-wrap items-start justify-between gap-3 border-b border-mathua-border p-4">
                  <div className="min-w-0">
                    <h2 className="font-mono text-sm text-mathua-primary">{activeThread.subject}</h2>
                    <p className="mt-1 font-mono text-[11px] text-mathua-muted">
                      <Link
                        href={`/admin/users/detail?id=${encodeURIComponent(activeThread.student_id)}`}
                        className="text-mathua-blue hover:underline"
                      >
                        {learnerLabel(activeThread)}
                      </Link>
                      {activeThread.student_email ? ` · ${activeThread.student_email}` : ''}
                    </p>
                  </div>
                  <button
                    type="button"
                    disabled={statusBusy}
                    onClick={() => void handleToggleStatus()}
                    className="h-9 shrink-0 border border-mathua-border px-3 font-mono text-[11px] text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue disabled:opacity-50"
                  >
                    {activeThread.status === 'open' ? 'Close thread' : 'Reopen thread'}
                  </button>
                </header>

                <div className="flex-1 space-y-3 overflow-y-auto p-4">
                  {messages.map(m => {
                    const isAdmin = m.sender_role === 'admin'
                    return (
                      <div
                        key={m.id}
                        className={`border p-3.5 ${
                          isAdmin
                            ? 'border-mathua-blue bg-mathua-bg'
                            : 'border-mathua-border bg-mathua-surface-elevated'
                        }`}
                      >
                        <div className="flex items-center justify-between gap-2 font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                          <span className={isAdmin ? 'text-mathua-blue' : 'text-mathua-primary'}>
                            {isAdmin ? `${m.sender_name} (staff)` : m.sender_name}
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

                <form onSubmit={handleSendReply} className="border-t border-mathua-border p-4 space-y-3">
                  <label htmlFor="admin-reply-body" className="sr-only">Reply to learner</label>
                  <textarea
                    id="admin-reply-body"
                    rows={3}
                    maxLength={4000}
                    value={replyBody}
                    onChange={e => setReplyBody(e.target.value)}
                    placeholder={
                      activeThread.status === 'closed'
                        ? 'Sending a reply will automatically reopen this conversation…'
                        : 'Write a reply…'
                    }
                    className="w-full border border-mathua-border bg-mathua-bg p-3 text-sm text-mathua-primary placeholder:text-mathua-muted focus:border-mathua-blue focus:outline-none"
                  />
                  <div className="flex flex-wrap items-center justify-between gap-3">
                    <label className="flex items-center gap-2 font-mono text-[11px] text-mathua-secondary">
                      <input
                        type="checkbox"
                        checked={sendEmail}
                        onChange={e => setSendEmail(e.target.checked)}
                      />
                      Also email learner if verified
                    </label>
                    <button
                      type="submit"
                      disabled={busy || !replyBody.trim()}
                      className="h-9 border border-mathua-blue bg-mathua-blue-faint px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-blue hover:text-white disabled:opacity-50"
                    >
                      {busy ? 'Sending…' : 'Send reply'}
                    </button>
                  </div>
                </form>
              </>
            )}
          </section>
        </div>
      </main>
    </AdminShell>
  )
}

export default function AdminMessagesPage() {
  return (
    <Suspense fallback={<AdminShell><main className="p-8 font-mono text-xs text-mathua-muted">Loading messages…</main></AdminShell>}>
      <AdminMessagesInbox />
    </Suspense>
  )
}
