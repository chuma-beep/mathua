# Integrations Phase 1 gate

This page records whether the Phase 1 read-only Drive slice is complete. It is an
evidence sheet, not a certification. Each control is marked met, pending or
deferred, with the command that proves it and the limit that remains.

The verdict is split on purpose:

- **Controls: met on local evidence.** Every control Phase 1 introduced is
  implemented and covered by a test that runs without a provider account.
- **Live provider acceptance: pending.** No Google OAuth client, consent screen
  or real Drive account has been used, because that is deployment work this
  repository cannot perform for itself.

Pending is not the same as failed. A failed control blocks the dependent phase
until it is fixed. A pending deployment input blocks only the claim that the
control works against a live provider, and a live re-check is named below for
each one.

## Scope

Phase 1 covered the read-only Drive path: a learner connects one Google account
with `drive.file`, browses the files the grant covers and imports a selected
file into a private library. It also covered the storage boundary the Phase 0
gate required before document bytes exist.

It did not cover extraction, sync, change detection, any provider other than
Google Drive, the read-only agent, approved writes or a Classroom, OneDrive,
Word or Canvas connector. No AI call was added or enabled.

## Gate items

| # | Gate item | Status | Evidence |
|---|---|---|---|
| 1 | Access and refresh tokens are sealed at rest with no plaintext column | met | `internal/credentials` and `internal/storage/credentials_test.go`. |
| 2 | A missing or wrong key fails closed and returns no token | met | `TestCredentialVaultFailsClosedWithoutItsKey`. |
| 3 | Key rotation and recovery from a database restore are proven | met | `internal/storage/credentials_recovery_test.go`: restore, rotation after restore and the paired failure cases. |
| 4 | OAuth state replay, expiry, wrong provider and open redirect are denied | met | `internal/integrations/oauth` tests, `internal/integrations` return-path tests, server callback tests. |
| 5 | Token refresh renews inside the skew, serialises per binding and asks for a reconnect when it cannot | met | `internal/integrations/refresh_test.go`, including the concurrent-refresh case and `ErrReconnectRequired`. |
| 6 | The Drive adapter constrains what it can ask for and what it returns | met | `internal/integrations/drive_test.go`: query escaping, id and MIME validation, page clamp, download cap, 401/403/404 mapping. |
| 7 | Document bytes live behind a tenant-prefixed key and pass one isolation matrix on both adapters | met | `runIsolationMatrix` in `internal/blobs/matrix_test.go`, passed by `LocalStore` and `S3Store`. |
| 8 | Re-import cannot destroy an earlier record or a learner correction | met | `internal/documents` tests: identical bytes return the existing row, changed bytes create a second row with its own digest. |
| 9 | Every new route is owner-scoped and returns not found rather than another learner's row | met | Vault, audit, job, document and integration server tests, including a second learner on each path. |
| 10 | Every Phase 1 action that matters is audited | met for browse, import and delete | `integration.browse` (failure), `integration.import` (success and failure) and `document.delete` are recorded and asserted. A token refresh has no event; see deferred item 2. |
| 11 | Integrations stay dark without explicit configuration, and document storage is dark separately | met | `/api/config` reports `integrations_enabled` and `documents_enabled`; a missing manager, flag or blob store returns 404. |
| 12 | Logs and responses carry no token, code, state or document body | met | The server flow test captures the log for connect, browse, import and replay and asserts none of those values appear; response bodies are checked the same way. |
| 13 | The core suite passes with integrations and AI disabled | met | Full Go, Vitest, build and lint runs were made with both disabled. |
| 14 | The selected file is read through the stored grant, not through a URL the browser supplies | met | The import route takes an account and a file id, resolves the account from the learner's own connections and downloads through `Manager.DownloadDriveFile`. |
| 15 | A real Google client completes the flow and one live browse and import succeed | pending deployment | No client is registered and no live account has been used. |
| 16 | The S3 adapter is proven against a real compatible service | pending | It is proven against the protocol with an in-process fake, not a bucket. |
| 17 | Limits and the chosen design are written down | met | `docs/integrations.md` and the limitation list below. |

## Evidence commands

