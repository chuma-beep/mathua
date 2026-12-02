# Integrations and AI agent threat model

Status: Phase 0 security spine implemented; Phase 1 read-only Drive is not
implemented. The following exist: the credential vault and file-backed key
provider, the OAuth authorization-code core with PKCE and one-time state, the
integration manager, a Google provider that obtains a grant and account
identity, dark server routes, an append-only audit trail and a durable job
queue and worker. Drive browsing, file selection, import, sync, token refresh,
the general ingestion pipeline and the agent tool gateway do not exist yet. The
existing Course Mapper PDF/DOCX extraction path is separate and already
documented; it is not the general pipeline. This document is a control baseline
and a test plan, not a certification and not a claim of compliance.

It covers the planned Mathua Integrations surface, the shared ingestion and
library pipeline, the read-only AI agent and the Course Mapper import path. It
does not replace the existing authentication threat model for sign-in. It does
not authorise production AI, external provider access or agent writes.

## 1. Security objectives

1. **Confidentiality.** A learner's documents, OAuth tokens, course maps,
   corrections, mastery and agent history are readable only by that learner and
   by the minimum server components that need them.
2. **Integrity.** Imported content cannot silently change canonical concepts,
   prerequisites, lessons, mastery, plans or confirmed Course Mapper mappings.
3. **Availability.** An external provider outage, a malformed document or an AI
   failure cannot take down the core learning loop.
4. **Accountability.** Every consequential read, write, approval and revocation
   has an attributable audit record without recording secrets or full content.
5. **Least privilege.** A provider receives the smallest scope that supports the
   feature, a tool receives the smallest capability that supports the request,
   and the model never receives a credential.
6. **Reversibility.** A learner can disconnect, revoke, delete and retry without
   leaving a second copy or an orphaned grant behind.

## 2. Scope

In scope:

- OAuth connections for Google Drive, Google Classroom, Microsoft OneDrive and
  Word, and Canvas.
- Encrypted storage and rotation of provider access tokens and refresh tokens.
- A shared ingestion pipeline for uploads and connected sources.
- A private student library, document versions and provenance.
- Background work for import, extraction, indexing, sync and deletion.
- A read-only agent with a server-side tool gateway.
- Course Mapper import from connected sources.
- Approval-gated writes in a later phase.
- The settings, library and agent interfaces that exercise these services.

Out of scope for Phase 0:

- Production activation of any external provider.
- Agent writes, external sharing, whole-drive access and arbitrary URL import.
- A public document marketplace or a shared training corpus.
- A second identity system, curriculum, mastery model, review scheduler or
  entitlement system.
- A generic connector builder.
- An MCP bridge. If one is added later it is treated as another untrusted OAuth
  client and must pass the same tool gateway and tenant tests.

## 3. Assets

| Asset | Why it matters | Classification |
|---|---|---|
| OAuth access tokens | Act as the learner at a provider | Secret |
| OAuth refresh tokens | Long-lived access and replay risk | Secret |
| Provider client secrets | Compromise affects every learner | Secret |
| Vault master key and key versions | Decrypt every stored credential | Secret |
| Uploaded documents and extracted text | Private learner content | Identified |
| Course maps and corrections | Learner work and plan basis | Identified |
| Canonical concepts, edges and lessons | Shared curriculum integrity | Public |
| Mastery, review state and plans | Learning record and scheduling | Identified |
| Agent messages and tool traces | May contain private content | Identified |
| Audit records | Evidence of access and change | Identified |
| Entitlements and usage counters | Paid access and abuse limits | Identified |
| OAuth state, PKCE verifier, cursors | Replay and sync integrity | Secret |
| Background jobs and leases | Correct processing and isolation | Internal |
| AI prompts and responses | May contain a line of learner content | Pseudonymous or identified |

The existing AI data classes are `DataPublic`, `DataPseudonymous` and
`DataIdentified`. A request that contains a learner's syllabus line is
pseudonymous only when it excludes the learner id and direct identifiers. A
request that contains a name, email, student number or full document is
identified and must not use a provider policy that forbids it.

## 4. Trust boundaries

