# Mathua Plus billing architecture

Status as of 2026-12-19: provider-independent foundation implemented, with a
Paddle adapter that supports sandbox and production. Paddle production checkout
is live with one active product. The signed manual webhook remains for tests and
operator-simulated state. Paddle merchant onboarding is live; final legal wording,
tax and merchant-of-record confirmation, Nigerian payout terms and the
support/refund/chargeback runbook remain pending.

## Boundary

Provider code is isolated from authorization:

```
provider webhook -> signature verification -> billing.Apply -> storage transaction
                                                         -> entitlements row
                                                         -> billing subscription + event
provider money movement -> billing_transactions (reporting only)
entitlement read -> internal/entitlements.Resolve -> capability check
```

No handler calls a provider at read time. A provider outage cannot remove the
learning loop or change what a learner can open. Provider payment, refund and
chargeback rows are recorded for audit and reporting and never drive
authorization.

## Identity

- `student_id` is Mathua's account id.
- `provider` is a stable adapter name such as `paddle` or `manual`.
- `provider_customer_id` and `provider_subscription_id` are provider ids.
- `price_id` maps a provider price to the Mathua plan. Live production maps the
  monthly and annual plans to configured Paddle price ids; a client cannot send
  a price.
- A unique partial index on `(provider, provider_subscription_id)` prevents two
  learners claiming one provider subscription.
- Completed provider payments are deduplicated by
  `(provider, provider_transaction_id)` through a partial unique index that
  excludes failed, pending, rejected and canceled payments.

## State machine

Implemented in `internal/billing/billing.go` and tested in
`internal/billing/billing_test.go`.

| Event | Result |
|---|---|
| `trial.started` | trialing, no access: no trial is sold |
| `trial.converted` | active, access until current period end |
| `subscription.activated` | active |
| `subscription.renewed` | active, new period end |
| `subscription.reactivated` | active |
| `invoice.paid` | active, period end |
| `subscription.cancel_scheduled` | active, `CancelAt` recorded, access until period end |
| `subscription.canceled` | canceled, access until paid-through date |
| `subscription.expired` | expired, no access |
| `invoice.payment_failed` | past_due, access until explicit grace end (default 72 hours) |
| `refund.issued` | expired immediately |
| `chargeback.opened` | expired immediately |
| `chargeback.reversed` | active for a stored paid period; ignored when no period is stored |
| unknown type | recorded as ignored, no state change |

Fail-closed rules:

- A premium state needs a future `ValidUntil`, except past due which needs a
  future `GraceUntil`.
- A zero date is missing state, not a lifetime grant.
- Unknown status and unknown capability are denied.
- The client never supplies plan, status or dates. A provider event is accepted
  only after signature verification.
- A cancellation without a paid-through date ends at the event time rather than
  granting an open-ended period.

## Webhook processing

`POST /api/billing/webhook`

- The webhook is signature authenticated. With Paddle configured,
  `Paddle-Signature` HMAC-SHA256 over `timestamp:raw_body` is required with a
  60-second tolerance and support for multiple `h1` values; the legacy
  `X-Mathua-Signature` path is refused on that endpoint. Without Paddle, the
  manual adapter requires `X-Mathua-Signature: sha256=<hex>` and is disabled
  unless `MATHUA_BILLING_WEBHOOK_SECRET` is set. An unconfigured endpoint
  answers 503 and writes nothing.
- Body limit is 64 KiB. The body is not logged.
- Event id, student id and type are required.
- `billing_events` has `UNIQUE(provider, event_id)`. A duplicate is recorded as
  `duplicate` and does not touch subscription or entitlement state.
- The stored `last_event_at` rejects an older event as `stale`. The event row is
  still written for audit, and state does not move backwards.
- Event insert, subscription upsert and entitlement upsert are one transaction.
  A crash cannot leave authorization ahead of its audit row.
- Verified Paddle transaction and approved adjustment events also record
  provider money movement in `billing_transactions`. Those rows contain no card
  data and no raw provider payload.
- A product event is emitted only when the state change was applied.

The manual test provider accepts this JSON:

```json
{
  "id": "evt_01",
  "type": "subscription.activated",
  "student_id": "stu_01",
  "subscription_id": "sub_01",
  "customer_id": "cus_01",
  "occurred_at": "2026-11-28T10:00:00Z",
  "current_period_end": "2026-12-28T10:00:00Z"
}
```

## API