```
go test ./internal/credentials ./internal/integrations/... ./internal/blobs \
        ./internal/documents ./internal/audit ./internal/jobs ./internal/storage \
        ./internal/server -count=1
go test ./... -count=1
go vet ./...
```

With a disposable Postgres database, `TEST_POSTGRES_DSN` also runs the gated
parity tests for credentials, OAuth state, audit, jobs and documents. Without the
variable they skip, and this page does not claim that coverage.

Frontend:

```
cd web/next-app
npx tsc --noEmit
npx vitest run test/integrationsSettings.test.tsx
npm run build
npm run lint
```

Two runs on this branch are not green and are not caused by this work. The two
date-dependent cases in `web/next-app/test/leaderboardPeriods.test.tsx` derive
the current week from `new Date()`. One generator test fails intermittently under
parallel load and passes on rerun. Neither file is touched by the integrations
work, and neither should be reported as a pass.

Later fix, 2026-12-02: both are repaired. `monthsAvailable` now requires the
earliest anchor to predate the current week, so a Monday that falls in the
previous month no longer opens an empty Month tab, and the day-snap test
addresses its calendar cell by ISO date. `ra.deriv.cantor_function` now asks a
different question for each of its three sections, and the shipping contract
passes the seed its comment claims, so the comparison is deterministic. The
leaderboard and generator suites are green.

## What was built

- A read-only Drive v3 adapter with a structured query instead of a raw `q`
  string, escaped name matching, validated MIME types and folder ids, a page size
  clamp of 100 and a 25 MiB download cap.
- A manager that resolves the provider grant, renews the access token inline and
  never hands a token to a handler.
- An object-storage boundary with tenant-prefixed keys, a quarantine state, a
  promotion step to the library, a size and content-type guard and a SHA-256
  taken while the bytes are written.- A document service that records the source identity, digest, size and content
  type before promoting the bytes, so a record never points at a half-written
  object.
- Import and library routes, plus a settings surface that browses, selects and
  imports, and never renders a token or a sealed record.

## Live acceptance still owed

1. Register the Google OAuth client: `INTEGRATIONS_GOOGLE_CLIENT_ID`,
   `INTEGRATIONS_GOOGLE_CLIENT_SECRET` and `INTEGRATIONS_GOOGLE_REDIRECT_URL`
   pointing at `/api/integrations/google/callback`.
2. Complete the consent screen, requesting `drive.file` and no whole-drive scope,
   and finish any review Google requires for the scopes shown to a learner.
3. Connect one real account and confirm that the consent screen lists only the
   files the learner selects, and that browsing shows only those files.
4. Browse, select and import one file, then confirm the record carries the
   source digest, the extraction version is empty and the bytes are readable from
   the library key.
5. Reconnect the same account and confirm the refresh token survives, and that a
   revoked grant returns a reconnect request rather than a silent failure.
6. Run the S3 adapter against a real compatible service, then repeat the
   isolation matrix there.

Each of these is a check to perform, not a control to design. Until they are
done, the honest statement is that the Drive path is proven against a fake
provider and a fake bucket.

## Deferred items

1. **Runtime kill switch.** Integrations and documents are still controlled by
   process configuration. A restart drops every route to 404. A runtime switch
   with its own audit event is required before the Phase 3 read-only agent,
   because an agent that can reach a provider grant must be stoppable without a
   deploy.
2. **Refresh audit event.** A successful refresh writes no event. It should,
   because a refresh is the moment a stored grant is used without the learner
   present. This stays open on the Phase 0 audit item and should close before the
   agent reads anything.
3. **Extractor.** No text reaches lessons, concepts or the Course Mapper, and
   `ExtractionVersion` stays empty. This is the whole of Phase 2, not a Phase 1
   gap.
4. **Sync and change detection.** Closed at import time: a changed source
   becomes the next revision of the same file, linked to the row it replaces,
   and the library lists current rows only. See
   `TestReimportingAChangedFileCreatesARevision`. Provider polling is still not
   implemented, so a change is noticed only on the next import.
