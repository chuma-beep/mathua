'use client'

import { useEffect, useState } from 'react'
import Link from 'next/link'
import Header from '../../components/Header'
import Footer from '../../components/Footer'
import SectionHeader from '../../components/SectionHeader'
import { useAuthState } from '../../hooks/useAuthState'
import {
  getBillingStatus,
  getConfig,
  getEntitlements,
  getErrorMessage,
  requestCheckout,
  type BillingStatus,
  type Entitlement,
  type PlusPricing,
} from '../../lib/api'

function dateLabel(value?: string) {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return date.toLocaleDateString(undefined, { year: 'numeric', month: 'long', day: 'numeric' })
}

// Money arrives in minor units so no rounding happens on the wire. A whole
// amount is shown without cents: "$10", not "$10.00".
function money(minor: number, currency: string) {
  const whole = minor % 100 === 0
  return new Intl.NumberFormat(undefined, {
    style: 'currency',
    currency,
    minimumFractionDigits: whole ? 0 : 2,
    maximumFractionDigits: whole ? 0 : 2,
  }).format(minor / 100)
}

const FREE_FEATURES = [
  'The complete curriculum and lessons',
  'Diagnostic, practice and mastery progression',
  'XP, streaks, review scheduling and history',
  'The existing learning loop, without a time limit',
]

const PLUS_FEATURES = [
  {
    title: 'Reasoning Lab',
    body: 'Original assumption, counterexample and proof-order exercises with a recorded attempt history. No XP or mastery side effects.',
    href: '/reasoning',
  },
  {
    title: 'Readiness & Retention',
    body: 'The Course Mapper dashboard: coverage, retention risk, review debt, recent accuracy and prerequisite weaknesses, with the evidence behind each figure.',
    href: '/course-mapper',
  },
  {
    title: 'Course Mapper',
    body: 'Upload a PDF or DOCX syllabus, review every extracted topic and mapping, correct it, then build a deadline-aware plan.',
    href: '/course-mapper',
  },
]

