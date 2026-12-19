import type { Metadata } from 'next'
import Link from 'next/link'
import Header from '../../components/Header'
import Footer from '../../components/Footer'

export const metadata: Metadata = {
  title: 'Refund and cancellation policy, Mathua',
  description: 'Refund and cancellation terms for Mathua Plus.',
}

const p = 'mt-4 text-sm leading-7 text-mathua-secondary'
const h2 = 'mt-10 border-b border-mathua-border pb-2 font-mono text-xs uppercase tracking-[0.2em] text-mathua-muted'

export default function RefundPolicyPage() {
  return (
    <>
      <Header />
      <main className="mx-auto w-full max-w-2xl px-4 pb-24 pt-24 sm:px-6">
        <p className="font-mono text-[10px] uppercase tracking-[0.2em] text-mathua-muted">Draft policy, pending owner and counsel review</p>
        <h1 className="mt-2 font-sans text-3xl text-mathua-primary">Refund and cancellation</h1>
        <p className={p}>
          This policy applies to Mathua Plus subscriptions bought through Paddle. Mathua Plus
          checkout is live; final legal wording awaits owner and counsel approval.
        </p>

        <h2 className={h2}>Cancellation</h2>
        <p className={p}>
          You may cancel in Settings at any time. Access continues until the paid-through date.
          Cancellation does not shorten the period you already paid for and does not delete your
          learning history.
        </p>

        <h2 className={h2}>Refunds</h2>
        <p className={p}>
          Under the proposed policy, Mathua reviews a refund request for a first subscription
          charge made within 14 days if the Plus features were not substantially used. Renewal
          charges, partial periods and accounts closed for abuse are not automatically refundable.
          Paddle processes an approved refund to the original payment method. An approved refund
          ends Plus access when it is recorded.
        </p>

        <h2 className={h2}>Chargebacks</h2>
        <p className={p}>
          A chargeback is handled by the payment provider. An approved chargeback adjustment ends
          Plus access immediately. If the chargeback is reversed and the payment stands, access is
          restored for the remaining paid period. Contact support before filing a chargeback so
          the issue can be resolved directly.
        </p>

        <h2 className={h2}>Payment failure</h2>
        <p className={p}>
          A failed renewal has a three-day grace period. The provider may retry the payment. If the
          payment still fails, Plus access ends and the free learning loop remains available.
        </p>

        <h2 className={h2}>How to ask</h2>
        <p className={p}>
          Use the private contact box on the contact page for a billing or refund request. Include
          the account email, the approximate charge date and the last four digits of the payment
          method if relevant. Do not send a full card number or a password. Do not post billing or
          account details on X, Discord or GitHub because those channels are public. A person
          reviews the request and answers through the same private channel.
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
