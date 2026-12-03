# Paddle sandbox integration

Status: sandbox adapter implemented and tested. No live credential, product,
price, checkout or transaction was created. Production activation remains
closed.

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

Source: https://www.paddle.com/pricing

## Merchant eligibility

Paddle's public documentation lists Nigeria among supported customer countries
for sales. That is not evidence that a Nigerian business can be onboarded as a
merchant, receive payouts in NGN or USD or pass business verification. Those
questions require a direct Paddle application and written response. No approval
is claimed here.

Open external questions:

- Can the operating entity apply from Nigeria, and what incorporation and
  identity documents are required?
- Which payout currencies and methods are available to that entity?
- Are there product-category restrictions for an educational subscription?
- Which taxes and invoices does Paddle handle under the actual account
  configuration?
- Does Paddle require approval for refunds and chargebacks in this account?

## Architecture

```
POST /api/billing/checkout
  -> paddle.Client.CreateCheckout
  -> POST https://sandbox-api.paddle.com/transactions
  -> checkout.url
  -> browser leaves Mathua for Paddle sandbox

Paddle -> POST /api/billing/webhook
  -> verify Paddle-Signature over raw bytes
  -> paddle.ParseEvent
  -> resolve student by custom_data, stored subscription or customer
  -> reject cross-account provider ids
  -> billing.Apply (existing state machine)
  -> storage.ApplyBillingEvent (one transaction)
  -> entitlement row
```

The existing state machine is not replaced. Paddle is an adapter that produces
the same `billing.Event` the manual adapter produces.

## Configuration

All values are environment variables. None are committed.

| Variable | Meaning |
|---|---|
| `PADDLE_API_KEY` | sandbox API key |
| `PADDLE_WEBHOOK_SECRET` | notification destination secret |
| `PADDLE_ENVIRONMENT` | must be `sandbox` |
| `PADDLE_PRICE_MONTHLY` | sandbox `pri_` id for monthly |
| `PADDLE_PRICE_ANNUAL` | sandbox `pri_` id for annual |
| `MATHUA_BILLING_CHECKOUT_ENABLED` | explicit owner switch, default `0` |

Checkout is available only when the adapter is fully configured, the
environment is sandbox and the owner switch is `1`. A live environment is
refused by `Configured()` and `WebhookReady()`.

## Checkout

`POST /api/billing/checkout` accepts `{"plan":"monthly"}` or
`{"plan":"annual"}`. The server maps the plan to a configured price; the client
cannot send a price. Paddle returns a transaction id and a hosted checkout URL.
The response is:

```json
{"checkout_url":"https://sandbox-checkout.paddle.com/...","transaction_id":"txn_...","environment":"sandbox"}
```

A checkout redirect is not proof of payment. Access changes only after a
verified webhook writes the entitlement.

## Webhooks

Paddle sends `Paddle-Signature: ts=...;h1=...`. The adapter computes
HMAC-SHA256 over `timestamp + ":" + raw body`, accepts multiple `h1` values and
rejects a timestamp outside 60 seconds. The body is read once and never
re-serialized.

Event mapping:

| Paddle event | Mathua event |
|---|---|
| `subscription.created` (trialing) | trial started |
| `subscription.created` (active) | subscription activated |
| `subscription.trialing` | trial started |
| `subscription.activated` | subscription activated |
| `subscription.updated` (active) | renewal |
| `subscription.updated` (canceled) | cancellation |
| `subscription.updated` (past_due) | payment failed |
| `subscription.canceled` | cancellation, paid-through retained |
| `subscription.past_due` | payment failed, 72-hour grace |

A trial event is recorded and grants no access. Mathua sells no trial, so the
`trialing` rows exist only so an unexpected provider state cannot become Plus.
| `subscription.paused` | expired |
| `subscription.resumed` | reactivated |
| `transaction.completed` / `transaction.paid` | invoice paid |
| `transaction.payment_failed` / `transaction.past_due` | payment failed |
| `adjustment.*` with refund action | refund |
| `adjustment.*` with chargeback action | chargeback |

Unknown event types are recorded and ignored with HTTP 200 so Paddle stops
retrying. A transaction event without a billing period is ignored rather than
widened into an indefinite grant; the subscription event is authoritative.

Delivery is at least once. `billing_events` is unique on
`(provider, event_id)`. A duplicate is recorded as `duplicate` and writes
nothing. An event older than the stored `last_event_at` is recorded as `stale`
and does not move state backwards.

## Cross-account protection

A provider subscription and a provider customer each belong to one Mathua
account. The webhook refuses a conflicting student with HTTP 409 before any
write. A renewal without `custom_data` is resolved from the stored subscription
or customer, never from a client field.

## Sandbox test evidence

`internal/billing/paddle/paddle_test.go` covers configuration, price mapping,
checkout request shape, signature verification, stale timestamps, trial
mapping, transaction mapping and refund mapping.

`internal/server/paddle_test.go` covers status, sandbox checkout, activation,
duplicate delivery, renewal without custom data, invalid signature,
cross-account conflict, disabled checkout and invalid plan.

No test contacts Paddle. The checkout test uses a local HTTP server.

## Production gates

- Paddle merchant approval and written Nigerian payout confirmation.
- Approved product and price ids in the account, not just local env values.
- Owner approval of the price, trial, refund and grace policy.
- A live webhook destination with a rotated secret.
- Tax and invoice configuration verified in the Paddle dashboard.
- Customer portal and cancellation flow verified.
- Refund and chargeback runbook approved.
- `MATHUA_BILLING_CHECKOUT_ENABLED` changed only after all of the above.

## Operations

- Secret rotation: create a new notification destination secret, deploy it,
  then disable the old one. The verifier accepts multiple `h1` values during the
  overlap.
- Outage: the last verified entitlement remains in Mathua's database. Do not
  revoke access because Paddle is unreachable.
- Reconciliation: compare `billing_events` and the stored subscription with the
  Paddle dashboard. Repair through a signed replay, not a manual database edit.
- Refund/chargeback: use the Paddle dashboard. The webhook records the state
  change; do not edit the entitlement by hand.

## Limitations

- No live products, prices or transactions.
- No customer portal link is stored yet; Paddle returns `management_urls` from
  the API, not from webhook payloads.
- No automatic reconciliation job.
- No dunning email beyond Paddle's own.
- The adapter is intentionally sandbox-only in this release.
