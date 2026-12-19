# Mathua Plus commercial readiness

Status: implementation review and launch assessment. This is not legal advice,
not a provider approval and not a final price list.

## Verdict

Ready with external conditions. The product boundary, server-side entitlement
enforcement, contributor grant, billing foundation, privacy controls and tests
are in place. Mathua Plus is not commercially launchable until legal clearance,
a payment provider approval and an explicit product-owner decision on price are
recorded.

## What is implemented

- Three Plus capabilities with one declaration in `internal/entitlements`.
- Server-side gating: Free accounts get three Reasoning Lab samplers, and the
  Course Mapper subtree and Readiness dashboard are denied.
- Contributor registry keyed by immutable GitHub numeric id, linked from the
  verified GitHub OAuth callback.
- Contributor grant computed at read time, so billing cannot overwrite it.
- Signed, idempotent billing webhook and a transactional subscription store.
- Cancellation keeps access to the paid-through date. Payment failure has a
  bounded 72-hour grace window. Refund and chargeback revoke immediately.
- Billing status, billing event history, no-op checkout and admin counts.
- Course Mapper document and map deletion, owner scoping and account deletion.
- Upgrade page that states billing is closed and shows no fake checkout.
- Product events for overview, upgrade intent, capability access and denial,
  renewal, cancellation, failure, refund and chargeback.

## Pricing proposal

These are proposals for the product owner to accept or reject. They are not
live prices and no page presents them as final.

| Option | Proposal | Rationale |
|---|---|---|
| Monthly | USD 10 | One price worldwide, high enough to cover payment fees at student volume |
| Annual | USD 84 | 30% below twelve monthly payments, collected upfront |
| Trial | none | Plus starts only after a verified payment |
| Grace | 3 days | Covers a failed card retry without giving away a month |
| Cancellation | End of paid period | Matches the implemented resolver |
| Refund | Case by case inside 14 days, unused | Needs a written policy and provider support |

Known costs:

