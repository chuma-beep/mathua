# Integrations

This page describes the external-account foundation that Mathua uses for Google
Drive, Microsoft OneDrive, Google Classroom and Canvas LMS. Word documents arrive
through the file providers rather than a separate service. It
is an engineering reference, not a claim that every provider is available.

For Mathua's read-only Model Context Protocol server (`/api/mcp`, OAuth 2.1 with
PKCE, RFC 8707 resource indicators, RFC 7009 revocation, scoped personal access
tokens and the global external AI client compatibility matrix) and the 30-provider
AI ecosystem (`/api/ai/*`), see [`docs/mcp-integrations.md`](mcp-integrations.md).

## Status

The Phase 0 security spine, three provider catalog entries, read-only browse and
the import path exist:

- A versioned credential vault with AES-256-GCM envelope encryption.
- A file-backed production key provider.
- OAuth 2.0 authorization-code flow with PKCE S256 and one-time state.
- An integration manager that never returns a token to a browser.
- A Google Drive provider that requests `drive.file` and the OpenID identity
  scopes. It does not request whole-drive access.
- A Microsoft OneDrive provider that requests `Files.Read` through Microsoft
  Graph. It does not request `Files.Read.All`.
- A Google Classroom provider that requests `classroom.courses.readonly` and
  `classroom.coursework.me.readonly` and lists classes and titles. It downloads
  no attachment and reads no grade.
- Authenticated start, list, browse, import and disconnect routes plus a public
  callback.
- An append-only audit trail, a durable job queue and a worker.
- A document library with versioned, page-citable extraction, a read-only
  assistant and an approval gate for writes.

The surface is dark by default. A deployment must set
`MATHUA_INTEGRATIONS_ENABLED=1` and provide a valid Google, Microsoft or
Classroom OAuth registration before the routes answer. The settings page explains when
connections are off.

Access-token renewal is implemented in the manager and is exercised by tests.
Browse is implemented: a learner can search the files the grant covers, page
through results and select one. An import copies the selected file into the
library. A changed provider file becomes a new revision when it is imported
again; polling a provider for changes is not implemented.

An import copies one selected file into the learner's document library. The
bytes go to the blob store rather than to a database column. The record keeps the
SHA-256 digest and a separate extraction version, so a later re-extraction cannot
silently erase a correction.

## Configuration

| Variable | Required | Meaning |
|---|---|---|
| `MATHUA_INTEGRATIONS_ENABLED` | to expose the feature | `1`, `true`, `yes` or `on` makes the routes live. |
| `MATHUA_CREDENTIAL_KEY_DIR` | when enabled | Directory holding `v<version>.key` files. The directory must not be group or world writable. |
| `MATHUA_CREDENTIAL_KEY_VERSION` | when enabled | Positive integer naming the active key file. Old files must remain while records use their version. |
| `INTEGRATIONS_GOOGLE_CLIENT_ID` | for Google | OAuth client id for the integrations flow. This is separate from the login client. |
| `INTEGRATIONS_GOOGLE_CLIENT_SECRET` | for Google | OAuth client secret. It never reaches a browser, a model or a log. |
| `INTEGRATIONS_GOOGLE_REDIRECT_URL` | for Google | Exact callback URL registered in Google Cloud. |
| `INTEGRATIONS_ONEDRIVE_CLIENT_ID` | for OneDrive | Microsoft Entra application (client) id. Separate from any login client. |
| `INTEGRATIONS_ONEDRIVE_CLIENT_SECRET` | for OneDrive | Client secret. It never reaches a browser, a model or a log. |
| `INTEGRATIONS_ONEDRIVE_REDIRECT_URL` | for OneDrive | Exact callback URL registered in Entra, ending `/api/integrations/onedrive/callback`. |
| `INTEGRATIONS_CLASSROOM_CLIENT_ID` | for Classroom | Google OAuth client id for the class list. May reuse the Drive client or use its own. |
| `INTEGRATIONS_CLASSROOM_CLIENT_SECRET` | for Classroom | Client secret. It never reaches a browser, a model or a log. |
| `INTEGRATIONS_CLASSROOM_REDIRECT_URL` | for Classroom | Exact callback URL registered in Google Cloud, ending `/api/integrations/classroom/callback`. |
| `INTEGRATIONS_CANVAS_BASE_URL` | for Canvas | Institution host only, for example `https://school.instructure.com`. A path, query or fragment is a startup error. |
| `INTEGRATIONS_CANVAS_CLIENT_ID` | for Canvas | Canvas developer key id. |
| `INTEGRATIONS_CANVAS_CLIENT_SECRET` | for Canvas | Canvas developer key secret. |
| `INTEGRATIONS_CANVAS_REDIRECT_URL` | for Canvas | Exact callback URL registered in Canvas, ending `/api/integrations/canvas/callback`. |
| `FRONTEND_URL` | recommended | Optional public origin used when the callback redirects back. Without it the redirect stays relative. |
| `MATHUA_BLOB_DIR` | for a local library | Directory holding imported documents. Development and single-host use. Must not be group or world writable. |
| `MATHUA_BLOB_MAX_MB` | optional | Per-document limit in MiB, 1 to 512. Default is the service's own 64 MiB guard. |
| `MATHUA_INTEGRATIONS_KILL_SWITCH_FILE` | recommended | Path whose existence pauses provider access while the process keeps running. Removing the file resumes it. A stat failure counts as paused. |
| `MATHUA_JOBS_DISABLED` | optional | `1` keeps the process from starting the background worker. The inline extraction route still works and background work is reported as unavailable. |
| `MATHUA_BLOB_S3_ENDPOINT` | for S3 | S3-compatible endpoint, for example a MinIO or R2 URL. |
| `MATHUA_BLOB_S3_BUCKET` | for S3 | Bucket holding imported documents. |
| `MATHUA_BLOB_S3_REGION` | for S3 | Signing region. |
| `MATHUA_BLOB_S3_ACCESS_KEY` | for S3 | Access key. It is read at startup and never returned to a browser. |
| `MATHUA_BLOB_S3_SECRET_KEY` | for S3 | Secret key. |
| `MATHUA_BLOB_S3_PREFIX` | optional | Key prefix inside the bucket. Segments may contain letters, digits, dot, underscore and hyphen. |
| `MATHUA_BLOB_S3_PATH_STYLE` | optional | `1` or `true` selects path-style URLs, which MinIO usually needs. |

