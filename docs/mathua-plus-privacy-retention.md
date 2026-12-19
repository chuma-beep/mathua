# Mathua Plus privacy and retention

Status: implemented controls plus a retention proposal updated 2026-12-19. Not
a legal opinion and not a claim of GDPR, NDPR or other compliance.

## Data classes

| Data | Where | Purpose | Current deletion |
|---|---|---|---|
| Uploaded PDF/DOCX | `course_documents.original` | extraction for this learner | document delete, account delete |
| Extracted JSON | `course_documents.extracted_json` | review and mapping | document delete, account delete |
| Course map and topics | `course_maps`, `course_topics` | review, diagnostic, plan | map delete, document delete, account delete |
| Diagnostic result | `course_mapper_diagnostics` | scope and plan | document delete, account delete |
| Plan and revisions | `course_plans`, items, revisions | schedule and history | map delete, account delete |
| Learner corrections | `course_topics` | preserve the learner's review | map/document/account delete |
| Contributor record | `contributors`, `contributor_audit` | access evidence and audit | account deletion detaches and revokes; record kept for audit |
| Billing subscription | `billing_subscriptions` | entitlement source and paid-through date | account deletion is refused while `active`, `trialing` or `past_due`; after cancellation, account delete removes the subscription row |
| Billing events | `billing_events` | idempotency and audit | retained after account deletion for dispute and audit; no automatic deletion job |
| Billing transactions | `billing_transactions` | provider-reported payments, refunds, chargebacks, fees and earnings | retained after account deletion for financial audit and disputes; no automatic deletion job |
| Product events | `product_events` | first-party product analytics | account delete removes |
| Session and auth | existing tables | sign-in and security | existing account delete |

## Implemented controls

- Every Course Mapper query filters by the authenticated student id.
- A row owned by another learner returns 404.
- No route serves an uploaded document by public URL.
- Course Mapper responses send `Cache-Control: private, no-store` and
  `Pragma: no-cache`.
- Document deletion cascades to map, topics, plan, items, revisions and
  diagnostic references.
- Map deletion removes the map and derived rows while keeping the uploaded
  document.
- Account deletion is refused with 409 while a subscription is `active`,
  `trialing` or `past_due`; the learner must cancel first. After cancellation,
  account deletion removes learning data, entitlement rows and the subscription
  row. It detaches and revokes a contributor record instead of deleting the
  audit evidence.
- `billing_events` and `billing_transactions` are retained after account
  deletion for dispute handling and financial audit. `billing_transactions`
  stores provider transaction ids, amounts, provider fee and earnings, status
  and timestamps, with no card data and no raw provider payload.
- Uploaded text is not written to application logs or product events.
- No OCR service receives an uploaded document. Course Mapper AI assistance is
  off unless the operator enables AI.
- When it is on, the first mapping pass sends a compact structural digest of at
  most 18 KiB: the first pages, the table of contents and the unit headings. It
  never sends the file, the original bytes, the learner id or the full
  extraction. The provider contract requires zero data retention, so the
  request is not stored or used for training, and `AI_ZDR_CONFIRMED` records the
  operator's confirmation of that contract.
- The match assistant behind **Ask AI for a better match** sends only the
  selected line, its section heading, the course title and a shortlist of
  candidate concept labels.
- Every AI request is classified as pseudonymous. A provider failure, a quota
  limit or a missing key falls back to the deterministic lexical mapper, and the
  map records which path produced it.

## Retention proposal

These periods are proposals for owner and counsel approval. They are not
implemented as an automatic job in this build.

| Data | Proposed retention | Reason |
|---|---|---|
| Original document | 90 days after last access, or until deleted | long enough for a term, short enough to limit exposure |
| Extracted JSON | same as the document | derived from the same content |
| Map, topics, plan, revisions | until the learner deletes the course or account | the plan is useful across a term |
| Diagnostic result | until map deletion or account deletion | bound to the map |
| Billing subscription | 7 years after account closure or as tax law requires | financial record |
| Billing events | 7 years, or provider/audit requirement | dispute and reconciliation |
| Billing transactions | 7 years, or tax/provider requirement | payment, refund and chargeback audit |
| Contributor record and audit | life of the programme plus 7 years | evidence of a grant and revocation |
| Product events | 24 months | product reporting, not learner history |
| Application logs | 30 days | incident response, no document content |

No automatic deletion job is enabled. A future job must be idempotent, must not
delete an active plan, and must write an audit outcome. A failed run must not
delete partial data.

## Open policy questions

- Does keeping billing event and billing transaction history after account
  deletion conflict with the deletion promise? A tax or dispute obligation may
  require it; counsel must decide.
- Does keeping contributor identity after account deletion require a separate
  notice and a lawful basis?
- Should a learner be able to export extracted text before deletion?
- Which retention period applies to a deleted document that is still referenced
  by an active plan? The current implementation deletes the plan with the map.
- Are uploaded documents education records under FERPA if a school later uses
  Mathua? That is a separate institutional question.

## Operations

- Backups must be encrypted and access-controlled. A restore test is required
  before launch.
- Support must never ask for a full card number or a password.
- Incident response must preserve `billing_events`, `billing_transactions` and
  `contributor_audit` while limiting access to uploaded documents.
- Secret rotation is documented in `docs/mathua-paddle-integration.md`.
