# Mathua Plus product specification

Status: implementation specification updated 2026-12-19. This document
separates what the code does today from what is proposed. It is not a pricing
page, a legal opinion or an offer.

## Free Mathua

Free is the existing learning loop. It remains complete and time-unlimited:

- Curriculum, domains, lessons and the concept graph.
- Diagnostic, ordinary practice, mastery progression, XP and streaks.
- Review scheduling, quizzes and learning history.
- The existing free analytics and account controls.

No route was paywalled to create Plus. A learner who never pays keeps the same
loop the application had before this work.

## Mathua Plus

Plus is a set of capabilities declared in `internal/entitlements`. A capability
is enforced on the server, not inferred from a client flag.

### Reasoning Lab

Implemented. One hundred and fifty original exercises across eight corpus
domains, in three forms: assumption identification, counterexample selection and
proof order. Each exercise names a corpus concept and one of its three knowledge
points. Attempts are idempotent by `attempt_key`, stored per learner and readable
only by that learner. An attempt awards no XP, changes no mastery and does not
move the review schedule.

A Free account receives three sampler exercises, one per kind, and may answer
only those. The full catalogue is served only to an entitled signed-in learner.
The answer key never leaves the server, and the explanation is returned on a
correct answer or after the learner has missed the same exercise twice. Option
and step ids are signed so a browser cannot invent a valid order. The queue can
be ordered by the learner's own state: due for review, then concepts in a
confirmed Course Mapper map, then active concept progress.

### Readiness and Retention

Implemented as the Course Mapper dashboard, not as a second analytics product.
The dashboard reads the learner's own course map, diagnostic, plan, mastery
snapshots and review state. It reports coverage, mastered concepts, retention
risk, review debt, recent accuracy and prerequisite weaknesses with the sample
size and the evidence behind each figure. It does not show an exam-pass
probability, a readiness score without mastery evidence or a retention estimate
without enough activity. Missing data is shown as missing, not as zero.

The server checks `readiness_retention` separately from `course_mapper`, so an
operator can grant the upload workflow without the dashboard. The normal
product grants both.

### Course Mapper

Implemented. The accepted Stage 1 and Stage 2 workflow is preserved:

1. Upload a PDF or DOCX.
2. Extract metadata, structure and mathematical topics.
3. Map topics to canonical concepts and knowledge points with a confidence and
   a rationale.
4. Review and correct, including rejecting a topic or choosing another concept.
5. Confirm the map. A low-confidence suggestion cannot be confirmed silently.
6. Run the existing diagnostic over confirmed topics only.
7. Build a deadline-aware plan over the existing prerequisite DAG.
8. Track, revise and replan without losing approved corrections.

The synthetic evaluation corpus is a regression floor. It is not evidence that
every real syllabus extracts perfectly. The mapper is lexical, not semantic,
and an unmatched topic remains visible for the learner to resolve.

## Entitlement boundaries

| Capability | Free | Plus | Contributor |
|---|---|---|---|
| `core_learning`, `diagnostic`, `practice`, `mastery`, `review`, `quiz`, `history` | yes | yes | yes |
| `reasoning_lab` | no | yes | yes |
| `readiness_retention` | no | yes | yes |
| `course_mapper` | no | yes | yes |
| `integrations` | no | yes | yes |
| `advanced_analytics`, `unlimited_practice`, `export` | no | declared | declared |

A contributor grant is computed at entitlement-read time from the contributor
registry. It is not a subscription row, so a billing webhook cannot overwrite
it. A revoked contributor falls back to any still-valid paid state and then to
Free.

The document library, versioned extraction, the document assistant, approved
writes and provider imports are enforced under `course_mapper` rather than a new
capability. They exist to turn a learner's own course material into a map, so a
plan without `course_mapper` has no use for them. The routes behind the rule are
`/api/documents`, `/api/documents/`, `/api/agent/ask`, `/api/approvals`,
`/api/integrations/{provider}/import` and `/api/integrations/{provider}/import-batch`.
Connecting an account and browsing a provider stay available, because a learner
may connect before upgrading and the grant carries no course content.

Bringing your own AI is enforced under `integrations`. The routes behind the
rule are `/api/ai/connections`, `/api/ai/connections/`, `/api/ai/routing` and
`/api/ai/usage`. The provider catalogue at `/api/ai/providers` stays public so a
Free learner can see what Plus would connect. The settings section shows the
plan by name when the gate refuses the first load. The MCP server at `/api/mcp`
answers `initialize`, `ping` and `tools/list` without a plan and refuses every
`tools/call` until `integrations` is granted; `docs/mcp-integrations.md` carries
the tool table. The service that runs on a learner's own connection, such as
Socratic Tutor, keeps working for a Free learner who connected before a plan
change.

A refusal is a server-side 403 and the pages name the plan rather than echoing
the wire message. `TestCourseLibraryNeedsTheCourseMapperCapability` pins that a
Free account cannot reach any of those routes and a paid one can.