The document library is dark unless `MATHUA_BLOB_DIR` or the S3 values are set.
Setting both is a startup error, as is a partial S3 configuration: an import
written to the wrong store is not recoverable by changing configuration later.

The three Google values must be set together. A partial set is a startup error.
A key directory that cannot be read, an unsafe permission, a missing current
version or a key that is not 32 bytes is also a startup error. The server does
not fall back to an in-memory key.

Create a key without putting it in shell history:

```
umask 077
mkdir -p /var/lib/mathua/credentials
head -c 32 /dev/urandom > /var/lib/mathua/credentials/v1.key
chmod 600 /var/lib/mathua/credentials/v1.key
```

To rotate, create `v2.key`, start a new process with
`MATHUA_CREDENTIAL_KEY_VERSION=2`, and keep `v1.key` until every record has been
re-encrypted or deleted. The vault can re-seal one record under the current key.
A backup of the database alone cannot recover a token after the key file is
lost. Back up the key directory separately, restrict it and test restoration.

The file provider is a secret-manager boundary for a single host. It is not a
KMS client. A managed deployment should mount the directory from its secret
manager or replace the provider with a KMS wrapper that returns unwrapped data
keys. The vault and its ciphertext format do not change.

## OAuth flow

1. The signed-in learner presses **Connect** on `/settings/integrations`.
2. `POST /api/integrations/{provider}/start` creates a 32-byte state, stores only
   its SHA-256 hash with the learner, provider, verifier and local return path,
   and returns the provider authorization URL.
3. The browser visits the provider. Google receives the exact redirect URL, the
   `drive.file` scope, `access_type=offline` and `prompt=consent`.
4. The provider redirects to
   `GET /api/integrations/{provider}/callback`.
5. The server consumes the state in one transaction, exchanges the code with
   PKCE, fetches the provider account identity and seals the access and refresh
   tokens in the credential vault.
6. The callback redirects to the stored local return path with
   `connected={provider}` or `error=connection_failed`. No token, code or state
   is placed in the URL.

State lives for ten minutes. A second callback with the same state fails. The
state is consumed even when the token exchange fails, so a replay cannot retry
it. The return path must be a local absolute path; a scheme, host, `//` prefix,
backslash or control character is rejected.

## Token refresh

`Manager.AccessToken` is the only way a caller obtains a usable access token. It
takes the learner, provider and external account, reads the sealed record and
returns the stored token when the expiry is unknown or more than two minutes
away. Inside that two-minute skew it renews through the provider's
`grant_type=refresh_token` endpoint and re-seals the result.

- Renewal is serialised per binding. Two goroutines asking for the same account
  produce one token-endpoint call, because a provider that rotates refresh tokens
  would invalidate the loser's copy.
- A response without a new refresh token keeps the stored one, and a response
  without scopes keeps the stored scopes.
- A stored grant with no refresh token returns `ErrReconnectRequired`. The learner
  must connect again; the server does not invent a token.
- The new access token exists in memory for the caller. It is never written to a
  response, a log or an audit event.

There is no refresh worker. Browsing renews on demand, which is enough for a
read path that is already making a request; a background refresh job can follow
the same call when a sync path needs one.

## Browsing Drive

