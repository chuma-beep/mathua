'use client'

import { useState } from 'react'
import Link from 'next/link'
import SettingsCard from './SettingsCard'
import AccountBadge from '../AccountBadge'
import { cancelSubscription, getBillingPortal, getBillingStatus, type AccountBadgeKind, type BillingStatus, type UserSettings } from '../../lib/api'

function billingDate(value?: string): string {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return date.toLocaleDateString(undefined, { year: 'numeric', month: 'long', day: 'numeric' })
}

function billingStatusLabel(billing: BillingStatus): string {
  if (billing.status === 'owner') return 'Owner access'
  if (billing.status === 'admin') return 'Admin access'
  if (billing.status === 'contributor') return 'Contributor access'
  if (billing.source === 'admin_grant' && billing.plan === 'premium') return 'Admin grant'
  if (!billing.status || billing.status === 'unknown') {
    return billing.plan === 'premium' ? 'active' : 'No subscription'
  }
  return billing.status.replace(/_/g, ' ')
}

interface BillingSettingsProps {
  billing: BillingStatus | null
  onBillingChange: (next: BillingStatus) => void
  settings?: UserSettings
  onShowBadges?: (show: boolean) => void
  highlightedId: string
}

function badgeFromBilling(billing: BillingStatus | null): AccountBadgeKind | null {
  if (!billing) return null
  if (
    billing.status === 'owner' ||
    billing.source === 'owner' ||
    billing.status === 'admin' ||
    billing.source === 'admin'
  ) {
    return null
  }
  if (billing.status === 'contributor' || billing.source === 'contributor') return 'contributor'
  if (billing.plan === 'premium') return 'plus'
  return null
}

