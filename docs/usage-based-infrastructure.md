# Usage-based infrastructure and cost control

Status: metering, resource policies, cost reporting and protection are
implemented and deployed to production. Provider billing imports and
provider-native spending alerts remain explicit operator actions.

## Deployment state, verified 2026-12-19

| Component | State |
|---|---|
| Fly production `mathua` | `ams`, 16 web `performance-2x` 4 GB machines configured as an on-demand ceiling with autostop and minimum 1 running, 1 worker `shared-cpu-2x` 2 GB |
| Fly SymPy | `mathua-sympy`, `ams`, 1 `performance-2x` 4 GB machine |
| Fly staging | `mathua-staging`, `fra`, 1 web `performance-2x` 4 GB and 1 worker |
| Neon | PostgreSQL 18, Launch plan, production and staging branches |
| Neon compute | Both production and staging endpoints `0.25` to `8` CU max, `pooler_enabled = false`, `suspend_timeout_seconds = 0` |
| Database pool | 20 open and 5 idle per process in production; SQLite uses 8 open connections |
| Background work | Worker process drains outbox, warms leaderboard, generates and delivers notifications and runs extraction jobs |
| AI | Shared provider chain with per-identity and global daily request caps; BYOK records estimated spend |
| Cost visibility | Admin Finance pages at `/admin/billing` and `/admin/billing/costs`; Neon consumption history imported daily by GitHub Actions, while Fly and Cloudflare bills remain manual imports |

Fixed costs are dominated by always-running Fly machines, especially the
duplicate staging topology. Variable costs are Neon compute and transfer, AI
tokens, SymPy and extraction CPU, R2 storage and operations, Redis commands,
email and external integration calls. The earlier list-price estimate of about
$380 to $450 per month is an estimate, not a provider invoice. At the full
16-web-machine ceiling if all machines ran continuously, the list-price rate
card would be about $1,056 per month for web machines; the full production
compute ceiling with 8 Neon CU running continuously adds about $701 per month,
plus $79 for worker and SymPy before storage, AI and egress. The autostop
configuration keeps the idle floor near one web machine and minimum Neon
compute instead of that full ceiling.

## Metering design

The hot path records only in-memory sharded counters. A flusher writes bounded
batches every 30 seconds and on graceful shutdown. A store failure restores the
unflushed batch and never fails a learning request. The buffer is bounded by
`MATHUA_METERING_MAX_KEYS` (default 400000) and drops new keys rather than
growing without limit.

Subjects are pseudonymous:

- A registered account uses a keyed digest of its account id.
- A guest or anonymous caller uses a keyed digest of the trusted client
  address. Raw addresses are not stored.
- System rows hold application-wide totals.
- Plan is recorded as `free`, `plus`, `anonymous` or `system`.

The meter records API requests, response bandwidth bytes, AI requests and
provider-reported prompt, output and reasoning tokens, database query count and
execution time, background job count and duration, symbolic grading count and
duration, storage bytes, quota denials and abuse flags. It never stores prompt
text, answers, email addresses or raw IP addresses.

### Tables

All tables are additive and mirrored in SQLite and PostgreSQL:

- `usage_daily`: `(day, subject_kind, subject_hash, plan, metric)` to value.
- `usage_monthly`: the same shape keyed by `YYYY-MM`.
- `usage_gauges`: point-in-time values such as storage bytes.
- `infra_usage_samples`: operator-imported provider usage such as Neon CU
  seconds or Fly machine hours.
- `infra_billing_records`: operator-imported actual provider billing records.

Existing `ai_usage`, `ai_usage_events` and `product_events` remain in place.

## Resource policies

Policies use the existing `internal/entitlements` resolver. There is no second
subscription or entitlement system. Core learning has no plan quota: lessons,
practice, answers, reviews, quizzes, mastery, spaced repetition, XP, streaks,
history and reports remain Free.

| Resource | Free | Plus |
|---|---|---|
| Shared AI requests | 5 per day, 100 per month | 50 per day, 1000 per month |
| Shared AI tokens | 20,000 per day | 200,000 per day |
| Course Mapper uploads | Capability-gated | 20 per day |
| Course Mapper extraction jobs | Capability-gated | 100 per month |
| Course Mapper AI mapping | Capability-gated | 20 per day, 100 per month |
| Exports | Capability-gated | 20 per day |
| BYOK AI | Not available unless granted | Existing per-connection monthly spending cap |