5. **Library page.** The library has routes and delete, and no page of its own.
6. **No cloud KMS.** The file keyring is a single-host secret boundary. The
   ciphertext format does not change if a deployment replaces it.

## Decision

The controls Phase 1 introduced are implemented, tested and fail closed. The
gate does not pass as a whole, because two acceptance checks depend on services
this repository cannot provision: a registered Google client and a real
S3-compatible bucket. They are recorded as pending with a named re-check, not as
met.

Phase 2 extraction may start. Extraction reads bytes that are already stored in
the library behind the tested blob boundary, and its test corpus is local. It
does not depend on a live Google grant, and deferring it would stall the one part
of the pipeline that can be built and proven without provider credentials.

Two conditions carry into Phase 2. Extraction must record a citation and an
extraction version for every page it reads, and re-extraction must never
overwrite a learner correction or a confirmed Course Map edge. Both are
integrity controls rather than features. They belong in the first extraction
slice, not at the end.

The live acceptance list above stays open after Phase 2 begins. It closes when a
real account completes one browse and one import against a registered client, and
when the isolation matrix passes against a real compatible bucket. Until then,
this page says pending and no release note may say otherwise.

## Phase 2 status at the time of writing

The first extraction slice is built and green, so the two conditions above are
now evidence rather than intent.

Every recorded page carries its PDF page number (or zero when the format does not
paginate), a 1-based ordinal, the heading that introduced it and a SHA-256 digest
of its text. The algorithm version `mathua-extract/1` is stored beside the run.

Versions are insert-only. `integration_extractions` and
`integration_extraction_pages` have no update path, a repeated run with the same
bytes and algorithm returns the existing version, and a later run adds the next
version while an earlier one stays readable. `TestANewAlgorithmAddsAVersionAndKeepsTheOldOne`
in `internal/extractions` and `TestExtractionStoreIsAppendOnlyPerVersion` in
`internal/storage` hold that behaviour, and the storage case also runs against
Postgres when `TEST_POSTGRES_DSN` is set.

Extraction can now run as a durable job as well. `POST
/api/documents/{id}/extraction-job` queues `document.extract`, the handler runs
the same service the route uses, and `GET /api/documents/{id}/extraction-job`
reports the run. The job row supplies the owner and the payload carries only the
document id, so a worker cannot be pointed at another learner's file. The inline
route stays, so the deterministic path does not depend on a worker being up.
`TestExtractionJobIsQueuedAndTheWorkerCompletesIt` in `internal/server` covers
queueing, idempotent repetition, the status route, tenant scoping and the
completed version.

One part of Phase 2 is deliberately not done: nothing maps a page to a lesson,
concept or Course Map edge yet. That is Phase 4 work and must keep the citation
and the version.

## Phase 3 status at the time of writing

The read-only agent exists as a backend and a page, and it is closed to writes by
construction rather than by instruction.

`internal/agent` holds a tool gateway with exactly two tools, `documents.list`
and `documents.pages`. The registry refuses any name it does not hold, any call
without a learner id and any argument map above eight keys, so a model cannot
reach a tool that was not registered. `internal/agent/library.go` adapts the
document and extraction services to that gateway and checks ownership before it
looks up an extraction, which keeps "not yours" distinct from "not read yet"
without revealing which one applies.

`internal/agent/run.go` runs a bounded loop: at most three tool rounds, one
selection per round and a repeated call ending the round. A refused call is
recorded as a note instead of counting as evidence. When no tool succeeded the
runner answers from a fixed sentence and does not ask the model a second time, so
a question with no evidence cannot become an invented answer. Citations are
merged from the tool results by the server; the model's own text never supplies
one.

`POST /api/agent/ask` refuses to start when the model chain is disabled, when the
document or extraction service is missing, or when the runtime pause is engaged,
and it fails closed when the pause cannot be read. It reserves one AI request
from the existing quota before calling the model and records `agent.ask` with an
outcome and counts. The question and the extracts are not stored.
`TestAgentAskIsDarkWithoutAChain`, `TestAgentAskRequiresAuthAndAQuestion`,
`TestAgentAskAnswersWithoutEvidenceAndAuditsIt` and
`TestAgentAskRefusesWhilePaused` in `internal/server` cover the refusals, the
deterministic no-evidence answer, the audit event and the paused path.