`advanced_analytics`, `unlimited_practice` and `export` remain declared premium
seams from the pre-product entitlement vocabulary. They are not sold, have no
upgrade copy and no route currently enforces them. They are kept because
removing a capability constant can silently weaken an existing check; the
product does not claim them as available. A later product decision may implement
or delete them.

## Account states

| State | Free learning | Plus |
|---|---|---|
| Guest | allowed where currently supported | denied |
| Free account | allowed | denied |
| Active Plus | allowed | allowed until paid-through date |
| Trial | not sold | not sold, because Plus starts only after a verified payment |
| Canceled | allowed | allowed until paid-through date |
| Expired | allowed | denied |
| Payment failure | allowed | allowed only inside the explicit grace window |
| Suspended | existing security policy | denied |
| Approved contributor | allowed | allowed without a subscription |
| Revoked contributor | allowed | paid state only, otherwise denied |

Account deletion is refused while a subscription is `active`, `trialing` or
`past_due`; the learner must cancel first. Cancellation keeps access until the
paid-through date.

## User journeys

### Free learner

Signs up, learns, reviews and sees the existing progress. Opening Reasoning
Lab shows the three sampler exercises and a link to `/upgrade`. Opening Course
Mapper shows a Plus explanation that links to `/upgrade`. Nothing in the free
loop is blocked.

### Paid learner

A verified provider webhook writes the subscription and entitlement rows. The
learner opens `/upgrade` to see status, paid-through date and cancellation
state. Paddle production checkout is live with monthly USD 10 and annual
USD 84 prices; the adapter also supports sandbox. Checkout returns a hosted
Paddle URL and a redirect is not proof of payment. Cancellation schedules the
subscription to end at the next billing period, and the customer portal opens
Paddle's hosted page for card updates, invoices and receipts.

### Contributor

Signs in with GitHub. The callback links the immutable numeric GitHub account
id to the Mathua account. If the registry has an approved record for that id,
the entitlement resolver returns every premium capability. No payment method is
required. A username change updates display data only. A GitHub identity that
is already linked to another Mathua account is never transferred automatically.

## Data dependencies

- Reasoning Lab: exercise catalogue, signed ids, learner attempt rows.
- Readiness: course map, diagnostic, plan, mastery snapshots, review state.
- Course Mapper: uploaded document, extracted JSON, map, topics, diagnostic,
  plan and revisions.
- Billing: provider customer and subscription ids, status, periods, verified
  event rows, and provider-reported payment, refund and chargeback rows with
  fee and earnings minor units.
- Contributor: GitHub numeric id, current username, linked Mathua account,
  approval and revocation record, audit rows.

No Plus feature uses lesson prose or question text from the NC licensed
curriculum. See `docs/mathua-plus-provenance.md`.

## Known limitations

- Paddle production checkout is live with one active product at monthly
  USD 10 and annual USD 84. The adapter supports sandbox and production;
  `checkout_available` and `prices_approved` are computed from configuration
  and environment.
- Final Terms, Privacy and Refund legal wording awaits owner and counsel.
  Tax, merchant-of-record terms, Nigerian payout confirmation and the
  support/refund/chargeback runbook are pending written confirmation.
- Reconciliation is an operator command,
  `mathua admin reconcile-paddle-transactions [--apply]`, dry-run by default;
  there is no automatic scheduled reconciliation job. Provider-paid revenue in
  `billing_transactions` is distinct from allocated per-user costs.
- No automatic dunning exists beyond Paddle, and no proration or plan change
  flow is implemented.
- Readiness is a dashboard over Course Mapper data; it is not a standalone
  prediction product.
- Course Mapper extraction is deterministic and lexical. OCR is detected and
  reported rather than performed as a supported feature; production images do
  not bundle server-side OCR. The public upgrade page claims scanned textbooks
  up to 64 MB with automatic OCR; that copy is inconsistent with the implemented
  and packaged behavior and must be corrected or backed by an explicit feature
  decision. This specification does not claim OCR support.
- Content licensing and provenance clearance remains pending external counsel.
- Admin contributor operations have an API and audit trail but no polished
  admin screen in this change set.
- Final legal review, tax and merchant-of-record confirmation, Nigerian payout
  confirmation and product-owner resolution of the OCR copy remain external
  gates.

## Acceptance criteria

- All three Plus capabilities are denied to Free and allowed to contributors.
- No free learning route is wrapped in a premium capability.
- A client cannot grant itself a plan or contributor status.
- A duplicate or stale webhook cannot change state twice.
- Account deletion is refused while a subscription is active, trialing or
  past_due, and succeeds after cancellation.
- Contributor revocation removes the grant but not an independent paid
  subscription.
- Course Mapper documents remain owner-scoped and deletable.
- The complete Go and frontend regression suites pass.
