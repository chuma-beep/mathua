import type { Metadata } from 'next'
import Link from 'next/link'
import Header from '../../components/Header'
import Footer from '../../components/Footer'

export const metadata: Metadata = {
  title: 'Refund and cancellation policy, Mathua',
  description: 'Proposed refund, cancellation and trial terms for Mathua Plus.',
}

const p = 'mt-4 text-sm leading-7 text-mathua-secondary'
const h2 = 'mt-10 border-b border-mathua-border pb-2 font-mono text-xs uppercase tracking-[0.2em] text-mathua-muted'

export default function RefundPolicyPage() {
  return (
    <>
      <Header />
      <main className="mx-auto w-full max-w-2xl px-4 pb-24 pt-24 sm:px-6">
        <p className="font-mono text-[10px] uppercase tracking-[0.2em] text-mathua-muted">Proposed policy, pending owner and counsel review</p>
        <h1 className="mt-2 font-sans text-3xl text-mathua-primary">Refund and cancellation</h1>
        <p className={p}>
          Billing is not open in this build, so no refund can be requested for a live payment yet.
          This page records the proposed policy for review before activation.
        </p>

        <h2 className={h2}>Trial</h2>
        <p className={p}>
          A seven-day trial is proposed. The trial length is configured on the Paddle price, not
          invented by the page. If a payment method is required, the first charge happens when the
          trial ends unless the subscription is canceled before then.
        </p>

        <h2 className={h2}>Cancellation</h2>
        <p className={p}>
          You may cancel from the subscription management link. Access continues until the
          paid-through date. Cancellation does not shorten the period you already paid for and does
          not delete your learning history.
        </p>

        <h2 className={h2}>Refunds</h2>
        <p className={p}>
          A refund is proposed for a first subscription charge requested within 14 days, if the
          Plus features were not substantially used. Renewal charges, partial periods and accounts
          closed for abuse are not automatically refundable. Paddle processes an approved refund to
          the original payment method.
        </p>

        <h2 className={h2}>Chargebacks</h2>
        <p className={p}>
          A chargeback is handled by the payment provider. Access may end immediately while the
          dispute is open. Contact support before filing a chargeback so the issue can be resolved
          directly.
        </p>

        <h2 className={h2}>Payment failure</h2>
        <p className={p}>
          A failed renewal has a three-day grace period. The provider may retry the payment. If the
          payment still fails, Plus access ends and the free learning loop remains available.
        </p>

        <h2 className={h2}>How to ask</h2>
        <p className={p}>
          Use the contact page with the account email, the approximate charge date and the last four
          digits of the payment method. Do not send a full card number or a password. A request is
          reviewed by a person and answered through the same channel.
        </p>

        <p className={p}>
          <Link href="/contact" className="text-mathua-blue underline underline-offset-4">Contact Mathua</Link>
          {' · '}
          <Link href="/terms" className="text-mathua-blue underline underline-offset-4">Terms of service</Link>
        </p>
      </main>
      <Footer />
    </>
  )
}