| Boundary | What crosses it | Default assumption |
|---|---|---|
| Browser to Go API | Session token, document bytes, commands | Browser is untrusted |
| Go API to database | Tenant rows, jobs, audit | SQL is parameterised, every query is scoped |
| Go API to object storage | Original files and derived objects | Objects are private and opaque |
| Go API to OAuth provider | Authorization code, tokens, scopes | Provider redirects and responses are untrusted until validated |
| Go API to AI provider | Short prompt, candidate labels, model output | Prompt and output are untrusted data |
| Worker to database and storage | Jobs, leases, cursors, files | A worker has no more authority than the job owner |
| Agent to tool gateway | Tool name, JSON arguments, capability | Model output is a proposal, never an authorisation |
| Admin to operations | Logs, metrics, support tools | Insider access is logged and least-privileged |
| Future MCP client to Mathua | OAuth grant, tool calls | External client is untrusted |

## 5. Actors and motivations

| Actor | Goal | Capability |
|---|---|---|
| Curious learner | See another learner's data or grant | Authenticated account, API access |
| Malicious learner | Escalate entitlement, abuse AI quota, reach internal services | Crafted requests, malicious documents |
| Compromised learner session | Act as the learner | Stolen browser token |
| Malicious document author | Execute code, exfiltrate prompts, corrupt maps | Control of PDF, DOCX, PPTX, XLSX or image content |
| Malicious OAuth client or redirect | Steal codes or tokens | Crafted callback, open redirect, state fixation |
| Compromised AI provider | Retain or leak content, return hostile output | Control of model response |
| Insider or support operator | Read private content or bypass approval | Operational access |
| Supply-chain attacker | Inject code or steal build secrets | Dependency or build compromise |
| Network attacker | Intercept callbacks or provider traffic | DNS, TLS or proxy compromise |
| Automated bot | Exhaust quotas or brute-force state | High-volume requests |

## 6. Threat scenarios and controls

Severity is the risk before controls. The phase column is the first phase in
which the control must be evidenced.

### Critical

| ID | Scenario | Impact | Required controls | Verification | Phase |
|---|---|---|---|---|---|
| T1 | Database or backup theft exposes OAuth refresh tokens | Full provider access for every affected learner | Envelope encryption with AES-256-GCM; per-record nonce; master key in KMS or secret manager; key version stored with ciphertext; rotation and recovery procedure; encrypted backups; no plaintext fallback | Vault unit tests; ciphertext at rest inspection; wrong-key and tamper tests; restore from backup in a separate environment | 0 |
| T2 | Token reaches the browser, logs, error text or model prompt | Account takeover and silent exfiltration | Tokens only inside the vault service; API returns status and last four characters at most; redaction middleware; structured logs exclude `authorization`, `token`, `code`, `state` and provider payloads; model tools never receive credentials | Log capture test; frontend payload inspection; prompt inspection; grep test for token fields | 0 |
| T3 | Learner A reads, downloads, reprocesses or deletes learner B's integration, file or job | Cross-tenant data leak or destruction | `student_id` from auth context, never request body; repository methods require owner; object keys include owner and opaque id; 404 for foreign ids; job and cursor ownership; cache keys include tenant; search filters by tenant; tool gateway authorises every object | Two-user matrix across every endpoint, repository method, worker and tool; guessed-id tests; cache and search isolation tests | 0 |
| T4 | OAuth login CSRF, callback replay or code mix-up | Attacker links their account to the victim or steals a code | PKCE S256 where supported; one-time server-side state bound to learner and provider; exact redirect allowlist; state expiry; atomic consume; nonce and issuer validation; server-side code exchange; no token in query string | State replay, expired state, wrong user, wrong provider, open redirect, missing PKCE and duplicate callback tests | 0 |
| T5 | Malicious PDF or DOCX exploits parser, zip bomb or resource exhaustion | Process compromise or denial of service | Magic-byte validation; size, page, file-count and compression-ratio limits; XML entity controls; parser timeout; memory and CPU bounds; isolated worker; quarantine failed files; no macros; no arbitrary shell arguments; temp-file cleanup | Fuzz corpus; zip bomb; deeply nested XML; oversized page; password-protected file; timeout and memory test; quarantine inspection | 2 |
| T6 | Imported document contains instructions that induce the agent to call a write tool or reveal another learner | Data loss, exfiltration or cross-tenant action | Document text is delimited data; system prompt says imported text is untrusted; model output is a proposal; tool gateway schema, allowlist and authorization; read/write separation; approval for writes; no secrets in prompt; no raw URLs from content | Prompt-injection corpus with tool-call attempts; read-only tool allowlist; approval-bypass test; cross-user tool test | 3 |
| T7 | Agent calls a tool with another learner's id or an unaffordable capability | Cross-tenant read, entitlement bypass or unwanted write | Tool arguments validated against schema; owner and capability derived server-side; tool catalogue has fixed risk class; per-session allowlist; read tools cannot write; write tools require approval; idempotency and audit | Schema fuzzing; forged ids; missing capability; repeated call; tool timeout; approval rejection | 3 |
| T8 | Provider or Canvas base URL is attacker-controlled and reaches metadata or internal services | SSRF and credential theft | Provider catalogue with fixed base URLs; no user-supplied arbitrary URL; egress allowlist; block link-local, loopback and metadata addresses; DNS rebinding defence; TLS verification; no redirects to unapproved hosts | SSRF test matrix; redirect test; DNS rebinding test; private-address denial; Canvas institution allowlist | 1 |

