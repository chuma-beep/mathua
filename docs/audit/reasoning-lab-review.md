# Reasoning Lab final review

Date: 2026-11-27
Scope: the complete uncommitted Reasoning Lab change set on
`feat/academic-depth-m1`, including modified and untracked files.

This is an internal code and content review. It is not a commercial approval,
not a legal opinion and not a substitute for an independent pedagogical review.

## Code review

Result: no critical or high defect remained after the corrective package.

The review checked the full diff, not only the corrective summary. It covered
the catalogue, public-id signing, request handling, storage, migrations, the
server routes, the frontend page, the shared proof widgets, navigation, tests
and documentation.

Findings closed during this review:

- `internal/reasoning/exercise.go`: corrected the id-key comment. The key is
  derived once per process from `JWT_SECRET`, or generated randomly when the
  secret is absent. The earlier comment said only that it was generated once per
  process.
- `internal/storage/migrate.go`: corrected the answer-key comment. The key never
  leaves the server process; the earlier wording said it lived only for one
  request.
- `internal/server/reasoning.go`: an `attempt_key` that was already used for a
  different exercise now returns 409 instead of returning the other exercise's
  stored verdict.
- `internal/reasoning/exercise.go`: duplicate dependency edges are now rejected
  at catalogue validation, so a future authoring mistake cannot inflate the
  order denominator.
- `internal/reasoning/catalogue.go`: the merge-sort and quicksort proofs now put
  the base case before the induction hypothesis. The previous dependency set
  accepted a base case stated immediately before the conclusion. That order is
  logically valid but reads as an afterthought.
- `internal/reasoning/catalogue.go`: the comparison-sorting lower bound now
  names `n` distinct keys, so the `n!` leaf count is stated under the assumption
  it needs.

## Mathematical and editorial review

All 24 exercises were read against their concept and knowledge point.

- Assumption identification: six exercises. The necessary, sufficient but
  unnecessary and irrelevant roles are consistent with the stated conclusion.
  The Dijkstra item correctly distinguishes nonnegative from strictly positive
  weights. The union-find item distinguishes amortized from per-operation cost.
- Counterexample selection: six exercises. Each has exactly one candidate that
  satisfies the hypotheses and breaks the conclusion. The BFS/DFS cycle,
  asymptotic constant-factor, BST height, hashing and weighted-BFS cases were
  checked directly.
- Proof order: twelve exercises. Every dependency edge is mathematically sound.
  The binary-search dependency chain rejects the old illogical order. The
  union-find rank argument uses the strict rank increase and the `2^r` node
  bound. The AVL, Dijkstra, Kruskal, BFS, hash, BST and comparison lower-bound
  arguments were checked step by step.
- Concept and KP mapping: every exercise names a current DSA concept and one of
  that concept's three knowledge points. The labels are checked against the
  concept file and the lesson shard.

Residual editorial judgement: an independent human review should still confirm
that the wording, distractor quality and difficulty are appropriate for the
intended learner. The code and this review establish correctness, not classroom
effectiveness.

## Test evidence

Commands run against the uncommitted tree:

- `go test ./internal/reasoning ./internal/server ./internal/storage -count=1`
  passed.
- `go vet ./...` passed.
- `gofmt -l` reported no file.
- `python3 scripts/check_docs.py` passed.
- `npm run typecheck` passed.
- Full Vitest: 204 files and 1915 tests passed.
- Playwright `e2e/reasoning.spec.ts` passed at 390x844, including the real
  proof-order control submission shape.
- `npm run build` passed.
- `npm run lint` reported 0 errors and 8 pre-existing warnings.
- Public client bundle grep found no reasoning id key, `idKey`, `signedID` or
  answer-key field. The only `JWT_SECRET` hit was documentation prose in the web
  docs, not a value.

Known unrelated failure: `go test ./...` intermittently fails a generator
variety test in `internal/generator/abstract` or
`internal/generator/calculus`. The failing package passes when rerun, and no
file in those packages is part of this change. The tests use unseeded variety
sampling, so the failure is pre-existing flakiness rather than a Reasoning Lab
regression.

## Open external work

- Mathematical and editorial sign-off by a human reviewer.
- Provenance and legal clearance for the source attributions, including the
  unresolved Algebrica, OpenStax and footer-image questions.
- A Plus launch decision after those reviews close.

Nothing in this record authorises a commit, push, merge or deployment.