`internal/integrations/drive.go` is the read-only Drive v3 adapter. It returns
file metadata and, when asked, one file's bytes with a 25 MiB cap. It never
lists a drive the grant does not cover: with `drive.file`, Google returns only
files the learner selected or created through Mathua, and a file outside that
set answers 404.

- `DriveQuery` is structured, not a raw Drive `q` string. The adapter escapes a
  name, validates up to 20 mime types and a folder id, always adds
  `trashed = false`, and clamps the page size to 100.
- A file id must be 1 to 200 characters of letters, digits, `-` and `_`. A
  download id that fails that check is refused before any request is built.
- `401` and `403` map to `ErrDriveForbidden`, `404` to `ErrDriveNotFound`, and
  an oversized download to `ErrDriveTooLarge`.
- `Manager.ListDriveFiles` and `Manager.DownloadDriveFile` resolve the provider,
  obtain the access token through `AccessToken` so an expired grant renews
  inline, and then call the adapter. A provider without a Drive surface answers
  `ErrProviderNotFound`.

`GET /api/integrations/{provider}/files` exposes the browse page. It requires a
learner, picks the connection by the `account` query when several exist and
returns `{files, next_page_token}`. The response has no token, no content and no
learner id. A revoked grant answers 409 with "reconnect the account to continue"
and records a failed `integration.browse` audit event with a short reason. The
settings page lists names, types and dates and lets a learner import one
selected file. Browsing never stores anything by itself.

## Microsoft OneDrive

`internal/integrations/onedrive.go` is the Microsoft Graph adapter behind the
same `DriveAPI` boundary, so browse, import and Course Map import work without a
provider-specific route.

- The registration uses the delegated `Files.Read` scope, not `Files.Read.All`.
  Mathua lists what the signed-in learner can already see and nothing else.
- The OAuth flow uses PKCE, `client_secret_post` and `offline_access`, so a
  reconnect keeps a refresh token.
- A Graph item id may contain characters a URL path and the other providers
  reject. The adapter encodes it with base64url at the boundary, so the browser
  only ever sees `[A-Za-z0-9_-]`, and decodes it inside `Download`.
- A name search calls Graph search and doubles a quote in the term. A folder
  listing calls `children` for that folder or for the drive root.
- A page follows the `@odata.nextLink` Graph returns only after checking that it
  is `https://graph.microsoft.com/v1.0/me/drive`, so a page token cannot become
  an arbitrary fetch.
- `401` and `403` map to `ErrDriveForbidden`, `404` to `ErrDriveNotFound`, `400`
  to `ErrDriveQuery`. The download cap is the same 25 MiB.
- Mime filters are applied after the Graph response, because Graph has no
  equivalent of a Drive mime clause.

## Google Classroom

`internal/integrations/classroom.go` is a read-only class surface, not a file
surface. It implements `Provider` and `CourseProvider`, so the catalog reports
`kind: "courses"` and the settings page offers **Browse classes** instead of
**Browse files**.

- The registration asks for `classroom.courses.readonly` and
  `classroom.coursework.me.readonly` only. It cannot create or archive a class,
  read a roster, read another learner's work or read or write a grade.
- `GET /api/integrations/classroom/courses` lists active classes.
  `GET /api/integrations/classroom/coursework?course=<id>` lists published titles
  in one class, with the work type and a date-only due date.
- Course and coursework ids are validated against `[A-Za-z0-9_-]{1,200}` and a
  paging token against a bounded character set, before either reaches a URL.
- `401` and `403` map to `ErrClassroomForbidden`, `404` to `ErrClassroomNotFound`
  and `400` to `ErrClassroomQuery`. A provider without a course surface answers
  404 rather than pretending the list is empty.
- A browse failure records `integration.browse` with a reason. A successful
  browse records nothing, matching the Drive path.

There is deliberately no download and no import. Classroom materials point at
Drive files, and reading those bytes would need a Drive scope this provider does
not request. Listing a title is the whole capability.

## Canvas LMS

`internal/integrations/canvas.go` is the second course provider. Canvas is not a
single hosted service, so the institution host is configuration and only the
paths below it are fixed: `/login/oauth2/auth`, `/login/oauth2/token` and
`/api/v1`.

- The token is obtained with the authorization-code flow and `client_secret_post`.
  Canvas OAuth2 has no scope list, so the request carries none; the developer key
  installed by the institution decides what the token may read.
- Identity comes from `/api/v1/users/self`, because Canvas has no OpenID userinfo
  endpoint. The external account id is the Canvas numeric user id.
- `GET /api/integrations/canvas/courses` lists active student enrolments through
  `/api/v1/courses`. `GET /api/integrations/canvas/coursework?course=<id>` lists
  `/api/v1/courses/{id}/assignments`.
- Coursework ids and course ids must be Canvas numeric ids. A value that is not
  all digits, or is zero, never reaches a URL path.