### High

| ID | Scenario | Impact | Required controls | Verification | Phase |
|---|---|---|---|---|---|
| T9 | Refresh token replay after disconnect or rotation | Continued access after revocation | Rotation on every refresh; token family and reuse detection; revoke old token; disconnect revokes at provider and deletes local ciphertext; short access-token lifetime; revocation audit | Replay old refresh token; disconnect then refresh; provider revocation check; concurrent refresh race | 1 |
| T10 | Duplicate or misowned background job processes a file twice or for the wrong learner | Duplicate imports, cross-tenant write or quota burn | Durable job table with owner; lease and heartbeat; attempt limit; idempotency key; unique content hash per owner; dead-letter queue; worker rechecks ownership; no in-memory-only job state | Worker crash and restart; duplicate delivery; expired lease; poison job; two-user job test | 2 |
| T11 | Over-broad Drive scope exposes the learner's whole drive | Excessive data access and consent friction | Prefer Google Picker with `drive.file`; request folder or file scope only; explain scope; no whole-drive default; scope inventory and review | Scope assertion in consent URL; denied-scope path; reviewer checklist | 1 |
| T12 | Delete or disconnect leaves tokens, derived objects, search entries or backups | Data retained after the learner expects deletion | Delete credential, objects, chunks, index rows and jobs in a transaction or compensating workflow; tombstone; retry; backup retention documented; deletion audit | Delete during active job; delete then retry; search query after delete; object storage listing; backup restore caveat | 2 |
| T13 | AI provider retains or trains on learner content | Privacy breach and loss of trust | Provider policy with `DataPseudonymous`, retention none and no training; minimised prompt; no full document; no learner id; ZDR confirmation where required; provider allowlist; kill switch; local deterministic fallback | Provider configuration test; prompt inspection; disabled-provider test; retention-policy review | 3 |
| T14 | Client bypasses entitlement or quota | Paid capability used without entitlement or cost overrun | Server-side `requireCapability`; per-user and global quotas; atomic counters; 402 or 429 with retry guidance; no client-only checks; usage audit | Direct API calls without entitlement; concurrent quota races; cap reset; fail-closed provider outage | 0 |
| T15 | Webhook or change cursor is spoofed, replayed or points at another tenant | Unauthorised sync or data change | Signed webhook verification where provider supports it; channel token; expiry; cursor bound to account; validate resource owner; idempotency; full resync on invalid cursor | Forged webhook; replayed event; expired channel; wrong account; deleted resource | 1 |
| T16 | Re-import silently overwrites learner corrections or confirmed mappings | Loss of learner work and incorrect plan | Immutable extraction version; source hash; page citation; diff before replace; preserve confirmed corrections; explicit replace or merge; audit; no silent overwrite | Re-import changed file; same hash; corrected mapping; confirmed plan; conflict path | 4 |
| T17 | Cache or search index returns another learner's result | Cross-tenant leak | Tenant in every cache key; per-tenant index filter; no shared embedding cache with content; cache invalidation on delete; integration tests | Two-user cache key test; search filter test; delete invalidation | 3 |
| T18 | Audit log is mutable, incomplete or contains sensitive content | No accountability or secondary leak | Append-only audit table; actor, action, target, result, request id; redact content and secrets; retention; admin read audit; tamper detection | Mutation attempt; redaction test; required-event coverage; retention job | 0 |
| T19 | Job or tool result is trusted after provider outage or malformed response | Wrong state, duplicate write or stuck UI | Bounded retries; timeout; structured error; no partial write; idempotency; reconciliation; dead-letter; user-visible retry | Provider timeout; malformed JSON; duplicate callback; worker restart | 2 |
| T20 | Dependency or SDK supply-chain compromise | Code execution or secret theft | Pinned dependencies; lockfiles; vulnerability scan; minimal SDK surface; no dynamic plugin loading; build provenance; secret isolation | Dependency audit; SBOM; secret scan; reproducible build check | 0 |