`/agent` is the learner surface. It hides its form when `agent_enabled` is false,
names each passage with the document, the page or section and the extraction
version, and states that the assistant cannot change a plan, a course map, a
concept or a prerequisite.

What Phase 3 does not do: it does not read mastery, the plan, the knowledge graph
or the Course Mapper. Those need a separate reviewed surface, not a new tool
added to this registry. It also does not stream, retry a model failure beyond the
existing chain policy, or cache an answer.

## Phase 4 status at the time of writing

Phase 4 reuses the Phase 2 extraction instead of parsing a second time.
`coursemapper.FromExtraction` turns the pages of a recorded version into the
shape the deterministic mapper already consumes, and
`POST /api/course-mapper/import` builds the map from that.

Both Phase 2 integrity conditions have evidence here:

1. **Every extracted page carries a citation and a version.** Each topic's
   `source_location` is `p.<n> · <heading> · v<k>` or `section <n> · v<k>`, and
   `TestFromExtractionCitesEveryPageWithItsVersion` asserts the exact strings.
2. **Re-extraction and re-import never overwrite a learner correction or a
   confirmed Course Map edge.** The import refuses with `409` and the existing
   map id when a map is already attached to the document, before it writes a
   row. `TestCourseMapImportUsesTheRecordedExtraction` renames and confirms a
   topic. It then imports again and asserts the stored topic is still the learner's.

The learner reaches the import from `/documents`: a row whose text has been read
offers **Map as a course**, and a refusal says the existing map was left
unchanged rather than reporting an error.

Deliberate limits at this point: a topic is derived from a heading or the first
line of a page, so a syllabus without headings produces coarse topics that a
learner will need to rename; the map still uses the Phase 2 text rather than any
page image; and the import is one document at a time with no batch action.

## Phase 5 status at the time of writing

Approved writes exist as a separate spine rather than as a new ability of the
assistant. A model may file a proposal; only a learner decision applies one.

Against the threat-model Phase 5 gate:

1. **No write occurs without an approval record.** `internal/approvals`
   exposes one applying method, `Approve`. The course executor is registered
   only there, and `TestApprovalsListAndApproveApplyOneTopic` proves the row
   changes on approval and not on proposal.
2. **A repeated approval does not duplicate the write.** The second request
   answers `409`, and the executor runs once.
   `TestApprovalStoreApprovesOnceAndScopesToTheOwner` asserts the executor
   count stays at one.
3. **A rejected approval changes nothing.**
   `TestApprovalStoreRejectsWithoutApplying` fails the test if the executor is
   called at all, and `TestApprovalRejectAppliesNothing` checks the stored
   topic is untouched.
4. **A write is attributable and reversible.** Every proposal records
   `proposed_by` as `learner` or `agent`, and the decision writes an
   `approval.approve` or `approval.reject` event with the kind and no content.
   A topic state change is reversible by proposing the opposite change; no
   destructive kind exists yet.

The single-topic guarantee is enforced below the service.
`SetCourseTopicState` updates one row with the owner predicate in the same
statement, and `TestSetCourseTopicStateTouchesOneOwnerScopedRow` proves the
sibling topic is unchanged and a foreign learner's write is refused. A full
`UpdateCourseMap` would have rewritten every topic and cleared `confirmed_at`.

The assistant gains one proposal tool, `course.propose_topic_change`. It is
registered only when the approval service and a course map store both exist, it
records `proposed_by = "agent"`, and it cannot reach an executor.
`TestProposalToolRecordsAPendingChangeOnly` and
`TestAgentCanProposeButNotApply` assert the topic is still `suggested` after a
proposal and becomes `confirmed` only after approval.

Decision routes refuse with `503` while the runtime pause is engaged, expire at
24 hours, cap at 20 pending proposals per learner and answer `404` for another
learner's proposal.

Deliberate limits: only `course_topic.confirm` and `course_topic.reject` exist;
a proposal names one topic, so a multi-topic change is several decisions; there
is no notification when a proposal arrives or expires; and a failed executor
leaves the proposal pending rather than marking it dead, so the learner sees the
error and can retry.

