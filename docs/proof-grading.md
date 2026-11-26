# Proof grading: Stages 1 to 6

Status: counterexample selection and assumption identification implemented. Contracts, validation and scoring live in
`internal/proof`; the grader is reachable as `GradingProof` through the type router, and the
engine resolves a grading type per item. Exactly one concept, `topo.brouwer`, is opted into
`proof` and mixes assumption identification, counterexample selection and `proof_order`. Learn, review,
the routine quiz, the timed quiz and the goal diagnostic all carry the public payload and
render the matching control; the admin lab does the same through an opaque server-side
reference. The active-session row persists the served item grading type, and no other concept
is opted in.

Structured proof grading is not free-form proof verification. Every item here is a
selection or an ordering over a finite set of statements the item itself supplies. Nothing
in this design reads prose, infers lemmas or judges a proof the learner writes.

## 1. Two structures

An item has a public payload the learner sees and a private answer key the grader holds.
The public payload never contains required answers, dependency graphs, verdicts or weights.

### Public payload

```json
{
  "v": 1,
  "kind": "proof_order",
  "prompt": "Order these steps into a proof that the sum of two even integers is even.",
  "steps": [
    {"id": "s1", "statement": "Let a = 2m and b = 2n."},
    {"id": "s2", "statement": "Then a + b = 2(m + n)."},
    {"id": "s3", "statement": "A prime is divisible only by one and itself."}
  ],
  "assumptions": [],
  "candidates": []
}
```

Every id is unique across the `steps`, `assumptions` and `candidates` namespaces, because a
submission names ids without a namespace. The prompt is non-empty. Unknown fields are
rejected, the document is capped at 16 KiB, and trailing data is an error.

### Private answer key

```json
{
  "v": 1,
  "kind": "proof_order",
  "required_steps": ["s1", "s2"],
  "dependencies": [{"from": "s1", "to": "s2"}],
  "distractors": ["s3"],
  "required_assumptions": [],
  "candidates": [],
  "points": {"selection": 40, "order": 60}
}
```

The key is serialised into the existing `expected_answer` column and stays server-side. It
is self-contained: a grader needs the public payload only to render, never to score.

`points` is optional. When absent the default budget for the kind applies: `selection 100`
for `proof_steps`, `selection 40` and `order 60` for `proof_order`, `assumption 100` for
`assumption`, `counterexample 100` for `counterexample`. When present, exactly the fields
for that kind must be non-negative and total 100, with every other field zero.

## 2. Submission schemas

Each kind has one shape, versioned with the same `v`.

```json
{"v": 1, "kind": "proof_steps", "selected": ["s1", "s3"]}
{"v": 1, "kind": "proof_order", "order": ["s1", "s2"]}
{"v": 1, "kind": "assumption", "selected": ["a1"]}
{"v": 1, "kind": "counterexample", "candidate_id": "c1"}
```

`proof_order` submits a sequence, not a set. Distractors may appear in `order`, because the
learner chooses from the whole step list; a distractor in the sequence costs points under
the same rule as a distractor in `proof_steps`, and the grader never silently drops a
submitted id.

The counterexample submission is a candidate id only. The learner never submits or
influences `hypotheses_hold` or `conclusion_holds`; those verdicts come from the key.

## 3. Validation

Validation runs before scoring and classifies every failure.

### Public payload

- Version is 1, the kind is known, the prompt is non-empty.
- Step ids are non-empty and unique, and no id is shared across the three namespaces.

### Answer key

- Version and kind match the public payload.
- `required_steps` is a non-empty subset of the payload steps. The same holds for
  `required_assumptions` over the payload assumptions.
- `distractors` are payload steps and are disjoint from `required_steps`.
- `proof_steps` carries no dependencies. An assumption key does not use dependencies, and any
  present are ignored.
- `proof_order` dependencies: every endpoint is a required step, no step depends on itself,
  no duplicate edge, and the graph is acyclic under a Kahn topological sort. Every required
  step is present in the payload by construction.