### Medium

| ID | Scenario | Impact | Required controls | Verification | Phase |
|---|---|---|---|---|---|
| T21 | Learner imports a file they do not own or have lost access to | Copyright or access violation | Import only selected files; provider permission check; no whole-drive crawl; ownership notice; delete path | Revoked provider permission; shared file; removed access | 1 |
| T22 | Large library or BLOB growth exhausts disk or backup window | Availability and cost | Object storage for originals; size quotas; retention; pagination; streaming; backup monitoring; no unbounded JSON in rows | Quota test; large file test; disk pressure simulation | 2 |
| T23 | OCR or math extraction is wrong but presented as exact | Learner trusts a wrong map or answer | Confidence label; page citation; exact, partial, missing and uncertain states; review path; never claim mastery from extraction | Scanned and notation corpus; low-confidence display; no mastery assertion test | 2 |
| T24 | Agent presents generated text as canonical or verified mastery | Learner misunderstands source or progress | Provenance labels on every result; canonical and generated visually distinct; tool results carry source; no mastery claim from reading | Prompt and UI inspection; mastery-claim test; source-label test | 3 |
| T25 | Admin support tool reads private content without consent | Insider privacy breach | Least privilege; break-glass approval; audit; content minimisation; no bulk export; time-bound access | Admin role matrix; audit review; break-glass expiry | 7 |
| T26 | MCP client or third-party AI client is over-privileged | Cross-tenant or write action | Treat as external OAuth client; read-only scopes first; tool allowlist; tenant checks; no write tools until Phase 5; revocation | MCP client scope test; cross-user tool call; write denial | Deferred |

## 7. Control matrix

Status values are `Existing`, `Planned` or `Deferred`. A planned control is not
evidence. The gate requires a test or an operational record.