- `GET /api/billing/status` returns the caller's own entitlement and
  subscription state. `checkout_available` is true when the Paddle adapter is
  configured and `MATHUA_BILLING_CHECKOUT_ENABLED` is enabled, and
  `prices_approved` is true only when checkout is available in production. Both
  are computed at read time, not hardcoded. The endpoint records one
  `plus_overview_viewed` product event per UTC day.
- `GET /api/billing/events` returns the caller's own recent event outcomes. It
  never returns another learner's rows or a provider payload.
- `POST /api/billing/checkout` creates a Paddle hosted checkout for a signed-in
  registered free account when checkout is enabled. It returns `checkout_url`,
  `transaction_id` and `environment`. Without configuration or the owner flag it
  answers 503; an account that already has Plus is refused with 409. It creates
  no local entitlement until a verified webhook arrives.
- `POST /api/billing/cancel` schedules Paddle cancellation with
  `effective_from=next_billing_period` for a Paddle subscription in `active`,
  `trialing` or `past_due` state. It writes no local state; the confirming
  `subscription.updated` webhook records `CancelAt`.
- `POST /api/billing/portal` mints a Paddle customer portal session for an
  account with a stored Paddle customer id and returns the overview URL.
- `POST /api/billing/webhook` is unauthenticated but signature authenticated.
- `GET /api/admin/billing?days=30` returns counts only: premium entitlements by
  status, approved and revoked contributors, product events and webhook types.
- `GET /api/admin/billing/revenue?days=30` returns provider-reported payment,
  refund and chargeback totals, a daily series, recent transactions, subscription
  counts and an estimated MRR from active or trialing subscriptions. The estimate
  is not collected cash. `POST /api/admin/billing/transactions` imports a manual
  transaction row for admin reporting.

## Pricing and provider selection

Pricing is implemented in `internal/billing/pricing.go`: USD 10 monthly and
USD 84 annual, one price worldwide. The live Paddle product has one active
product with matching monthly and annual prices. Regional pricing and
purchasing-power discounts are not implemented.

Paddle is the selected provider and is live in production. The provider
comparison in `docs/mathua-plus-commercial-readiness.md` remains an evaluation
record, not evidence that other providers were integrated. Written confirmation
of tax and merchant-of-record handling, Nigerian payout terms and the
support/refund/chargeback runbook remains pending.

## What a real adapter must add

The Paddle adapter implements the adapter surface:

- A hosted checkout and customer portal, created server-side: implemented.
- Webhook signature verification using the provider's scheme: implemented with
  `Paddle-Signature`.
- Mapping from provider price ids to Mathua plans: implemented for the configured
  monthly and annual prices.
- Tax and invoice handling under a merchant-of-record provider: Paddle is the
  merchant of record; account tax configuration and written terms are still
  pending confirmation.
- Reconciliation against provider state, not only webhook history: implemented
  as an operator dry run and `--apply` command for completed payments; no
  automatic scheduled job.
- Refund and chargeback operations with an audited actor: provider dashboard is
  the operation; approved adjustments map to state changes and transaction rows,
  and the written runbook is pending.

The adapter must write through `storage.BillingStore.ApplyBillingEvent` or an
equivalent transaction so idempotency and audit are not reimplemented in the
adapter.

## Operational rules

- A failed webhook is retried by the provider. Processing is idempotent.
- A delayed event older than the stored event is recorded but ignored.
- A payment failure grants only the documented grace window.
- Cancellation does not revoke access before the paid-through date. A scheduled
  cancellation keeps active status and records `CancelAt`.
- Refund and opened chargeback revoke access immediately. A reversed chargeback
  restores access for the stored paid period when one exists.
- Account deletion is refused while the subscription status is `active`,
  `trialing` or `past_due`; the learner must cancel first. After cancellation,
  deletion removes the entitlement and subscription rows. `billing_events` and
  `billing_transactions` are retained for audit and dispute handling. Contributor
  evidence is detached and revoked separately, not deleted.
- Support should reconcile a disputed subscription from `billing_events`,
  `billing_transactions` and the provider dashboard, never from a client
  screenshot.
- Provider-paid revenue in `billing_transactions` is distinct from allocated
  per-user infrastructure or AI costs. No per-user cost allocation is implemented.
- Reconciliation is an operator command, not a scheduled job:
  `mathua admin reconcile-paddle-transactions [--apply]` is dry-run by default
  and imports completed non-zero payments idempotently.

## Not implemented

- Automatic scheduled reconciliation job.
- Automatic dunning beyond Paddle's own retries and emails.
- Proration and plan changes.
- Regional pricing or purchasing-power discounts.
- Final Terms, Privacy and Refund legal wording approved by owner and counsel.
- Written tax, merchant-of-record, Nigerian payout and support/refund/chargeback
  confirmation.