- Canvas paginates with a `Link` header, so the adapter reads the `rel="next"`
  page number from it and returns that number as the page token; the absolute URL
  in the header is never followed.
- An assignment description is stripped of markup and then truncated before it is
  returned, and a link is kept only when it is `http` or `https`.
- `401` and `403` map to the shared course-forbidden error, `404` to
  not-found and `400` to query. The server mapping is the same one Classroom
  uses, so the route, the settings panel and the audit reason need no second
  vocabulary.

The course types are provider-neutral (`Course`, `Coursework`, `CourseAPI` in
`internal/integrations/courses.go`), and the Classroom names are aliases of them.
A third course provider implements `Courses() CourseAPI` and needs no server
change.

## Importing

`POST /api/integrations/{provider}/import` copies one file the learner selected.
The server resolves the connected account, downloads through
`Manager.DownloadDriveFile` with a token that is renewed on demand, and hands the
stream to `documents.Service.Import`.

The import is one-way and idempotent:

1. The body is written to the blob store in the `quarantine` state under
   `<student>/quarantine/<id>` while SHA-256 is computed and the size limit is
   enforced. A rejected upload publishes nothing.

A `.docx` file imports like any other document and extracts into citable heading
sections. A legacy Word 97-2003 `.doc` file is a binary container no extractor
here reads, so it is refused with status 415 and the sentence "Word 97-2003
files are not supported; save the file as .docx and import it again". The refusal
is recorded as `legacy_word`, and the batch route reports it per file without
failing its siblings.
2. A record is inserted with the source identity, digest, content type, size and
   an empty extraction version. The unique key is the student, provider,
   external id and digest.
3. The object moves to `<student>/library/<id>` and the record's state becomes
   `library`.

A second import of the same source and bytes returns the existing record and
stores nothing. Changed bytes for the same source become the next revision: a
new row carries `revision` 2 and `previous_id` naming the row it replaces, and
the old row gains `superseded_by`. The library lists current rows only, so one
provider file is one row, while the earlier revision stays readable by id for
the map that cites it. A revision never overwrites an extraction version or a
learner correction, because both are attached to the row that produced them.

Detection happens at import time. Mathua does not poll a provider for changes,
so a learner who never re-imports keeps the revision they have. Deleting a file
removes every revision of that source and every stored set of bytes, because a
deleted file whose earlier revision survived would be hidden evidence rather
than a deletion. `ExtractionVersion` records which extractor produced the
current text; it stays empty until an extractor runs.

`POST /api/integrations/{provider}/import-batch` copies up to ten selected files
in one request. Each file goes through the same download, quarantine, digest and
idempotency path and records its own `integration.import` audit event, so a
batch is a convenience over the same guarantees rather than a second importer.
The response reports two lists, `imported` documents and `failed` entries with a
per-file message, so one refused type does not discard the files that already
landed. The same file id twice in one request is one import.

The accepted types are PDF, DOCX, plain text and Markdown, chosen from the fileextension. Anything else is refused rather than stored and rejected later.

The learner's library is `GET /api/documents`, and deleting a document removes
the record and both blob states. Neither response contains a token, a blob key or
the bytes.

## Extraction

`POST /api/documents/{id}/extract` reads one library document and records a
version. `internal/extract` turns the bytes into citable text. A PDF yields one page per
PDF page; DOCX and Markdown yield one section per heading; plain text yields one
section. Every page carries its number, an ordinal, the heading that introduced it
and a SHA-256 digest of its text. The algorithm version is `mathua-extract/1` and
is stored beside the result.

`GET /api/documents/{id}/extraction` returns the newest version, and
`?version=N` returns one recorded version. Both are owner-scoped: another
learner's document id answers 404.

Extraction is versioned and insert-only:

- A run inserts a new row in `integration_extractions` and its pages in
  `integration_extraction_pages`. Nothing updates an earlier version.
- The document record's `extraction_version` names the newest version (`v1`,
  `v2`). It is a pointer, not the history.
- Repeating a run with the same bytes and the same algorithm returns the existing
  version and writes nothing, so a retry cannot fill the history with identical
  rows.
- A changed algorithm or changed text adds the next version. Version 1 stays
  readable, which is what lets a learner correction or a confirmed Course Map
  edge keep pointing at the text it was made against.

Extraction has two shapes. `POST /api/documents/{id}/extract` runs inside the
request and answers with the recorded version, which keeps the deterministic path
independent of any worker. `POST /api/documents/{id}/extraction-job` queues the
same run instead and answers 202 with a job id; `GET
/api/documents/{id}/extraction-job` reports the newest run for that document as
`queued`, `running`, `succeeded` or `dead`. A queued run is keyed by the document
and its current version, so a repeated tap collapses onto one job while a later
rerun after a version exists gets its own.