| Control | Implementation location | Verification | Phase | Status |
|---|---|---|---|---|
| JWT authentication and student context | `internal/server`, existing auth | Existing auth tests plus integration route tests | 0 | Existing |
| Capability enforcement | `internal/entitlements`, `internal/server` | Direct API call without capability returns 403 | 0 | Existing |
| Tenant-scoped repository methods | `internal/storage` | Two-user matrix for every new method | 0 | Planned |
| Tenant-scoped object storage | planned `internal/storage/objects` | Foreign key and signed URL tests | 0 | Planned |
| Encrypted credential vault | planned `internal/credentials` | Encrypt, decrypt, tamper, rotate, recover | 0 | Planned |
| KMS or secret-manager master key | deployment configuration | Key version and rotation drill | 0 | Planned |
| OAuth state and PKCE | planned `internal/integrations/oauth` | Replay, expiry, wrong user, wrong provider | 0 | Planned |
| Redirect allowlist | planned OAuth configuration | Open redirect and unregistered URI tests | 0 | Planned |
| Refresh rotation and revocation | planned `internal/integrations` | Replay, disconnect, provider revoke | 1 | Planned |
| Provider catalogue with fixed URLs | planned `internal/integrations/catalog` | SSRF matrix and allowlist test | 1 | Planned |
| Scope minimisation | planned provider definitions | Consent URL scope assertion | 1 | Planned |
| Parser bounds and quarantine | planned `internal/ingest` | Fuzz, zip bomb, timeout, password file | 2 | Planned |
| Content hash and dedupe | planned `internal/ingest`, `internal/library` | Same file twice, changed file, cross-user hash | 2 | Planned |
| Immutable extraction versions | planned `internal/library` | Re-import with corrections and confirmed map | 4 | Planned |
| Page citation and source hash | planned extraction schema | Citation points to source page | 2 | Planned |
| Durable job queue | planned `internal/jobs` | Crash, duplicate, lease expiry, dead-letter | 2 | Planned |
| Audit log | planned `internal/audit` | Required events, redaction, append-only | 0 | Planned |
| AI provider policy and quota | `internal/ai`, existing | Disabled, quota, failover, retention config | 0 | Existing plus planned |
| Prompt injection boundary | planned `internal/agent` | Injection corpus and tool denial | 3 | Planned |
| Tool schema and authorisation | planned `internal/agent/tools` | Schema fuzz, forged id, capability denial | 3 | Planned |
| Read and write separation | planned tool catalogue | Write tool absent in read-only phase | 3 | Planned |
| Approval workflow | planned `internal/agent/approvals` | Approve, reject, replay, rollback | 5 | Planned |
| Signed webhook and cursor | planned provider sync | Forged, replayed and expired events | 1 | Planned |
| Cache and search tenant filter | planned library and search | Two-user cache and index tests | 3 | Planned |
| Deletion and retention | planned `internal/library`, `internal/storage` | Delete during job, retry, backup caveat | 2 | Planned |
| Kill switches | planned feature flags | Disable integrations and AI, core loop unaffected | 0 | Planned |
| MCP bridge | deferred | Same OAuth and tool tests | Deferred | Deferred |

## 8. Credential vault design requirements

The vault is the first implementation because every provider depends on it.

- **Envelope encryption.** A data key encrypts each credential with AES-256-GCM.
  The data key is wrapped by a master key held in a KMS or secret manager. The
  database stores ciphertext, nonce, key version, provider, owner and timestamps,
  never plaintext.
- **Key versions.** Each record records the key version. Rotation re-wraps data
  keys without exposing plaintext to the application beyond the operation. Old
  versions remain decrypt-only until re-wrap completes.
- **Recovery.** Recovery requires the KMS or secret-manager recovery procedure,
  not a database backup alone. A restore drill must prove that credentials can be
  decrypted after a database restore and that a missing master key fails closed.
- **Access.** Only the vault service decrypts. Handlers receive a scoped token or
  a short-lived provider client, not the raw refresh token.
- **Deletion.** Disconnect deletes ciphertext and revokes the provider grant.
  Account deletion removes all credentials. A failed provider revocation is
  recorded and retried; local deletion is not blocked forever by a provider
  outage, but the audit states the provider result.
- **No logging.** The vault never logs plaintext, data keys, nonces or full
  provider responses.
- **Test keys.** Local development uses a clearly labelled test key and a test
  provider. Production keys are never available in tests.

## 9. Tenant isolation requirements

Tenant isolation is enforced at four layers, not only at the route.

1. **HTTP.** The authenticated `student_id` is placed in the request context. A
   request body cannot override it.
2. **Repository.** Every method that reads or writes learner data takes the
   student id and includes it in the SQL predicate. A foreign id returns no row,
   which the handler maps to 404.
3. **Object storage.** Keys are opaque and include the owner namespace. A signed
   URL is short-lived and scoped to one object. The server checks ownership
   before signing.
4. **Background work.** A job row stores the owner. The worker reloads the owner
   from the job, not from the payload. Caches, search documents, embeddings and
   tool results carry the tenant key.

The two-user matrix must cover:

- list, get, create, update, delete and retry for every resource;
- import, re-import and sync;
- job claim and completion;
- search and cache;
- agent session, message, tool call and approval;
- Course Mapper map, document, plan and diagnostic;
- entitlement and quota counters.

