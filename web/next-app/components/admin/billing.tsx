'use client'

import { useCallback, useEffect, useState } from 'react'
import {
  AdminRevenue,
  AdminInfrastructure,
  adminInfrastructure,
  adminRevenue,
  getErrorMessage,
} from '../../lib/api'
import { Skeleton } from '../ui/skeleton'

function money(minor: number, currency: string): string {
  try {
    return new Intl.NumberFormat('en-US', { style: 'currency', currency }).format(minor / 100)
  } catch {
    return `${(minor / 100).toFixed(2)} ${currency}`
  }
}

function usd(amount: number): string {
  return new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD' }).format(amount)
}

function number(value: number): string {
  return value.toLocaleString()
}

export default function AdminBillingDashboard() {
  const [days, setDays] = useState(30)
  const [revenue, setRevenue] = useState<AdminRevenue | null>(null)
  const [infra, setInfra] = useState<AdminInfrastructure | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)

  const load = useCallback((windowDays: number) => {
    let cancelled = false
    setLoading(true)
    setError('')
    Promise.all([adminRevenue(windowDays), adminInfrastructure(windowDays)])
      .then(([r, i]) => {
        if (cancelled) return
        setRevenue(r)
        setInfra(i)
      })
      .catch((e) => {
        if (!cancelled) setError(getErrorMessage(e))
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => { cancelled = true }
  }, [])

  useEffect(() => load(days), [days, load])

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-center gap-2">
        {[7, 30, 90].map((d) => (
          <button
            key={d}
            type="button"
            onClick={() => setDays(d)}
            className={`border px-3 py-1.5 font-mono text-[11px] ${
              days === d
                ? 'border-mathua-blue bg-mathua-blue-faint text-mathua-blue'
                : 'border-mathua-border bg-mathua-surface text-mathua-secondary hover:text-mathua-primary'
            }`}
          >
            {d}d
          </button>
        ))}
      </div>

      {error && (
        <p role="alert" className="border border-mathua-red bg-mathua-surface p-4 font-mono text-xs text-mathua-red">
          {error}
        </p>
      )}

      {loading && !revenue && !infra && <Skeleton className="h-48 w-full" />}

      {revenue && (
        <section aria-labelledby="revenue-heading" className="border border-mathua-border bg-mathua-surface p-5">
          <div className="flex flex-wrap items-baseline justify-between gap-2">
            <h2 id="revenue-heading" className="font-serif text-xl text-mathua-primary">Payments and revenue</h2>
            <span className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">User payments to Mathua</span>
          </div>
          <p className="mt-2 max-w-3xl font-mono text-[11px] text-mathua-secondary">{revenue.labels.actual_provider_reported}</p>
          <p className="mt-1 max-w-3xl font-mono text-[11px] text-mathua-secondary">{revenue.labels.estimated_mrr}</p>

          <div className="mt-5 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            {revenue.totals.length === 0 ? (
              <p className="font-mono text-xs text-mathua-muted">No provider-reported payments in this window.</p>
            ) : revenue.totals.map((t) => (
              <div key={t.currency} className="border border-mathua-border bg-mathua-surface p-4">
                <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Gross payments ({t.currency})</p>
                <p className="mt-1 font-mono text-lg text-mathua-primary tabular-nums">{money(t.gross_minor, t.currency)}</p>
                <dl className="mt-3 space-y-1 font-mono text-[11px]">
                  <div className="flex justify-between gap-2"><dt className="text-mathua-muted">Payments</dt><dd>{number(t.payments)}</dd></div>
                  <div className="flex justify-between gap-2"><dt className="text-mathua-muted">Refunds</dt><dd>{money(t.refund_minor, t.currency)}</dd></div>
                  <div className="flex justify-between gap-2"><dt className="text-mathua-muted">Chargebacks</dt><dd>{money(t.chargeback_minor, t.currency)}</dd></div>
                  <div className="flex justify-between gap-2"><dt className="text-mathua-muted">Fees</dt><dd>{money(t.fee_minor, t.currency)}</dd></div>
                  <div className="flex justify-between gap-2 border-t border-mathua-border pt-1"><dt className="text-mathua-primary">Net</dt><dd className="text-mathua-primary">{money(t.net_minor, t.currency)}</dd></div>
                </dl>
              </div>
            ))}
          </div>

          <div className="mt-5 flex flex-wrap gap-6 border-t border-mathua-border pt-4">
            <div>
              <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">Estimated MRR (active/trialing)</p>
              <p className="mt-1 font-mono text-lg text-mathua-primary tabular-nums">
                {money(revenue.mrr_estimate.estimated_monthly_minor, revenue.mrr_estimate.currency)}
              </p>
              <p className="mt-1 font-mono text-[10px] text-mathua-muted">
                {number(revenue.mrr_estimate.active_subscriptions)} active or trialing subscriptions
                {revenue.mrr_estimate.prices_configured ? '' : ' (price IDs not configured)'}
              </p>
            </div>
          </div>

          <h3 className="mt-6 font-mono text-[11px] uppercase tracking-wider text-mathua-muted">Recent payments and adjustments</h3>
          {revenue.recent.length === 0 ? (
            <p className="mt-2 font-mono text-xs text-mathua-muted">No payment records in this window.</p>
          ) : (
            <div className="mt-2 overflow-x-auto">
              <table className="w-full min-w-[720px] border-collapse font-mono text-[11px]">
                <thead>
                  <tr className="border-b border-mathua-border text-left text-mathua-muted">
                    <th className="py-2 pr-3 font-normal">When</th>
                    <th className="py-2 pr-3 font-normal">Learner</th>
                    <th className="py-2 pr-3 font-normal">Kind</th>
                    <th className="py-2 pr-3 font-normal">Status</th>
                    <th className="py-2 pr-3 text-right font-normal">Gross</th>
                    <th className="py-2 text-right font-normal">Net</th>
                  </tr>
                </thead>
                <tbody>
                  {revenue.recent.map((tx) => (
                    <tr key={tx.id} className="border-b border-mathua-border">
                      <td className="py-2 pr-3 text-mathua-secondary">{tx.occurred_at.slice(0, 10)}</td>
                      <td className="py-2 pr-3 text-mathua-primary">
                        {tx.student_username ? `@${tx.student_username}` : tx.student_name || tx.student_id || 'Unlinked'}
                      </td>
                      <td className="py-2 pr-3 capitalize text-mathua-secondary">{tx.kind.replace(/_/g, ' ')}</td>
                      <td className="py-2 pr-3 text-mathua-secondary">{tx.status || '—'}</td>
                      <td className="py-2 pr-3 text-right tabular-nums">{money(tx.gross_minor, tx.currency)}</td>
                      <td className="py-2 text-right tabular-nums">{money(tx.net_minor, tx.currency)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>
      )}

      {infra && (
        <section aria-labelledby="infra-heading" className="border border-mathua-border bg-mathua-surface p-5">
          <div className="flex flex-wrap items-baseline justify-between gap-2">
            <h2 id="infra-heading" className="font-serif text-xl text-mathua-primary">Infrastructure costs</h2>
            <span className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">What Mathua pays providers</span>
          </div>
          <p className="mt-2 max-w-3xl font-mono text-[11px] text-mathua-secondary">{infra.labels.estimated}</p>
          <p className="mt-1 max-w-3xl font-mono text-[11px] text-mathua-secondary">{infra.labels.actual_provider_reported}</p>
          <p className="mt-1 max-w-3xl font-mono text-[11px] text-mathua-secondary">{infra.labels.allocated_per_user}</p>

          <div className="mt-5 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <Metric label="Estimated monthly cost" value={usd(infra.cost.estimated_monthly.total_usd)} hint={`Fixed ${usd(infra.cost.estimated_monthly.fixed_usd)} · Variable ${usd(infra.cost.estimated_monthly.variable_usd)}`} />
            <Metric label="Actual provider bills" value={money(infra.cost.actual_provider_reported.amount_minor, infra.cost.currency)} hint={`${infra.cost.actual_provider_reported.records.length} imported record(s)`} />
            <Metric label="Cost per active user" value={usd(infra.cost.allocated_per_user.cost_per_active_user_usd)} hint="Estimated allocation" />
            <Metric label="Cost per paying user" value={usd(infra.cost.allocated_per_user.cost_per_paying_user_usd)} hint="Estimated allocation" />
          </div>

          {infra.cost.monthly_budget_usd > 0 && (
            <p className={`mt-4 border p-3 font-mono text-xs ${infra.cost.budget_exceeded ? 'border-mathua-red text-mathua-red' : 'border-mathua-border text-mathua-secondary'}`}>
              Monthly budget: {usd(infra.cost.monthly_budget_usd)} — {infra.cost.budget_exceeded ? 'estimate exceeds the configured budget.' : 'estimate is within the configured budget.'}
            </p>
          )}

          <dl className="mt-5 grid gap-3 border-t border-mathua-border pt-4 font-mono text-[11px] sm:grid-cols-2 lg:grid-cols-4">
            <Fact label="Active free accounts" value={number(infra.usage.active_users.free_registered)} />
            <Fact label="Active Plus accounts" value={number(infra.usage.active_users.plus_registered)} />
            <Fact label="Active anonymous" value={number(infra.usage.active_users.anonymous)} />
            <Fact label="API requests" value={number(infra.usage.summary.api_requests ?? 0)} />
            <Fact label="AI requests" value={number(infra.usage.summary.ai_requests ?? 0)} />
            <Fact label="AI tokens" value={number(infra.usage.summary.ai_tokens ?? 0)} />
            <Fact label="Database queries" value={number(infra.usage.summary.db_queries ?? 0)} />
            <Fact label="Quota denials" value={number(infra.usage.summary.quota_denials ?? 0)} />
          </dl>
        </section>
      )}
    </div>
  )
}

function Metric({ label, value, hint }: { label: string; value: string; hint?: string }) {
  return (
    <div className="border border-mathua-border bg-mathua-surface p-4">
      <p className="font-mono text-[10px] uppercase tracking-wider text-mathua-muted">{label}</p>
      <p className="mt-1 font-mono text-lg text-mathua-primary tabular-nums">{value}</p>
      {hint && <p className="mt-1 font-mono text-[10px] text-mathua-muted">{hint}</p>}
    </div>
  )
}

function Fact({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex justify-between gap-2">
      <dt className="text-mathua-muted">{label}</dt>
      <dd className="text-mathua-primary tabular-nums">{value}</dd>
    </div>
  )
}