export default function BillingSettings({
  billing,
  onBillingChange,
  settings,
  onShowBadges,
  highlightedId,
}: BillingSettingsProps) {
  const badgeKind = badgeFromBilling(billing)
  const showBadges = settings?.show_badges !== false
  const [confirmingCancel, setConfirmingCancel] = useState(false)
  const [canceling, setCanceling] = useState(false)
  const [cancelMessage, setCancelMessage] = useState('')
  const [portalBusy, setPortalBusy] = useState(false)
  const [portalMessage, setPortalMessage] = useState('')

  const confirmCancelSubscription = async () => {
    setCanceling(true)
    setCancelMessage('')
    try {
      const result = await cancelSubscription()
      setCancelMessage(result.message)
      setConfirmingCancel(false)
      try {
        onBillingChange(await getBillingStatus())
      } catch {
        // Keep confirmation message even if re-read fails.
      }
    } catch (e) {
      setCancelMessage(e instanceof Error ? e.message : 'Could not cancel the subscription')
    } finally {
      setCanceling(false)
    }
  }

  const openBillingPortal = async () => {
    setPortalMessage('')
    setPortalBusy(true)
    const tab = window.open('', '_blank')
    if (tab) tab.opener = null
    try {
      const url = await getBillingPortal()
      if (tab) {
        tab.location.href = url
      } else {
        window.location.href = url
      }
    } catch {
      tab?.close()
      setPortalMessage('Could not open the Paddle portal. Try again in a moment.')
    } finally {
      setPortalBusy(false)
    }
  }

  return (
    <div id="subscription" className="space-y-4">
      <SettingsCard
        id="setting-plan-billing"
        title="Plan and billing"
        description="The server decides your plan from Mathua's own records. A cancellation takes effect at the end of the paid period."
        highlighted={highlightedId === 'setting-plan-billing'}
      >
        {billing === null ? (
          <p className="font-mono text-[11px] text-mathua-muted">Reading your plan.</p>
        ) : (
          <>
            <dl className="grid gap-3 font-mono text-[11px] sm:grid-cols-2 border border-mathua-border bg-mathua-code p-3.5">
              <div>
                <dt className="uppercase tracking-wide text-mathua-muted">Plan</dt>
                <dd className="mt-1 text-mathua-primary">
                  {billing.plan === 'premium' ? 'Mathua Plus' : 'Free'}
                </dd>
              </div>
              <div>
                <dt className="uppercase tracking-wide text-mathua-muted">Status</dt>
                <dd className="mt-1 text-mathua-primary">{billingStatusLabel(billing)}</dd>
              </div>
              {billing.valid_until ? (
                <div>
                  <dt className="uppercase tracking-wide text-mathua-muted">Access until</dt>
                  <dd className="mt-1 text-mathua-primary">{billingDate(billing.valid_until)}</dd>
                </div>
              ) : null}
              {billing.current_period_end ? (
                <div>
                  <dt className="uppercase tracking-wide text-mathua-muted">Paid through</dt>
                  <dd className="mt-1 text-mathua-primary">{billingDate(billing.current_period_end)}</dd>
                </div>
              ) : null}
              {billing.cancel_at ? (
                <div>
                  <dt className="uppercase tracking-wide text-mathua-muted">Cancels</dt>
                  <dd className="mt-1 text-mathua-primary">{billingDate(billing.cancel_at)}</dd>
                </div>
              ) : null}
            </dl>

            <p className="mt-3 font-mono text-[11px] leading-5 text-mathua-secondary">{billing.message}</p>

            {billing.plan === 'premium' &&
            billing.provider === 'paddle' &&
            billing.source !== 'admin_grant' &&
            billing.status !== 'owner' &&
            billing.status !== 'admin' &&
            billing.status !== 'contributor' &&
            !billing.cancel_at ? (
              <div className="mt-4">
                {confirmingCancel ? (
                  <div className="flex flex-wrap items-center gap-2">
                    <p className="font-mono text-[11px] text-mathua-secondary">
                      {billing.current_period_end || billing.valid_until
                        ? `Access continues until ${billingDate(billing.current_period_end || billing.valid_until)}. Cancel anyway?`
                        : 'Access continues until the end of the paid period. Cancel anyway?'}
                    </p>
                    <button
                      type="button"
                      onClick={() => void confirmCancelSubscription()}
                      disabled={canceling}
                      className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-9 text-xs font-mono disabled:opacity-40"
                    >
                      {canceling ? 'Cancelling' : 'Yes, cancel'}
                    </button>
                    <button
                      type="button"
                      onClick={() => setConfirmingCancel(false)}
                      disabled={canceling}
                      className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-9 text-xs font-mono disabled:opacity-40"
                    >
                      Keep it
                    </button>
                  </div>
                ) : (
                  <button
                    type="button"
                    onClick={() => {
                      setCancelMessage('')
                      setConfirmingCancel(true)
                    }}
                    className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-9 text-xs font-mono"
                  >
                    Cancel subscription
                  </button>
                )}
              </div>
            ) : null}

            {cancelMessage ? (
              <p role="status" className="mt-2 font-mono text-[11px] leading-5 text-mathua-secondary">
                {cancelMessage}
              </p>
            ) : null}

            {billing.provider === 'paddle' && billing.provider_customer_id ? (
              <div className="mt-4">
                <button
                  type="button"
                  onClick={() => void openBillingPortal()}
                  disabled={portalBusy}
                  className="border border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue rounded-none px-4 h-9 text-xs font-mono disabled:opacity-40"
                >
                  {portalBusy ? 'Opening Paddle' : 'Manage payment method and invoices'}
                </button>
                {portalMessage ? (
                  <p role="status" className="mt-2 font-mono text-[11px] leading-5 text-mathua-secondary">
                    {portalMessage}
                  </p>
                ) : null}
              </div>
            ) : null}
          </>
        )}

        {badgeKind && onShowBadges ? (
          <div className="mt-4 border-t border-mathua-border pt-4">
            <div className="flex flex-wrap items-center gap-2">
              <p className="font-mono text-xs text-mathua-primary">Account badge</p>
              {showBadges ? <AccountBadge kind={badgeKind} showLabel /> : <span className="font-mono text-[10px] uppercase text-mathua-muted">Hidden</span>}
            </div>
            <p className="mt-1 font-mono text-[11px] leading-5 text-mathua-muted">
              Choose whether to display your badge on your profile, sidebar and leaderboards.
            </p>
            <div className="mt-3 flex flex-wrap gap-2">
              <button
                type="button"
                aria-pressed={showBadges}
                onClick={() => onShowBadges(true)}
                className={`border rounded-none px-4 h-9 text-xs font-mono transition-colors ${
                  showBadges
                    ? 'border-mathua-blue text-mathua-blue bg-mathua-blue-faint'
                    : 'border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue'
                }`}
              >
                Show my badge
              </button>
              <button
                type="button"
                aria-pressed={!showBadges}
                onClick={() => onShowBadges(false)}
                className={`border rounded-none px-4 h-9 text-xs font-mono transition-colors ${
                  !showBadges
                    ? 'border-mathua-blue text-mathua-blue bg-mathua-blue-faint'
                    : 'border-mathua-border text-mathua-secondary hover:border-mathua-blue hover:text-mathua-blue'
                }`}
              >
                Hide my badge
              </button>
            </div>
          </div>
        ) : null}

        {billing?.status !== 'owner' && billing?.status !== 'admin' && billing?.status !== 'contributor' ? (
          <div className="mt-4 border-t border-mathua-border pt-3">
            <Link
              href="/upgrade"
              className="inline-flex min-h-[36px] items-center font-mono text-xs text-mathua-blue hover:text-mathua-blue-hover"
            >
              {billing?.plan === 'premium' ? 'See what Plus includes' : 'Compare Free and Plus'}
            </Link>
          </div>
        ) : null}
      </SettingsCard>
    </div>
  )
}
