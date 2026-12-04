# Engineering log, December 2026

This document records the work completed in the December 2026 session and the reasoning
behind each decision. It is an engineering record, not a release note: every section names
the symptom, the decision, the evidence and the commit. Numbers are quoted from the owner
that produces them, so the depth counts come from the audit script and the corpus, not from
this page.

The session covered four workstreams.

1. Closed the academic depth campaign.
2. Restored the missing lesson figures and reviewed every new drawing.
3. Fixed two documentation defects and canonicalized lesson image paths.
4. Fixed the diagnostic step-down, the concept graph's unreadable All view and the
   recommendation path that depends on both.

Nothing has been pushed. All commits are local on `feat/academic-depth-m1`.

---

## 1. Academic depth campaign: closed

### Goal

Every concept in the corpus should reach the top `strong` verdict under the depth rubric,
without padding lessons with irrelevant material. A concept is remediable if a mathematically
appropriate dimension can be added: a definition with assumptions, a worked example with
intermediate reasoning, a derivation, a theorem with hypotheses, a proof covering cases,
realistic misconceptions or applications.

### Method

`scripts/audit_depth.py` assigns a band from the domain's structure, then checks the lesson
text for the dimensions that band needs.

- Foundations need a worked example, an introduction of at least 30 words, aligned practice
  and a named misconception.
- Procedural domains need a worked example, practice and either a derivation or a theorem.
- Proof domains need a theorem, a proof, a worked example and a counterexample.

A theorem alone does not lift a procedural lesson: the worked example is mandatory, because a
statement without a computation does not teach the procedure. Concepts that share a lesson
file are lifted once, in the shared file, and a dedicated lesson is created only where sharing
is unsuitable.

The rule that a file changing is not evidence came from two silent failures earlier in the
campaign. Every batch is verified by a probe over `data/concepts/<domain>.json` after the
write, not by the writer's own success message.

### Result

The campaign closed on 2026-12-02: **3030 concepts across 25 domains and 9090 knowledge
points score `strong`**, with no concept left on the rubric. Verification:

- `python3 scripts/audit_depth.py --quiet` regenerated the baseline.
- `python3 scripts/audit_depth.py --check` confirmed the baseline was current.
- `python3 scripts/audit_lessons.py` reported 3030 concepts, 3030 lesson entries, 2929
  sources, 3030 knowledge-point files, 9090 KPs and 0 issues.
- `go test ./internal/lessons -count=1` passed.
- `git diff --check` was clean.

The campaign changed lesson prose only. It added no figure, no interactive and no new lesson
file.

### Defects found and fixed while lifting lessons

The rubric measures structure, so the prose was read as well. Examples of real defects caught:

- A statistics box-plot example used the wrong lower quartile.
- A range example computed variance from the wrong denominator.
- A hypergeometric variance example had a factor error.
- A calculus II claim that a convergent series can be regrouped to a different sum was
  corrected to a statement about rearrangement.
- A data structures lower-bound example stated an average of 2.5 where the correct value was
  8/3.
- An AVL node sequence and three clause commas were tightened.

### Honest limits

These are recorded in `docs/audit/depth-campaign-progress.md` and remain true:

- Several arithmetic lessons are the same OpenStax section copied onto different concept ids.
  The introductions and examples now differ, but the bodies overlap.
- The base-five arithmetic lesson is superseded by open community PR 481.
- A rich shared file can hide a sparse topic. The band verdict is per concept, but the file
  may serve a narrower idea than some of its ids.
- Five statistics concepts (`stat.prob.basic`, `stat.prob.complement`, `stat.prob.compound`,
  `stat.prob.counting`, `stat.prob.sample_space`) map to five copies of OpenStax Prealgebra
  5.5 that share their first 388 lines. That section covers mean, median, mode and a basic
  probability definition but not sample spaces, complements, compound events or counting
  rules. Concept-specific sections now carry the missing content, but the duplicate source
  mapping is still in `data/lessons/lessons.json`.