A PDF with no selectable text fails with a message that names OCR, rather than
returning an empty result. Encrypted files, unsupported types, files above the
size ceiling and documents above the page limit are refused before anything is
recorded. The extractor reads bytes only: it does not run macros, follow links or
call an external converter.

## The library page

`/documents` is the learner's own view of what was imported, and it is reached
from the sidebar so a file does not have to be found again through the Drive
browser. It shows one row per document: name, an ordinary type label, size, the
provider and external id, the extraction version when one exists and the date
the record last changed.

Each row offers two actions. **Read the text** extracts when the document has no
version yet, and **Show the text** reads the stored version instead of running
the extractor again, so opening the library cannot silently produce a second
version. Where a worker is running, **Read in the background** queues the run
instead and reports the version when it lands.

The result opens as a reader: `Version n · N pages · algorithm`, then one page at
a time with its heading or page number, its position in the run, the full text
and Previous and Next buttons. The text is the recorded extraction, not a preview,
and the page stays inside a scrollable region so a long page does not push the
rest of the library off the screen. **Delete** asks for confirmation and then
removes the record and both blob states.

The page is dark when the deployment has no document storage, and it says so
rather than showing an empty library that looks like lost work. It never shows a
token, a blob key or another learner's row.

## The assistant

`/agent` answers questions about the learner's own imported and extracted
documents. It is the Phase 3 read-only agent, and it is the narrowest form of
one: the model chooses which of two read-only tools to call, the server runs
them under the caller's learner id, and the model writes prose from what came
back.

The tools are `documents.list` and `documents.pages`. There is no third tool, so
no answer can import a file, delete a document, change a plan, create a concept
or write a prerequisite. The gateway refuses any name it does not list, any call
without a learner id, and any argument map above eight keys. `documents.pages`
reads at most eight pages and four thousand characters per page per call, so a
single question cannot walk a whole library.

A question runs at most three tool rounds. An empty selection, an unparseable
selection or a repeated call ends the loop. If no tool succeeded, the server
answers from a fixed sentence rather than asking the model again, so a question
with no evidence cannot become an invented one.

Citations are collected by the server from the pages the tools actually read,
never taken from the model's text. Each one carries the document id and name,
the extraction version, the PDF page or the section ordinal, the heading and the
page digest. The model is instructed not to invent page numbers or file names,
but the citation list does not depend on that instruction being obeyed.

The route refuses to start when the model chain is disabled, when the document
or extraction service is missing or when the runtime pause is engaged. It
records `agent.ask` with an outcome, a tool-call count and a citation count. The
question text and the extracts are never written to the audit trail.

## Course Map import

A file that is already in the library can become a course map without being
parsed a second time. `POST /api/course-mapper/import` takes
`{"document_id": "..."}`, reads the document's most recent extraction version and
builds the same `ExtractedDocument` the upload path produces, from those pages
rather than from the bytes.

Every topic it creates carries the place it came from and the version it came
from, in `source_location`: `p.3 · Week 1 · v2` for a paginated file and
`section 2 · v2` for a format that does not paginate. Because `source_location`
is an ordinary text column, the citation needs no schema change and survives
storage. The same version is recorded in the map's diagnostics.

The import is refused in three cases:

- the file has no extraction yet (`409`, "read the text of this file first");
- a map already exists for that file (`409`, with the existing `map_id` and
  `no_overwrite: true`);
- the extraction yields no usable sections (`422`).

The second refusal is the point. A map is the learner's edited copy: a topic can
be renamed, confirmed or rejected. A plan can be built from it. Re-importing
the same file must not replace that work, so the server checks
`GetCourseMapByDocument` before it writes anything and answers with the existing
map instead. The import also stores no second copy of the bytes: it writes a
`course_documents` row with status `imported` and an empty blob, because the file
already lives in the document store.

On `/documents`, a row whose text has been read offers **Map as a course**. A
refusal reads as "already exists, left unchanged" rather than as an error.

This is a deterministic conversion. No model participates, and the route cannot
confirm a topic, create a concept or edge or touch a plan.

## Approved writes

An approved write is the only path from a suggestion to a stored change, and the
learner is the only one who can open it. `internal/approvals` holds a proposal as
inert data: a kind, a target, a summary, the exact before and after rows and an
executor payload that is never sent to a browser or a model. A proposal is
created by a route or by the assistant, and nothing in the package can apply one
except `Approve`.

Four kinds exist: `course_topic.confirm`, `course_topic.reject`,
`course_topic.rename` and `course_topic.bulk`. The first three name one course
map and one topic. Confirm and reject change the topic's status through
`SetCourseTopicState`; the executor re-reads the map for the owning learner and
refuses to confirm a topic with no matched concept. Rename goes through
`SetCourseTopicName`, which writes only the name, so an approved rename cannot
alter a status, a concept match or a confirmation flag. A full map update is
deliberately not used for any of them: it would rewrite every topic and clear the
map's confirmed timestamp.