- `counterexample` has exactly one verdict per payload candidate, each naming an offered
  candidate, and at least one candidate with `hypotheses_hold` true and `conclusion_holds`
  false.
- Points are valid as described above.

### Submission

- Version and kind match.
- `proof_steps` and `assumption` use `selected`; `proof_order` uses `order`;
  `counterexample` uses `candidate_id` referring to a payload candidate.
- A field belonging to another kind is an error.
- An empty selection or order is a valid, zero-scoring attempt.
- Unknown ids and duplicate ids are submission errors.

### Error mapping

| Condition | Result |
| --- | --- |
| Malformed public payload or key | `Unavailable` |
| Missing dependency endpoint, self-dependency, duplicate edge, cycle | `Unavailable` |
| Points invalid or not summing to the denominator | `Unavailable` |
| Missing or unknown required id in the key | `Unavailable` |
| Malformed learner submission | `Incorrect`, zero |
| Unknown or duplicate learner-selected id | `Incorrect`, zero |
| Field from another kind | `Incorrect`, zero |

`ErrInvalidKey` marks content problems and must map to `Unavailable` so a broken key is
never recorded as a learner miss. `ErrInvalidSubmission` marks an attempt and scores zero.
At the HTTP hosts this is enforced when the served item or its concept is declared proof: the
study path returns `ungraded`, the routine quiz and the goal diagnostic return 503 before
recording an attempt, and the timed quiz releases its claim instead of scoring the item.

## 4. Scoring

Scores are integer points out of 100. `Correct` is `points == 100`. `Score` is
`points / 100` and is the only float, produced at the existing `grader.Result` boundary.

Notation: `R` required steps, `S` selected required steps, `D` selected distractors,
`edges_ok` satisfied dependency edges, `edges_all` dependency edges, `A` required
assumptions, `Ra` correctly selected assumptions, `M` missing required assumptions,
`W` selected decoy assumptions.

```
proof_steps:  points = clamp(0, 100, (100 * S) / R - 10 * D)

proof_order:  selection = (40 * S) / R
              order     = edges_all == 0
                            ? (S == R ? 60 : 0)
                            : (60 * edges_ok) / edges_all
              points    = clamp(0, 100, selection + order - 10 * D)

assumption:   base    = (100 * Ra) / A
              capped  = M > 0 ? min(base, 50) : base
              points  = clamp(0, 100, capped - 20 * W)

counterexample: points = 100 when the selected candidate has hypotheses_hold true
                        and conclusion_holds false, otherwise 0
```

Division is integer division. The zero-edge rule gives full order credit only when every
required step is present, so an empty submission scores 0 even when no dependencies exist.
Only dependency edges are checked, so every topological order of the required steps earns
full order credit. A step that is missing skips its incident edges: those edges stay in
`edges_all` for the order fraction, so they earn no order points, but they are not counted as
violations and the feedback reports the checkable count separately.

An assumption item caps at 50 when a required assumption is missing: the structure can be
right while a hypothesis is absent, and that is never full credit.

### Assumption roles

An assumption key may instead carry one private role per offered assumption:

- `necessary`: removing it makes the claim fail. These are the only assumptions that earn
  selection credit.
- `sufficient_unnecessary`: it makes the claim true but is stronger than the claim requires.
  Selecting it is not a missing assumption; it costs 5 points and the feedback says it is
  stronger than needed.
- `irrelevant`: it has no bearing on the claim. Selecting it costs 10 points.

A necessary assumption the learner leaves out is a **missing assumption**. It reduces the
necessary-selection fraction and caps the item at 50, so an incomplete selection can never earn
full credit. The roles never travel to the client. The grader computes

```
points = clamp(0, 100, (100 * necessary_selected) / necessary_total
                         - 5 * sufficient_selected
                         - 10 * irrelevant_selected)
```

and caps at 50 when a necessary assumption is missing. `Correct` is still only `points == 100`.
Partial assumption credit is a miss: no XP, no streak, no mastery or progression.

## 5. Edge-case matrix

