# Controlled launch checklist

> Historical release-candidate snapshot. This file records the
> `feat/academic-depth-m1` release candidate and deployed build version 739 from
> November 2026. It is not the current state. As of 2026-12-19 Paddle production
> is live and checkout is enabled; see `docs/mathua-paddle-integration.md` and
> `docs/mathua-plus-commercial-readiness.md` for current state.

Status: historical snapshot marked on 2026-12-19. Nothing here is a current
deployment, production approval or payment approval.

## Release candidate

- Branch: `feat/academic-depth-m1`
- Base HEAD: `9914626a812d9ad27d5f70cc8ee6fe1f5b75dba4`
- The release candidate is the working tree, not the base commit. It has not been
  committed, pushed or deployed.
- Production is a Fly app `mathua`, one machine in `ams`, image
  `mathua:deployment-01M8A035Z9DRPXJTHGTAHPG5NJ`, version 739, last updated
  2026-11-25. It is not the current tree.

## Differences to expect

The snapshot tree added the Plus entitlement, billing and contributor schema,
the Paddle sandbox adapter, the upgrade and policy pages, the skip link, the
contributor admin page and the documentation. The deployed build predated all of
it and served a stale 3,015-concept corpus while this snapshot tree has 3,030.

## Required environment at the time of this snapshot

New variables, all documented in `.env.example`:

- `MATHUA_BILLING_PROVIDER` (empty or `manual` keeps the old behaviour)
- `MATHUA_BILLING_WEBHOOK_SECRET` (manual adapter only)
- `MATHUA_BILLING_CHECKOUT_ENABLED` (must stay `false`)
- `PADDLE_API_KEY`, `PADDLE_WEBHOOK_SECRET`, `PADDLE_ENVIRONMENT=sandbox`
- `PADDLE_PRICE_MONTHLY`, `PADDLE_PRICE_ANNUAL` (sandbox price ids)
- Existing `JWT_SECRET`, database URL, Litestream R2 variables.

At the time of this snapshot no live Paddle credential was present. The snapshot
instruction was to keep checkout disabled unless
`MATHUA_BILLING_CHECKOUT_ENABLED=true` and Paddle was fully configured in
sandbox. That instruction is historical: Paddle production is now live with a
live credential and production checkout enabled.

## Database

- SQLite and PostgreSQL both run the migrations in `internal/storage`.
- New tables at the time of this snapshot: `billing_subscriptions`,
  `billing_events`, `contributors` and `contributor_audit`. New columns were
  added to `entitlements` and `course_topics`. `billing_transactions` was added
  later and is not part of this snapshot.
- Migrations are additive and idempotent. The Postgres suite and the SQLite suite
  pass.
- Before deploy, take a backup and confirm the restore procedure. The production
  backup is current, but the restore drill did not complete in the available
  session; see the final report. Do not deploy on an unverified restore.

## Compatibility and rollback

- The frontend reads new optional fields and tolerates their absence.
- The API adds routes; it does not remove an existing route.
- Old code can read the old columns. New columns have defaults, so a rollback to
  version 739 should still start.
- A rollback does not need a down migration. It will ignore the new tables.
- The one-way risk is data written by the new code after deploy: contributor and
  billing rows stay in the database but are ignored by the old binary. Do not
  delete them on rollback.
- Rollback command is the normal Fly image rollback to version 739. It was not
  exercised, because no staging deploy was authorised.

## Monitoring

- Existing health check is `/api/health`.
- Billing failures are observable through `billing_events.outcome` and the
  `payment_failed` product event. The webhook body and secret are never logged.
- Contributor changes are in `contributor_audit` and the admin audit trail.
- An alert should fire on webhook signature failures, a spike in `stale` or
  `duplicate` outcomes, and a checkout 503 rate. No new alerting service was
  added.

## CSP report window

The content security policy is report-only until the reports justify enforcing it.
The policy names its destination, `/api/csp-report`, in both headers. The endpoint
writes one log line for each report and stores nothing.

1. Deploy the policy in `web/next-app/public/_headers` and in the Go binary.
2. Collect reports from real traffic for one week. A shorter window misses the
   pages that learners reach less often.
3. Read the reports with `fly logs | grep 'csp:'`.
4. Add an allowance to the policy for each directive that fires on a page we own.
5. Change the header to enforcing only after a full day of reports is empty.

## Pre-deploy checklist at the time of this snapshot

1. Freeze writes or take a fresh backup.
2. Verify the backup with an isolated restore. This is currently unproven.
3. Run `go test ./... -count=1`, `go vet ./...`, frontend tests, typecheck, lint,
   build and Playwright against the release candidate.
4. Run the Postgres suite with `TEST_POSTGRES_DSN`.
5. Confirm `MATHUA_BILLING_CHECKOUT_ENABLED` is unset or false.
6. Deploy to staging, run the free learner, contributor and paid-entitled
   journeys, then roll back to the previous image and verify the free loop.
7. Deploy to production only with owner approval.
8. Keep the old image available until the health check and a real learner
   journey pass.

## Not done at the time of this snapshot

- Production restore proof.
- Staging deploy and rollback proof.
- Production migration dry run.
- Live Paddle credentials, merchant approval and payout confirmation. Live
  credentials and merchant onboarding were completed later. Written payout
  terms, tax and merchant-of-record confirmation remain pending.
- Legal, tax and refund approval. Final legal wording and support/refund runbook
  confirmation remain pending.
- Full manual screen-reader review and WCAG conformance claim.