Every limit is overridable with environment variables using the
`MATHUA_QUOTA_FREE_*` and `MATHUA_QUOTA_PLUS_*` prefixes. Expensive operations
use an atomic reservation transaction in `usage_daily` and `usage_monthly`.
Daily keys reset at UTC midnight and monthly keys reset at the first UTC day of
the month. Exhausted quotas return HTTP 429. A quota-store failure on an
expensive operation returns HTTP 503; ordinary learning routes do not depend on
the quota store.

The global shared AI daily cap remains in force. A shared AI call reserves a
conservative token estimate before the provider call and reconciles the
provider-reported prompt and output tokens afterwards. A failed provider call
releases the reservation.

The shared token ceiling applies to assistant, goal scope, Socratic Tutor,
Course Mapper mapping, the document agent and the shared fallback inside BYOK
routing. BYOK provider calls bypass the shared token ceiling and still record
tokens for reporting.

## User payments and revenue

The admin Finance section has two dedicated pages: `/admin/billing` shows user
payments and revenue, and `/admin/billing/costs` shows infrastructure bills and
resource usage. User payment records live in `billing_transactions` and contain
provider transaction ids, learner link, kind, status, currency and minor-unit
amounts. They never contain card data or a raw provider payload.

- Paddle transaction and approved adjustment webhooks record payment and
  refund facts on the verified webhook path.
- `GET /api/admin/billing/revenue?days=30` returns actual payment totals,
  refunds, chargebacks, fees, net revenue, a daily series, previous-period
  totals, recent records and an estimated MRR based on active or trialing
  subscriptions and the price list.
- `POST /api/admin/billing/transactions` imports or backfills one payment,
  refund or chargeback record idempotently.
- Estimated MRR is labelled as an estimate. It is not collected cash.
- Provider-reported payment totals are labelled as actual only when they come
  from a verified webhook or an operator import.

## Cost reporting

Admin routes require the existing admin permission:

- `GET /api/admin/infrastructure?range=30d` returns usage, active users,
  Free versus Plus consumption, AI tokens, database and storage measurements,
  background work, imported provider usage, actual billing records, estimated
  monthly cost and per-user allocation.
- `POST /api/admin/infrastructure/billing` imports an actual provider billing
  record. The body carries provider, period, currency, amount in minor units,
  category, source and an optional note.
- `POST /api/admin/infrastructure/usage` imports a provider usage sample such as
  Neon `compute_cu_seconds` or Fly machine hours.

The response labels three different quantities:

- **Actual provider-reported**: imported billing records. Empty until imported.
- **Estimated**: configured rate card multiplied by measured or configured
  usage. Not a provider invoice.
- **Allocated per user**: estimated total divided by active users. It is an
  allocation, not a provider charge per learner.

The rate card is configured by `MATHUA_COST_*` environment variables. Defaults
are documented list-price estimates and must not be presented as billed
amounts. `MATHUA_MONTHLY_BUDGET_USD` enables the budget-exceeded flag when set
above zero.

### Import Neon consumption history

`scripts/import_neon_usage.py` imports daily Neon project consumption for
`compute_unit_seconds`, `public_network_transfer_bytes` and
`root_branch_bytes_month` into `infra_usage_samples`. The script runs
`neon api /consumption_history/v2/projects`, so the Neon CLI reads
`NEON_API_KEY` from the environment or the operator's Neon credential profile.
The script does not place the token in the command line and does not print
tokens or connection strings.

1. Set `NEON_ORG_ID` and `NEON_PROJECT_ID`. Use `--org-id` and `--project-id`
   when the environment variables are not set. Repeat `--project-id` or pass a
   comma-separated list to import more than one project.
2. Pass `--from` and `--to` dates in UTC. The command is a dry run by default
   and prints the rows and record hashes without changing a database.
3. Run the same command with `--apply` to insert the rows.

```bash
NEON_ORG_ID=org-example NEON_PROJECT_ID=delicate-dawn-54854667 \
  python3 scripts/import_neon_usage.py --from 2026-12-14 --to 2026-12-19

NEON_ORG_ID=org-example NEON_PROJECT_ID=delicate-dawn-54854667 \
  python3 scripts/import_neon_usage.py --from 2026-12-14 --to 2026-12-19 --apply
```