## Phase 6 status at the time of writing

One second provider exists: Microsoft OneDrive through Microsoft Graph. It
implements the same `DriveAPI` boundary as Google, so browse, import and Course
Map import are unchanged.

Evidence by control:

- Scope: the registration asks for delegated `Files.Read`, `User.Read`, `openid`,
  `email`, `profile` and `offline_access`. `TestOneDriveProviderConfigIsNarrow`
  fails if a whole-tenant scope such as `Files.Read.All` appears.
- Identity: `TestOneDriveFetchesAccount` reads `/me` and requires an id.
- Browse: `TestOneDriveListsChildrenWithSafeIDs` checks the request, maps a
  folder and a file and asserts the item id is not the raw Graph id.
  `TestOneDriveSearchEscapesTheTerm` checks quote doubling and the page-size
  clamp. `TestOneDriveFiltersMimeAndFolderLookup` covers a folder and a mime
  filter.
- Paging: a next link is accepted only when it is
  `https://graph.microsoft.com/v1.0/me/drive`. `TestOneDriveRejectsUnsafeTokensAndIDs`
  proves a foreign host and a foreign Graph path answer `ErrDriveQuery`.
- Download: `TestOneDriveDownloadDecodesTheID` proves the encoded id is decoded
  inside the adapter and the 25 MiB cap still applies.
- Error mapping: `TestOneDriveMapsStatuses` maps 404, 401, 403 and 400.

A third provider followed: Google Classroom as a read-only class surface. It is
not a `DriveAPI` adopter, because Classroom materials point at Drive files and
downloading them would need a Drive scope the provider deliberately does not
request. `ClassroomProvider` adds `CourseProvider` and the catalog reports
`kind: "courses"`.

- Scope: `TestClassroomProviderConfigIsNarrow` requires
  `classroom.courses.readonly` and `classroom.coursework.me.readonly` and fails on
  a course, roster or Drive write scope.
- Identity: `TestClassroomFetchesAccount` reuses the fixed userinfo URL.
- Courses: `TestClassroomListsActiveCourses` checks the path, the `ACTIVE`
  filter, the page size, the bearer header and that an unusable course id is
  dropped rather than shown.
- Coursework: `TestClassroomListsPublishedCoursework` checks the published
  filter, the date-only due date and the description bound.
- Refusals: `TestClassroomRejectsUnsafeTokensAndIDs` proves an empty token, an
  injection-shaped page token and a traversal course id never reach a request.
  `TestClassroomMapsStatusCodes` maps 404, 401, 403 and 400.
- Route: `TestClassroomBrowseListsClassesAndWorkWithoutTokens` covers the 409
  before connect, the class and work pages, the store token inside the adapter,
  the absence of a token or code in either response and the cross-learner 409.
  `TestClassroomBrowseRefusals` covers a missing class, a wrong method and a
  forbidden grant with a `reconnect` message and one `integration.browse` audit
  event. `TestClassroomRejectsAProviderWithoutCourses` proves a file provider
  answers 404 instead of an empty list.

Deliberate limits: no live Microsoft or Google Classroom registration or consent
evidence yet, so the tenant-facing flow is unproven; no Word or Canvas provider;
Classroom lists titles only and cannot download an attachment; there is no change
notification or sync, so a learner re-imports to pick up an edited file; and both
the Graph adapter and the Classroom adapter are proven against `httptest`
servers, not against the live services.

The integration surfaces also gained their first browser coverage:
`web/next-app/e2e/integrationSurfaces.spec.ts` runs nine Playwright cases over
the off switch, a library read, a refused second course map, an assistant answer
with its server-chosen citation, an approval decision, an assistant that cannot
reach a write route, and the unconfigured connection screen.

## Limits closed after Phase 6 started

Four limits that needed no deployment decision were closed rather than deferred:

