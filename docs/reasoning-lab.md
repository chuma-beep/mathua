# Reasoning Lab

The Reasoning Lab is a standalone practice surface for mathematical argument. A
learner identifies the assumptions behind a theorem, chooses a counterexample or
orders the steps of a proof. It is not a study session and it is not contest
mode.

## What it does not touch

An answer writes one `reasoning_attempts` row. It writes no learning-evidence
attempt, awards no XP, moves no mastery, touches no streak, schedules no review
and counts toward no daily goal. The lab is therefore safe as a warm-up or as a
diagnostic of argument, because it cannot change the record the scheduler reads.

## Plus capability and the Free sampler

The full lab is a Mathua Plus capability. The server checks the resolved plan on
both `/api/reasoning/exercises` and `/api/reasoning/attempts`, so a hidden button
cannot unlock it.

A signed-in Free account is not refused outright. It receives three sampler
exercises, one per kind, and may answer only those. The response marks the set
with `is_sampler` and reports `locked_total`. The page shows the sampler with a
banner that names the size of the full catalogue and links to `/upgrade`.
Submitting any other exercise id returns 403. Guests are rejected and asked to
create a free account, because an attempt has to belong to somebody.

## The catalogue

The catalogue holds 150 exercises across the eight corpus domains that carry
drills. Every exercise is mapped to a concept and to one of that concept's three
knowledge points, and a test loads each domain's concept file and KP shard and
fails when either label drifts.

| Domain | Exercises |
| --- | --- |
| Data structures and algorithms | 24 |
| Calculus I | 18 |
| Calculus II | 18 |
| Linear algebra | 18 |
| Discrete mathematics | 18 |
| Probability theory | 18 |
| Real analysis | 18 |
| Abstract algebra | 18 |

By kind, that is 48 assumption identification exercises, 48 counterexample
selection exercises and 54 proof-order exercises.

Assumption identification asks the learner to select every condition the claim
needs. An option is necessary when removing it admits a counterexample, and
sufficient but unnecessary when it is stronger than the claim requires.
Counterexample selection offers four candidates: exactly one satisfies the
hypotheses and breaks the conclusion, at least one fails the hypotheses and at
least one satisfies both. Proof order uses four to six steps with an acyclic
dependency graph, and the grader credits every topological order rather than one
memorised sequence.

Statements, options and steps are original. Provenance names the classical
result or textbook chapter the exercise is built on and records that the wording
was written for Mathua. That provenance is not a legal opinion, and independent
editorial and licensing review remains external sign-off before commercial
release.

## Answer keys and explanations

The public exercise carries the prompt, concept, knowledge point, provenance and
options or steps only. Assumption roles, counterexample verdicts, the correct
candidate id, the dependency edges and the explanation stay in the private
server-side exercise. Options and steps are shuffled deterministically from the
exercise id, and public ids carry a random nonce and an HMAC over the exercise,
the nonce and the private id. The private id never leaves the server.

The explanation is two to four sentences of mathematics: why the counterexample
works, which assumption was overstrong, or why each dependency is needed. It is
returned when the answer is correct, and also when the learner has already made
two attempts at that exercise, so a stuck learner is never left without the
reason. A first miss does not reveal it.

## The queue

`GET /api/reasoning/exercises` accepts `domain`, `kind`, `concept_id` and
`mode=recommended`. `GET /api/reasoning/index` is public and returns counts only,
so Learn, the concept view and Course Mapper can link to `/reasoning?concept=`
only where drills exist.

`GET /api/reasoning/attempts` returns recent attempts, a per-concept summary and
a `by_exercise` rollup with `attempts`, `best_score`, `last_score`, `solved`,
`last_attempted_at` and `needs_review`.

`needs_review` is a plain spacing rule computed from the attempt history, with
no schema change: a miss stays due until it is solved, and a solved exercise
returns after three days, then ten, then thirty.

`mode=recommended` orders the visible exercises by the learner's own state:

1. due for review, because a missed or overdue item is the cheapest win;
2. unsolved and named in a confirmed Course Mapper map;
3. unsolved and present in active concept progress;
4. the remaining unsolved exercises;
5. solved exercises that are not yet due.

Within a rank the order is domain, kind and id, so the queue does not reshuffle
between requests.

## The page

`/reasoning` filters on three axes: queue status (Recommended, Needs review,
Unsolved, Solved or All), domain and kind. Each row names its domain, kind, title
and a plain status tag of Solved, Retry, Due or New, with the best score so far.
Prompt, feedback and explanation render through the same KaTeX component as the
rest of the app.

Deep links are read on load: `?exercise=` preselects an exercise,
`?concept=` filters to one concept with a visible reset chip, `?domain=` sets the
domain and `?mode=recommended` opens the queue. Learn and the Course Mapper rows
show `Practice reasoning (N)` when the concept has drills.

After a correct answer the explanation appears with a Next exercise button that
advances to the next unsolved or due item in the current list and moves focus to
the exercise heading. The existing accessibility guarantees remain: keyboard
ordering, a live region for the verdict, 44px touch targets and mobile
detail-first order.

## Storage

Attempts live in `reasoning_attempts`, keyed by student, exercise, kind and
concept, with the replayed submission and an optional idempotency key. The
rollup and the review rule are computed from that table on read, so the lab adds
no scheduler state and no mastery row.
