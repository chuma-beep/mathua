# Integrations Phase 7 gate

Status: PARTIAL. The controls this repository can prove have evidence. The items
that need an outside party, a real provider or a production environment are
listed as owed, not as passed. This document is the published matrix the threat
model's Phase 7 gate asks for, with the limitations stated rather than implied.

## Gate items

| # | Requirement | Status | Evidence |
|---|---|---|---|
| 1 | External penetration test findings resolved or accepted with an owner | owed | No external test has run. The threat model carries the owner column, so a finding has a place to land. |
| 2 | Parser fuzzing and malicious corpus clean for the agreed bounds | met | Two fuzz targets. `FuzzText` in `internal/extract/hardening_test.go`: 1,010,598 executions in 15 seconds. `FuzzExtract` in `internal/coursemapper/hardening_test.go`: 1,192,904 executions in 12 seconds. Neither produced a panic or a result over its limits. `TestHostileDocumentsAreRefusedOrBounded` covers seven hostile extractor shapes and `TestHostileCourseDocumentsAreRefusedOrBounded` covers eight hostile Course Mapper containers. |
| 3 | Load and provider-outage tests pass | partial | Outage: `TestProviderOutageFailsBounded` proves a 502 with a recorded `provider_failed` reason and no secret in the body. Bounded failure: `TestDriveListRespectsTheClientTimeout`, `TestDriveListRespectsTheCallerDeadline` and `TestTokenRefreshRespectsTheCallerDeadline` prove a hung provider returns control in tens of milliseconds. Concurrency: `TestConcurrentDocumentReadsStayStable` runs sixteen simultaneous library reads. Throughput: `BenchmarkTextMarkdown`, `BenchmarkTextDOCX` and `BenchmarkDriveList` report per-operation cost. None of this is a production load test. |
| 4 | Google and Microsoft verification evidence recorded | owed | No client is registered. See `docs/integrations-reminders.md`. |
| 5 | Incident runbook and kill-switch drill complete | met (drill at code level) | `docs/integrations-incident-runbook.md`; `TestKillSwitchPausesProviderAccessWithoutRestart`, `TestPausedCallbackKeepsItsState`, `TestKillSwitchFollowsTheFile`, `TestKillSwitchFailsClosedWhenTheFilesystemFails`. |
| 6 | Final PASS, PARTIAL or FAIL matrix published with evidence | this document | PARTIAL, with the two owed items named below. |

## What parser fuzzing actually proved

The target calls `extract.Text` with arbitrary bytes and an arbitrary declared
content type, under a small `Limits`. Two invariants are asserted on every
execution: no panic, and a result never larger than the limits it was given.

The corpus covers a truncated PDF, a PDF past the page limit, a DOCX container
without `word/document.xml`, a DOCX body with fifty thousand paragraph runs,
Markdown of a single 200 KiB line, plain text that is really binary and Markdown
made of nested angle brackets.

One real defect surfaced while writing it. A caller could declare `text/plain`
for bytes that were not text, and a NUL or other control byte travelled into the
stored page and the citation. `extractText` now checks the bytes against the
declared type with `textSafe` and answers `ErrUnsupported`. A declared type is
evidence, not a promise.

The fuzz corpus that Go collected lives in the build cache. No failing input
was found, so nothing is committed under `testdata`.

## What the outage check proves

A provider that fails is a 502 rather than a hang, an empty list or a leaked
error body. The audit trail records one `integration.browse` with outcome
`failed` and reason `provider_failed`, which is the same event a 403 produces
with a different reason. The check does not simulate a slow provider or a
partial network failure; those need a fault-injecting proxy, which is a
deployment exercise.

## What the numbers say

Measured on one machine, not extrapolated:

| Operation | Cost | Notes |
|---|---|---|
| Markdown extraction, 10 KiB | 178 us | 57 MB/s |
| DOCX extraction, 100 sections | 463 us | zip overhead dominates at this size |
| Drive page, 100 files | 180 us | loopback HTTP and JSON decode, not provider latency |

The useful conclusion is that parsing and metadata are cheap next to network latency and model calls, so a background worker is sized by provider round trips and not by CPU. The numbers are a sizing input and nothing more: they say nothing about a thousand concurrent learners on a small host, which is the run still owed.

## The drill

The runbook is procedural and follows the STE subset, and `scripts/check_ste.py`
now lists it, so it cannot drift into a register an operator cannot follow under
pressure. The drill is the four Go tests named above, run before the gate and
again after any change to the switch. A production drill needs a host, the pause
file path and a real provider grant, which is why the drill is recorded at code
level and the host run stays owed.

## Owed, with the reason

| Item | Why it is owed | Where it is tracked |
|---|---|---|
| External penetration test | Needs a tester and a deployed surface | Item 1 above |
| Google and Microsoft verification | Needs registered clients and provider review | `docs/integrations-reminders.md` |
| Production load test | The benchmarks measure one operation, not a deployment under traffic | Item 3 above |
| Real S3-compatible bucket run | The adapter is proven against an in-process fake | Phase 0 and Phase 1 gates |
| Postgres parity run | `TEST_POSTGRES_DSN` is unset here; the gated tests skip | Phase 0 gate |
| Automated key rotation pass | `Vault.Rotate` re-seals one record and has no operator command | Runbook, rotation section |
| Notification channel | Needs a product decision before any channel is built | Reminders |
| Provider polling for changed files | Detection happens only when the learner imports again | Phase 1 gate |

## Decision

Phase 7 does not pass as a whole, and it cannot pass from inside this
repository. Two of its six items are met on evidence, one is partial, two wait
on an external party and the sixth is this matrix. That is the honest position:
the code-side hardening is done, the parser boundary is fuzzed, the outage path
is bounded and the runbook exists, while the penetration test, the provider
verification and a production load run remain owed.

No later phase depends on Phase 7, because Phase 7 is the last one. The
integrations surface stays dark by default until the owed items have evidence.
