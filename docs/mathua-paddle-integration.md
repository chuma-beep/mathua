# Paddle billing integration

Status as of 2026-12-19: the Paddle adapter supports sandbox and production,
and Paddle production is live. Production runs with
`PADDLE_ENVIRONMENT=production`, `checkout_available=true`, one active product
and two configured prices: monthly `pri_01m9tcfeh49db0smqqevszra83` at USD 10 and
annual `pri_01m9tcfftsa2hsq6sxstjq97jk` at USD 84. A sandbox key does not work
against production, and the adapter rejects a key whose prefix does not match
the configured environment. Production checkout, cancellation, customer portal
sessions, webhook verification, provider-reported transaction recording and an
operator reconciliation command are implemented. No secret is committed to the
repository.

## Official sources

- https://developer.paddle.com/llms.txt
- https://developer.paddle.com/webhooks/about/signature-verification.md
- https://developer.paddle.com/webhooks/about/how-webhooks-work.md
- https://developer.paddle.com/api-reference/transactions/create-transaction
- https://developer.paddle.com/build/transactions/create-transaction.md
- https://developer.paddle.com/build/trials/create-trial.md
- https://developer.paddle.com/build/subscriptions/cancel-subscriptions.md
- https://developer.paddle.com/build/customers/integrate-customer-portal.md
- https://developer.paddle.com/webhooks/subscriptions/subscription-created

## Fees

Paddle's public pricing page on 2026-11-28 lists 5% + USD 0.50 per checkout
transaction for the pay-as-you-go plan. Tax handling, fraud protection,
chargeback handling and buyer support are included. Custom pricing exists for
high-volume or low-value transactions. Currency conversion and payout fees are
account-specific and must be confirmed in the merchant agreement.

At the USD 10 monthly price the fee is USD 1.00, leaving USD 9.00 before
other costs. At USD 84 annual the fee is USD 4.70, leaving USD 79.30.

On 2026-12-19 production data showed two captured card payments totaling
USD 21.50 gross, including USD 3.03 tax, with USD 2.08 Paddle fees and
USD 16.39 provider earnings, plus one USD 0 discounted completed transaction.
The adapter stores Paddle's provider fee and earnings values and uses provider
earnings for net when the field is present.

Source: https://www.paddle.com/pricing

## Merchant eligibility

Paddle production is live for the operating account and has processed card
payments, so merchant onboarding is no longer an open gate. Written
confirmation of the following is still pending:

- Which payout currencies and methods are available to the Nigerian operating
  entity, and under what terms?
- Which taxes and invoices does Paddle handle under the actual account
  configuration, and what merchant-of-record terms apply?
- Which product-category restrictions apply to an educational subscription?
- Which support, refund and chargeback runbook applies to this account?

Paddle's public documentation lists Nigeria among supported customer countries
for sales. That is not evidence of the payout terms for a Nigerian business.
No written confirmation of payout, tax or refund terms is claimed here.

## Architecture

```
POST /api/billing/checkout
  -> paddle.Client.CreateCheckout
  -> POST https://api.paddle.com/transactions          (production)
     or https://sandbox-api.paddle.com/transactions    (sandbox)
  -> checkout.url
  -> browser leaves Mathua for Paddle

Paddle -> POST /api/billing/webhook
  -> verify Paddle-Signature over raw bytes
  -> paddle.ParseEvent and paddle.ParseTransactionRecord
  -> resolve student by custom_data, stored subscription or customer
  -> reject cross-account provider ids
  -> record billing_transactions (deduplicated provider payment rows)
  -> billing.Apply (existing state machine)
  -> storage.ApplyBillingEvent (one transaction)
  -> entitlement row

POST /api/billing/cancel
  -> paddle.Client.CancelSubscription
  -> POST /subscriptions/{id}/cancel with effective_from=next_billing_period
  -> confirmation arrives in subscription.updated webhook

POST /api/billing/portal
  -> paddle.Client.CreatePortalSession
  -> POST /customers/{id}/portal-sessions
  -> return overview URL only
```

The existing state machine is not replaced. Paddle is an adapter that produces
the same `billing.Event` the manual adapter produces. Money movement goes to
`billing_transactions` for reporting; it never drives entitlement decisions.

## Configuration

All values are environment variables. None are committed.