- In calculus II, several concept ids share one source file, so presence is measured
  file-wide. Each concept gained a worked example and a derivation on its topic, but the
  section count is not one per concept id.

---

## 2. Figure restoration and visual review

### Problem

Lessons referred to diagrams that did not exist, and some figure captions had no image at
all. The corpus had text such as "the figure shows" with nothing to show.

### Decision

Draw the figures from the lesson's own numbers rather than reusing generic stock. One asset
per caption, referenced from the lesson that needs it. Hand-authored SVG was chosen because
the drawings are diagrams of specific worked examples: axes, intercepts, rays, triangles and
graphs whose labels must match the text. A photograph is used only where the lesson describes
a real object, which is why the rainbow and the water wheel are images.

### Inventory

86 new assets were added:

- 36 algebra figures (slope, lines, polynomials, inequalities, equations, grids).
- 1 geometry figure.
- 24 angles and radians figures, including one photograph.
- 25 sine and cosine figures, including one photograph.

### Review process

Every asset was rendered at 2x with `rsvg-convert` and assembled into twelve labeled contact
sheets, grouped by lesson and captioned with the filename. The sheets were reviewed one by
one, because a label collision or a clipped edge is invisible in the source coordinates and
obvious in a render.

### Defects fixed

Twenty-two SVGs changed. The defect classes were consistent:

- Labels sitting on the line they named (gas tank, race, tree height, parallel trees, standard
  form, inequalities).
