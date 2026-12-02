# Reasoning Lab

The Reasoning Lab is a standalone practice surface for data-structures and
algorithms reasoning. It asks the learner to identify assumptions, choose a
counterexample or order the steps of a proof. It is not a study session and it
is not contest mode.

## What it does not touch

A submitted answer writes one row in `reasoning_attempts`. It does not write an
attempt in the learning-evidence table, award XP, move a concept's mastery,
change a streak, schedule a review or count toward a daily goal. The lab is
therefore safe to use as a warm-up or a diagnostic without changing the record
that the scheduler reads.

Reasoning Lab is a Mathua Plus capability. The server requires `reasoning_lab`
on `/api/reasoning/exercises` and `/api/reasoning/attempts`; a Free account gets
HTTP 403 before an exercise or attempt is served. An approved contributor
receives the capability without a subscription. The free learning loop is not
gated by it.

## Catalogue

The catalogue holds 24 exercises:

| Kind | Count | What the learner does |
| --- | --- | --- |
| Assumption identification | 6 | Select every condition that is necessary for the conclusion |
| Counterexample selection | 6 | Choose the example that satisfies the hypotheses and breaks the conclusion |
| Proof order | 12 | Put the steps in an order that respects every dependency |

Every exercise names one current concept and one of that concept's three
knowledge points. A test loads
`data/concepts/data_structures_algorithms.json` and
`data/lessons/kp/<concept>.json` and fails when the concept label or the KP
label drifts. Each exercise links to that concept in `/learn`, which is where
the assessed practice and the mastery record live.

The statements are original. Provenance on each exercise names the classical
result or textbook chapter the exercise is built on and records that the wording
was written for Mathua. The catalogue does not reproduce textbook prose.

The provenance field is not a legal opinion. Independent editorial and licensing
review of the source attributions remains an external sign-off before commercial
release; the code can keep the attribution present and tested, but it cannot
certify originality on the reviewer's behalf.

## Answer keys

The public exercise contains the prompt, the concept, the KP, the provenance and
the options or steps. It never contains the assumption roles, the counterexample
verdicts, the correct candidate id or the dependency edges. Those live only in
the private `Exercise` value on the server.

Options and steps are shuffled deterministically from the exercise id. The
shuffle keeps the served position from being the canonical order, but it is not
a secret: someone who knows the seed and the algorithm can reproduce it. Every
public option and step id is signed: it carries a random nonce and an HMAC over
the exercise, the nonce and the private id. The private id itself never leaves
the server. Because the nonce travels with the id, the server can resolve a
submission without keeping a per-serve mapping, and a guessed, reversed or
tampered id cannot be turned into a valid one. The private dependency edges
still name the private ids, and a submitted order is translated back before
grading.

The id key is derived from `JWT_SECRET` with a domain separator, so every
replica that shares the secret accepts the same ids. Without `JWT_SECRET`, local
development uses a random key and a restart invalidates old public ids; the
stored attempt and its verdict are unchanged. Production already requires a
shared `JWT_SECRET` for sessions.

## Grading

An assumption exercise uses the same balance as the proof contract:

- 100 points split across the necessary assumptions.
- A missing necessary assumption caps the score at 50.
- A sufficient but unnecessary assumption costs 5 points.
- An irrelevant assumption costs 10 points.
- Correct only at 100.

A counterexample scores 100 when the chosen example satisfies the hypotheses and
fails the conclusion. A hypothesis failure or a conclusion that still holds
scores zero, with feedback that says which one happened.

A proof order is valid when it places every step exactly once and respects every
dependency. The score is the fraction of dependencies respected, rounded down to
an integer. An unknown id, a duplicate id or a missing step scores zero. Any
topological order of the dependency graph earns full credit, so a proof with two
independent middle steps accepts both orders.

## API

All three routes require a signed-in account. A guest token is rejected with
403 because reasoning attempts belong to an account.

| Method and path | Purpose |
| --- | --- |
| `GET /api/reasoning/exercises` | List public exercises. Optional `kind` and `concept_id` filters. |
| `POST /api/reasoning/attempts` | Grade a submission and record the verdict. |
| `GET /api/reasoning/attempts` | Read the learner's recent verdicts and per-concept summary. |

The grade response carries the verdict, the score, the feedback and the attempt
id. It never carries the answer key or the dependency fields; the feedback names
a reversed pair in prose so the learner can act on it. A submission may include
`attempt_key`, an opaque client key. Repeating the same key returns the stored
attempt instead of writing a second row. The POST route uses the shared write
limiter, so a client cannot flood the table.

## Storage

`reasoning_attempts` exists in both the SQLite and Postgres schemas:

```sql
student_id, exercise_id, kind, concept_id, submission, attempt_key, score,
correct, feedback, created_at
```

The submission is stored in the catalogue's private ids so an operator can
score it with `reasoning.Replay` after a restart. The answer key is not stored
by the lab. `attempt_key` has a partial unique index per learner, so a retry
cannot create a duplicate row. The table is deliberately not cleared by
a progress reset: it is reasoning history, not learning evidence, and deleting
the account removes it through the foreign key.

## Accessibility

The proof-order control has no drag-only path. Every step carries Move up and
Move down buttons, the moved statement is announced in a live region, and focus
follows the step the learner acted on. The Reasoning Lab hides the shared
widget's Set aside control because every step in a catalogue item belongs to the
proof; leaving one out is an invalid submission and would only produce a
zero-score attempt.

On a narrow screen the selected exercise is first in the document and first on
screen, and selecting an exercise moves focus to its heading. The verdict panel
is a polite live region and receives focus when a result arrives. The Learn link
has a 44px touch target.

## Tests

- `internal/reasoning/reasoning_test.go` checks the 6/6/12 mix, concept and KP
  alignment, the absence of key material in public payloads, random signed ids,
  bare private-id rejection, tampered-id rejection, full and alternative
  topological orders, the binary-search illogical order, dependency violations,
  unknown and duplicate ids, assumption and counterexample scoring, the merge
  and union-find role corrections, the rank-size bound, the induction base cases
  and deep copying.
- `internal/storage/reasoning_test.go` checks the SQLite round trip, the
  idempotency key, the per-concept summary, the score range guard and the
  Postgres leg when `TEST_POSTGRES_DSN` is set.
- `internal/server/reasoning_test.go` checks the keyless public list, KP fields,
  proof grading through the API, bare option ids scoring zero, history
  recording, real bearer-token history scoping, idempotent retries, rate
  limiting and authentication.
- `web/next-app/test/reasoning.test.ts` checks the catalogue-to-widget mapping.
- `web/next-app/test/reasoningPage.test.tsx` checks the mobile document order,
  focus movement, result announcement and touch target.
- `web/next-app/e2e/reasoning.spec.ts` checks the 390x844 layout and focus.
- `web/next-app/test/nav.test.ts` checks that the lab is reachable for a
  signed-in learner and absent for a guest.

The final code and content review is recorded in
[`docs/audit/reasoning-lab-review.md`](audit/reasoning-lab-review.md). It records
the findings, the verification commands and the external sign-offs that remain
open.
