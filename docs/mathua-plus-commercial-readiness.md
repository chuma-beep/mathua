# Mathua Plus commercial readiness

Status: implementation review and launch assessment updated 2026-12-19. This is
not legal advice and does not claim legal or regulatory compliance.

## Verdict

Commercially live with open legal and operational conditions. Paddle production
is live with one active product and two configured prices, and has processed
real card payments. The product boundary, server-side entitlement enforcement,
contributor grant, billing foundation, privacy controls and tests are in place.
Unrestricted launch still depends on final Terms, Privacy and Refund legal
wording, tax and merchant-of-record confirmation, Nigerian payout confirmation,
a support and refund runbook, content licensing and provenance clearance, and
resolution of the public OCR copy inconsistency.

## What is implemented

- Three Plus capabilities with one declaration in `internal/entitlements`.
- Server-side gating: Free accounts get three Reasoning Lab samplers, and the
  Course Mapper subtree and Readiness dashboard are denied.
- Contributor registry keyed by immutable GitHub numeric id, linked from the
  verified GitHub OAuth callback.
- Contributor grant computed at read time, so billing cannot overwrite it.
- Signed, idempotent billing webhook and a transactional subscription store.
- Paddle adapter supporting sandbox and production, with production checkout
  live, cancellation at next billing period, customer portal sessions, webhook
  verification and provider transaction recording.
- Dynamic billing status: `checkout_available` requires a configured adapter and
  the owner flag, and `prices_approved` is true only for available production
  checkout. Neither is hardcoded false.
- Cancellation keeps access to the paid-through date. Payment failure has a
  bounded 72-hour grace window. Refund and chargeback revoke immediately; a
  reversed chargeback restores a stored paid period.
- Billing status, billing event history, checkout, cancel, portal and admin
  count and revenue reporting endpoints.
- Operator reconciliation command
  `mathua admin reconcile-paddle-transactions [--apply]`: dry-run by default and
  idempotent imported payment rows.
- Account deletion refuses to proceed while a subscription is `active`,
  `trialing` or `past_due` until it is cancelled.
- Course Mapper document and map deletion, owner scoping and account deletion.
- Product events for overview, upgrade intent, capability access and denial,
  renewal, cancellation, failure, refund and chargeback.

## Pricing

The USD 10 monthly and USD 84 annual prices are live Paddle prices and match
`internal/billing/pricing.go`. They are no longer only a proposal.

| Option | Value | Rationale |
|---|---|---|
| Monthly | USD 10 | One price worldwide, high enough to cover payment fees at student volume |
| Annual | USD 84 | 30% below twelve monthly payments, collected upfront |
| Trial | none | Plus starts only after a verified payment |
| Grace | 3 days | Covers a failed card retry without giving away a month |
| Cancellation | End of paid period | Matches the implemented resolver |
| Refund | Proposal only: case by case inside 14 days, unused | Needs final legal wording, owner approval and a provider runbook |

Known costs:

