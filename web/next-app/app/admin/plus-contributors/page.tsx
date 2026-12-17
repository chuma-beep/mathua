'use client'

import AdminShell from '@/components/admin/AdminShell'
import { useCallback, useEffect, useState } from 'react'
import SectionHeader from '../../../components/SectionHeader'
import Loading from '../../../components/Loading'
import {
  approveAdminContributor,
  getAdminContributorAudit,
  getErrorMessage,
  listAdminContributors,
  restoreAdminContributor,
  revokeAdminContributor,
  type AdminContributor,
  type AdminContributorAudit,
} from '../../../lib/api'
import { useAdminMe } from '../../../hooks/useAdminMe'

// Plus contributor access is separate from staff roles. This page approves a
// verified GitHub numeric account id, a verified email address or both, never a
// username alone, and every action is written to the contributor audit trail.
export default function PlusContributorsPage() {
  const { can } = useAdminMe()
  const canManage = can('contributors.manage')
  const [records, setRecords] = useState<AdminContributor[] | null>(null)
  const [total, setTotal] = useState(0)
  const [query, setQuery] = useState('')
  const [status, setStatus] = useState('')
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [selected, setSelected] = useState<AdminContributor | null>(null)
  const [audit, setAudit] = useState<AdminContributorAudit[] | null>(null)

  const load = useCallback(() => {
    setError('')
    listAdminContributors(query.trim(), status)
      .then((res) => { setRecords(res.contributors); setTotal(res.total) })
      .catch((e) => setError(getErrorMessage(e)))
  }, [query, status])

  useEffect(() => { load() }, [load])

  async function act(kind: 'revoke' | 'restore', record: AdminContributor) {
    const reason = window.prompt(kind === 'revoke' ? 'Why is access being revoked?' : 'Why is access being restored?')
    if (!reason?.trim()) return
    setError(''); setNotice('')
    try {
      if (kind === 'revoke') await revokeAdminContributor(record.id, reason.trim())
      else await restoreAdminContributor(record.id, reason.trim())
      setNotice(kind === 'revoke' ? 'Contributor access revoked.' : 'Contributor access restored.')
      setSelected(null)
      load()
    } catch (e) {
      setError(getErrorMessage(e))
    }
  }

  async function open(record: AdminContributor) {
    setSelected(record)
    setAudit(null)
    try {
      setAudit(await getAdminContributorAudit(record.id))
    } catch (e) {
      setError(getErrorMessage(e))
    }
  }

  return (
    <AdminShell>
      <main className="mx-auto w-full max-w-[1200px] min-w-0 px-4 py-8 sm:px-6 sm:py-12 overflow-x-hidden">
        <SectionHeader label="Administration" title="Plus contributors" />
        <p className="mt-3 max-w-3xl font-mono text-[11px] leading-6 text-mathua-secondary">
          Approved contributors and donors receive every Mathua Plus capability without a
          subscription or payment. Match by immutable numeric GitHub id, verified email or a
          Mathua student id. A username is display data and may change. A record linked to one
          Mathua account is never transferred automatically.
        </p>

        {error ? <p role="alert" className="mt-4 border border-mathua-red bg-mathua-surface p-4 font-mono text-xs text-mathua-red">{error}</p> : null}
        {notice ? <p role="status" className="mt-4 border border-mathua-green bg-mathua-surface p-4 font-mono text-xs text-mathua-green">{notice}</p> : null}

        {canManage ? <ApproveForm onCreated={() => { setNotice('Contributor approved.'); load() }} /> : (
          <p className="mt-4 border border-mathua-border bg-mathua-surface p-4 font-mono text-xs text-mathua-secondary">
            You can inspect records but not approve or revoke them.
          </p>
        )}

        <section className="mt-8">
          <div className="flex flex-col gap-2 sm:flex-row">
            <input
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="GitHub id, username, email or student id"
              aria-label="Search contributors"
              className="h-11 flex-1 border border-mathua-border bg-mathua-code px-3 font-mono text-xs text-mathua-primary"
            />
            <select
              value={status}
              onChange={(e) => setStatus(e.target.value)}
              aria-label="Filter by status"
              className="h-11 border border-mathua-border bg-mathua-code px-3 font-mono text-xs text-mathua-primary"
            >
              <option value="">All</option>
              <option value="approved">Approved</option>
              <option value="revoked">Revoked</option>
            </select>
          </div>

          <p className="mt-3 font-mono text-[10px] uppercase tracking-wider text-mathua-muted">{total} record{total === 1 ? '' : 's'}</p>
          {!records ? <Loading label="LOADING CONTRIBUTORS" /> : records.length === 0 ? (
            <p className="mt-3 font-mono text-xs text-mathua-muted">No contributor records match.</p>
          ) : (
            <ul className="mt-3 space-y-1">
              {records.map((record) => (
                <li key={record.id} className="flex flex-col gap-2 border border-mathua-border bg-mathua-surface px-4 py-3 sm:flex-row sm:items-center sm:justify-between">
                  <div className="min-w-0">
                    <button type="button" onClick={() => open(record)} className="text-left font-mono text-xs text-mathua-primary underline-offset-4 hover:underline">
                      {[record.github_username || (record.github_id ? 'GitHub user' : ''), record.github_id, record.email].filter(Boolean).join(' · ') || record.id}
                    </button>
                    <p className="mt-1 break-all font-mono text-[10px] text-mathua-muted">
                      {record.status} · Mathua {record.student_id || 'not linked'} · {record.approval_reason || 'no reason recorded'}
                    </p>
                  </div>
                  {canManage ? (
                    <div className="flex shrink-0 gap-2">
                      {record.status === 'approved' ? (
                        <button type="button" onClick={() => act('revoke', record)} className="h-9 border border-mathua-border px-3 font-mono text-[11px] text-mathua-secondary hover:text-mathua-red">
                          Revoke
                        </button>
                      ) : (
                        <button type="button" onClick={() => act('restore', record)} className="h-9 border border-mathua-border px-3 font-mono text-[11px] text-mathua-secondary hover:text-mathua-blue">
                          Restore
                        </button>
                      )}
                    </div>
                  ) : null}
                </li>
              ))}
            </ul>
          )}
        </section>

        {selected ? (
          <section className="mt-8 border border-mathua-border bg-mathua-surface p-4">
            <div className="flex items-start justify-between gap-3">
              <h2 className="font-serif text-lg text-mathua-primary">Audit · {selected.github_username || selected.email || selected.github_id}</h2>
              <button type="button" onClick={() => setSelected(null)} className="h-8 border border-mathua-border px-2 font-mono text-[11px] text-mathua-secondary">Close</button>
            </div>
            {!audit ? <Loading label="LOADING AUDIT" /> : (
              <ul className="mt-3 space-y-2">
                {audit.map((entry) => (
                  <li key={entry.id} className="border-t border-mathua-border pt-2 font-mono text-[11px] text-mathua-secondary">
                    <span className="text-mathua-primary">{entry.action}</span> · {entry.actor || 'unknown'} · {entry.created_at || ''}
                    {entry.reason ? <span className="block text-mathua-muted">{entry.reason}</span> : null}
                  </li>
                ))}
              </ul>
            )}
          </section>
        ) : null}
      </main>
    </AdminShell>
  )
}

