'use client'

import { useEffect, useState } from 'react'
import Link from 'next/link'
import Header from '../../components/Header'
import Footer from '../../components/Footer'
import SectionHeader from '../../components/SectionHeader'
import { useAuthState } from '../../hooks/useAuthState'
import {
  getBillingStatus,
  getEntitlements,
  getErrorMessage,
  requestCheckout,
  type BillingStatus,
  type Entitlement,
} from '../../lib/api'

function dateLabel(value?: string) {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  return date.toLocaleDateString(undefined, { year: 'numeric', month: 'long', day: 'numeric' })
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
          readiness view and the Course Mapper workflow. Billing is not open in this build; no
          price is final and no payment can be taken.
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
                <p className="font-mono text-[11px] text-mathua-secondary">
                  Proposed pricing: USD 6 per month or USD 48 per year, with a 7-day trial if the
                  provider configuration allows it. These amounts are proposals, not a final offer.
                </p>
                {billing?.checkout_available ? (
                  <>
                    <fieldset className="mt-3">
                      <legend className="font-mono text-[10px] uppercase tracking-wide text-mathua-muted">Billing period</legend>
                      <div className="mt-2 flex gap-2">
                        {(['monthly', 'annual'] as const).map((value) => (
                          <button
                            key={value}
                            type="button"
                            aria-pressed={plan === value}
                            onClick={() => setPlan(value)}
                            className={`min-h-[44px] border px-3 font-mono text-xs ${plan === value ? 'border-mathua-blue text-mathua-blue' : 'border-mathua-border text-mathua-secondary'}`}
                          >
                            {value === 'monthly' ? 'Monthly' : 'Annual'}
                          </button>
                        ))}
                      </div>
                    </fieldset>
                    <button
                      type="button"
                      onClick={checkout}
                      disabled={busy || !loggedIn}
                      className="mt-3 min-h-[44px] border border-mathua-blue px-3 font-mono text-xs text-mathua-blue disabled:opacity-50"
                    >
                      {busy ? 'Opening checkout' : 'Continue to Paddle sandbox'}
                    </button>
                    <p className="mt-2 font-mono text-[10px] text-mathua-muted">
                      Sandbox only. A test card is used and no real money moves.
                    </p>
                  </>
                ) : (
                  <>
                    <p className="mt-2 font-mono text-[11px] text-mathua-secondary">
                      Billing is not open. The button records interest and cannot create a checkout
                      or charge a card.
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
              </div>
            ) : null}
          </section>
        </div>

        <section className="mt-10 border border-mathua-border p-5">
          <h2 className="font-mono text-xs uppercase tracking-[0.2em] text-mathua-muted">Cancellation and refunds</h2>
          <p className="mt-2 text-sm text-mathua-secondary">
            Cancel from the provider management link. Access continues to the paid-through date.
            A failed renewal has a three-day grace period. A first charge can be refunded within
            14 days if Plus was not substantially used. The full proposal is on the{' '}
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
          No invented urgency and no false scarcity. The free learning loop is not time-limited and
          does not depend on a payment method. Prices shown anywhere else are proposals, not an
          offer.
        </p>
      </main>
      <Footer />
    </>
  )
}