- Paddle's public pay-as-you-go price is 5% + USD 0.50 per checkout
  transaction (verified on https://www.paddle.com/pricing on 2026-11-28).
  At these prices that is USD 1.00 on a USD 10 monthly charge and USD 4.70
  on a USD 84 annual charge, before any currency conversion or payout cost.
- The fee includes tax handling, fraud protection, chargeback handling and
  buyer support, so it is not directly comparable to a bare card processor.
- Production on 2026-12-19 recorded two captured card payments totaling
  USD 21.50 gross, including USD 3.03 tax, with USD 2.08 Paddle fees and
  USD 16.39 provider earnings, plus one USD 0 discounted completed transaction.
  No refunds or chargebacks had occurred.
- Currency conversion and payout fees, if any, are account-specific.
- Hosting is a small Go binary and a Postgres database. Course Mapper parsing is
  local and CPU-bound; there is no per-upload AI bill.
- Support is human time, not infrastructure. A failed upload or a disputed
  charge costs more than a month of hosting.
- Provider-paid revenue in `billing_transactions` is distinct from an allocated
  per-user cost for hosting, AI or support. No per-user cost allocation is
  implemented, so the two must not be combined into a per-user margin claim.

Unknown costs:

- Tax registration and filing.
- Chargeback fees.
- Legal review.
- Customer acquisition cost.
- Any payout or conversion cost under the actual Nigerian merchant terms.

Nigerian and international reality:

- A Nigerian learner may have a NGN card, a USD card or no international card.
- Paddle production is live and has accepted card payments. Written payout terms
  and tax or merchant-of-record confirmation for the Nigerian operating entity
  are still pending.
- A local processor may serve NGN better but can complicate international
  subscriptions and tax. No local processor is integrated.
- Regional pricing is not implemented. Do not launch a second price without a
  provider that supports it and a policy for currency and refunds.

Do not invent willingness-to-pay data. The price should be tested with real
learners after the product is available, not asserted from a survey that does
not exist.

## Provider comparison

This was an evaluation framework, not a claim that every provider will approve
Mathua. Paddle is now selected and live; the other columns remain evaluation
notes and no other provider adapter is implemented.

| Criterion | Why it matters | Paddle | Lemon Squeezy | Paystack | Flutterwave | Stripe |
|---|---|---|---|---|---|---|
| Merchant of record | Handles tax and international compliance | Live; tax terms confirmation pending | Candidate | No, generally a processor | No, generally a processor | No |
| Nigerian business | Can Mathua contract and receive payouts | Live merchant; payout terms confirmation pending | Must confirm | Strong local fit | Strong local fit | Not directly available |
| International cards | Learners outside Nigeria | Live; card payments captured | Candidate | Limited | Limited | Strong where available |
| Subscriptions | Recurring billing | Live | Yes | Yes | Yes | Yes |
| Tax handling | VAT, sales tax, invoices | Provider-dependent; account confirmation pending | Provider-dependent | Local | Local | Add-on |
| Payout currency | USD or NGN | Confirmation pending | Must confirm | NGN | Multi | Multi |
| Refunds and chargebacks | Operational burden | Provider workflow; runbook pending | Provider workflow | Provider workflow | Provider workflow | Provider workflow |
| Webhook reliability | Idempotency and retries | Implemented and live | Yes | Yes | Yes | Yes |
| Integration effort | Time to first safe payment | Implemented | Low | Medium | Medium | Low |
| Approval risk | Can the business be onboarded | Live merchant | Unknown | High for local | High for local | Not applicable |

Paddle remains the chosen provider. Lemon Squeezy, Paystack and Flutterwave
are not integrated and are kept only as historical comparison notes. The signed
manual webhook adapter remains for tests and operator-simulated state.

## Launch blockers

1. External legal review of the NC curriculum and paid feature boundary, plus
   content licensing and provenance clearance. The current boundary is that paid
   features do not use NC content.
2. Final Terms, Privacy and Refund legal wording approved by the owner and
   counsel.
3. Written confirmation of tax handling, merchant-of-record terms and Nigerian
   payout terms for the live account.
4. Written support, refund, chargeback and grace-period runbook, including who
   handles billing disputes and account deletion.
5. Resolution of the OCR copy inconsistency: the public upgrade page advertises
   scanned OCR up to 64 MB, while the product specification and production
   packaging report OCR as detected and reported rather than performed and do
   not bundle server-side OCR. The public claim must be corrected or backed by a
   deliberate feature decision.
6. Owner confirmation on whether paid features may use any NC content. The
   current boundary is that they do not.

Resolved earlier on 2026-12-19: the unlicensed footer artwork and its test
contract were removed, and the footer now uses the theme-token panel with only
licensed DiceBear shape avatars.

## Security findings

- Entitlements are server-side and fail closed.
- A client cannot set its own plan or contributor status.
- The webhook is HMAC verified, size bounded, idempotent and transactional.
- A duplicate or stale event cannot move state backwards.
- Only approved adjustments revoke access; pending or rejected adjustments do
  not.
- The Paddle adapter rejects a key whose prefix does not match the configured
  environment. The owner flag is separate from credentials.
- Cancellation and portal routes require a registered signed-in account with a
  stored Paddle subscription or customer id.
- Mathua stores no card data. `billing_transactions` holds provider ids, amounts,
  fee, earnings, status and timestamps, with no raw provider payload.
- Course Mapper routes are owner scoped and send `private, no-store`.
- Uploaded content is not written to logs or product events.
- The contributor registry is admin-only and never public.
- Admin actions require a database-backed role and a named permission.
- Self-approval is refused by Mathua account id and by a linked GitHub id.

Residual risks:

- Paddle API key and webhook secret are environment variables. A leaked secret
  can call the API or forge events until rotated. Rotate it and audit
  `billing_events` and Paddle activity after any suspected leak.
- The manual webhook secret is also an environment variable. A leaked secret can
  forge events until rotated. Rotate it and audit `billing_events` after any
  suspected leak.
- Reconciliation is an operator command, not a scheduled job. Until an operator
  runs it, `billing_transactions` can lag provider payments even when
  subscriptions and entitlements are correct.
- Admin contributor approval has no second-approver rule. A compromised admin
  account can grant permanent Plus. The audit trail records the actor.
- Account deletion keeps contributor evidence and retains `billing_events` and
  `billing_transactions` after account deletion. This is a privacy decision that
  counsel should review.

## Operational readiness

Implemented: event history, idempotent processing, stale-event handling, account
deletion guard, document deletion, admin counts, revenue report, transaction
deduplication, Paddle checkout, cancellation and portal sessions, webhook
verification and reconciliation CLI.

Manual procedures still required: refunds, chargebacks, provider outage,
dunning, backup restore, secret rotation, incident response and a scheduled
reconciliation cadence. No automatic dunning exists beyond Paddle, and no
proration or plan change exists. See `docs/mathua-plus-billing-architecture.md`
and `docs/mathua-paddle-integration.md`.

Production state on 2026-12-19:

- Three subscriptions: two active monthly, one of which has a scheduled
  cancellation, and one canceled annual.
- Three completed transactions: two captured card payments totaling USD 21.50
  gross, including USD 3.03 tax, with USD 2.08 Paddle fees and USD 16.39
  earnings, plus one USD 0 discounted completed transaction.
- Four ready and two draft unpaid checkouts.
- Seventeen billing events, three matching billing subscriptions and
  entitlements, and zero `billing_transactions` before reconciliation.
- Zero adjustments, so no refunds or chargebacks.

Run `mathua admin reconcile-paddle-transactions` as a dry run, review the
counts, then pass `--apply` to backfill the provider-reported transaction ledger.
The command is idempotent and does not change entitlement state.

## Test evidence

- `go test ./internal/entitlements ./internal/billing ./internal/billing/paddle ./internal/storage ./internal/server`.
- Contributor storage lifecycle, account deletion detach and cross-account
  link refusal.
- Contributor entitlement union and admin approval/revocation/audit.
- Webhook signature, duplicate, stale, cancellation, failure, refund,
  chargeback and chargeback reversal cases.
- Paddle sandbox and production status and checkout, owner-flag gating, key and
  environment guard, cancellation, portal, minor-unit parsing, pagination and
  approved-only adjustment mapping.
- `billing_transactions` provider earnings net, payment deduplication, refund
  totals and admin revenue/import.
- Course Mapper owner isolation, document deletion and map deletion.
- Frontend typecheck and unit tests for the upgrade and capability surfaces.

Full results are in the final report for this work package.

## Paddle production update (2026-12-19)

Paddle production is live with `PADDLE_ENVIRONMENT=production`,
`checkout_available=true`, one active product, monthly price
`pri_01m9tcfeh49db0smqqevszra83` at USD 10 and annual price
`pri_01m9tcfftsa2hsq6sxstjq97jk` at USD 84. A sandbox key is rejected by the live
key and by the adapter's environment guard.

The adapter supports both sandbox and production. `checkout_available` and
`prices_approved` are calculated from configuration and environment rather than
hardcoded. Production checkout, cancellation with
`effective_from=next_billing_period`, customer portal sessions and webhook
verification are implemented. Event mapping handles approved-only adjustments,
refunds, chargebacks, `chargeback_reverse`, `subscription.updated` scheduled
cancellation and `transaction.past_due`. The adapter parses Paddle integer
lowest-unit strings, stores provider fee and earnings, deduplicates completed
payment rows by `(provider, provider_transaction_id)` and computes net from
stored provider earnings. There was no automatic reconciliation job until the
operator command `mathua admin reconcile-paddle-transactions [--apply]` was
added in this branch. See `docs/mathua-paddle-integration.md`.