function ApproveForm({ onCreated }: { onCreated: () => void }) {
  const [githubID, setGithubID] = useState('')
  const [username, setUsername] = useState('')
  const [email, setEmail] = useState('')
  const [studentID, setStudentID] = useState('')
  const [reason, setReason] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const trimmedGithub = githubID.trim()
  const trimmedEmail = email.trim()
  const trimmedStudent = studentID.trim()
  const githubValid = trimmedGithub === '' || /^\d+$/.test(trimmedGithub)
  const emailValid = trimmedEmail === '' || /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(trimmedEmail)
  const hasIdentity = trimmedGithub !== '' || trimmedEmail !== '' || trimmedStudent !== ''

  async function submit() {
    setBusy(true); setError('')
    try {
      await approveAdminContributor({
        github_id: trimmedGithub, github_username: username.trim(),
        email: trimmedEmail, student_id: studentID.trim(), reason: reason.trim(),
      })
      setGithubID(''); setUsername(''); setEmail(''); setStudentID(''); setReason('')
      onCreated()
    } catch (e) {
      setError(getErrorMessage(e))
    } finally {
      setBusy(false)
    }
  }

  return (
    <section className="mt-6 border border-mathua-border bg-mathua-surface p-4">
      <h2 className="font-serif text-lg text-mathua-primary">Approve a contributor or donor</h2>
      <div className="mt-3 grid gap-2 sm:grid-cols-2">
        <label className="block">
          <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">GitHub numeric id (optional if email or student id set)</span>
          <input value={githubID} onChange={(e) => setGithubID(e.target.value)} inputMode="numeric" className="mt-1 h-11 w-full border border-mathua-border bg-mathua-code px-3 font-mono text-xs text-mathua-primary" />
        </label>
        <label className="block">
          <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">GitHub username (display)</span>
          <input value={username} onChange={(e) => setUsername(e.target.value)} className="mt-1 h-11 w-full border border-mathua-border bg-mathua-code px-3 font-mono text-xs text-mathua-primary" />
        </label>
        <label className="block">
          <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Verified email (optional if GitHub id or student id set)</span>
          <input value={email} onChange={(e) => setEmail(e.target.value)} type="email" placeholder="name@gmail.com" className="mt-1 h-11 w-full border border-mathua-border bg-mathua-code px-3 font-mono text-xs text-mathua-primary" />
        </label>
        <label className="block">
          <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Mathua student id (optional if GitHub id or email set)</span>
          <input value={studentID} onChange={(e) => setStudentID(e.target.value)} className="mt-1 h-11 w-full border border-mathua-border bg-mathua-code px-3 font-mono text-xs text-mathua-primary" />
        </label>
        <label className="block sm:col-span-2">
          <span className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Reason</span>
          <input value={reason} onChange={(e) => setReason(e.target.value)} className="mt-1 h-11 w-full border border-mathua-border bg-mathua-code px-3 font-mono text-xs text-mathua-primary" />
        </label>
      </div>
      <button
        type="button"
        onClick={submit}
        disabled={busy || !hasIdentity || !githubValid || !emailValid || !reason.trim()}
        className="mt-3 h-11 border border-mathua-blue px-4 font-mono text-xs text-mathua-blue disabled:opacity-50"
      >
        {busy ? 'Approving' : 'Approve'}
      </button>
      {error ? <p role="alert" className="mt-2 font-mono text-[11px] text-mathua-red">{error}</p> : null}
    </section>
  )
}