| Variable | Meaning |
|---|---|
| `PADDLE_API_KEY` | live or sandbox API key; prefix must match `PADDLE_ENVIRONMENT` |
| `PADDLE_WEBHOOK_SECRET` | notification destination secret |
| `PADDLE_ENVIRONMENT` | `production` or `sandbox`; `live` aliases `production`, and empty defaults to `sandbox` |
| `PADDLE_PRICE_MONTHLY` | `pri_` id for the monthly plan |
| `PADDLE_PRICE_ANNUAL` | `pri_` id for the annual plan |
| `MATHUA_BILLING_CHECKOUT_ENABLED` | explicit owner switch, default off |

`PADDLE_ENVIRONMENT=production` selects `https://api.paddle.com` and
`PADDLE_ENVIRONMENT=sandbox` selects `https://sandbox-api.paddle.com`. An unknown
environment leaves the adapter closed. `Configured()` requires a key whose
prefix matches the environment (`pdl_live_` for production and not
`pdl_sdbx_`), a webhook secret and two distinct `pri_` price ids. Webhook
verification requires only a valid environment and a webhook secret, so
webhooks can be verified while checkout is closed. Cancellation and portal API
calls require only a valid API key and environment.

Current production values on 2026-12-19: `PADDLE_ENVIRONMENT=production`, one
active product, monthly `pri_01m9tcfeh49db0smqqevszra83` (USD 10), annual
`pri_01m9tcfftsa2hsq6sxstjq97jk` (USD 84), checkout enabled. The owner switch
is separate from credentials and can close checkout without removing webhook
processing.

## Status and checkout

`GET /api/billing/status` returns the caller's own entitlement and subscription
state. `checkout_available` and `prices_approved` are computed at read time, not
hardcoded. `checkout_available` is true when the Paddle adapter is configured
and `MATHUA_BILLING_CHECKOUT_ENABLED` is enabled. `prices_approved` is true only
when checkout is available and the adapter environment is `production`.

`POST /api/billing/checkout` accepts `{"plan":"monthly"}` or
`{"plan":"annual"}`. The server maps the plan to a configured price; the client
cannot send a price. It requires a signed-in registered free account and refuses
a guest, an account that already has Plus and an unknown plan. Paddle returns a
transaction id and a hosted checkout URL. The response is:

```json
{"checkout_url":"https://checkout.paddle.com/...","transaction_id":"txn_...","environment":"production"}
```

In sandbox the URLs use the sandbox hosts and `environment` is `sandbox`. A
checkout redirect is not proof of payment. Access changes only after a verified
webhook writes the entitlement.

## Cancellation and customer portal

`POST /api/billing/cancel` requires a signed-in registered account with a
Paddle subscription in `active`, `trialing` or `past_due` state. It calls
`POST /subscriptions/{id}/cancel` with `{"effective_from":"next_billing_period"}`.
Mathua writes no local cancellation state from that call. Paddle confirms the
change in a `subscription.updated` webhook carrying
`scheduled_change.action=cancel`; that event maps to
`subscription.cancel_scheduled` and records `CancelAt`. Access continues until
the paid-through date. Already scheduled cancellation returns the existing
`cancel_at` without calling Paddle again. A subscription without a Paddle id or
a non-Paddle subscription returns 409.

`POST /api/billing/portal` requires a signed-in registered account with a
stored Paddle customer id. It mints a customer portal session with
`POST /customers/{id}/portal-sessions` and returns only the overview URL as
`{"url":"https://..."}`. Paddle's per-subscription deep links are dropped
because the browser needs none of them. Mathua stores no card data; card
updates, invoices and receipts stay on Paddle's page.

## Webhooks

Paddle sends `Paddle-Signature: ts=...;h1=...`. The adapter computes
HMAC-SHA256 over `timestamp + ":" + raw body`, accepts multiple `h1` values and
rejects a timestamp outside 60 seconds. The body is read once and never
re-serialized. When the Paddle verifier is configured, a webhook without a valid
`Paddle-Signature` is refused; the legacy manual `X-Mathua-Signature` path is not
accepted on the same endpoint.

Event mapping:

