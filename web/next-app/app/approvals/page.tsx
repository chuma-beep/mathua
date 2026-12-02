'use client'

import { useCallback, useEffect, useState } from 'react'
import Link from 'next/link'
import AppShell from '../../components/app-shell'
import SectionHeader from '../../components/SectionHeader'
import Footer from '../../components/Footer'
import Loading from '../../components/Loading'
import { decideApproval, getConfig, listApprovals, type ApprovalProposal } from '../../lib/api'
import { isLoggedIn } from '../../lib/auth'

function kindLabel(kind: string): string {
  switch (kind) {
    case 'course_topic.confirm':
      return 'Confirm a course topic'
    case 'course_topic.reject':
      return 'Reject a course topic'
    case 'course_topic.rename':
      return 'Rename a course topic'
    case 'course_topic.bulk':
      return 'Several course topics'
    default:
      return kind
  }
}

function expiryLabel(value: string): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return date.toLocaleDateString(undefined, { year: 'numeric', month: 'short', day: 'numeric' })
}

export default function ApprovalsPage() {
  const [restricted, setRestricted] = useState(false)
  const [loading, setLoading] = useState(true)
  const [enabled, setEnabled] = useState(false)
  const [proposals, setProposals] = useState<ApprovalProposal[]>([])
  const [busy, setBusy] = useState('')
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')

  const load = useCallback(async () => {
    const pending = await listApprovals()
    setProposals(pending)
  }, [])

  useEffect(() => {
    if (!isLoggedIn()) {
      setRestricted(true)
      setLoading(false)
      return
    }
    getConfig()
      .then(cfg => {
        if (!cfg?.approvals_enabled) {
          setEnabled(false)
          setLoading(false)
          return
        }
        setEnabled(true)
        load()
          .catch(e => setError(e instanceof Error ? e.message : 'Could not load pending changes.'))
          .finally(() => setLoading(false))
      })
      .catch(() => {
        setError('Could not load pending changes.')
        setLoading(false)
      })
  }, [load])

  const decide = async (proposal: ApprovalProposal, decision: 'approve' | 'reject') => {
    setBusy(`${decision}:${proposal.id}`)
    setError('')
    setNotice('')
    try {
      await decideApproval(proposal.id, decision)
      setProposals(current => current.filter(item => item.id !== proposal.id))
      setNotice(
        decision === 'approve'
          ? `Applied: ${proposal.summary}`
          : `Rejected: ${proposal.summary}`,
      )
    } catch (e) {
      setError(e instanceof Error ? e.message : 'The decision could not be saved.')
    } finally {
      setBusy('')
    }
  }

  if (restricted) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 py-20 text-center overflow-x-hidden min-w-0">
          <p className="font-mono text-xs text-mathua-secondary mb-4">Pending changes belong to your account.</p>
          <Link href="/login" className="border border-mathua-blue text-mathua-blue hover:bg-mathua-blue-faint px-6 py-2 font-mono text-xs min-h-[36px] inline-flex items-center justify-center">Sign in</Link>
        </div>
        <Footer />
      </AppShell>
    )
  }

  if (loading) {
    return (
      <AppShell>
        <div className="max-w-container mx-auto px-4 sm:px-6 text-center overflow-x-hidden min-w-0">
          <Loading label="LOADING PENDING CHANGES" />
        </div>
        <Footer />
      </AppShell>
    )
  }

  return (
    <AppShell>
      <div className="max-w-container mx-auto px-4 sm:px-6 pb-[calc(80px+env(safe-area-inset-bottom))] lg:pb-0 overflow-x-hidden min-w-0">
        <section className="pt-8 min-w-0">
          <div className="max-w-xl mx-auto mt-8 sm:mt-12 w-full max-w-full min-w-0">
            <SectionHeader label="Approvals" title="Pending changes" />
            <p className="text-mathua-secondary text-sm text-center mt-2 mb-8">
              An assistant or you can propose a change. Nothing happens until you approve it, and only the change shown is applied.
            </p>

            {!enabled ? (
              <div className="bg-mathua-surface border border-mathua-border rounded-none p-4 sm:p-6 w-full max-w-full min-w-0">
                <p className="font-mono text-sm text-mathua-primary">Approvals are not enabled here.</p>
                <p className="text-mathua-muted text-xs mt-2">
                  This deployment has no approval store configured. No change can be proposed or applied.
                </p>
              </div>
            ) : (
              <div className="space-y-4">
                {proposals.length === 0 ? (
                  <div className="bg-mathua-surface border border-mathua-border rounded-none p-4 sm:p-6 w-full max-w-full min-w-0">
                    <p className="font-mono text-sm text-mathua-primary">No change is waiting for you.</p>
                    <p className="text-mathua-muted text-xs mt-2">
                      Proposals appear here after an import, an assistant suggestion or your own request.
                    </p>
                  </div>
                ) : (
                  proposals.map(proposal => {
                    const approveKey = `approve:${proposal.id}`
                    const rejectKey = `reject:${proposal.id}`
                    return (
                      <div key={proposal.id} className="bg-mathua-surface border border-mathua-border rounded-none p-4 sm:p-6 w-full max-w-full min-w-0">
                        <div className="flex flex-wrap items-baseline justify-between gap-2">
                          <span className="font-mono text-xs text-mathua-secondary">{kindLabel(proposal.kind)}</span>
                          <span className="font-mono text-[10px] text-mathua-muted">
                            {proposal.proposed_by === 'agent' ? 'Proposed by the assistant' : 'Proposed by you'}
                            {proposal.expires_at ? ` · expires ${expiryLabel(proposal.expires_at)}` : ''}
                          </span>
                        </div>
                        <p className="text-mathua-primary text-sm mt-2 break-words">{proposal.summary}</p>
                        <ul className="mt-3 space-y-1">
                          {(proposal.changes || []).map((change, index) => (
                            <li key={`${proposal.id}-${index}`} className="font-mono text-[11px] text-mathua-secondary break-words">
                              {change.field}: <span className="text-mathua-muted">{change.before || 'nothing'}</span>
                              {' -> '}
                              <span className="text-mathua-primary">{change.after}</span>
                            </li>
                          ))}
                        </ul>
                        <div className="mt-4 flex flex-wrap gap-2">
                          <button
                            type="button"
                            onClick={() => void decide(proposal, 'approve')}
                            disabled={busy !== ''}
                            className="min-h-[44px] border border-mathua-blue px-4 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint disabled:opacity-50"
                          >
                            {busy === approveKey ? 'Applying…' : 'Approve'}
                          </button>
                          <button
                            type="button"
                            onClick={() => void decide(proposal, 'reject')}
                            disabled={busy !== ''}
                            className="min-h-[44px] border border-mathua-border px-4 font-mono text-xs text-mathua-secondary hover:border-mathua-red hover:text-mathua-red disabled:opacity-50"
                          >
                            {busy === rejectKey ? 'Rejecting…' : 'Reject'}
                          </button>
                        </div>
                      </div>
                    )
                  })
                )}
              </div>
            )}

            <div role="status" aria-live="polite" className="min-h-[24px] mt-3">
              {notice ? <p className="font-mono text-[11px] text-mathua-green break-words">{notice}</p> : null}
              {error ? <p className="font-mono text-[11px] text-mathua-red break-words">{error}</p> : null}
            </div>

            <p className="text-mathua-muted text-[11px] px-1 mt-4">
              Rejecting discards the proposal and changes nothing. An expired proposal cannot be approved.
            </p>
          </div>
        </section>
      </div>
      <Footer />
    </AppShell>
  )
}