- Paddle's public pay-as-you-go price is 5% + USD 0.50 per checkout
  transaction (verified on https://www.paddle.com/pricing on 2026-11-28).
  At these prices that is USD 1.00 on a USD 10 monthly charge and USD 4.70
  on a USD 84 annual charge, before any currency conversion or payout cost.
- The fee includes tax handling, fraud protection, chargeback handling and
  buyer support, so it is not directly comparable to a bare card processor.
- Currency conversion and payout fees, if any, are account-specific.
- Hosting is a small Go binary and a Postgres database. Course Mapper parsing is
  local and CPU-bound; there is no per-upload AI bill.
- Support is human time, not infrastructure. A failed upload or a disputed
  charge costs more than a month of hosting.

Unknown costs:

- Provider application and compliance cost.
- Tax registration and filing.
- Chargeback fees.
- Legal review.
- Customer acquisition cost.

Nigerian and international reality:

- A Nigerian learner may have a NGN card, a USD card or no international card.
- A merchant-of-record provider can simplify tax and international card
  acceptance but must approve the business and the product.
- A local processor may serve NGN better but can complicate international
  subscriptions and tax.
- Regional pricing is a proposal only. Do not launch a second price without a
  provider that supports it and a policy for currency and refunds.

Do not invent willingness-to-pay data. The price should be tested with real
learners after the product is available, not asserted from a survey that does
not exist.

## Provider comparison

This is an evaluation framework, not a claim that any provider will approve
Mathua. Eligibility and terms must be confirmed directly with each provider.

| Criterion | Why it matters | Paddle | Lemon Squeezy | Paystack | Flutterwave | Stripe |
|---|---|---|---|---|---|---|
| Merchant of record | Handles tax and international compliance | Candidate | Candidate | No, generally a processor | No, generally a processor | No |
| Nigerian business | Can Mathua contract and receive payouts | Must confirm | Must confirm | Strong local fit | Strong local fit | Not directly available |
| International cards | Learners outside Nigeria | Candidate | Candidate | Limited | Limited | Strong where available |
| Subscriptions | Recurring billing | Yes | Yes | Yes | Yes | Yes |
| Tax handling | VAT, sales tax, invoices | Provider-dependent | Provider-dependent | Local | Local | Add-on |
| Payout currency | USD or NGN | Must confirm | Must confirm | NGN | Multi | Multi |
| Refunds and chargebacks | Operational burden | Provider workflow | Provider workflow | Provider workflow | Provider workflow | Provider workflow |
| Webhook reliability | Idempotency and retries | Yes | Yes | Yes | Yes | Yes |
| Integration effort | Time to first safe payment | Medium | Low | Medium | Medium | Low |
| Approval risk | Can the business be onboarded | Unknown | Unknown | High for local | High for local | Not applicable |

Recommendation: evaluate Paddle first for an international merchant-of-record
subscription, with Lemon Squeezy as a fallback. Evaluate Paystack or Flutterwave
only if the primary market is Nigeria and NGN billing is the product decision.
Do not integrate a live adapter until one provider confirms in writing that it
will onboard the business and the product. The manual webhook adapter is the
only implemented adapter and is not a production provider.

## Launch blockers

1. External legal review of the NC curriculum and paid feature boundary.
2. Provider merchant approval and a signed merchant agreement.
3. Product-owner approval of price, refund and regional policy.
4. Written refund, chargeback and grace-period policy.
5. Tax and invoice handling for the chosen provider.
6. A support process for billing disputes and account deletion.
7. ~~Resolution or replacement of the nine unlicensed footer images.~~ Resolved
   2026-12-19: the unlicensed artwork and its test contract were removed, and the
   footer now uses the theme-token panel with only licensed DiceBear shape avatars.
8. A decision on whether paid features may use any NC content. The current
   boundary is that they do not.

## Security findings

- Entitlements are server-side and fail closed.
- A client cannot set its own plan or contributor status.
- The webhook is HMAC verified, size bounded, idempotent and transactional.
- A duplicate or stale event cannot move state backwards.
- Course Mapper routes are owner scoped and send `private, no-store`.
- Uploaded content is not written to logs or product events.
- The contributor registry is admin-only and never public.
- Admin actions require a database-backed role and a named permission.
- Self-approval is refused by Mathua account id and by a linked GitHub id.

Residual risks:

- The manual webhook secret is an environment variable. A leaked secret can
  forge events until rotated. Rotate it and audit `billing_events` after any
  suspected leak.
- Admin contributor approval has no second-approver rule. A compromised admin
  account can grant permanent Plus. The audit trail records the actor.
- Account deletion keeps contributor evidence deliberately. This is a privacy
  decision that counsel should review.

## Operational readiness

Implemented: event history, idempotent processing, stale-event handling,
account deletion, document deletion, admin counts and audit rows.

Manual procedures still required: refunds, chargebacks, provider outage,
dunning, backup restore, secret rotation and incident response. See
`docs/mathua-plus-billing-architecture.md`.

## Test evidence

- `go test ./internal/entitlements ./internal/billing ./internal/storage ./internal/server`.
- Contributor storage lifecycle, account deletion detach and cross-account
  link refusal.
- Contributor entitlement union and admin approval/revocation/audit.
- Webhook signature, duplicate, stale, cancellation, failure, refund and
  chargeback cases.
- Course Mapper owner isolation, document deletion and map deletion.
- Frontend typecheck and unit tests for the upgrade and capability surfaces.

Full results are in the final report for this work package.

## Paddle sandbox update (2026-11-28)

The provider-neutral billing seam now has a Paddle sandbox adapter. It creates
a Paddle transaction for a configured `pri_` price, returns the hosted checkout
URL and verifies `Paddle-Signature` over the raw body. It maps subscription and
transaction events into the existing state machine and keeps the manual adapter
for tests. See `docs/mathua-paddle-integration.md`.

Checkout remains closed unless `MATHUA_BILLING_CHECKOUT_ENABLED=1` and the
sandbox API key, webhook secret and both price ids are set. The live Paddle
environment is refused. No live product, price, transaction or credential was
created.

The remaining provider gate is a Paddle merchant application and a written
answer on onboarding and payouts for the Nigerian operating entity. The public
docs list Nigeria as a supported customer country, which is not the same thing.