- **Batch import.** `POST /api/integrations/{provider}/import-batch` copies up to
  ten selected files in one request and answers `imported` and `failed` lists.
  `TestIntegrationImportBatchKeepsPartialSuccess` proves one refused type does
  not discard the files that already landed, a duplicate id imports once, an
  invalid id fails alone and an oversized batch is refused before any download.
  Both routes share `importSelectedFile`, so the digest, quarantine and
  idempotency rules cannot drift between them.
- **A second write kind.** `course_topic.rename` joins confirm and reject.
  `SetCourseTopicName` updates one owner-scoped row and nothing else, and
  `TestApprovalRenameChangesOnlyTheName` proves an approved rename leaves the
  status, the concept match and the confirmation flag untouched, that a sibling
  topic is never renamed, and that a no-op or empty rename is refused before a
  proposal exists. The assistant's proposal tool gained `action: rename` with a
  required `name`, and `TestProposalToolRenamesWithoutChangingStatus` proves a
  name on a confirm is rejected rather than silently ignored.
- **Browser coverage.** `e2e/integrationSurfaces.spec.ts` covers the surfaces
  that had no spec: the library, a read, a refused second course map, an
  assistant answer and its citation, an approval decision, an assistant that
  cannot reach a write route and a Classroom class list with no import action.
- **A bulk write kind.** `course_topic.bulk` covers a run of up to eight topics
  on one map in a single decision. `SetCourseTopicsState` applies the set in one
  transaction, so a missing or foreign topic rolls every row back:
  `TestSetCourseTopicsStateIsAtomic` proves both the apply and the rollback on
  SQLite with a gated Postgres parity case, and
  `TestBulkApprovalIsAllOrNothing` proves a failed set leaves the topic unchanged
  and the proposal pending. `TestBulkProposalAppliesEveryTopicOrNone` proves one
  approved proposal confirms two topics and that nothing moves before approval.
  The assistant reaches it through `confirm_many` and `reject_many`, which take
  `topic_ids`, and `TestProposalToolRejectsAnUnusableRun` proves an empty,
  duplicated or over-long run never reaches the proposer.
- **The user-only list.** `docs/integrations-reminders.md` collects the work no
  code can do: provider registrations, the key directory, the KMS decision, live
  acceptance runs, a real bucket and the decisions that block notifications.

## Phase 6 completion: Word and Canvas

Two provider items finished the phase.

**Word is not a provider, and the code now says so.** A `.docx` file arrives
through Drive or OneDrive, imports like any other document and extracts into
citable heading sections: `TestIntegrationImportsAWordDocumentAndReadsItsSections`
downloads a generated DOCX from the fake drive, imports it, extracts it and
asserts two heading sections with no token in the body. A legacy `.doc` file is a
binary container no extractor here reads, so `documents.Service.Import` returns
`ErrLegacyWord`, the single and batch routes answer 415 with an actionable
sentence and record the reason `legacy_word`:
`TestImportNamesLegacyWordInsteadOfAGenericRejection` proves the sentinel for both
`.doc` and `.DOC` with no record written, and
`TestIntegrationImportNamesLegacyWordDocuments` proves the route message and an
unchanged library.

**Canvas is the fourth provider and the second course surface.** The course types
were made provider-neutral first (`Course`, `Coursework`, `CourseAPI` in
`internal/integrations/courses.go`, with the Classroom names kept as aliases and
`CourseProvider` renamed to `Courses()`), so the routes, the settings panel and
the audit reasons serve both providers without a second vocabulary.
`internal/integrations/canvas.go` derives its OAuth2 and API paths from the
institution host, obtains identity from `/api/v1/users/self`, validates numeric
ids, reads the `rel="next"` page number from Canvas's `Link` header instead of
following the URL, strips markup from a description and keeps only `http` or
`https` links. `TestCanvas*` (nine adapter cases) covers endpoints, narrow
configuration, identity, paging, numeric ids, markup stripping and the four
status mappings. On the server, `TestCanvasCoursesUseTheSharedCourseRoutes`
connects a Canvas provider, lists classes and assignments through the same
`/courses` and `/coursework` routes Classroom uses and asserts no access token,
refresh token or code reaches the response.

Still open, and deliberately so: page-image evidence on a course map, a
notification channel, sync and change detection and the live provider evidence
the reminder file names.