export default function UpgradePage() {
  const { loggedIn } = useAuthState()
  const [entitlement, setEntitlement] = useState<Entitlement | null>(null)
  const [billing, setBilling] = useState<BillingStatus | null>(null)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')
  const [busy, setBusy] = useState(false)
  const [plan, setPlan] = useState<'monthly' | 'annual'>('monthly')
  const [pricing, setPricing] = useState<PlusPricing | null>(null)

  useEffect(() => {
    let live = true
    // The price list is public and comes from the server, because the page and
    // the checkout must show the same numbers. It is fetched for guests too:
    // a visitor decides whether Plus is worth an account before signing in.
    getConfig()
      .then((cfg) => {
        if (live) setPricing(cfg?.plus_pricing ?? null)
      })
      .catch(() => {
        if (live) setPricing(null)
      })
    return () => {
      live = false
    }
  }, [])

  useEffect(() => {
    if (!loggedIn) {
      setEntitlement(null)
      setBilling(null)
      return
    }
    let live = true
    Promise.all([getEntitlements(), getBillingStatus()])
      .then(([ent, status]) => {
        if (!live) return
        setEntitlement(ent)
        setBilling(status)
      })
      .catch((err) => {
        if (live) setError(getErrorMessage(err))
      })
    return () => {
      live = false
    }
  }, [loggedIn])

  const hasPlus = entitlement?.premium ?? false
  const isContributor = entitlement?.contributor ?? false

  const checkout = async () => {
    setBusy(true)
    setNotice('')
    try {
      const session = await requestCheckout(plan)
      window.location.assign(session.checkout_url)
    } catch (err) {
      const message = getErrorMessage(err)
      setNotice(
        message.includes('not open')
          ? 'Billing is not open in this build. Your interest was recorded and no payment was taken.'
          : message,
      )
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <Header />
      <main className="mx-auto w-full max-w-5xl px-4 pb-24 pt-24 sm:px-6">
        <SectionHeader label="Mathua Plus" title="More than the next question" />
        <p className="max-w-3xl font-mono text-[12px] leading-6 text-mathua-secondary">
          Mathua&apos;s learning loop stays free. Plus adds reasoning assessment, an evidence-based
          readiness view and the Course Mapper workflow. One price in US dollars for every learner.
        </p>

        {error ? (
          <p role="alert" className="mt-6 border border-mathua-border p-3 font-mono text-xs text-mathua-primary">
            {error}
          </p>
        ) : null}

        {loggedIn && hasPlus ? (
          <section className="mt-8 border border-mathua-blue bg-mathua-surface p-5">
            <h2 className="font-mono text-xs uppercase tracking-[0.2em] text-mathua-blue">
              {isContributor ? 'Contributor access' : 'Plus is active'}
            </h2>
            <p className="mt-2 text-sm text-mathua-primary">
              {isContributor
                ? 'Your approved contributor record grants every Mathua Plus capability. There is no subscription and no charge.'
                : 'Your subscription is verified by the server. Entitlements are read from Mathua\u2019s own records, not from this page.'}
            </p>
            <dl className="mt-4 grid gap-3 font-mono text-[11px] text-mathua-secondary sm:grid-cols-2">
              <div>
                <dt className="uppercase tracking-wide text-mathua-muted">Status</dt>
                <dd className="mt-1 text-mathua-primary">{billing?.status ?? entitlement?.status}</dd>
              </div>
              <div>
                <dt className="uppercase tracking-wide text-mathua-muted">Access source</dt>
                <dd className="mt-1 text-mathua-primary">{entitlement?.access_source ?? billing?.source ?? 'unknown'}</dd>
              </div>
              {billing?.current_period_end ? (
                <div>
                  <dt className="uppercase tracking-wide text-mathua-muted">Paid through</dt>
                  <dd className="mt-1 text-mathua-primary">{dateLabel(billing.current_period_end)}</dd>
                </div>
              ) : null}
              {billing?.cancel_at ? (
                <div>
                  <dt className="uppercase tracking-wide text-mathua-muted">Cancels</dt>
                  <dd className="mt-1 text-mathua-primary">{dateLabel(billing.cancel_at)}</dd>
                </div>
              ) : null}
            </dl>
            {billing?.message ? (
              <p className="mt-4 font-mono text-[11px] text-mathua-secondary">{billing.message}</p>
            ) : null}
            <div className="mt-4 flex flex-wrap gap-2">
              <Link href="/reasoning" className="inline-flex min-h-[44px] items-center border border-mathua-border px-3 font-mono text-xs text-mathua-blue hover:border-mathua-blue">
                Open Reasoning Lab
              </Link>
              <Link href="/course-mapper" className="inline-flex min-h-[44px] items-center border border-mathua-border px-3 font-mono text-xs text-mathua-blue hover:border-mathua-blue">
                Open Course Mapper
              </Link>
            </div>
          </section>
        ) : null}

        <div className="mt-10 grid gap-6 lg:grid-cols-2">
          <section className="border border-mathua-border p-5">
            <h2 className="font-mono text-xs uppercase tracking-[0.2em] text-mathua-muted">Free</h2>
            <p className="mt-2 font-sans text-2xl text-mathua-primary">The learning loop</p>
            <ul className="mt-4 space-y-2 text-sm text-mathua-secondary">
              {FREE_FEATURES.map((item) => (
                <li key={item} className="flex gap-2">
                  <span aria-hidden="true" className="text-mathua-muted">-</span>
                  <span>{item}</span>
                </li>
              ))}
            </ul>
          </section>

          <section className="border border-mathua-blue p-5">
            <h2 className="font-mono text-xs uppercase tracking-[0.2em] text-mathua-blue">Plus</h2>
            <p className="mt-2 font-sans text-2xl text-mathua-primary">Reasoning, readiness and a plan</p>
            <div className="mt-4 space-y-4">
              {PLUS_FEATURES.map((feature) => (
                <div key={feature.title}>
                  <h3 className="font-mono text-xs text-mathua-primary">{feature.title}</h3>
                  <p className="mt-1 text-sm text-mathua-secondary">{feature.body}</p>
                  {hasPlus ? (
                    <Link href={feature.href} className="mt-1 inline-block font-mono text-[11px] text-mathua-blue underline underline-offset-4">
                      Open
                    </Link>
                  ) : null}
                </div>
              ))}
            </div>
            {!hasPlus ? (
              <div className="mt-5 border-t border-mathua-border pt-4">
                {pricing ? (
                  <>
                    <fieldset>
                      <legend className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Billing period</legend>
                      <div className="mt-2 flex flex-wrap gap-2">
                        {(['monthly', 'annual'] as const).map((value) => (
                          <button
                            key={value}
                            type="button"
                            aria-pressed={plan === value}
                            onClick={() => setPlan(value)}
                            className={`min-h-[44px] border px-3 font-mono text-xs ${plan === value ? 'border-mathua-blue text-mathua-blue' : 'border-mathua-border text-mathua-secondary'}`}
                          >
                            {value === 'monthly'
                              ? `Monthly \u00b7 ${money(pricing.monthly_minor, pricing.currency)}`
                              : `Annual \u00b7 ${money(pricing.annual_minor, pricing.currency)}`}
                          </button>
                        ))}
                      </div>
                    </fieldset>

                    <div className="mt-4" aria-live="polite">
                      {plan === 'monthly' ? (
                        <>
                          <p className="font-sans text-2xl text-mathua-primary">
                            {money(pricing.monthly_minor, pricing.currency)}
                            <span className="ml-1 font-mono text-xs text-mathua-secondary">per month</span>
                          </p>
                          <p className="mt-1 text-sm text-mathua-secondary">Billed every month. Cancel any time.</p>
                        </>
                      ) : (
                        <>
                          <p className="font-sans text-2xl text-mathua-primary">
                            {money(pricing.annual_minor, pricing.currency)}
                            <span className="ml-1 font-mono text-xs text-mathua-secondary">per year</span>
                          </p>
                          <p className="mt-1 text-sm text-mathua-secondary">
                            {money(pricing.annual_monthly_equivalent_minor, pricing.currency)} a month
                            equivalent, billed {money(pricing.annual_minor, pricing.currency)} once a year.
                          </p>
                          <p className="mt-1 font-mono text-[11px] text-mathua-blue">
                            Save {pricing.savings_percent}% against twelve monthly payments.
                          </p>
                        </>
                      )}
                    </div>

                    <p className="mt-3 font-mono text-[10px] leading-5 text-mathua-muted">
                      Prices are in {pricing.currency}. Paddle may show your local currency at checkout.
                      The amount shown there is the amount charged.
                    </p>
                    <p className="mt-1 font-mono text-[10px] leading-5 text-mathua-muted">
                      No free trial. Plus starts after the first verified payment.
                    </p>

                    {billing?.checkout_available ? (
                      <>
                        <button
                          type="button"
                          onClick={checkout}
                          disabled={busy || !loggedIn}
                          className="mt-3 min-h-[44px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue disabled:opacity-50"
                        >
                          {busy ? 'Opening checkout' : `Continue with ${plan}`}
                        </button>
                        <p className="mt-2 font-mono text-[10px] text-mathua-muted">
                          You finish on Paddle&apos;s checkout page. Card details never reach Mathua.
                        </p>
                      </>
                    ) : (
                      <>
                        <p className="mt-2 font-mono text-[11px] text-mathua-secondary">
                          Billing is not open yet. The button records interest and cannot create a
                          checkout or charge a card.
                        </p>
                        <button
                          type="button"
                          onClick={checkout}
                          disabled={busy || !loggedIn}
                          className="mt-3 min-h-[44px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue disabled:opacity-50"
                        >
                          {busy ? 'Recording' : 'Register interest'}
                        </button>
                      </>
                    )}
                    {!loggedIn ? (
                      <p className="mt-2 font-mono text-[10px] text-mathua-muted">
                        <Link href="/login" className="underline underline-offset-4">Sign in</Link> to continue.
                      </p>
                    ) : null}
                    {notice ? (
                      <p role="status" className="mt-2 font-mono text-[11px] text-mathua-secondary">{notice}</p>
                    ) : null}
                  </>
                ) : (
                  <p className="font-mono text-[11px] text-mathua-secondary">
                    Prices are unavailable right now. Reload the page to try again.
                  </p>
                )}
              </div>
            ) : null}
          </section>
        </div>

        <section className="mt-10 border border-mathua-border p-5">
          <h2 className="font-mono text-xs uppercase tracking-[0.2em] text-mathua-muted">Cancellation and refunds</h2>
          <p className="mt-2 text-sm text-mathua-secondary">
            Cancel in Settings at any time. Access continues to the paid-through date. A failed
            renewal has a three-day grace period. A first charge can be refunded within 14 days if
            Plus was not substantially used. The full policy is on the{' '}
            <Link href="/refund-policy" className="text-mathua-blue underline underline-offset-4">refund page</Link>{' '}
            and the{' '}
            <Link href="/terms" className="text-mathua-blue underline underline-offset-4">terms page</Link>.
          </p>
        </section>

        <section className="mt-10 border border-mathua-border p-5">
          <h2 className="font-mono text-xs uppercase tracking-[0.2em] text-mathua-muted">Contributors</h2>
          <p className="mt-2 text-sm text-mathua-secondary">
            Approved contributors receive every Plus capability without a subscription or payment.
            Approval is manual and based on a qualifying contribution, not on starring the
            repository or opening an issue. Sign in with GitHub so Mathua can recognise the
            verified numeric account id; the username is display data and can change.
          </p>
          <p className="mt-2 text-sm text-mathua-secondary">
            The contributor record is not public. An administrator reviews the contribution and
            records the decision. Revocation is explicit and audited.
          </p>
        </section>

        <p className="mt-8 font-mono text-[10px] leading-5 text-mathua-muted">
          Prices are listed in US dollars. Checkout is created by the server from the two configured
          plans, so a browser cannot choose or change an amount. The free learning loop is not
          time-limited and does not depend on a payment method.
        </p>
      </main>
      <Footer />
    </>
  )
}