| Case | Expected |
| --- | --- |
| Empty submission, any kind | 0 |
| All required steps, one dependency reversed | 40 (order component lost) |
| All independent steps in an alternative order | 100 |
| One required step missing, no dependency edges | 20 |
| Every required assumption plus one decoy | 80 |
| Valid counterexample candidate | 100 |
| Hypotheses hold and conclusion holds | 0 |
| Zero required steps in the key | `Unavailable` |
| Cyclic dependency graph | `Unavailable` |
| Duplicate or unknown submitted id | 0 as a learner attempt |

The Stage 1 test table freezes the same expectations and asserts that each fixture is
structurally valid, so Stage 2 cannot drift from this document without a failing test.

## 6. Limits

- The pilot scores structured selections against a private rubric. It is not a general measure
  of theorem-proving ability and must not be presented as equivalent to independently
  constructing a proof.
- Structured items only: selection, ordering, assumption identification and a finite
  counterexample choice.
- No free-form proofs, no prose, no user-defined objects or expressions.
- A correct proof expressed with statements the item does not offer cannot be submitted. The
  ordering item grades ids, so an unlisted id makes the submission invalid and scores zero.
  Rewriting the proof in the learner's own words is outside this structured format, not a
  partial-credit case.
- Counterexample candidates are finite and carry structured verdicts; the item author
  decides the verdicts, not the learner.

## 7. Stage 3 integration

### The persisted envelope

The private key is only meaningful against the payload it was authored for: every id in the
key names an id in the payload, and validating one without the other cannot detect a
mismatched pair. Both therefore travel as one document, `proof.Envelope`:

```json
{"v":1,"public":{...},"key":{...}}
```

It is stored in the question's `expected_answer` text, which is already server-side and
already reaches `GradeAnswer`. No schema change is needed. `ParseEnvelope` is strict, and
`ValidateEnvelope` checks the payload and then the key against it.

### Routing

`GradingProof` is one case in the type router. `internal/proof` imports no grading code and
the grader imports it, so there is no cycle and the numeric, exact and SymPy paths are not
touched.

| Outcome | Result |
| --- | --- |
| Unreadable or inconsistent envelope | `Unavailable`, feedback names the unreadable key |
| Malformed or unknown submission | Zero-score attempt, never `Unavailable` |
| Valid submission | Key score; `Correct` only at the full budget |

### Grading type resolution

An item's grading type is resolved in this order:

1. `Problem.GradingType`, when the generator set it;
2. the concept's `grading_type`;
3. `numeric`.

`GradeAnswer` keeps its signature and always starts at step 2. `GradeAnswerForItem` carries
the item type and starts at step 1. A `GradedGenerator` still takes precedence over both,
exactly as before.

The session-based study path stores the served item's type beside its expected answer and
uses it at grading time. Scaffold subgoals clear the override, because a subgoal is graded as
its own item and not as the parent problem.

The anchor-based study path and the quiz path never hold the original `Problem` pointer at
grading time, but both carry the served item's grading type: the study anchor persists it and
the quiz handler reads it from the served problem before grading. A persisted proof envelope
also identifies itself by its `key` field, and the engine routes such a document to the proof
grader even when no type was threaded to it. That is a backstop behind the explicit type, not
a replacement: grading an envelope numerically would mark a correct proof wrong because of an
authoring omission.

### The key never reaches the client

`AnswerResult.ExpectedAnswer` reveals the answer after grading, and attempt history and the
share report reveal it later. For a proof item the stored value is the envelope, so every
one of those surfaces passes through `engine.RedactExpectedAnswer`, which returns an empty
string for any JSON object carrying a `key` field and the value unchanged otherwise. The
check reads the document rather than the grading type, so an item-level override cannot slip
past a path that was not handed the item type. Numeric, exact and symbolic reveals are
byte-identical to their previous values.

### Known limit

The durable active-session row stores the served item grading type in
`active_sessions.item_grading_type`, with an empty value meaning the concept fallback. SQLite
and Postgres both migrate existing rows to the empty value, and a rehydrated session restores
the type before grading. The envelope backstop remains as a second line of defence. A mixed
concept therefore survives a process restart with the correct grader.