| Paddle event | Condition | Mathua event |
|---|---|---|
| `subscription.created` | `status=trialing` | trial started |
| `subscription.created` | `status=active` | subscription activated |
| `subscription.created` | `status=canceled` | cancellation |
| `subscription.created` | `status=past_due` | payment failed |
| `subscription.created` | `status=paused` | expired |
| `subscription.trialing` | | trial started |
| `subscription.activated` | | subscription activated |
| `subscription.updated` | `status=active` with `scheduled_change.action=cancel` | cancellation scheduled, with `CancelAt` |
| `subscription.updated` | `status=active` without scheduled cancellation | renewal |
| `subscription.updated` | `status=trialing` | trial started |
| `subscription.updated` | `status=canceled` | cancellation |
| `subscription.updated` | `status=past_due` | payment failed |
| `subscription.updated` | `status=paused` | expired |
| `subscription.canceled` | | cancellation, paid-through retained |
| `subscription.past_due` | | payment failed, 72-hour grace |
| `subscription.paused` | | expired |
| `subscription.resumed` | | reactivated |
| `transaction.completed` or `transaction.paid` | | invoice paid |
| `transaction.payment_failed` or `transaction.past_due` | | payment failed |
| `adjustment.*` | `status=approved`, action contains `chargeback_reverse` | chargeback reversed |
| `adjustment.*` | `status=approved`, action contains `chargeback` | chargeback opened |
| `adjustment.*` | `status=approved`, action contains `refund` | refund issued |
| `adjustment.*` | other action or non-approved status | recorded and ignored |

Mapping details:

- A trial event is recorded and grants no access. Mathua sells no trial, so a
  `trialing` row exists only so an unexpected provider state cannot become Plus.
- `subscription.created` uses the provider's reported status. A paused or
  canceled created subscription is not treated as active.
- `subscription.updated` with active status and a scheduled cancellation maps to
  `subscription.cancel_scheduled`, not renewal. Access stays active and
  `CancelAt` is preserved for the status display.
- `subscription.canceled` uses `current_billing_period.ends_at`. Paddle clears the
  period when a cancellation takes effect, so the adapter falls back to
  `canceled_at`; an immediate cancellation ends access instead of carrying a
  stale future period.
- Only an approved adjustment can revoke access. A pending or rejected
  adjustment maps to the raw event name and is recorded and ignored.
- `chargeback_reverse` is checked before `chargeback` because substring matching
  had read a reversed dispute as a new chargeback and revoked access. A reversed
  chargeback restores access for a paid period that is still stored and is
  ignored when no period is present.
- An adjustment with another action, such as a credit, stays a recorded provider
  event and is not guessed into a refund.

Unknown event types are recorded and ignored with HTTP 200 so Paddle stops
retrying. A transaction event without a billing period is ignored rather than
widened into an indefinite grant; the subscription event is authoritative. The
server reuses a known period only when the stored subscription is `active` or
`trialing`, so a dead subscription's old period is not copied onto a paid
invoice.

Delivery is at least once. `billing_events` is unique on
`(provider, event_id)`. A duplicate is recorded as `duplicate` and writes
nothing. An event older than the stored `last_event_at` is recorded as `stale`
and does not move state backwards.

## Transaction ledger

Verified Paddle `transaction.*` events and approved adjustments also record a
row in `billing_transactions` with source `paddle_webhook`. Paddle integer
lowest-unit strings are parsed as minor units (`1150` is USD 11.50), with a
decimal major-unit fallback for older payloads. The adapter stores gross, fee
and provider earnings in minor units. Net uses Paddle's `earnings` total when
present and otherwise computes gross minus fee. Gross includes provider tax;
tax is not stored in a separate column. Rows contain no card data and no raw
provider payload.

Completed payment rows are deduplicated by
`(provider, provider_transaction_id)` through a partial unique index that
excludes failed, pending, rejected and canceled payments. A duplicate signed
webhook or reconcile import returns no new row. Money movement is reporting
data only; it never changes entitlement state.

## Cross-account protection

A provider subscription and a provider customer each belong to one Mathua
account. The webhook refuses a conflicting student with HTTP 409 before any
write. A renewal without `custom_data` is resolved from the stored subscription
or customer, never from a client field. A webhook for a price this deployment
does not sell is recorded and ignored.

## Reconciliation

`mathua admin reconcile-paddle-transactions [--apply]` imports completed
provider payments into `billing_transactions`.

- Dry run is the default. It lists
  `GET /transactions?status=completed&per_page=100` from the configured Paddle
  host and follows cursor pagination only when the link stays on that host. It
  prints fetched, eligible, zero-value skipped, other skipped and
  `missing_student` counts and each candidate row.
