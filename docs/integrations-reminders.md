# Integrations reminders

This page lists work only a person can finish. It is the list of things the code
cannot prove by itself. Each item names the evidence that closes it.

## Before a live provider can be used

1. **Register the Google OAuth client and consent screen.** Create a client in
   Google Cloud, then set three variables:
   - `INTEGRATIONS_GOOGLE_CLIENT_ID`
   - `INTEGRATIONS_GOOGLE_CLIENT_SECRET`
   - `INTEGRATIONS_GOOGLE_REDIRECT_URL`, pointing at
     `/api/integrations/google/callback` on the deployment host.

   Request the `drive.file` scope only. Complete the consent-screen review.
   This is live acceptance item 1 in
   [`integrations-phase-1-gate.md`](integrations-phase-1-gate.md).

   For OneDrive, register a Microsoft Entra application, then set
   `INTEGRATIONS_ONEDRIVE_CLIENT_ID`,
   `INTEGRATIONS_ONEDRIVE_CLIENT_SECRET` and
   `INTEGRATIONS_ONEDRIVE_REDIRECT_URL`, ending
   `/api/integrations/onedrive/callback`, and grant `Files.Read` as a delegated
   permission. It is the narrower scope: `Files.Read.All` is not requested.

   For Classroom, register a client (the Drive client may be reused) and set
   `INTEGRATIONS_CLASSROOM_CLIENT_ID`,
   `INTEGRATIONS_CLASSROOM_CLIENT_SECRET` and
   `INTEGRATIONS_CLASSROOM_REDIRECT_URL`, ending
   `/api/integrations/classroom/callback`. Enable the Google Classroom API in
   the project and request `classroom.courses.readonly` and
   `classroom.coursework.me.readonly`. Do not add a Drive scope: the Classroom
   surface lists titles and does not download attachments.

   For Canvas, create a developer key in the institution's Canvas instance and
   set `INTEGRATIONS_CANVAS_BASE_URL` to the school host only (for example
   `https://school.instructure.com`), plus
   `INTEGRATIONS_CANVAS_CLIENT_ID`,
   `INTEGRATIONS_CANVAS_CLIENT_SECRET` and
   `INTEGRATIONS_CANVAS_REDIRECT_URL`, ending
   `/api/integrations/canvas/callback`. Canvas OAuth2 has no scope list, so the
   developer key decides what the token may read; keep it read-only. A base URL
   with a path, query or fragment is a startup error.

2. **Commission the Phase 7 evidence.** Book an external penetration test
   against a deployed surface, and plan a production-shaped load run with a
   provider outage injected. Both are owed in
   `docs/integrations-phase-7-gate.md` and neither can be produced from this
   repository.

3. **Register the credential keys.** Create a key directory outside the web
   root and the database backup:
   ```
   umask 077
   mkdir -p /var/lib/mathua/credentials
   head -c 32 /dev/urandom > /var/lib/mathua/credentials/v1.key
   chmod 600 /var/lib/mathua/credentials/v1.key
   ```
   Set `MATHUA_CREDENTIAL_KEY_DIR` and `MATHUA_CREDENTIAL_KEY_VERSION=1`. Back
   the directory up separately and test a restore. A database backup alone
   cannot recover a token.

4. **Choose the key boundary for production.** The file keyring is a single-host
   secret boundary. A managed deployment should mount it from a secret manager
   or replace it with a KMS wrapper behind the same `KeyProvider` interface. The
   ciphertext format does not change.

## Live acceptance still owed

These runs need a real account, a real bucket or a real deployment. No local test
substitutes for them.

- One live Drive browse and one live import, checking the stored digest against
  the provider file.
- One live OneDrive browse and one live import through Graph, confirming the
  base64url item id never reaches the provider as a path.
- One reconnect that keeps the refresh token, then one forced expiry that renews
  it through `Manager.AccessToken`.
- The blob isolation matrix against a real S3-compatible bucket (MinIO, R2 or
  S3), not the in-process fake.
- Postgres parity against the deployment database with `TEST_POSTGRES_DSN` set.
- The pause file exercised on the deployment host, confirming provider actions
  answer 503 and the catalog reports paused.

## Decisions that block a build

- **Background-read notifications.** A background read can finish after the
  learner leaves the page. The learner notification pipeline now handles review,
  study, milestone, inactivity and direct-message notices through in-app and
  email channels, with push available when configured. No integration
  background read sends a notification yet. Decide which events are worth
  sending and which channel carries them before that build starts.
- **Public provider catalog.** A second and third provider follow the same
  pattern as Google. The order matters less than the review: each new scope is
  a new consent sentence.

## Deliberately not built

- The assistant has no write tool. It can propose a change, and only the learner
  can approve it on `/approvals`. Adding a write tool needs a separate review.
- No page-image evidence on a course map. The map cites the extracted text and
  its version.
- No notification when a proposal or a background read finishes. That waits on a
  channel choice, recorded above.