`--apply` pipes the SQL to `neon psql production -- ...` by default. Use
`--branch` or `--target-project-id` to change the Neon target, or pass
`--psql-command` for another psql-compatible command that reads SQL from
standard input. The insert uses `ON CONFLICT (record_hash) DO NOTHING`, so a
rerun leaves existing rows unchanged. Values for the same metric and timeframe
are summed across projects because `infra_usage_samples` has no project column.

The workflow `.github/workflows/neon-usage-import.yml` runs this import daily at
04:17 UTC and on manual dispatch. It uses the project-scoped GitHub Actions
secret `NEON_API_KEY` and imports the last seven days into production with
`--apply`. Overlapping days are safe because the insert is idempotent. A
workflow run fails without writing if the Neon API key is missing or revoked.

## Protection changes

- Guest tokens carry a guest marker. Ordinary rate limits key registered
  accounts by account id and guests or anonymous callers by trusted client
  address. Minting a fresh guest row no longer resets the bucket.
- Slow AI and extraction requests keep the per-identity limit and gain a
  process-wide `MATHUA_SLOW_MAX_CONCURRENCY` limit (default 16).
- Repeated HTTP 429 and 403 responses are counted in a bounded abuse tracker.
  Crossing `MATHUA_ABUSE_THRESHOLD` (default 20 in 300 seconds) records an abuse
  flag and a metric. It does not block ordinary learning.
- Existing request timeouts, grading deadline, load shedding, database pool
  limits and graceful shutdown remain in force.
- `scripts/check_deploy_limits.py` runs before deploy and rejects more than 16
  web replicas, more than one worker or a database connection budget above 400.
  The ceilings are configurable with `MATHUA_MAX_WEB_REPLICAS`,
  `MATHUA_MAX_WORKER_REPLICAS` and `MATHUA_DB_CONNECTION_BUDGET`.

## Infrastructure defaults and rollout state

Applied to production through `deploy/fly.scale.toml` and the deploy guard:

- Production web: 16 configured machines as the on-demand ceiling, with
  `auto_stop_machines = "stop"`, `auto_start_machines = true` and
  `min_machines_running = 1`.
- Production worker: 1 replica. SymPy: 1 machine until cold-start behavior is
  measured.
- `scripts/check_deploy_limits.py` rejects more than 16 web replicas, more
  than one worker or a database connection budget above 400 unless its ceilings
  are raised.

Staging validation completed:

- Staging is reduced to 1 web machine and 1 worker outside load tests.
  Scale back up for load runs.
- Neon scale-to-zero was validated on 2026-12-19: after manually suspending the
  staging endpoint, the first database-backed request returned HTTP 200 in
  1.19 seconds and the compute restarted. The endpoint timeout was restored to
  `0` (plan default) afterward.
- Fly autostart was validated on 2026-12-19: after stopping the single web
  machine, the first public request started it through the Fly proxy and
  returned HTTP 200 in 7.88 seconds. Follow-up health and database-backed
  requests returned in 0.4 to 0.6 seconds. Staging was restored to 1 web and
  1 worker.

Still pending before changing production defaults:

- Neon production: evaluate `0.25` to `4` CU with scale-to-zero enabled before
  applying a smaller cap. Current range is `0.25` to `8` CU max. On the Launch
  plan, the API rejected `0.25` to `16` CU with `max - min must be <= 8 CU`.
  Reaching the measured 16 CU requires raising the minimum to 8 CU (about $701
  per month at the list-price rate card if continuously active) or changing
  the plan; no production Neon change was made.
- Test transaction pooling in staging before enabling it in production. Keep
  the Go pool at 20 open and 5 idle per process until the connection budget
  shows a need for a change.

## Testing and load tests

Automated tests cover anonymous and authenticated metering, daily and monthly
quota enforcement, quota reset keys, Free and Plus policy differences,
concurrent reservations on SQLite and PostgreSQL when `TEST_POSTGRES_DSN` is
set, metering store failures, guest rate-limit identity, abuse thresholds,
cost estimation, storage and cost report endpoints and deployment ceilings.

