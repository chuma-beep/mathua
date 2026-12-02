# Integrations Phase 0 gate

This page records whether the Phase 0 security spine is complete. It is an
evidence sheet, not a certification. Each gate item from
[`integrations-threat-model.md`](integrations-threat-model.md) is marked met,
partly met or not applicable yet, with the command that proves it and the limit
that remains.

Phase 1 read-only Drive work must not begin while an item is unmet.

## Gate items

| # | Gate item | Status | Evidence |
|---|---|---|---|
| 1 | Threat model reviewed and accepted | met | `docs/integrations-threat-model.md`, 26 threats T1-T26 with a control matrix and phase gates. |
| 2 | Vault encrypts, decrypts, detects tampering, rotates keys and recovers from a database restore with the key present | met | `internal/credentials` tests plus the recovery drill below. |
| 3 | A missing or wrong master key fails closed and does not return plaintext | met | `TestCredentialVaultFailsClosedWithoutItsKey`. |
| 4 | Two-user matrix passes for every new repository and object-storage method | met | Owner-scoped tests for credentials, OAuth state, audit and jobs, plus `runIsolationMatrix` in `internal/blobs/matrix_test.go`, which both `LocalStore` and `S3Store` pass. |
| 5 | OAuth state replay, expiry, wrong user, wrong provider, open redirect and duplicate callback are denied | met | `internal/integrations/oauth`, `internal/integrations` and server tests. |
| 6 | Logs contain no token, code, state, secret or document body | met | The flow test captures the server log for the whole connect and replay and asserts none of those values appear. |
| 7 | Audit events exist for connect, callback failure, disconnect, token refresh failure, import, delete and approval | met except approval | Start, connect, disconnect, failed browse, import (success and failure), document extract (queued, ok and failed) and document delete are recorded. Token refresh now records both outcomes, so a revoked grant leaves a trace. Approval has no event because no approval flow exists. |
| 8 | A kill switch disables integrations and AI without affecting lessons, practice, review, mastery or plans | met for integrations | `MATHUA_INTEGRATIONS_KILL_SWITCH_FILE` pauses provider access in a running process and removing it resumes, with one `integration.pause` audit event per engagement. AI stays process-level. Lessons, practice, review, mastery and plans never touch the switch. |
| 9 | The core test suite passes with integrations and AI disabled | met | The full Go, Vitest, build and Playwright runs in this session were made with both disabled. |
| 10 | Recovery steps are written down, including key rotation and key loss | met | `docs/integrations.md` gives the key creation, rotation and backup procedure. |

## Evidence commands

```
go test ./internal/credentials ./internal/integrations/... ./internal/audit ./internal/jobs ./internal/storage ./internal/server -count=1
go test ./... -count=1
go vet ./...
```

With a disposable Postgres database, `TEST_POSTGRES_DSN` also runs the gated
parity tests for credentials, OAuth state, audit and jobs. Without the variable
they skip, and this page does not claim that coverage.

Frontend:

```
cd web/next-app
npx tsc --noEmit
npx vitest run test/integrationsSettings.test.tsx
npm run build
npx playwright test
```

## Recovery drill

`TestCredentialVaultRecoversFromDatabaseRestore` seals a token into a
file-backed SQLite database, takes a `VACUUM INTO` copy, closes the original,
and opens the copy as a new store with a keyring built only from the key
directory. The token opens and its scopes survive.

The drill exists because a database backup alone is not recovery. The paired
test opens the same database copy with a keyring that lacks the sealed version
and with a different key at the same version. The first returns `ErrKey`, the
second returns `ErrIsolation`, and neither returns a token. A third test rotates
a restored record from version 1 to version 2 and reads it back.

## What is genuinely in place

- AES-256-GCM envelope encryption with a fresh nonce per seal. The additional
  authenticated data binds learner, provider and external account, so a
  ciphertext moved to another row does not open.
- Versioned keys. The key version is stored beside the ciphertext and old
  versions stay readable through a rotation.
- A file-backed key provider that refuses symlinks, non-regular files, group or
  world readable keys, a group or world writable directory and any key that is
  not exactly 32 bytes.
