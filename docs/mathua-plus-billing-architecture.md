# Mathua Plus billing architecture

Status: provider-independent foundation implemented, with a Paddle sandbox
adapter. No live payment is enabled. The signed manual webhook remains for
tests and operator-simulated state. Paddle merchant approval is not confirmed.

## Boundary

Provider code is isolated from authorization:

```
provider webhook -> signature verification -> billing.Apply -> storage transaction
                                                         -> entitlements row
                                                         -> billing subscription + event
entitlement read -> internal/entitlements.Resolve -> capability check
```

No handler calls a provider at read time. A provider outage cannot remove the
learning loop or change what a learner can open.

## Identity

- `student_id` is Mathua's account id.
- `provider` is a stable adapter name such as `manual`.
- `provider_customer_id` and `provider_subscription_id` are provider ids.
- `price_id` maps a provider price to the Mathua plan. Prices are not approved.
- A unique partial index on `(provider, provider_subscription_id)` prevents two
  learners claiming one provider subscription.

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
| `subscription.canceled` | canceled, access until paid-through date |
| `subscription.expired` | expired, no access |
| `invoice.payment_failed` | past_due, access until explicit grace end (default 72 hours) |
| `refund.issued` | expired immediately |
| `chargeback.opened` | expired immediately |
| unknown type | recorded as ignored, no state change |

Fail-closed rules:

- A premium state needs a future `ValidUntil`, except past due which needs a
  future `GraceUntil`.
- A zero date is missing state, not a lifetime grant.
- Unknown status and unknown capability are denied.
- The client never supplies plan, status or dates. A provider event is accepted
  only after HMAC verification.

## Webhook processing

`POST /api/billing/webhook`

- Disabled unless `MATHUA_BILLING_WEBHOOK_SECRET` is set. An unconfigured
  endpoint answers 503 and writes nothing.
- Requires `X-Mathua-Signature: sha256=<hex>` over the exact request body.
- Body limit is 64 KiB. The body is not logged.
- Event id, student id and type are required.
- `billing_events` has `UNIQUE(provider, event_id)`. A duplicate is recorded as
  `duplicate` and does not touch subscription or entitlement state.
- The stored `last_event_at` rejects an older event as `stale`. The event row is
  still written for audit, and state does not move backwards.
- Event insert, subscription upsert and entitlement upsert are one transaction.
  A crash cannot leave authorization ahead of its audit row.
- A product event is emitted only when the state change was applied.

The test provider accepts this JSON:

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
  subscription state. `checkout_available` and `prices_approved` are false in
  this build. It records one `plus_overview_viewed` product event per UTC day.
- `GET /api/billing/events` returns the caller's own recent event outcomes. It
  never returns another learner's rows or a provider payload.
- `POST /api/billing/checkout` records an upgrade click and answers 503. It
  creates no checkout, stores no card and takes no payment.
- `POST /api/billing/webhook` is unauthenticated but signature authenticated.
- `GET /api/admin/billing?days=30` returns counts only: premium entitlements by
  status, approved and revoked contributors, product events and webhook types.

## Pricing and provider selection

Pricing is a proposal, not an implementation. See
`docs/mathua-plus-commercial-readiness.md`. A provider must be chosen after
merchant eligibility, Nigerian business support, international cards, tax
handling, merchant-of-record status, payouts, refunds, chargebacks and webhook
reliability are verified. No provider approval is claimed.

## What a real adapter must add

- A hosted checkout or customer portal, created server-side.
- Provider API verification of the customer and subscription after redirect.
- Webhook signature verification using the provider's scheme.
- Mapping from provider price ids to Mathua plans.
- Tax and invoice handling, or a merchant-of-record provider.
- Reconciliation against provider state, not only webhook history.
- Refund and chargeback operations with an audited actor.

The adapter must write through `storage.BillingStore.ApplyBillingEvent` or an
equivalent transaction so idempotency and audit are not reimplemented in the
adapter.

## Operational rules

- A failed webhook is retried by the provider. Processing is idempotent.
- A delayed event older than the stored event is recorded but ignored.
- A payment failure grants only the documented grace window.
- Cancellation does not revoke access before the paid-through date.
- Refund and chargeback revoke access immediately.
- Account deletion removes the entitlement and subscription rows. Contributor
  evidence is detached and revoked separately, not deleted.
- Support should reconcile a disputed subscription from `billing_events` and
  the provider dashboard, never from a client screenshot.

## Not implemented

- Live checkout, live prices and live credentials.
- Provider merchant approval.
- Tax registration and invoices.
- Dunning email.
- Proration and plan changes.
- Automatic reconciliation job.

These are deliberate omissions, not hidden features.

## Paddle sandbox adapter

`internal/billing/paddle` is the first real provider adapter. It is sandbox
only:

- `POST /transactions` with a server-mapped `price_id`, `quantity: 1` and
  `custom_data.student_id`.
- The hosted `checkout.url` is returned to the browser. A redirect is not proof
  of payment.
- `Paddle-Signature` is HMAC-SHA256 over `timestamp:raw_body`, with a 60-second
  tolerance and support for multiple `h1` values during rotation.
- `POST /customers/{customer_id}/portal-sessions` mints a customer portal
  session. Only the overview URL is returned; the per-subscription deep links
  are dropped because the browser needs none of them.
- Subscription and transaction events are translated into the existing
  `billing.Event` vocabulary, then applied by the same `billing.Apply` and
  `storage.ApplyBillingEvent` path.
- A provider subscription or customer belongs to one Mathua account. A
  conflicting event returns 409 before any write.
- A renewal without `custom_data` is resolved from the stored provider
  subscription or customer.
- A transaction event with no billing period is ignored, because the
  subscription event is authoritative and a missing period must not become an
  indefinite grant.

Configuration is environment-only: `PADDLE_API_KEY`,
`PADDLE_WEBHOOK_SECRET`, `PADDLE_ENVIRONMENT=sandbox`,
`PADDLE_PRICE_MONTHLY`, `PADDLE_PRICE_ANNUAL` and
`MATHUA_BILLING_CHECKOUT_ENABLED=1`. The flag is separate from credentials.

### Paddle event map

| Paddle | Mathua |
|---|---|
| `subscription.created` trialing | trial started |
| `subscription.created` active | subscription activated |
| `subscription.trialing` | trial started |
| `subscription.activated` | subscription activated |
| `subscription.updated` active | renewal |
| `subscription.updated` canceled | cancellation |
| `subscription.updated` past_due | payment failed |
| `subscription.canceled` | cancellation, paid-through retained |
| `subscription.past_due` | payment failed, 72-hour grace |
| `subscription.paused` | expired |
| `subscription.resumed` | reactivated |
| `transaction.completed` or `.paid` | invoice paid |
| `transaction.payment_failed` | payment failed |
| adjustment with refund | refund |
| adjustment with chargeback | chargeback |

Unknown events are recorded and ignored with HTTP 200. Duplicate and stale
events are handled by `billing_events` and `last_event_at`, as before.