`course_topic.bulk` is one decision about a run of topics on one map, capped at
eight. It exists because a learner reviewing a long outline makes one judgement
about a run, not twenty separate ones. The proposal carries one change row per
topic, so a bulk approval is still eight readable diffs. The executor validates
every row, skips rows already in the target state and hands the remainder to
`SetCourseTopicsState`, which applies them in one transaction: a missing or
foreign topic rolls the whole set back and leaves the proposal pending. A row of
the set is a `(topic, confirm)` pair, so the stored payload cannot express a
status the executor did not choose.

Limits are enforced before a row exists: a proposal lives 24 hours, at most 20
can be pending per learner, the summary is bounded and there are at most eight
change rows. An expired or already decided proposal cannot be approved, and
another learner's proposal reads as not found. A failed executor leaves the
proposal pending so the learner can retry, and a successful one is single-use.

The assistant may call `course.propose_topic_change`, which files a proposal
with `proposed_by = "agent"` and a visible diff. Its `action` is `confirm`,
`reject`, `rename`, `confirm_many` or `reject_many`. A rename requires the new
name, which appears as the `after` value of a `name` change. The two batch
actions take `topic_ids` of up to eight ids and produce one bulk proposal. It cannot call an executor: the tool is
registered only when the approval service exists, and the service runs writes
only from `Approve`.

| Method | Route | Auth | Result |
|---|---|---|---|
| `GET` | `/api/approvals` | bearer + Course Mapper | Pending proposals, summary and changes only. |
| `POST` | `/api/approvals/{id}/approve` | bearer + Course Mapper | Runs the executor, then marks the proposal approved. |
| `POST` | `/api/approvals/{id}/reject` | bearer + Course Mapper | Discards the proposal and changes nothing. |

Decision routes answer `503` while the runtime pause is engaged. The library,
the extraction routes, the assistant, the approval routes and both import routes
also require the Course Mapper capability: they are Plus surfaces, and a Free
account receives a 403 that the pages translate into a plan message. Connecting
an account and browsing a provider remain available on any plan. Approval and
rejection write `approval.approve` and `approval.reject` audit events with the
kind only, never the summary, the changes or the payload. On `/approvals`, each
card shows the summary, the exact before and after and the two buttons; the page
is dark unless `approvals_enabled` is true in `/api/config`.

## Storage

| Table | Purpose |
|---|---|
| `integration_credentials` | Sealed access and refresh tokens, key version, nonce, scopes and expiry, keyed by learner, provider and external account. |
| `integration_oauth_states` | Pending authorization requests. Only the state hash is stored. |
| `audit_events` | Append-only integration actions. No token, code, state or document content. |
| `background_jobs` | Durable work with a lease, attempts, backoff and dead-letter state. |
| `integration_documents` | Imported source identity, digest, size, state and the newest extraction version. No bytes. |
| `integration_extractions` | One row per extraction version: algorithm, content type, page count and a digest of the ordered pages. Append-only. |
| `integration_extraction_pages` | Citable pages with page number, ordinal, heading, text and a per-page digest. |

Every row is owner-scoped by `student_id`. A foreign id returns not found rather
than a record. The credential table has no plaintext token column. The store
receives ciphertext only, and the vault re-checks the learner, provider and
external account after a read before it decrypts.

## Document storage

Document bytes do not go in the database. They live behind `internal/blobs`, a
small boundary with two adapters:

- `LocalStore` writes one directory per tenant under a root created with mode
  0700. It refuses a root that is a symlink, is not a directory or is group or
  world writable, writes each object 0600 through a temporary file and a
  rename, and resolves every read to confirm the path stays inside the root.
- `S3Store` speaks Signature Version 4 against any S3-compatible endpoint
  (AWS, MinIO, Cloudflare R2). Its configuration supplies credentials to the
  constructor; they never come from a request. A copy is server-side, and the
  response body is checked for an error because S3 can report a failed copy
  inside a 200.

A key is `<tenant>/<state>/<id>`. The tenant is the learner id, `state` is
`quarantine` or `library`, and `id` is a generated opaque id. Every segment must
match `^[A-Za-z0-9_-]{1,64}$`, so a traversal, an empty segment or a slash
cannot become a path. An upload starts in `quarantine`. Promotion to `library`
is an explicit move, and a cross-tenant move is refused.

`Guard` enforces a 64 MiB default limit and an optional content-type allowlist
while it hashes the stream with SHA-256, so a rejected upload publishes nothing
and an accepted one records its digest. A reader that fails mid-stream also
publishes nothing.

Both adapters pass one shared acceptance test, `runIsolationMatrix` in
`internal/blobs/matrix_test.go`: another tenant's key returns not found on open,
stat and delete; quarantine and library stay separate objects; a move promotes
one and removes the other; six malformed keys are rejected; delete is
idempotent; an oversized body and a failing reader leave nothing behind. That
test is the tenant-isolation evidence the Phase 0 gate deferred.