- Eligible rows are `kind=payment` with gross greater than zero. A USD 0
  discounted completed transaction is counted as zero-value skipped; other
  kinds and zero or negative rows are skipped. The student id comes from
  `custom_data.student_id` or, when absent, the stored Paddle subscription.
- `--apply` writes each candidate with source `paddle_reconcile` and prints
  `inserted` and `already_present` counts. It is idempotent: a rerun or a later
  signed transaction webhook cannot create a second payment row for the same
  provider transaction.
- The command is not a scheduled job. Operators run the dry run, review the
  output and then run `--apply`. Production held 0 `billing_transactions`
  before reconciliation despite completed payments; the dry run and `--apply`
  are the documented backfill step.

## Production state (2026-12-19)

Read-only verification of Paddle production and the production database found:

- One active product with monthly `pri_01m9tcfeh49db0smqqevszra83` at USD 10 and
  annual `pri_01m9tcfftsa2hsq6sxstjq97jk` at USD 84. `PADDLE_ENVIRONMENT` is
  `production` and `checkout_available` is true. Sandbox is rejected by the live
  key.
- Three subscriptions: two active monthly (one with scheduled cancellation) and
  one canceled annual.
- Three completed transactions: two captured card payments totaling USD 21.50
  gross, including USD 3.03 tax, with USD 2.08 Paddle fees and USD 16.39
  earnings, plus one USD 0 discounted completed transaction.
- Four ready and two draft unpaid checkouts.
- Seventeen billing events, three matching billing subscriptions and
  entitlements, and zero `billing_transactions` before reconciliation.
- Zero adjustments, so no refunds or chargebacks.

## Test evidence

`internal/billing/paddle/paddle_test.go` covers sandbox and production
configuration with key/environment guard, price mapping, checkout request shape,
cancellation and portal calls, signature verification, stale timestamps, trial
and subscription status mapping, transaction and adjustment mapping, scheduled
cancellation, chargeback reversal, approved-only adjustments and pagination with
minor units. `internal/storage/billing_transactions_test.go` covers provider
earnings net and payment deduplication.

`internal/server/paddle_test.go` covers status in sandbox and production,
checkout in both environments, owner-flag disablement, activation, duplicate
delivery, renewal without custom data, invalid signature, cross-account
conflict and invalid plan. `internal/server/billing_cancel_test.go`,
`internal/server/billing_portal_test.go` and
`internal/server/admin_revenue_test.go` cover cancellation, portal sessions,
revenue reporting and manual transaction import.

No automated test contacts Paddle. Tests use local HTTP servers. The production
snapshot above came from a separate read-only verification on 2026-12-19.

## Remaining gates and limitations

- Final Terms, Privacy and Refund legal wording awaits owner and counsel
  review.
- Tax handling, merchant-of-record terms, Nigerian payout confirmation and the
  support/refund/chargeback runbook require written confirmation.
- Reconciliation is an operator command, not an automatic scheduled job. No
  automatic job repairs drift between Paddle and Mathua.
- No automatic dunning beyond Paddle's own retries and emails.
- No proration or plan change flow exists.
- Provider-paid revenue in `billing_transactions` is distinct from allocated
  per-user infrastructure or AI costs. No per-user cost allocation is
  implemented.
- `billing_transactions` stores gross, fee and net only; provider tax is inside
  gross and is not broken out.
- Content licensing and provenance clearance remains pending external counsel.
  See `docs/mathua-plus-provenance.md`.

## Operations

- Secret rotation: create a new notification destination secret, deploy it,
  then disable the old one. The verifier accepts multiple `h1` values during the
  overlap.
- Outage: the last verified entitlement remains in Mathua's database. Do not
  revoke access because Paddle is unreachable.
- Reconciliation: run `mathua admin reconcile-paddle-transactions` as a dry run,
  review the counts, then pass `--apply`. Compare `billing_events` and the
  stored subscription with the Paddle dashboard. Repair subscription state
  through a signed replay, not a manual database edit.
- Refund/chargeback: use the Paddle dashboard. An approved adjustment webhook
  records the state change and a `billing_transactions` row; non-approved
  adjustments are ignored. Do not edit the entitlement by hand.
- Customer support: use Paddle's customer portal for card updates, invoices and
  receipts; do not ask a learner for card details or a password.