Load tests run only against staging. Record requests per second, p50, p95 and
p99 latency, error rate, Neon compute and connections, memory and estimated
cost per test. `docs/capacity-plan.md` records a staging measurement at 100,000
simulated users using 16 web replicas and 16 Neon compute units. Production is
configured with a 16-web-machine on-demand ceiling and the current `0.25` to
`8` Neon CU max with minimum 1 web machine. The staging measurement ran all 16
machines and fixed 16 CU rather than a cold simultaneous wake-up, and
production cannot set a `0.25` minimum with a 16 CU maximum on the Launch plan.
Production therefore still does not claim that capacity until a controlled
on-demand cold-start load test is recorded with an approved Neon configuration.

## Rollout and rollback

Production rollout completed after staging measurement and owner approval:

1. Storage and server tests ran, including the PostgreSQL parity job.
2. The additive migrations were applied without removing existing columns.
3. AI quota, upload quota, cost import and cost report routes were exercised.
4. The deployment-default guard passed before the production release.

Remaining staging work is concurrency scaling before production depends on
tighter instance limits. Neon staging cold start and Fly staging autostart have
both been measured and are recorded above.

Production restore drill on 2026-12-19: a temporary Neon branch was created
from production, reached ready, matched production's public schema fingerprint
and matched row counts for six key tables (`answer_submissions` 141,597,
`diagnostic_sessions` 124, `infra_usage_samples` 15, `question_reports` 562,
`students` 41,030 and `usage_daily` 1,167). The temporary branch was deleted.
This restored the current production tip rather than a historical point in
time and did not run an application read test against the restored branch.

Rollback:

- Set `MATHUA_METERING_ENABLED=0` to disable metering and quotas without a
  schema change. The implementation also keeps routes working when the meter is
  nil.
- Revert `deploy/fly.scale.toml` and the deploy count if an elasticity default
  causes a regression.
- Usage and billing tables are additive and can remain in place during a
  rollback.

## Remaining risks

- Fifteen daily samples covering 2026-12-14 through 2026-12-18 were backfilled
  into `infra_usage_samples`. The scheduled workflow now imports the last seven
  days daily, so future periods are covered without an operator command. No
  Neon invoice has been imported yet, and a failed workflow run does not retry
  on its own until the next scheduled run or manual dispatch.
  A `$25/month` notification-only spending threshold is configured with
  suspension disabled; Neon emails org admins at 80% and 100%.
- Fly organization spend alerts are configured at `$50/month`, with warning
  emails at 90% and 100%; it is a notification only and does not cap resources.
- Cloudflare billing and budget-alert APIs returned 403 with the current OAuth
  token scopes. Cloudflare budget alerts and Workers spend policies still need
  an owner-configured Billing token or dashboard action.
- Per-user cost is an allocation by usage, not a metered provider bill.
- Inline extraction and queued extraction jobs both reserve against the monthly
  extraction quota. Course Mapper AI mapping reserves the durable daily and
  monthly mapping quota.
- The outbox drain, outbox prune, leaderboard warmer, notification generator,
  notification delivery and notification retention loops record background job
  counts and durations.
- The storage gauge counts database-backed document and image bytes plus the
  database size. R2 object bytes and provider edge egress still require an
  imported provider usage sample; the app does not call provider billing APIs.
- Cost reporting has deployed admin pages at `/admin/billing` and
  `/admin/billing/costs`.
- The cost estimate includes imported Neon compute samples for covered windows
  and warns when no Neon provider usage sample is present. The estimate also
  does not include R2 object bytes or edge egress until provider usage is
  imported.
- Fly autostop is observed in production with one web machine stopped while the
  other serves traffic. Staging manual-stop autostart was measured at 7.88
  seconds. Production now has 16 web machines configured as an on-demand
  ceiling with minimum 1 running; controlled simultaneous wake-up and load
  behavior for all 16 still needs measurement before claiming 100,000-user
  capacity. Neon remains `0.25` to `8` CU max on the Launch plan, below the 16
  CU measured staging ceiling. A $50 organization spend alert is
  notification-only and does not cap scale-out cost.
- The in-process abuse tracker and slow-request guard are per replica. Shared
  Redis counters can replace them if staging shows a need.