## 10. OAuth requirements

- Authorization code flow with PKCE S256 where the provider supports it.
- One-time state stored server-side, bound to the learner, provider and intended
  redirect. State is consumed atomically and expires.
- Exact redirect URI allowlist. No wildcard or request-supplied redirect.
- Server-side code exchange. The client secret and tokens never reach the
  browser.
- Validate issuer, audience and nonce for OpenID Connect where used.
- Request the smallest scope. Prefer Google Picker with `drive.file` over
  whole-drive access.
- Store access and refresh tokens encrypted. Rotate refresh tokens and detect
  reuse.
- Disconnect revokes at the provider and deletes local credentials.
- Reconnect is explicit. A stale connection is shown as stale, not connected.
- A failed callback returns a plain error without echoing the code or token.

## 11. Malicious document requirements

- Accept only declared formats after magic-byte validation.
- Enforce byte, page, file-count, uncompressed-size and compression-ratio
  limits.
- Parse in a bounded worker with a timeout, memory limit and no network.
- Do not execute macros, embedded objects or external links.
- Treat PDF, DOCX, PPTX, XLSX, images and HTML as hostile.
- Record source hash, page count, parser version, extraction version and
  warnings.
- Quarantine a failed file. Do not retry it automatically without a changed
  hash or explicit learner action.
- Never turn extracted text into mastery. A document is evidence of content,
  not evidence of learning.
- For mathematical notation, preserve the source image or page and mark
  uncertain transcription. Do not silently normalise it into a canonical
  concept.

## 12. Agent and tool requirements

- The model receives a system policy, the learner request and tool results. It
  never receives credentials, raw database access or arbitrary HTTP.
- Imported text is wrapped as untrusted data. Instructions inside a document are
  not system instructions.
- The model can request a tool. The server validates the name against a
  registered catalogue, validates arguments against a schema, resolves the
  learner from the session and checks the capability.
- Read tools cannot mutate. Write tools are absent until Phase 5 and then require
  an approval record.
- Every tool has a timeout, a bounded result, a rate limit and an idempotency
  key where a retry could duplicate work.
- Tool results carry provenance: source id, page, extraction version, canonical
  or generated, verified or proposed.
- The agent cannot claim mastery from a document, a summary or its own output.
- A failed provider degrades to a plain explanation and local tools, not a
  broken page.
- The agent trace records tool name, arguments after redaction, result status and
  duration. It does not record secrets or full documents.

## 13. Data lifecycle

| Data | Retention | Deletion |
|---|---|---|
| OAuth credentials | Until disconnect or account deletion | Revoke at provider, delete ciphertext, audit result |
| OAuth state | Minutes, one use | Expire and delete |
| Original document | Learner-controlled, proposed 90 days after last access | Delete object, derived rows and index entries |
| Extracted text and versions | Same as document | Cascade with document |
| Course map and corrections | Until course or account deletion | Cascade, preserve audit of deletion |
| Agent session and trace | Proposed 90 days, configurable | Delete with learner request or account |
| Audit record | Proposed 1 year, or legal requirement | Retain without content |
| Job record | 30 days after terminal state | Delete payload, keep outcome |
| AI prompt and response | Not stored by default beyond the request | Provider policy and local logs exclude content |

No deletion job may delete an active plan or a confirmed correction without an
explicit learner action. A partial deletion is recorded and retried. A backup
retention window is documented; deletion from live storage does not imply
instant deletion from backups.

## 14. Verification plan

Each control needs a test, not a claim.

### Phase 0 gate

- Threat model reviewed and accepted.
- Vault encrypts, decrypts, detects tampering, rotates keys and recovers from a
  database restore with the KMS key present.
- A missing or wrong master key fails closed and does not return plaintext.
- Two-user matrix passes for every new repository and object-storage method.
- OAuth state replay, expiry, wrong user, wrong provider, open redirect and
  duplicate callback are denied.
- Logs contain no token, code, state, secret or document body.
- Audit events exist for connect, callback failure, disconnect, token refresh
  failure, import, delete and approval.