- Labels clipped at a panel edge (Cleo's `rise 8`, the cosine `(0, 1)`).
- FOIL circles straddling cell borders.
- Flow return labels sitting on the return arc.
- Brick labels overflowing their bricks.
- Distributive products crossing internal grid lines, moved into the panel captions.
- A ray labeled at its arrowhead, corrected by putting the point on the shaft.
- Zero labels touching the horizontal axis.
- Period-change panels with no equations, now labeled `y = sin x`, `y = sin 2x` and
  `y = sin(x/2)`.
- Reference angles too small to read, rebuilt as a 2x2 grid at a legible font.
- The Ferris wheel drawn with the center at 7 ft when the lesson says 4 ft. It was redrawn at
  25 px/ft with the center 4 ft off the ground, radius 3 ft and P at the lowest point.

Three suspected errors were checked and found correct, so no change was made:

- The negative amplitude graph is `-4 sin x`.
- The -135 degree arc sweeps clockwise below the axis.
- The 140/-220 coterminal pair is drawn correctly.

Three style choices were accepted rather than changed:

- Period ticks read `0.5π` and `1.5π` instead of `π/2` and `3π/2`.
- Stacked period panels carry no per-panel equations because the lesson prose gives the order.
- Exercise graphs carry no equation because the exercise asks the reader to find it.

### Audit state

After the review, `data/lessons/figure-audit.json` reports 29 orphan caption candidates, 34
promising prose passages and 5 unreferenced diagrams. All 29 orphan candidates are `Solution`
labels in geometry lessons, not captions, so they need no artwork. There are no certain and no
likely figure debts left.

### Commit

`98c6aa67` "fix: tidy the diagram labels and correct the Ferris wheel", 22 SVGs.

A standalone gallery was served from a temporary directory on port 3001 for review. It
symlinked the real `public/diagrams` and was not committed, because it is a review aid, not a
product surface.

---

## 3. Documentation fixes

### Table clipping

The Learning Capability Map table in `docs/system-design.md` was clipped. The cause was
`min-width: max-content` on the table inside a 792px column: the table measured 1172px and
spilled past the content column.

The decision was to let the table fill its column and wrap long cells rather than give it a
horizontal scrollbar. `.docs-table-wrap table` now uses `width: 100%; min-width: 100%` and
cells use `overflow-wrap: anywhere`, so package paths break inside a cell.

Measured at 1280px: wrapper 792, table 792, last cell right edge 1166, no horizontal scroll.
At 390px: 358/358/358 and all 24 rows present.

### "On this page" highlight

Two independent faults kept the highlight on the wrong heading.

1. `useActiveHeading` used an IntersectionObserver with a band from 20% to 30% of the
   viewport. A heading scrolled to the 104px header offset sits above that band, so clicking
   a TOC entry never made its heading intersect. The callback then did nothing and the old
   highlight stayed.
2. `scrollToHeading` used smooth scrolling. The docs page grows by about 3132px as diagrams
   above the target lay out, and a smooth animation keeps its old pixel destination. Scroll
   anchoring corrects an instant jump but not an animated one, so a long jump could land
   3236px below the heading.

The decision was to make the scroll position the single source of truth. `useActiveHeading`
now uses a rAF-throttled scroll and resize handler that picks the last heading whose top is at
or above 120px, forces the final heading at the bottom of the page and runs once on mount.
`scrollToHeading` keeps smooth motion for short jumps and scrolls instantly when the distance
exceeds two viewport heights, so layout growth cannot leave the landing off target.

Verified on `/docs/system-design` at 1440px: initial highlight section 1, a long jump to
section 22 lands with the heading at 104px and highlights section 22, a short upward jump
highlights section 2, the bottom highlights Summary and the top returns to section 1.

### Lesson image paths

A probe of 660 image references in `data/lessons/**/*.md` against the running app found 47
broken references in 36 Algebrica lesson files. They used relative paths such as
`svg/complex-plane.svg` or a bare `quadratic-equations.svg`, which resolve under the app root
and 404.

The renderer already normalizes relative images through `resolveLessonImageUrl`, so the
in-app view was mostly unaffected, but the markdown was wrong for every other consumer. All 47
were rewritten to `/diagrams/algebrica/<basename>`. The assets were not moved or renamed.
After the rewrite, all 489 unique lesson image URLs return 200.

One docs image was a real 404: `docs/efficacy.md` embeds
`../figures/output/efficacy-overview.svg`, which resolved to `/docs/figures/`. `DocsMarkdown`
now normalizes `../figures/output/` to `/figures/`, and the figure loads from
`/figures/efficacy-overview.svg`.

### Commit

`6da1bf88` "fix: keep docs tables whole and track the active section", 39 files: the 36 lesson
files plus `DocsMarkdown.tsx`, `TableOfContents.tsx` and `useActiveHeading.ts`.

---

## 4. Diagnostic: an admission now settles

### Symptom

Reported by the user: answering "I don't know" or failing a question in Calculus I did not
step down to easier material, so the run never found the learner's true level. A twelve-admit
trace reproduced it: continuity, complex-fraction limits, revenue optimization, total
distance, sliding ladder, Stolz-Cesaro, inverse-function continuity, cylinder optimization,
shadow length, periodic integrals, absolute-value derivatives, floor integrals. Every concept
was visited once and none twice. The run never descended.

### Root cause

`internal/diagnostic/cat.go`:

- `recordTimed` sets `doneSet[conceptID] = totalCount >= 2`. A first admission leaves the
  concept unsettled.
- `NextQuestion` calls `prerequisiteGapLocked` first, but that returns "" unless the last
  concept is settled. With an unsettled last attempt, selection falls through to
  `pickByInfoGain`, which picks the highest-information concept anywhere in the compressed
  cover, not a prerequisite.

The two-probe rule is right for a graded miss: a slip deserves a second chance. It is wrong
for an admission: the learner has already said they do not know the concept, so re-asking
wastes a question and blocks the descent the placement run exists to perform.

### Decision

An admission settles the concept immediately. Graded misses keep the two-probe rule.

```go
s.doneSet[conceptID] = s.totalCount[conceptID] >= 2
// An admission is terminal. Re-asking a concept the learner has already
// disclaimed burns a question, and an unsettled last attempt stops
// prerequisiteGapLocked from stepping down to the foundations the
// placement run exists to find. Graded misses keep the 2-probe rule so a
// slip gets its second chance.
if dontKnow {
    s.doneSet[conceptID] = true
}
```

Alternatives rejected:

- Re-ask the admitted concept until two probes accumulate. This preserves the old settle rule
  but burns a question on a concept the learner has explicitly disclaimed.
- Descend without settling. The concept would remain eligible for information-gain selection,
  so the gap could reappear later and the run would not honour "advance past" the admission.

### Tests

- New `TestDontKnowDescendsImmediately` in `internal/diagnostic/gap_test.go`: a six-concept
  chain, focus on `c05`, admit, assert `doneSet[c05]` and assert the next question is `c04`,
  the nearest prerequisite.
- `TestEngine_RecordDontKnow` now also asserts `doneSet[cid]`.
- `TestMissDescendsToTheNearestPrerequisite` still pins the two-probe rule for graded misses.

### Verification

After restarting the API, a twelve-admit Calculus I run descended continuity → continuity
types → concept of a limit → functions: domain and range → slope-intercept form → plotting
points → negative numbers. Once the root cluster was settled, selection moved to another
branch, which is the intended behavior.

### Commit

`ee7ba15e`, part 1.

---

## 5. Concept graph readability

### Symptom

The All view rendered every concept at once: **3030 nodes and 5612 edges** on a precomputed
coordinate grid of **12,270 x 8,820 px**. `fitView` reduced the whole graph to roughly 0.15
zoom, so the page opened as a wall of unreadable dashes. A learner could not see their graph
at all.

### Root cause

`ConceptGraphFlow` mounts all nodes when there is no goal, concept focus or domain focus.
Commit `3b77a4f7` had already established that a focused domain should mount only that domain
plus one hop, because the full set is too large. The All chip bypassed that protection. The
per-domain subset also looked wrong: it sliced one column out of the global layout, which is a
tall narrow strip, and fitView shrank it further.

### Decision

Four changes, in order of the learner's path:

1. **All becomes a domain overview.** With no domain, goal or focus, the page renders a grid
   of 25 domain cards with concept counts and, when signed in, learned counts. Clicking a card
   applies that domain filter. This is the legible answer to "show me everything": one card
   per subject, not 3030 labels.
2. **A subset is laid out as a subset.** A domain, concept focus or goal path re-runs dagre
   over the mounted set instead of slicing the global positions. The domain view now lays out
   276 nodes rather than 3030.
3. **Fit view has a readability floor.** `FIT_VIEW_OPTIONS` now includes `minZoom: 0.55`, so
   fitView refuses to shrink below a scale where labels can be read. The user pans a large map
   and can still zoom out manually to the canvas minimum of 0.03.
4. **The keyboard fit command uses the same options.** The `0` shortcut previously carried its
   own copy of the options, which would have bypassed the floor.

### Why not clustering inside the canvas

Compound nodes would keep the All view as a graph, but a 25-cluster graph on a 12,270px canvas
still needs a fit-to-view decision, and the clusters would overlap edges that cross domains.
The card grid gives every domain a readable name, a count and a target size, and it costs one
click to open the map. The flow remains the right view for a domain, a goal path or a focus,
where the node count is bounded by the mounted set.

### Verification

- `/graph` shows 25 domain cards and 0 flow nodes. Clicking Calculus I opens
  `?domain=calc1` with 276 mounted nodes.
- At 1440px the viewport transform is `scale(0.55)`, and 65 nodes are rendered in the DOM at
  once because React Flow virtualises the rest. Labels such as "Cauchy's convergen…" and
  "The mean value th…" are legible; the map opens centered and clips at the edges because the
  graph cannot fit at 0.55, which is the intended trade.
- `npx tsc --noEmit` passes.

### Commit

`ee7ba15e`, part 2.

---

## 6. Recommendation system check

The user reported that the recommendation system seemed broken and connected it to the graph.
The diagnostic fix changes the input to that system, so the whole path was exercised rather
than inspected.

### Test

A guest Arithmetic diagnostic was run to completion with every question admitted: 45
questions, 0 correct. This was a manual observation in a running app, so it can be repeated
by hand but not from a test in the repository.

### Result

The results screen showed:

- "This was a guest run. The plan is saved to this browser, but it is not attached to an
  account yet."
- 0% diagnostic score, 0/45 correct.
- "Arithmetic — 45 to review · 0 strong".
- A next step: "Learn Single-digit addition →".
- "Start practicing →" and "Every question you've answered →".

The panel is not empty and it names a next concept. With every answer admitted, reviewing the
45 probed concepts and starting at single-digit addition is coherent, so the reported failure
was not reproduced on this path. Before the admission fix, the same run produced no settled
concepts, which is the most likely reason the recommendation looked wrong.

### Remaining gap

A guest diagnostic is saved to the browser, but the graph only fetches `getProgress` and
`getScores` when the learner is signed in. A guest therefore sees the domain overview without
any diagnostic coloring. This is not fixed. It needs a decision: either show browser-local
progress in the guest graph, or state plainly on the results screen that the graph needs an
account.

---

## 7. Verification ledger

| Check | Result |
| --- | --- |
| `python3 scripts/audit_depth.py --check` | current |
| `python3 scripts/audit_lessons.py` | 3030 concepts, 3030 entries, 2929 sources, 9090 KPs, 0 issues |
| `go test ./internal/lessons -count=1` | pass |
| `go test ./internal/diagnostic -count=1` | pass, 0.509s |
| `npx tsc --noEmit` (web/next-app) | pass |
| `git diff --check` | pass |
| `/graph` overview | 25 cards, 0 flow nodes |
| `/graph?domain=calc1` | 276 mounted, 65 rendered, scale 0.55 |
| Guest diagnostic, 45 admits | manual run, results and next step rendered |

---

## 8. Open items

### Product and content

- The guest graph does not show a guest diagnostic's progress. Section 6 records the gap.
- The Plus platform is built and dark. Its launch checklist still needs production restore
  proof, staging deploy and rollback proof, a production migration dry run, live Paddle
  credentials with merchant approval and payout confirmation, legal, tax and refund approval,
  and a manual screen-reader and WCAG review. The Google OAuth client is not registered.
- Nothing has been pushed. The branch is local.

### Security and correctness findings

A read-only audit followed this log and found defects in code the sessions above touched.
They are listed here so the record is complete. Section 10 records where the log above is
wrong about them.

Critical:

- `ValidateToken` does not check the token audience, so a notification unsubscribe link,
  signed with the same secret for 30 days, works as a session token.

High, authentication and authorization:

- OAuth login auto-links an identity to an existing account on an unverified email claim.
  Google, Microsoft and Facebook all set `EmailVerified` without reading `email_verified`,
  `xms_edov` or `verified`.
- `handleOAuthLogin` stores an unvalidated `?return=` and `handleOAuthCallback` redirects to
  it before checking `state`. `frontendRedirect` accepts a protocol-relative `//host` path.
- The session JWT is handed to the browser in `/login?token=`, and `/login` establishes any
  token it finds in the query string. There is no token revocation on password change.
- Web Push delivery accepts any `https://` subscription URL and uses `http.DefaultClient`,
  so a subscription can point at an internal address.
- Accepting an admin invitation does not require a verified email.

High, billing:

- Guest accounts can complete checkout and then fail every Plus request.
- The billing webhook reads, decides and writes outside one locked transaction, and the
  subscription table has no unique `(provider, provider_customer_id)`.
- Six Paddle event-mapping bugs: an adjustment's status is ignored, `chargeback_reverse` is
  read as a chargeback, a scheduled cancellation is recorded as a renewal, grace is reset
  indefinitely, `subscription.created` forces non-active states active and a paid invoice
  copies the previous period end. The webhook also never validates the price id.
- `aiQuotaKey` keys guest tokens per subject, so minting guests bypasses the per-user AI
  quota and drains the global daily cap.

High, diagnostic and graph:

- An admission settles `doneSet` but leaves confidence at 0.5, so the supplemental probe can
  re-ask it and the report files it under insufficient evidence.
- `ApplyGoalResults` marks failed and admitted concepts placement-seeded, which unlocks their
  successors.
- Setting a goal mounts all 3030 nodes, and `/graph?concept=` is swallowed by the domain
  overview.

Medium: CSP is report-only on Cloudflare and absent in single-binary mode, the Worker is
reachable on `workers.dev`, several sensitive routes have no rate limit, SQLite lock upgrades
can fail immediately, the container runs as root, CI uses mutable action tags and OneDrive
paths are not validated.

---

## 9. Commit ledger

| Commit | Subject | Scope |
| --- | --- | --- |
| `98c6aa67` | fix: tidy the diagram labels and correct the Ferris wheel | 22 lesson SVGs |
| `6da1bf88` | fix: keep docs tables whole and track the active section | 36 lesson files, 3 docs components |
| `ee7ba15e` | fix: settle an admission at once and make the graph readable | diagnostic engine, 2 tests, graph page, flow component |

The depth campaign's lesson changes and the figure additions landed in earlier local commits
on the same branch. They were not amended or rebased during this session.

---

## 10. Post-audit corrections

The audit was read against the code, not against this document. Three statements in the
sections above describe an intended state rather than the state that shipped. The code has not
changed yet; the entries stay here until the fixes land.

### Section 4: an admission settles the concept but not its confidence

`recordTimed` sets `doneSet[conceptID] = true` on an admission, which is what steps the run
down. It leaves `confidence[conceptID]` at 0.5. `supplementalDiagnostic` deletes the done flag
when confidence is below 0.7 to fill a short run, so an admitted concept can be asked again,
and `DiagnosticReport` puts a one-probe admission in `InsufficientEvidenceByDomain` rather than
`GapsByDomain`. The fix is to record an admission as high-confidence evidence of a gap or to
track admissions separately.

### Section 5: the 0.55 floor is not on every fit command

`FIT_VIEW_OPTIONS` with `minZoom: 0.55` is passed to `<ReactFlow>` and to the `0` keyboard
shortcut. The on-screen `<Controls>` component is rendered without `fitViewOptions`, so its Fit
button still fits the whole mounted set and can return to roughly 0.15.

### Section 3: the scroll-spy still highlights the last heading on a short page

`useActiveHeading` treats `atBottom` as true when the document is shorter than the viewport,
which holds at `scrollY === 0` on such a page, so the last section is highlighted on mount. The
rule should require `scrollY > 0`.

### Numbers corrected in this revision

- The domain count is 25, not 26. `DOMAIN_ORDER` lists 25 and the concept data has 25 domain
  files, so `/graph` renders 25 cards.
- The five `stat.prob.*` lessons share a 388-line prefix, not a byte-identical body. They
  diverge after the OpenStax 5.5 mean, median and mode material.
- The guest diagnostic in section 6 was a manual run in a running app, not a repository test.

---

## 11. Remediation of the audit findings

The audit's Critical and High findings were fixed in ten commits after the log above was
written. Each one carries its own tests; the verification ledger at the end records the run
that covers them all.

| Commit | Subject | What changed |
| --- | --- | --- |
| `02ed7cc5` | docs: correct the engineering log against the audit | 25 domains not 26, three Oxford commas, the 388-line statistics prefix and section 10 recording the three overstatements |
| `7f1441dd` | fix: scope session tokens to a session audience | `ValidateToken` requires `aud: session`, rejects a non-empty purpose and unsubscribe tokens use a derived key |
| `19467ab3` | fix: hand OAuth logins to the browser as a one-time code | `/login?code=` trades a 90-second single-use code for the token by POST; `frontendRedirect` emits no token |
| `11cd7dcf` | fix: require a verified email before linking an OAuth identity | provider verification is read from `email_verified`, `xms_edov` and `verified`; an unverified row no longer merges; `return` is validated before any redirect |
| `223c1d84` | fix: revoke session tokens when the password changes | `students.token_version` is stamped into the token and compared on every request |
| `1e4fb2da` | fix: drop root in the container and ration sensitive routes | gosu entrypoint, `.dockerignore` secrets, `workers_dev` off, email, report and AI limits, `_txlock=immediate` |
| `220fd784` | fix: treat an admission as a gap and only a pass as placement | admission confidence 1.0, supplemental probe skips it, `ApplyGoalResults` seeds from passes only |
| `f78440e1` | fix: open a concept deep link and trim the goal graph | focus deep links, goal path default, selection no longer re-runs dagre, `<Controls>` uses the fit floor, guests get progress |
| `ed6309b3` | fix: make billing event application atomic and close checkout gaps | one locked transaction for resolution, ownership, decision and writes; guest and existing-Plus checkout refused; Paddle state fixes; AI quota keys guests by IP |
| `43e00fb0` | fix: give the probability lessons their own bodies and knowledge points | five concept-specific lessons and aligned KP shards, no shared OpenStax prefix |
| `c3eba353` | fix: close the remaining SSRF, invite and docs edge cases | push dialer refuses non-public addresses, invite requires a verified email, OneDrive ids validated, CSP/HSTS in single-binary mode, weak areas deduplicated and topologically ordered |

### Behavior changes an operator must know

- **Every existing session token is now invalid.** The audience claim did not exist before, so
  clients sign in once after this deploy. There is no grace release.
- **A password change signs other devices out.** The client that changed the password receives
  a fresh token in the response; every older token fails.
- **A guest account cannot start checkout.** It must register first, because a guest row is
  claimable and a purchase must belong to an account.
- **An account with a live subscription cannot be deleted.** It must cancel first, and
  Settings now provides the control that does it.
- **Paddle webhooks now require the provider signature** when the Paddle secret is configured;
  the legacy `X-Mathua-Signature` path is refused on that endpoint.
- **SQLite write transactions begin with a write lock.** Concurrent reads still interleave, but
  a write that started as a read no longer fails with `SQLITE_BUSY` after the upgrade.

### Ops tail and the Settings section

Four later commits closed what the ten above left open, and the fixes came from running the
code rather than reading it.

- `b8223776` restores the domain overview and loads guest progress. Defaulting `goalPathOnly`
  to true had also switched off the overview, so `/graph` opened on the full map again. The
  condition is now `!activeDomain && !focusId && !goalId`. The guest effect had never fetched
  anything, because `getUserInfo()` is null for a guest and `getGuestId()` only reads; it now
  uses `ensureGuestId()` and re-runs on the `auth-changed` event when the guest token arrives.
- `f9b8120c` keys a guest's AI budget by address. A guest row is an ordinary UUID, not a
  `guest_` prefix, so the prefix test never matched and every guest received a per-subject
  budget. `aiQuotaKey` now asks `registeredAccount`, with a test that covers a guest row and
  the same row after `SetEmail`.
- `c0ebb028` pins every input the scheduled jobs run. The three workflows use commit SHAs with
  version comments, the Fly installer is downloaded from a release and checked against
  `FLYCTL_SHA256`, and `figures/requirements.txt` plus hashed font URLs replace the unpinned
  installs. The efficacy PNG reproduced byte for byte under the pinned set; the PDF's render
  was pixel-identical, so it was regenerated once and the first scheduled run is a no-op.
  `contents: write` stays, because the job exists to commit the refreshed figure.
- `1eb2707b` shows the resolved plan in Settings. It reads `/api/billing/status` and displays
  plan, status, access date, paid-through date, cancel date and the server message. It starts
  no checkout, because checkout belongs on the page that explains Plus. A free account's
  `unknown` status is shown as "No subscription" rather than left as a word that reads like a
  data fault.

The container was also built and run to prove the non-root path: PID 1 is `mathua` at uid 999,
`/app` is not writable by the app user, and a fresh root-owned Docker volume is chowned and
written by the server as `mathua`.

### The CSP window and in-app cancellation

Two items on the human launch list needed code first, and neither could start without it.

`1ce93080` gives the report-only policy somewhere to report. Neither header named a
destination, so the window collected nothing and could not have justified enforcing. The policy
now carries `report-uri` and `Reporting-Endpoints`, and `/api/csp-report` accepts both the
legacy object and the Reporting API array. It caps a report at 16 KiB and answers 204 whatever
it received: an error status invites a retry of the same oversized body. It writes one quoted,
truncated log line. It stores nothing: a table would need a migration and a retention
rule for data that only answers which directive fires on which page. The checklist gained the
procedure, which is deploy, one week of traffic, `fly logs | grep 'csp:'`, add an allowance for
each directive that fires, and enforce only after a full day with no reports.

`2b681b46` makes the deletion rule actionable. A live subscription still blocks deletion, but
Settings now offers Cancel subscription for a Paddle plan with no cancellation scheduled. The
handler refuses a guest, a missing subscription and a status outside active, trialing or
past due, and it writes nothing: it calls `POST /subscriptions/{id}/cancel` with
`effective_from: next_billing_period`, and the webhook records the date. Cancelling immediately
would take away a period already paid for, so the confirmation names the date access ends. The
Paddle client requires only an API key for this call, not the full checkout configuration,
because a learner must be able to leave while checkout is closed.

### The customer portal

Settings now offers **Manage payment method and invoices** when Paddle holds a customer record
for the account. `POST /api/billing/portal` mints a portal session with
`POST /customers/{id}/portal-sessions` and returns only the overview URL: the response also
carries per-subscription deep links, and the browser needs none of them, so each one that is
not returned is one URL that cannot leak through a referrer. The button opens the tab during
the click and points it at Paddle when the session arrives, because a tab opened after the
request is treated as a popup.

The link is the only route to the card on file. Mathua stores no payment details, and receipts,
invoices and card updates all happen on Paddle's page.

### Deliberately not done

- The portal link is proven in sandbox only. Live portal sessions wait for merchant approval,
  like checkout.
- CSP remains report-only on Cloudflare and in the Go binary. The reports now have a
  destination, so the window can start; the decision to enforce is still open.
- Duplicate heading slugs are still generated by two implementations (`docsToc.ts` and
  `DocsMarkdown.tsx`). They agree on today's headings; unifying them is a refactor, not a fix.

### Verification

- `go test ./... -count=1` passed for every package.
- `npx vitest run` passed 1,969 tests in 210 files.
- `go test ./internal/billing/... ./internal/server` passed for the cancel and CSP changes.
- A browser run against the dev servers, with only `/api/billing/status` and
  `/api/billing/cancel` mocked, showed the confirmation naming 15 January 2027, issued the POST
  and rendered the scheduled message. A registered account with no subscription received 409,
  and an anonymous caller received 401.
- `npx tsc --noEmit` passed.
- `python3 scripts/audit_lessons.py` reports 3030 concepts, 3030 entries, 2929 sources, 9090
  KPs, 0 issues.
- `python3 scripts/audit_depth.py --check` reports the baseline current, every concept strong.
- `python3 scripts/check_docs.py` passes, now including a domain-count rule that reads the
  domain files rather than a literal.
- `git diff --check` is clean. Nothing has been pushed.