- OAuth authorization code with PKCE S256, a one-time state stored only as a
  SHA-256 hash, a ten-minute lifetime and consumption before the token exchange
  so a failed exchange cannot be replayed.
- A provider catalog that validates the return path as a local absolute path and
  never returns a token to a handler.
- Google Drive with `drive.file`, `access_type=offline` and a fixed userinfo URL.
  No whole-drive scope is requested.
- Dark routes. Every `/api/integrations` response is 404 unless the feature is
  enabled and a manager is attached.
- An append-only audit table with no update or delete path and metadata keys
  that name a token, secret, code or state rejected at the recorder.
- A durable job queue with idempotent enqueue, atomic claim, leases, bounded
  attempts, exponential backoff and a dead state, plus a worker that recovers
  panics and bounds each handler.

## Limits that Phase 1 must close

1. **Token refresh was missing, and now exists in the manager.** A stored grant
   outlives its access token, so `Manager.AccessToken` renews it inside a
   two-minute skew, serialises renewal per binding and returns
   `ErrReconnectRequired` when the grant has no refresh token. Phase 1 closed the
   integration point as well: `ListDriveFiles` and `DownloadDriveFile` renew
   inline. A refresh still writes no audit event.
2. **No document store was wired.** Phase 1 closed this: `internal/blobs` stores
   document bytes behind a tenant-prefixed key, `integration_documents` records
   the source, `documentsOption` selects a local or S3-compatible store at
   startup, and import writes to quarantine before promoting to the library. See
   [`integrations-phase-1-gate.md`](integrations-phase-1-gate.md).
3. **No runtime kill switch.** The feature is controlled by process
   configuration. Toggling it needs a restart, and there is no admin control or
   audit event for the change itself.
4. **Audit coverage is narrow.** Refresh failure, import, delete and approval
   events arrive with the features that produce them.
5. **No cloud KMS.** The file keyring is a single-host secret boundary. A
   deployment that can call a KMS should implement `KeyProvider` there. The
   ciphertext format does not change.
6. **No provider sandbox evidence.** No real Google account has completed the
   flow in this repository, and no client credentials are committed. The Google
   scope choice also needs consent screen review before a real learner sees it.
7. **The settings page is a connection screen.** Phase 1 added read-only browse
   and import to it. It still has no document library of its own, and the
   library routes are not yet surfaced as a page.

## Decision

The spine is usable and the parts that exist fail closed. Nine items are met on
evidence.

Item 7 is met for every path that exists. Refresh records both outcomes, import
and extraction record success and failure, and delete is recorded. The one
remaining column is approval, which has no flow to audit; it becomes binding the
moment an approval action is built, which is Phase 5.

Item 4 moved from deferred to met. The object-storage half is no longer a
promise: `internal/blobs` stores document bytes behind a tenant-prefixed key,
`LocalStore` and `S3Store` pass one shared matrix, and the matrix covers another
tenant's key, quarantine to library promotion, cross-tenant moves, malformed
keys, oversized bodies and a failing reader. The S3 adapter is proven against
the protocol with an in-process fake, not against a real bucket.

Item 8 is met for integrations. The pause is a file, so an operator stops
provider egress without a restart, the settings page reports `paused: true`, a
callback keeps its state for a retry, and the engagement records one audit event.
AI remains process configuration: a model call needs the same treatment before
the read-only agent is exposed, and that is Phase 3 work along with the agent
itself.

Phase 1 may therefore start on token refresh and the document storage decision.
Both are done, and read-only Drive browse exists: a learner can search the files
the grant covers and page through results. Import now exists too. A selected file
is downloaded through the stored grant, written to quarantine, recorded with its
digest and an empty extraction version, then promoted to the library. A repeat
import of the same bytes returns the existing record, and changed bytes create a
second record rather than replacing the first, which is what keeps a later sync
from erasing a learner's corrections.

What the build does not do yet: no page is mapped to a lesson, concept or Course
Map edge; there is no sync or change detection; the library page lists and reads
but is not a page-by-page reader.

Recording a gap is cheaper than discovering it in a support ticket.

The Phase 1 evidence sheet, with the split verdict between controls met on local
evidence and live provider acceptance still owed, is
[`integrations-phase-1-gate.md`](integrations-phase-1-gate.md).