## 8. Compatibility and gates

Numeric tolerance, `internal/exact`, SymPy and every current generator stay unchanged.
Proof items add a kind, a payload and a grader; they change no existing result.
`internal/engine/grading_snapshot_test.go` freezes the pre-integration results of numeric and
exact grading, including `1/3` against `0.3333333333` and equivalent exact fractions, and
fails if any of them moves.

| Stage | Content | Gate |
| --- | --- | --- |
| 1 | Contracts, validation, submission schemas, scoring specification, tests | This document and `internal/proof` reviewed |
| 2 | Pure Go grader for one kind, deterministic scoring, unit tests | Stage 1 approved |
| 3 | `GradingProof`, per-item grading type on `Problem`, loader and audit support, engine routing | Stage 2 approved |
| 4 | One `proof_order` pilot concept rendered and graded end to end | Stage 3 approved |
| 5 | Counterexample selection on the same concept, mixed with proof_order | Stage 4 approved |
| 6 | Assumption identification with private logical roles | Stage 5 approved; this document |

A partial proof score travels in the live answer response (`score`), and the grader's
statement-level feedback travels with it. The durable attempt row records correctness, the
learner's submission and the generator explanation; it has no score or grader-feedback column,
so attempt history and moderation reports do not show the fraction. Recording it durably needs
a schema change and is deferred. A partial score is not a mastery increment: the attempt is
recorded as a miss, awards no XP, resets the streak and never advances progression.

## 9. The proof pilot

- **Concept.** `topo.brouwer`, the Brouwer fixed point theorem. The concept record in
  `data/concepts/topology.json` declares `"grading_type": "proof"`, so the engine reaches the
  proof grader through the ordinary concept fallback.
- **Items.** `internal/generator/topology/proof_brouwer.go` mixes three kinds on the one proof
  concept. The hypotheses variant is assumption identification: finite dimension, closedness,
  boundedness, continuity and the self-map property are necessary, a contraction or isometry
  is sufficient but unnecessary, and connectedness, injectivity and completeness are
  irrelevant. The open-disk
  variant is counterexample selection: it offers one map that satisfies the hypotheses and has
  no fixed point, alongside candidates that hold the conclusion or fail the hypotheses. The
  retraction variant is `proof_order`, with a dependency graph built from logical necessity, so
  every topological order is a valid proof and earns full credit. Each key keeps its roles,
  verdicts or canonical order server-side.
- **Per-item generalisation.** `abstract.field.extension` and `prob.bayes.conjugate` remain
  numeric and exact concepts respectively. Each serves one structured item at KP2 and keeps numeric items on the other
  knowledge points, so the override is per item rather than a concept-wide opt-in. The durable
  session column stores the served type and restores it after a restart.
- **Transport.** The practice and session payloads carry `proof`, a public payload copied out
  of the stored envelope. The lab carries `proof` plus an opaque `proof_ref`; a reference is
  bound to its originating concept, expires after an hour and is rejected with 403 when
  presented under another concept. A request carrying both `expected` and `proof_ref` is
  rejected. No response carries the envelope.
- **Hosts.** Learn (`LearnStepper`), review (`ReviewHost`), the routine quiz (`QuizHost`), the
  timed quiz (`TimedQuizHost`) and the goal diagnostic (`DiagnosticStep`) render
  `components/proof/ProofInput.tsx`, which dispatches to the order control, the
  counterexample radio group or the assumption checkbox group. The order control is keyboard-first and non-drag: Move up, Move down,
  Set aside and Include, with an `aria-live` announcement and focus restoration.
- **Reports.** A proof report carries no expected answer from the browser. Replay first recovers the envelope from the attempt row for the
  report's session and concept. Real Learn
  reports carry no session id and quiz reports carry the quiz session, while the attempt is
  stored under the study session, so replay also searches the reporter's recent attempts for
  the concept and accepts only rows that stored a proof envelope. If none matches, replay
  returns a 400 instead of grading against an empty key.
