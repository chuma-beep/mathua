'use client'

import AdminShell from '@/components/admin/AdminShell'
import { Suspense, useEffect, useState } from 'react'
import Link from 'next/link'
import { useSearchParams } from 'next/navigation'
import SectionHeader from '../../../../components/SectionHeader'
import LeagueAvatar from '../../../../components/LeagueAvatar'
import AccountBadge, { resolveAdminAccountBadge } from '../../../../components/AccountBadge'
import { dicebearUrl, isDicebearStyle } from '../../../../lib/dicebear'
import {
  API_BASE,
  approveAdminContributor,
  getAdminUser,
  grantAdminUserPlus,
  revokeAdminContributor,
  revokeAdminUserPlus,
  createAdminMessage,
  getErrorMessage,
  type AdminUser,
  type AdminUserAvatar,
  type AdminUserContributor,
  type AdminUserDetail,
  type AdminUserPlus,
  type Role,
} from '../../../../lib/api'
import ConfirmDialog from '../../../../components/ConfirmDialog'
import { useAdminMe } from '../../../../hooks/useAdminMe'

// One account, as an administrator needs to see it while answering a report or a support
// message: who they are, what they have done in aggregate, what they sent us and what happened
// to their role.
//
// The address is `?id=`, not a path segment, because this site is a static export. A dynamic
// segment would need `generateStaticParams`, which can only list ids that existed at build time,
// so every account created afterwards would 404.
//
// The page shows counts, never answers. `AdminUserReportSchema` in lib/api.ts omits the
// learner's answer and the expected answer for the same reason the schema there omits a
// password hash: a field the client does not name cannot reach the page.

function roleLabel(role: Role): string {
  return role === 'owner' ? 'owner'
    : role === 'admin' ? 'administrator'
    : role === 'moderator' ? 'moderator'
    : 'learner'
}

function labelFor(user: { name?: string; username?: string; email?: string; id: string }): string {
  return user.name || user.username || user.email || user.id
}

// The same precedence the sidebar and profile use: custom upload, Google
// photo, DiceBear pick, then the generated initial. The server resolves the
// custom-upload path because only it knows the account's photo version.
function UserAvatar({
  user,
  avatar,
  leagueTier,
  xpTotal,
}: {
  user: AdminUser
  avatar: AdminUserAvatar
  leagueTier?: string
  xpTotal?: number
}) {
  const pick = avatar.avatar_dicebear
  const storedURL = avatar.avatar_url
  const url = storedURL
    ? (storedURL.startsWith('/') ? `${API_BASE}${storedURL}` : storedURL)
    : (pick && isDicebearStyle(pick.style) ? dicebearUrl(pick.style, pick.seed) : undefined)
  return (
    <LeagueAvatar
      tier={leagueTier}
      weeklyXp={xpTotal}
      seed={user.id}
      name={labelFor(user)}
      size={56}
      url={url}
      preset={avatar.avatar_preset ?? null}
    />
  )
}

function Count({ label, value }: { label: string; value: number | string }) {
  return (
    <div className="border border-mathua-border bg-mathua-surface p-3">
      <dt className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">{label}</dt>
      <dd className="mt-1 font-mono text-sm text-mathua-primary">{value}</dd>
    </div>
  )
}

function plusLabel(plus?: AdminUserPlus): string {
  if (!plus || !plus.active) return 'Free'
  switch (plus.access_source) {
    case 'admin_grant':
      return plus.valid_until ? `Mathua Plus (granted until ${plus.valid_until.slice(0, 10)})` : 'Mathua Plus (granted)'
    case 'contributor':
      return 'Mathua Plus (contributor)'
    case 'owner':
    case 'admin':
      return 'Mathua Plus (staff)'
    case 'trial':
      return 'Mathua Plus (trial)'
    case 'subscription':
      return 'Mathua Plus (paid subscription)'
    default:
      return 'Mathua Plus'
  }
}

function contributorLabel(contributor?: AdminUserContributor): string {
  if (!contributor?.active) return 'Not a contributor'
  if (contributor.github_username) return `Contributor (${contributor.github_username})`
  if (contributor.email) return `Contributor (${contributor.email})`
  return 'Contributor'
}