- Per-user cost allocation.

These are deliberate omissions, not hidden features.

## Paddle adapter (sandbox and production)

`internal/billing/paddle` is the real provider adapter. It supports both
`sandbox` and `production` (`live` aliases `production`) and selects
`https://sandbox-api.paddle.com` or `https://api.paddle.com` accordingly. It
requires a key whose prefix matches the environment, so a sandbox key cannot be
used in production.

Production state on 2026-12-19: one active product with monthly
`pri_01m9tcfeh49db0smqqevszra83` at USD 10 and annual
`pri_01m9tcfftsa2hsq6sxstjq97jk` at USD 84, and `checkout_available=true`.

Implemented behavior:

- `POST /transactions` with a server-mapped `price_id`, `quantity: 1` and
  `custom_data.student_id`.
- The hosted `checkout.url` is returned to the browser. A redirect is not proof
  of payment; the entitlement changes only after a verified webhook.
- `Paddle-Signature` is HMAC-SHA256 over `timestamp:raw_body`, with a 60-second
  tolerance and multiple `h1` values during secret rotation.
- `POST /subscriptions/{id}/cancel` with `effective_from=next_billing_period`
  schedules cancellation at the end of the paid period. It requires only an API
  key and environment; the confirming webhook records `CancelAt`.
- `POST /customers/{customer_id}/portal-sessions` mints a customer portal
  session. Only the overview URL is returned; per-subscription deep links are
  dropped because the browser needs none of them.
- Subscription, transaction and adjustment events are translated into the
  existing `billing.Event` vocabulary, then applied by the same `billing.Apply`
  and storage transaction path.
- A provider subscription or customer belongs to one Mathua account. A
  conflicting event returns 409 before any write.
- A renewal without `custom_data` is resolved from the stored provider
  subscription or customer.
- A transaction event with no billing period is ignored unless the stored
  subscription is active or trialing, in which case the known period is reused.
  The subscription event remains authoritative.
- Integer lowest-unit strings from Paddle are parsed as minor units (`1150` is
  USD 11.50). Gross, provider fee and provider earnings are stored in
  `billing_transactions`; net uses provider earnings when present and otherwise
  gross minus fee.
- `GET /transactions?status=completed&per_page=100` paginates only when the next
  cursor stays on the configured Paddle host, for the reconciliation command.

Configuration is environment-only: `PADDLE_API_KEY`,
`PADDLE_WEBHOOK_SECRET`, `PADDLE_ENVIRONMENT=sandbox|production`,
`PADDLE_PRICE_MONTHLY`, `PADDLE_PRICE_ANNUAL` and
`MATHUA_BILLING_CHECKOUT_ENABLED=1`. The flag is separate from credentials.
`PADDLE_ENVIRONMENT` defaults to `sandbox` when empty, and an unknown value
leaves the adapter closed.

### Paddle event map

| Paddle | Condition | Mathua |
|---|---|---|
| `subscription.created` | status `trialing` | trial started |
| `subscription.created` | status `active` | subscription activated |
| `subscription.created` | status `canceled` | cancellation |
| `subscription.created` | status `past_due` | payment failed |
| `subscription.created` | status `paused` | expired |
| `subscription.trialing` | | trial started |
| `subscription.activated` | | subscription activated |
| `subscription.updated` | active with scheduled cancellation | cancellation scheduled, with `CancelAt` |
| `subscription.updated` | active without scheduled cancellation | renewal |
| `subscription.updated` | trialing | trial started |
| `subscription.updated` | canceled | cancellation |
| `subscription.updated` | past_due | payment failed |
| `subscription.updated` | paused | expired |
| `subscription.canceled` | | cancellation, paid-through retained |
| `subscription.past_due` | | payment failed, 72-hour grace |
| `subscription.paused` | | expired |
| `subscription.resumed` | | reactivated |
| `transaction.completed` or `.paid` | | invoice paid |
| `transaction.payment_failed` or `transaction.past_due` | | payment failed |
| `adjustment.*` | approved, action contains `chargeback_reverse` | chargeback reversed |
| `adjustment.*` | approved, action contains `chargeback` | chargeback opened |
| `adjustment.*` | approved, action contains `refund` | refund issued |
| `adjustment.*` | other action or non-approved status | recorded and ignored |

Unknown events are recorded and ignored with HTTP 200. Duplicate and stale
events are handled by `billing_events` and `last_event_at`, as before. Only
approved adjustments map to refund or chargeback states; a pending or rejected
adjustment cannot revoke access.
