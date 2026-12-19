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
import { openPaddleCheckout, paddleClientToken } from '../../lib/paddleCheckout'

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
    title: 'Course Mapper',
    body: 'Upload a PDF, DOCX, Markdown, public link, pasted outline or cloud document up to 64 MB. Clean and group topics into units with AI, review every mapping and build an exam-paced study plan. Scanned documents are detected and reported; OCR is not yet supported.',
    href: '/course-mapper',
  },
  {
    title: 'Reasoning Lab',
    body: 'Practice 150 proof, assumption and counterexample exercises across eight domains, plus multi-turn Socratic coaching on both Reasoning Lab drills and your Course Mapper topics without giving away answers.',
    href: '/reasoning',
  },
  {
    title: 'Readiness & Retention',
    body: 'Track course coverage, review debt, recent accuracy and shaky prerequisites before exam day so you always know what to focus on next.',
    href: '/course-mapper',
  },
  {
    title: 'Cited Document Q&A',
    body: 'Ask questions across files imported into your Document Library and get answers grounded in exact page and section citations, with optional syllabus change proposals sent to Approvals.',
    href: '/agent',
  },
  {
    title: 'Bring Your Own AI & MCP',
    body: 'Connect your own API key or local Ollama model across 30 providers with per-task routing, or connect ChatGPT, Claude, Cursor and VS Code read-only to your Mathua study plan via MCP.',
    href: '/settings',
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
  const [configCheckoutAvailable, setConfigCheckoutAvailable] = useState(false)

  useEffect(() => {
    let live = true
    // The price list and checkout flag are public because the pricing page is
    // public. They are fetched for guests too so a visitor sees the real
    // prices and upgrade path before signing in.
    getConfig()
      .then((cfg) => {
        if (!live) return
        setPricing(cfg?.plus_pricing ?? null)
        setConfigCheckoutAvailable(Boolean(cfg?.checkout_available))
      })
      .catch(() => {
        if (!live) return
        setPricing(null)
        setConfigCheckoutAvailable(false)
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

  // Paddle returns the learner here with the transaction id. The server created
  // it; the overlay only collects the payment details.
  useEffect(() => {
    const params = new URLSearchParams(window.location.search)
    const transactionId = params.get('_ptxn')
    if (!transactionId) return
    if (!paddleClientToken()) {
      setNotice('Checkout is not configured for this build.')
      return
    }
    let live = true
    openPaddleCheckout({
      transactionId,
      successUrl: `${window.location.origin}/upgrade?checkout=complete`,
      onCompleted: () => {
        if (live) window.location.replace('/upgrade?checkout=complete')
      },
    }).then((opened) => {
      if (live && !opened) setNotice('Paddle checkout could not load. Reload the page to try again.')
    })
    return () => {
      live = false
    }
  }, [])

  // The webhook is the source of truth. After the overlay closes the plan can
  // take a moment to appear, so the page asks a few times instead of claiming
  // success before the trigger has run.
  useEffect(() => {
    const params = new URLSearchParams(window.location.search)
    if (params.get('checkout') !== 'complete') return
    setNotice('Payment received. Paddle confirms it in a moment and this page updates when it does.')
    if (!loggedIn) return
    let live = true
    let attempts = 0
    let timer: ReturnType<typeof setTimeout> | undefined
    const poll = async () => {
      try {
        const [ent, status] = await Promise.all([getEntitlements(), getBillingStatus()])
        if (!live) return
        setEntitlement(ent)
        setBilling(status)
        if (ent.premium) {
          setNotice('Plus is active. Paddle sends the receipt by email.')
          return
        }
      } catch {
        // The status endpoint can be briefly unavailable. Try again below.
      }
      attempts += 1
      if (!live || attempts >= 10) return
      timer = setTimeout(poll, 2000)
    }
    void poll()
    return () => {
      live = false
      if (timer) clearTimeout(timer)
    }
  }, [loggedIn])

  const hasPlus = entitlement?.premium ?? false
  const isContributor = entitlement?.contributor ?? false
  const isOwner = entitlement?.access_source === 'owner' || entitlement?.status === 'owner'
  const isAdmin = entitlement?.access_source === 'admin' || entitlement?.status === 'admin'
  const isAdminGrant = entitlement?.access_source === 'admin_grant' || billing?.source === 'admin_grant'
  const checkoutAvailable = billing?.checkout_available ?? configCheckoutAvailable
  const checkout = async () => {
    setBusy(true)
    setNotice('')
    try {
      const session = await requestCheckout(plan)
      if (!paddleClientToken()) {
        // Without a client token the overlay cannot open, and the provider's own
        // link points at the configured default payment page, which is production.
        // Sending a local tester there is a 404, so say what is wrong instead.
        setNotice('Checkout is not configured for this build.')
        return
      }
      const successUrl = `${window.location.origin}/upgrade?checkout=complete`
      const opened = await openPaddleCheckout({
        transactionId: session.transaction_id,
        successUrl,
        onCompleted: () => window.location.replace(successUrl),
      })
      if (!opened) {
        setNotice('Paddle checkout could not load. Reload the page and try again.')
      }
    } catch (err) {
      setNotice(getErrorMessage(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <Header />
      <main className="mx-auto w-full max-w-5xl px-4 pb-24 pt-24 sm:px-6">
        <SectionHeader label="Mathua Plus" title="Your syllabus, turned into a plan" />
        <p className="max-w-3xl font-mono text-[12px] leading-6 text-mathua-secondary">
          Extra learning tools built on top of the free Mathua curriculum: Course Mapper for syllabi
          and textbooks, Socratic Tutor and Reasoning Lab, exam readiness, cited Document Q&amp;A
          and Bring Your Own AI / MCP integrations. One price in US dollars for every learner.
        </p>

        {error ? (
          <p role="alert" className="mt-6 border border-mathua-border p-3 font-mono text-xs text-mathua-primary">
            {error}
          </p>
        ) : null}

        {loggedIn && hasPlus ? (
          <section className="mt-8 border border-mathua-blue bg-mathua-surface p-5">
            <h2 className="font-mono text-xs uppercase tracking-[0.2em] text-mathua-blue">
              {isOwner ? 'Owner access' : isAdmin ? 'Admin access' : isContributor ? 'Contributor access' : isAdminGrant ? 'Plus access granted' : 'Plus is active'}
            </h2>
            <p className="mt-2 text-sm text-mathua-primary">
              {isOwner
                ? 'Your owner account includes every Mathua Plus capability. There is no subscription and no charge.'
                : isAdmin
                  ? 'Your admin account includes every Mathua Plus capability. There is no subscription and no charge.'
                  : isContributor
                    ? 'Your approved contributor record grants every Mathua Plus capability. There is no subscription and no charge.'
                    : isAdminGrant
                      ? 'Your account has complimentary Mathua Plus access across Course Mapper, Reasoning Lab, Socratic Tutor, Document Q&A and AI integrations. There is no subscription and no charge.'
                      : 'Your Mathua Plus access is active across Course Mapper, Reasoning Lab, Socratic Tutor, Document Q&A and AI integrations.'}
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
            <p className="mt-2 font-sans text-2xl text-mathua-primary">Learning tools built on your syllabus</p>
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
                    {plan === 'monthly' ? (
                      <p className="mt-2 font-mono text-[10px] leading-5 text-mathua-secondary">
                        Annual: {money(pricing.annual_minor, pricing.currency)} a year,{' '}
                        {money(pricing.annual_monthly_equivalent_minor, pricing.currency)} a month
                        equivalent. Save {pricing.savings_percent}%.
                      </p>
                    ) : null}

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

                    {checkoutAvailable ? (
                      loggedIn ? (
                        <>
                          <button
                            type="button"
                            onClick={checkout}
                            disabled={busy}
                            className="mt-4 inline-flex min-h-[44px] items-center justify-center bg-mathua-blue px-5 font-mono text-xs font-medium text-white transition-colors hover:bg-mathua-blue-hover disabled:opacity-50"
                          >
                            {busy ? 'Opening checkout' : `Continue with ${plan}`}
                          </button>
                          <p className="mt-2 font-mono text-[10px] text-mathua-muted">
                            You finish in Paddle&apos;s secure checkout. Card details never reach Mathua.
                          </p>
                        </>
                      ) : (
                        <>
                          <Link
                            href="/login?return=/upgrade"
                            className="mt-4 inline-flex min-h-[44px] items-center justify-center bg-mathua-blue px-5 font-mono text-xs font-medium text-white transition-colors hover:bg-mathua-blue-hover"
                          >
                            Sign in to upgrade
                          </Link>
                          <p className="mt-2 font-mono text-[10px] text-mathua-muted">
                            Sign in to finish in Paddle&apos;s secure checkout. Card details never reach Mathua.
                          </p>
                        </>
                      )
                    ) : (
                      <p className="mt-3 font-mono text-[11px] text-mathua-secondary">
                        Online checkout is not enabled on this server.
                      </p>
                    )}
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
            renewal has a 72-hour grace period while payment is retried. Refund requests follow
            the draft{' '}
            <Link href="/refund-policy" className="text-mathua-blue underline underline-offset-4">refund policy</Link>
            , which is pending owner and counsel review; the guideline is a request within 14 days
            of a first charge if Plus was not substantially used. See the{' '}
            <Link href="/terms" className="text-mathua-blue underline underline-offset-4">terms page</Link>.
          </p>
        </section>

      </main>
      <Footer />
    </>
  )
}