`s3_test.go` runs the same matrix against an in-process fake that verifies the
signature, the date and the payload digest. No test has run against a real
bucket yet, so the S3 adapter is proven against the protocol, not against a
provider.

No production wiring exists yet: the server does not select a store, and there
is no document table or ingestion path.

## API

| Method | Route | Auth | Result |
|---|---|---|---|
| `GET` | `/api/integrations` | bearer | Provider catalog and the caller's connection metadata. |
| `POST` | `/api/integrations/{provider}/start` | bearer | `{url}` for the provider consent screen. |
| `GET` | `/api/integrations/{provider}/callback` | state | Redirect back to the stored local path. |
| `POST` | `/api/integrations/{provider}/disconnect` | bearer | Deletes the caller's stored grant for one external account. |
| `POST` | `/api/integrations/{provider}/import` | bearer | Copies one selected file into the learner's library. |
| `POST` | `/api/integrations/{provider}/import-batch` | bearer | Copies up to ten selected files and reports `imported` and `failed` per file. |
| `GET` | `/api/documents` | bearer | The caller's imported documents, newest first. |
| `DELETE` | `/api/documents/{id}` | bearer | Removes one document record and its stored bytes. |
| `POST` | `/api/documents/{id}/extract` | bearer | Records a new extraction version and returns its citable pages. |
| `GET` | `/api/documents/{id}/extraction` | bearer | The newest extraction version, or the one named by `?version=`. |
| `POST` | `/api/documents/{id}/extraction-job` | bearer | Queues a background extraction run and answers 202 with a job id. |
| `GET` | `/api/documents/{id}/extraction-job` | bearer | The newest queued run for that document, or 404 when there is none. |
| `GET` | `/api/integrations/{provider}/files` | bearer | One page of file metadata the grant can see. Accepts `account`, `name`, `mime`, `folder`, `page_token` and `page_size`. |
| `GET` | `/api/integrations/{provider}/courses` | bearer | One page of active classes for a course provider. Accepts `account` and `page_token`. |
| `GET` | `/api/integrations/{provider}/coursework` | bearer | One page of published titles in one class. Requires `course`, accepts `account` and `page_token`. |
| `POST` | `/api/course-mapper/import` | bearer + Course Mapper | Builds a draft map from a library document's recorded extraction. |
| `POST` | `/api/agent/ask` | bearer | Answers a question from the caller's extractions and returns the passages the server used. |
| `GET` | `/api/approvals` | bearer + Course Mapper | Pending proposals, summary and changes only. |
| `POST` | `/api/approvals/{id}/approve` | bearer + Course Mapper | Runs the registered executor, then marks the proposal approved. |
| `POST` | `/api/approvals/{id}/reject` | bearer + Course Mapper | Discards the proposal and changes nothing. |

The list response has no access token, refresh token, sealed envelope, learner
id or client secret. `Cache-Control: private, no-store` is set on every
response, including the callback redirect.

## Audit

The server records `integration.start`, `integration.connect`,
`integration.disconnect`, `integration.refresh` and a failed
`integration.browse`. It also records `document.extract`, `document.delete`,
`course_map.import`, `agent.ask`, `approval.approve` and `approval.reject`. Each
event carries
the provider and an outcome. The target is the integration, not the account id.
Metadata is limited to a short reason such as `provider_not_found`,
`invalid_return_to` or `forbidden`. A successful browse is not recorded, because
one event per page view would bury the events that matter; a failed browse is,
because a revoked grant is the signal a learner needs to act on. A renewal is
recorded whether it succeeds or fails: the failure is how a revoked grant
surfaces, and the success proves the stored refresh path still works. Only the
provider and a short reason are written, never the token or the provider
response.

While the runtime switch is engaged, the first refused action records one
`integration.pause` event with the outcome `denied`. One event per engagement,
not one per request, because a paused switch would otherwise bury the trail.
An audit write failure is logged and does not fail the learner action.

The audit store exposes append and list only. There is no update or delete API.
A future retention job must delete whole events by age, not rewrite them.

## Jobs

`internal/jobs` provides a durable queue with idempotent enqueue, exclusive
claims, lease expiry, bounded attempts, exponential backoff and a dead state.
`internal/storage/jobs.go` implements it for SQLite and Postgres. The worker
recovers panics, bounds each handler with a timeout and records a clean failure
reason.

One job kind exists, `document.extract`. Its payload holds only the document id
and its owner comes from the job row, so a worker cannot be told to read another
learner's file. The handler classifies a refusal the same way the route does and
records `document.extract` in the audit trail with the version on success or a
short reason on failure.

The worker starts with the server when the document library is enabled and the
storage adapter provides a queue. Set `MATHUA_JOBS_DISABLED=1` on a web-only
replica: that process then serves the inline route and reports background work as
unavailable, so the browser never waits on a job nothing drains. The queue lives
in the database, so any process can enqueue and any worker can drain.