function AccountDetail() {
  const params = useSearchParams()
  const id = params.get('id') ?? ''
  const { isStaff, can } = useAdminMe()
  const canManagePlus = can('contributors.manage')
  const canManageContributors = can('contributors.manage')
  const canMessage = can('users.read')
  const [data, setData] = useState<AdminUserDetail | null>(null)
  const [error, setError] = useState('')
  const [actionError, setActionError] = useState('')
  const [notice, setNotice] = useState('')
  const [sentThreadId, setSentThreadId] = useState('')
  const [pendingPlusAction, setPendingPlusAction] = useState<'grant' | 'revoke' | null>(null)
  const [durationDays, setDurationDays] = useState(0)
  const [reason, setReason] = useState('')
  const [pendingContributorAction, setPendingContributorAction] = useState<'grant' | 'revoke' | null>(null)
  const [contributorReason, setContributorReason] = useState('')
  const [contributorDialogError, setContributorDialogError] = useState('')
  const [messageOpen, setMessageOpen] = useState(false)
  const [messageSubject, setMessageSubject] = useState('')
  const [messageBody, setMessageBody] = useState('')
  const [messageSendEmail, setMessageSendEmail] = useState(true)
  const [busy, setBusy] = useState(false)

  const refresh = () => {
    if (!id) return
    getAdminUser(id)
      .then((res) => { setData(res); setError('') })
      .catch((e) => setError(getErrorMessage(e)))
  }

  useEffect(() => {
    if (!id) {
      setError('Open this page from a row on the users list or from a report.')
      return
    }
    let live = true
    getAdminUser(id)
      .then((res) => { if (live) { setData(res); setError('') } })
      .catch((e) => { if (live) setError(getErrorMessage(e)) })
    return () => { live = false }
  }, [id])

  async function confirmPlusAction() {
    if (!id || !pendingPlusAction) return
    setBusy(true)
    setActionError('')
    setNotice('')
    try {
      if (pendingPlusAction === 'grant') {
        await grantAdminUserPlus(id, { duration_days: durationDays, reason })
        setNotice(durationDays > 0 ? `Granted Mathua Plus for ${durationDays} days.` : 'Granted Mathua Plus access.')
      } else {
        await revokeAdminUserPlus(id, reason)
        setNotice('Revoked Mathua Plus grant.')
      }
      setPendingPlusAction(null)
      setReason('')
      setDurationDays(0)
      refresh()
    } catch (e) {
      setActionError(getErrorMessage(e))
      setPendingPlusAction(null)
      refresh()
    } finally {
      setBusy(false)
    }
  }

  async function confirmContributorAction() {
    if (!id || !pendingContributorAction) return
    if (!contributorReason.trim()) {
      setContributorDialogError('Enter a reason for this contributor change.')
      return
    }
    setBusy(true)
    setActionError('')
    setNotice('')
    setContributorDialogError('')
    try {
      if (pendingContributorAction === 'grant') {
        await approveAdminContributor({ student_id: id, reason: contributorReason.trim() })
        setNotice('Granted contributor status.')
      } else {
        const contributorID = data?.contributor?.contributor_id
        if (!contributorID) {
          setContributorDialogError('This account has no active contributor record.')
          return
        }
        await revokeAdminContributor(contributorID, contributorReason.trim())
        setNotice('Revoked contributor status.')
      }
      setPendingContributorAction(null)
      setContributorReason('')
      refresh()
    } catch (e) {
      setActionError(getErrorMessage(e))
      setPendingContributorAction(null)
      refresh()
    } finally {
      setBusy(false)
    }
  }

  async function confirmSendMessage() {
    if (!id) return
    if (!messageSubject.trim() || !messageBody.trim()) {
      setActionError('Enter both a subject and a message.')
      return
    }
    setBusy(true)
    setActionError('')
    setNotice('')
    setSentThreadId('')
    try {
      const res = await createAdminMessage({
        student_id: id,
        subject: messageSubject.trim(),
        body: messageBody.trim(),
        send_email: messageSendEmail,
      })
      setSentThreadId(res.thread.id)
      setNotice('Message sent. The learner can reply directly from their inbox.')
      setMessageOpen(false)
      setMessageSubject('')
      setMessageBody('')
      refresh()
    } catch (e) {
      setActionError(getErrorMessage(e))
      setMessageOpen(false)
    } finally {
      setBusy(false)
    }
  }

  const activity = data?.activity

  return (
    <AdminShell>
      <main className="mx-auto w-full max-w-[1200px] min-w-0 px-4 sm:px-6 py-8 sm:py-12 overflow-x-hidden">
        <SectionHeader label="Administration" title="Account" />
  
        <p className="mb-4">
          <Link href="/admin/users" className="font-mono text-xs text-mathua-blue hover:underline">
            ← All accounts
          </Link>
        </p>

        {!isStaff && (
          <p role="status" className="border border-mathua-border bg-mathua-surface p-4 font-mono text-xs text-mathua-secondary">
            This area needs a staff role. If you hold one, sign in with that account.
          </p>
        )}

        {error && (
          <p role="alert" className="border border-mathua-red bg-mathua-surface p-4 font-mono text-xs text-mathua-red">
            {error}
          </p>
        )}

        {!data && !error && (
          <p className="font-mono text-xs text-mathua-muted">Loading account…</p>
        )}

        {data && (
          <>
            <section className="border border-mathua-border bg-mathua-surface p-4">
              <div className="flex items-center gap-3">
                <UserAvatar user={data.user} avatar={data.avatar} leagueTier={data.league_tier} xpTotal={data.xp_total} />
                <div className="flex flex-wrap items-center gap-2">
                  <h2 className="font-mono text-sm text-mathua-primary">{labelFor(data.user)}</h2>
                  <AccountBadge kind={resolveAdminAccountBadge(data.user.role, data.plus)} />
                </div>
              </div>
              <dl className="mt-3 grid grid-cols-1 sm:grid-cols-2 gap-2 font-mono text-[11px] text-mathua-secondary">
                <div><dt className="text-mathua-muted">Account id</dt><dd className="break-all" title={data.user.id}>{data.user.id}</dd></div>
                <div><dt className="text-mathua-muted">Role</dt><dd className={data.user.role === 'student' ? 'text-mathua-muted' : 'text-mathua-blue'}>{roleLabel(data.user.role)}</dd></div>
                <div><dt className="text-mathua-muted">Plus access</dt><dd className={data.plus?.active ? 'text-mathua-blue' : 'text-mathua-muted'}>{plusLabel(data.plus)}</dd></div>
                <div><dt className="text-mathua-muted">Contributor status</dt><dd className={data.contributor?.active ? 'text-mathua-blue' : 'text-mathua-muted'}>{contributorLabel(data.contributor)}</dd></div>
                <div><dt className="text-mathua-muted">Email</dt><dd className="break-all">{data.user.email || ', '}</dd></div>
                <div><dt className="text-mathua-muted">Username</dt><dd>{data.user.username ? `@${data.user.username}` : ', '}</dd></div>
                <div><dt className="text-mathua-muted">Created</dt><dd>{data.user.created_at || ', '}</dd></div>
                <div>
                  <dt className="text-mathua-muted">Sign-in</dt>
                  <dd>{data.user.has_password ? 'Password' : 'OAuth provider, no password'}</dd>
                </div>
              </dl>
              {(canMessage && (data.user.email || data.user.has_password)) || (canManagePlus && (data.plus?.can_grant || data.plus?.can_revoke)) || (canManageContributors && (data.contributor?.can_grant || data.contributor?.can_revoke)) ? (
                <div className="mt-4 flex flex-wrap items-center gap-2 border-t border-mathua-border pt-3">
                  {canMessage && (data.user.email || data.user.has_password) ? (
                    <button
                      type="button"
                      onClick={() => { setActionError(''); setNotice(''); setSentThreadId(''); setMessageSubject(''); setMessageBody(''); setMessageSendEmail(true); setMessageOpen(true) }}
                      className="h-9 border border-mathua-border px-3 font-mono text-xs text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue"
                    >
                      Message
                    </button>
                  ) : null}
                  {canManagePlus && data.plus?.can_grant ? (
                    <button
                      type="button"
                      onClick={() => { setActionError(''); setNotice(''); setSentThreadId(''); setDurationDays(0); setReason(''); setPendingPlusAction('grant') }}
                      className="h-9 border border-mathua-blue px-3 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint"
                    >
                      Grant Plus
                    </button>
                  ) : null}
                  {canManagePlus && data.plus?.can_revoke ? (
                    <button
                      type="button"
                      onClick={() => { setActionError(''); setNotice(''); setSentThreadId(''); setReason(''); setPendingPlusAction('revoke') }}
                      className="h-9 border border-mathua-red px-3 font-mono text-xs text-mathua-red hover:bg-mathua-surface-elevated"
                    >
                      Revoke Plus
                    </button>
                  ) : null}
                  {canManageContributors && data.contributor?.can_grant ? (
                    <button
                      type="button"
                      onClick={() => { setActionError(''); setNotice(''); setSentThreadId(''); setContributorReason(''); setContributorDialogError(''); setPendingContributorAction('grant') }}
                      className="h-9 border border-mathua-blue px-3 font-mono text-xs text-mathua-blue hover:bg-mathua-blue-faint"
                    >
                      Grant Contributor
                    </button>
                  ) : null}
                  {canManageContributors && data.contributor?.can_revoke ? (
                    <button
                      type="button"
                      onClick={() => { setActionError(''); setNotice(''); setSentThreadId(''); setContributorReason(''); setContributorDialogError(''); setPendingContributorAction('revoke') }}
                      className="h-9 border border-mathua-red px-3 font-mono text-xs text-mathua-red hover:bg-mathua-surface-elevated"
                    >
                      Revoke Contributor
                    </button>
                  ) : null}
                </div>
              ) : null}
              {actionError && (
                <p role="alert" className="mt-3 border border-mathua-red bg-mathua-bg p-3 font-mono text-xs text-mathua-red">
                  {actionError}
                </p>
              )}
              {notice && (
                <p role="status" className="mt-3 border border-mathua-green-faint bg-mathua-bg p-3 font-mono text-xs text-mathua-green">
                  {notice}
                  {sentThreadId ? (
                    <>
                      {' '}
                      <Link href={`/admin/messages?id=${encodeURIComponent(sentThreadId)}`} className="underline hover:text-mathua-blue">
                        Open thread
                      </Link>
                    </>
                  ) : null}
                </p>
              )}
              {!data.user.email && !data.user.has_password && (
                <p className="mt-3 font-mono text-[11px] text-mathua-muted">
                  No address and no password: this is an unclaimed guest. Their reports and attempts
                  are real, but the account cannot be signed into or recovered.
                </p>
              )}
            </section>

            {activity && (
              <section className="mt-4">
                <h2 className="mb-2 font-mono text-xs uppercase tracking-wider text-mathua-muted">Activity</h2>
                <dl className="grid grid-cols-2 sm:grid-cols-4 gap-2">
                  <Count label="XP total" value={activity.xp_total} />
                  <Count label="XP today" value={activity.xp_today} />
                  <Count label="Concepts touched" value={activity.concepts_touched} />
                  <Count label="Concepts mastered" value={activity.concepts_mastered} />
                  <Count label="Attempts" value={activity.attempts} />
                  <Count label="Reports filed" value={activity.reports_filed} />
                  <Count label="Last active day" value={activity.last_active_day || ', '} />
                  <Count label="Last attempt" value={activity.last_attempt_at ? activity.last_attempt_at.slice(0, 10) : ', '} />
                </dl>
                <p className="mt-2 font-mono text-[10px] text-mathua-muted">
                  Diagnostic {activity.diagnostic_completed_at ? `completed ${activity.diagnostic_completed_at.slice(0, 10)}` : 'not completed'}.
                  Counts only: answers and attempt rows are not shown here.
                </p>
              </section>
            )}

            <section className="mt-6">
              <h2 className="mb-2 font-mono text-xs uppercase tracking-wider text-mathua-muted">
                Reports from this account ({activity?.reports_filed ?? 0})
              </h2>
              {data.reports.length === 0 ? (
                <p className="font-mono text-xs text-mathua-muted">They have not reported anything.</p>
              ) : (
                <ul className="border border-mathua-border">
                  {data.reports.map((r) => (
                    <li key={r.id} className="border-b border-mathua-border last:border-b-0 p-3">
                      <div className="flex flex-wrap items-baseline justify-between gap-2">
                        <span className="font-mono text-[11px] text-mathua-primary">
                          {r.concept_id || '(no concept)'}
                          <span className="ml-2 text-mathua-muted">{r.kind} · {r.reason}</span>
                        </span>
                        <span className="font-mono text-[10px] text-mathua-muted">#{r.id} · {r.status} · {r.created_at.slice(0, 10)}</span>
                      </div>
                      {r.detail && (
                        <p className="mt-1 font-mono text-[11px] text-mathua-secondary whitespace-pre-wrap break-words">{r.detail}</p>
                      )}
                    </li>
                  ))}
                </ul>
              )}
            </section>

            <section className="mt-6">
              <h2 className="mb-2 font-mono text-xs uppercase tracking-wider text-mathua-muted">Role history</h2>
              {data.history.length === 0 ? (
                <p className="font-mono text-xs text-mathua-muted">No role changes recorded.</p>
              ) : (
                <ul className="border border-mathua-border">
                  {data.history.map((h) => (
                    <li key={h.id} className="border-b border-mathua-border last:border-b-0 p-3 font-mono text-[11px] text-mathua-secondary">
                      <span className="text-mathua-primary">{h.action}</span>
                      {' by '}
                      <span className="break-all">{h.actor_id || '(system)'}</span>
                      <span className="text-mathua-muted"> · {h.created_at.slice(0, 10)}</span>
                    </li>
                  ))}
                </ul>
              )}
            </section>
          </>
        )}
      </main>
      <ConfirmDialog
        open={pendingPlusAction !== null}
        title={pendingPlusAction === 'revoke' ? 'Revoke Mathua Plus grant?' : 'Grant Mathua Plus access?'}
        confirmLabel={pendingPlusAction === 'revoke' ? 'Revoke Plus' : 'Grant Plus'}
        tone={pendingPlusAction === 'revoke' ? 'destructive' : 'default'}
        busy={busy}
        onCancel={() => setPendingPlusAction(null)}
        onConfirm={confirmPlusAction}
      >
        {data && (
          <div className="space-y-3">
            <p>
              {pendingPlusAction === 'grant'
                ? `${labelFor(data.user)} will receive every Mathua Plus capability immediately, without a subscription or charge.`
                : `${labelFor(data.user)} will return to the Free plan immediately. Their learning history stays intact.`}
            </p>
            {pendingPlusAction === 'grant' ? (
              <div>
                <label htmlFor="detail-plus-duration" className="block font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                  Duration
                </label>
                <select
                  id="detail-plus-duration"
                  value={durationDays}
                  onChange={(e) => setDurationDays(Number(e.target.value))}
                  className="mt-1 h-10 w-full border border-mathua-border bg-mathua-bg px-2.5 font-mono text-xs text-mathua-primary focus:border-mathua-blue focus:outline-none"
                >
                  <option value={0}>No expiry (until revoked)</option>
                  <option value={30}>30 days</option>
                  <option value={90}>90 days</option>
                  <option value={365}>1 year</option>
                </select>
              </div>
            ) : null}
            <div>
              <label htmlFor="detail-plus-reason" className="block font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                Audit note (optional)
              </label>
              <input
                id="detail-plus-reason"
                type="text"
                maxLength={240}
                value={reason}
                onChange={(e) => setReason(e.target.value)}
                placeholder={pendingPlusAction === 'grant' ? 'e.g. Donor, beta tester or scholarship' : 'e.g. Pilot ended'}
                className="mt-1 h-10 w-full border border-mathua-border bg-mathua-bg px-2.5 font-mono text-xs text-mathua-primary placeholder:text-mathua-muted focus:border-mathua-blue focus:outline-none"
              />
            </div>
            <p className="text-mathua-muted">Recorded in the audit log.</p>
          </div>
        )}
      </ConfirmDialog>

      <ConfirmDialog
        open={pendingContributorAction !== null}
        title={pendingContributorAction === 'revoke' ? 'Revoke contributor status?' : 'Grant contributor status?'}
        confirmLabel={pendingContributorAction === 'revoke' ? 'Revoke Contributor' : 'Grant Contributor'}
        tone={pendingContributorAction === 'revoke' ? 'destructive' : 'default'}
        busy={busy}
        onCancel={() => { setPendingContributorAction(null); setContributorDialogError('') }}
        onConfirm={confirmContributorAction}
      >
        {data && (
          <div className="space-y-3">
            <p>
              {pendingContributorAction === 'grant'
                ? `${labelFor(data.user)} will receive Contributor status and every Mathua Plus capability immediately. This does not require a linked GitHub id or email.`
                : `${labelFor(data.user)} will lose Contributor status and return to the plan their other access provides. Their learning history stays intact.`}
            </p>
            <div>
              <label htmlFor="detail-contributor-reason" className="block font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                Reason
              </label>
              <input
                id="detail-contributor-reason"
                type="text"
                maxLength={240}
                value={contributorReason}
                onChange={(e) => { setContributorReason(e.target.value); setContributorDialogError('') }}
                placeholder={pendingContributorAction === 'grant' ? 'e.g. Merged contribution to Mathua' : 'e.g. Contribution reversed'}
                className="mt-1 h-10 w-full border border-mathua-border bg-mathua-bg px-2.5 font-mono text-xs text-mathua-primary placeholder:text-mathua-muted focus:border-mathua-blue focus:outline-none"
              />
            </div>
            {contributorDialogError ? (
              <p role="alert" className="font-mono text-[11px] text-mathua-red">{contributorDialogError}</p>
            ) : null}
            <p className="text-mathua-muted">Recorded in the contributor audit log.</p>
          </div>
        )}
      </ConfirmDialog>

      <ConfirmDialog
        open={messageOpen}
        title={data ? `Message ${labelFor(data.user)}` : 'Message user'}
        confirmLabel="Send message"
        tone="default"
        busy={busy}
        onCancel={() => setMessageOpen(false)}
        onConfirm={confirmSendMessage}
      >
        {data && (
          <div className="space-y-3">
            <p className="text-mathua-secondary">
              Starts a two-way conversation in {labelFor(data.user)}&apos;s Mathua inbox. They can read and reply directly inside the app.
            </p>
            <div>
              <label htmlFor="detail-msg-subject" className="block font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                Subject
              </label>
              <input
                id="detail-msg-subject"
                type="text"
                maxLength={140}
                value={messageSubject}
                onChange={(e) => setMessageSubject(e.target.value)}
                placeholder="e.g. Welcome to Mathua Plus"
                className="mt-1 h-10 w-full border border-mathua-border bg-mathua-bg px-2.5 font-mono text-xs text-mathua-primary placeholder:text-mathua-muted focus:border-mathua-blue focus:outline-none"
              />
            </div>
            <div>
              <label htmlFor="detail-msg-body" className="block font-mono text-[10px] uppercase tracking-wider text-mathua-muted">
                Message
              </label>
              <textarea
                id="detail-msg-body"
                rows={4}
                maxLength={4000}
                value={messageBody}
                onChange={(e) => setMessageBody(e.target.value)}
                placeholder="Write your message…"
                className="mt-1 w-full border border-mathua-border bg-mathua-bg p-2.5 text-sm text-mathua-primary placeholder:text-mathua-muted focus:border-mathua-blue focus:outline-none"
              />
            </div>
            <label className="flex items-center gap-2 font-mono text-[11px] text-mathua-secondary">
              <input
                type="checkbox"
                checked={messageSendEmail}
                onChange={(e) => setMessageSendEmail(e.target.checked)}
              />
              Also email learner if their address is verified
            </label>
          </div>
        )}
      </ConfirmDialog>
    </AdminShell>
  )
}

export default function AdminUserDetailPage() {
  return (
    <Suspense fallback={<div style={{ background: 'var(--bg)', minHeight: '100vh' }} />}>
      <AccountDetail />
    </Suspense>
  )
}