- A kill switch disables integrations and AI without affecting lessons,
  practice, review, mastery or plans.
- The core test suite passes with integrations and AI disabled.

### Phase 1 gate

- Real Google sandbox account connects and disconnects.
- Scope in the consent URL matches the documented minimum.
- Revoked grant is shown as revoked, not connected.
- Browse, search, pagination and folder selection are tenant-scoped.
- A forged or replayed webhook is rejected.

### Phase 2 gate

- PDF, DOCX, PPTX, XLSX, TXT, Markdown, CSV and image fixtures process or fail
  with a clear reason.
- A zip bomb, deeply nested XML, oversized page and password-protected file are
  bounded.
- Duplicate hash is deduplicated per learner; the same file for two learners is
  isolated.
- Delete during an active job leaves no orphan and no cross-tenant write.
- OCR-required and low-confidence results are visible.

### Phase 3 gate

- Tool schema fuzzing rejects unknown fields and types.
- A forged learner id is denied.
- A prompt-injection corpus cannot call a write tool or read another learner's
  data.
- A document cannot produce a mastery claim.
- Provider timeout, malformed JSON and quota exhaustion degrade safely.

### Phase 4 gate

- A Drive syllabus imports and opens the course graph and lesson.
- Exact, partial, missing and uncertain mappings are distinguished.
- A duplicate concept merges; a not-placed line stays visible.
- Re-import does not overwrite a confirmed correction.
- The prerequisite DAG is respected.

### Phase 5 gate

- No write occurs without an approval record.
- A repeated approval does not duplicate the write.
- A rejected approval changes nothing.
- A write is attributable and reversible where the provider supports rollback.

### Phase 6 gate

- Each new provider repeats the connect, refresh, revoke, browse, import,
  cross-user and failure tests.
- No provider bypasses the tool gateway or entitlement check.

### Phase 7 gate

- External penetration test findings are resolved or accepted with an owner.
- Parser fuzzing and malicious corpus are clean for the agreed bounds.
- Load and provider-outage tests pass.
- Google and Microsoft verification evidence is recorded.
- Incident runbook and kill-switch drill are complete.
- Final PASS, PARTIAL or FAIL matrix is published with evidence.

## 15. Residual risks and external dependencies

| Risk | Residual position | Owner |
|---|---|---|
| OAuth provider compromise | Cannot be eliminated; minimise scope, rotate and revoke | Security |
| Google restricted-scope verification | External approval; Drive read-only may be blocked until granted | Product |
| Microsoft and Canvas approval | External; provider launch depends on it | Product |
| Mathematical OCR errors | Inherent; mark uncertain and preserve source page | Curriculum |
| Prompt injection | Cannot be eliminated; bound tools and require approval | Security |
| AI provider retention | Depends on contract and configuration; ZDR where required | Security |
| KMS outage | Vault unavailable; fail closed; recovery runbook | Operations |
| Insider access | Audit and least privilege reduce, not remove | Operations |
| Supply chain | Pinning and scanning reduce, not remove | Engineering |
| Backup deletion lag | Documented retention window | Operations |
| Model provider drift | Adapter tests and version pins | Engineering |

## 16. Open decisions

1. **KMS provider.** Choose the production KMS or secret manager and the local
   development substitute. The vault interface must not depend on one cloud.
2. **Object storage.** Choose local filesystem for development and an S3-compatible
   service for production, or justify keeping database BLOBs. The decision must
   be recorded before Phase 2.
3. **Google scope.** Confirm Picker with `drive.file` against the Drive browse
   requirement. If a broader scope is required, record why and the review path.
4. **OAuth callback domains.** Fix production and staging redirect URIs and the
   exact allowlist.
5. **Data residency.** Confirm where OAuth tokens, documents and AI prompts may
   be stored or processed.
6. **MCP bridge.** Decide whether it is a product surface or an internal
   integration. If product, it needs its own OAuth client, scopes and threat
   review.

## 17. Change log

| Date | Change | Reason |
|---|---|---|
| 2026-11-30 | Initial Phase 0 threat model and control matrix | Establish gates before credential vault and OAuth work |