## Runtime pause

`MATHUA_INTEGRATIONS_KILL_SWITCH_FILE` names a file that acts as a pause button.
While the file exists, `POST /api/integrations/{provider}/start`, the browse and
import routes and the disconnect route answer 503 with a plain message. The
catalog route still answers so the settings page can explain the pause, and it
reports `paused: true`. A provider callback is redirected back with
`error=paused` without consuming its one-time state, so the learner can retry
inside the ten-minute window once the pause is lifted.

Removing the file resumes access on the next request; no restart and no
redeploy. The check is cached for one second, so a busy browse loop does not stat
the file per request. A stat error other than "not found" counts as engaged: a
switch that cannot be read is not evidence that egress is safe.
`MATHUA_INTEGRATIONS_KILL=1` engages the same switch at startup for a deployment
that wants to begin paused.

The switch covers provider egress only. The document library, extraction and the
learner's own imported files keep working, because they do not call an external
service.

## Security boundaries

- The browser never receives a provider token.
- A model never receives a token or the OAuth code.
- The callback destination comes from the server-side pending record, not from
  the query string.
- Google Drive access is limited to files the learner selects with
  `drive.file`. Mathua does not request a full-drive scope.
- The integration manager does not expose arbitrary provider URLs. The Google
  endpoints and userinfo URL are fixed in code.
- The feature is dark unless explicitly enabled. A missing manager, flag or
  provider fails closed.
- Disconnecting deletes the stored grant immediately. Imported files are a
  separate lifecycle and remain until the learner deletes them.

The detailed threat model and phase gates are in
[`integrations-threat-model.md`](integrations-threat-model.md). The Phase 7
matrix, including the parser fuzz evidence and the items still owed, is in
[`integrations-phase-7-gate.md`](integrations-phase-7-gate.md). The operator
procedure for a pause, a key rotation, a key loss and a suspected token leak is
in [`integrations-incident-runbook.md`](integrations-incident-runbook.md). The Phase 0
evidence sheet, including the database-restore drill and the items still open,
is [`integrations-phase-0-gate.md`](integrations-phase-0-gate.md). The Phase 1
read-only Drive evidence sheet, including the live acceptance still owed, is
[`integrations-phase-1-gate.md`](integrations-phase-1-gate.md). The work only a
person can finish is listed in
[`integrations-reminders.md`](integrations-reminders.md).

## Verification

```
go test ./internal/credentials ./internal/integrations/... ./internal/audit ./internal/jobs ./internal/storage ./internal/server -count=1
go test ./... -count=1
go vet ./...
```

The storage tests include gated Postgres parity cases. They run only when
`TEST_POSTGRES_DSN` names a disposable database; without it they skip. The
repository does not claim Postgres coverage for a run that skipped them.

## Known limitations

- A course map built from a read document cites the page, the heading and the
  extraction version, but no page is mapped to a lesson or a concept yet. That
  remains open, and any future mapping must keep the citation and the version.
- There is no provider polling, so a change is noticed only when the learner
  imports the file again. A revision is never merged into the previous one.
- The library page lists, reads and deletes. The reader steps through the
  recorded pages one at a time. Neither searches across a document nor renders
  the original file, and no page is mapped to a lesson yet.
- The inline extraction route still holds the connection for the duration of a
  large run. The background route exists for that case; a deployment that leaves
  the worker off keeps the inline cost.
- No token refresh worker. `Manager.AccessToken` renews on demand and is tested;
  there is no scheduled renewal.
- OneDrive, Classroom and Canvas are the second, third and fourth providers.
  Microsoft Word is not a provider: `.docx` files arrive through Drive and
  OneDrive and import like any other document, while a legacy `.doc` file is
  refused with a message asking for `.docx`. Classroom and Canvas list classes
  and titles; neither can download a class
  attachment, because that would need a Drive scope it does not request.
- No Google verification for restricted scopes. `drive.file` is the narrow
  scope chosen to reduce that burden, but the OAuth consent screen and any
  required review remain deployment work.
- The file key provider is not a cloud KMS. It is a single-host secret boundary.
- The settings page is a connection, browse and import screen. The library at
  `/documents` lists what was imported.
- The blob store is proven against a local directory and an in-process S3 fake,
  not a real bucket. A MinIO run is still owed before production.
- The runtime pause is a file. A deployment without a writable control plane
  can still flip it, and one with an admin console would want to drive the same
  switch from there.
- No production provider credentials or sandbox evidence are committed. The
  Drive adapter is proven against an `httptest` server, not live Google.
- The assistant answers about documents only. It is not wired to mastery, the
  plan, the Course Mapper or the knowledge graph. It has no write tool, so that
  access cannot arrive without a new, separately reviewed surface.
