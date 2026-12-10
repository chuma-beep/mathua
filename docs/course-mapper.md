# Course Mapper

Course Mapper is the third Mathua Plus capability. A learner uploads a private
PDF, DOCX, Markdown or plain text document (syllabus, handbook, timetable or
lecture notes). Mathua extracts its structure or scans its mathematical prose,
then maps the topics onto the canonical concept and knowledge-point graph. The course opens on the same
knowledge graph as the main graph page. The first concept the learner has not
learned is selected as the current node, with one primary **Start lesson**
action. Choosing another node changes the current lesson. A short diagnostic is
available as a secondary action. Correcting the map is available, but review is
not a gate before starting. The existing adaptive diagnostic runs over the
relevant concepts, then a dated study plan respects prerequisites and the
learner's evidence.

It is not a summariser and it does not create curriculum. The confirmed map is a
private overlay. The canonical lessons, concepts and mastery thresholds are
unchanged.

## Capability boundary

The entitlement vocabulary is `reasoning_lab`, `readiness_retention` and
`course_mapper`. Course Mapper routes require `course_mapper`; the dashboard
route additionally requires `readiness_retention`. The capability is available
on an active, trialing or canceled-but-paid-through Premium plan with a future
`ValidUntil`, inside an explicit past-due grace window or through an approved
contributor grant. A Free, expired, out-of-grace or guest account resolves to
Free and receives HTTP 403 before any upload, extraction, mapping, diagnostic or
plan operation runs. The page explains the capability without showing a price
or a checkout. It does not call the premium routes for a Free account.

The ordinary learning loop stays Free: lessons, practice, mastery, review,
quizzes, diagnostics and history are not gated by this capability.

## Lifecycle

1. Upload a PDF, DOCX, Markdown or plain text document and optionally set the
   exam date and daily minutes. The server validates the bytes, not the filename.
2. Extract course metadata, headings, tables, objectives and topics.
3. Map each extracted topic to a canonical concept, to knowledge points or to
   an explicit not placed state.
4. Open the course knowledge graph. It selects the first concept the learner
   has not learned as the current node. The learner can correct the map, but
   review is optional. Every field keeps its provenance.
5. Start the current lesson, choose another node or take the optional
   diagnostic. Starting the diagnostic places the confident mappings and writes
   no XP or mastery. Low-confidence suggestions stay suggestions and are not
   silently confirmed.
6. Run the existing adaptive diagnostic over mapped concepts and weak
   prerequisites. Concepts with strong evidence are skipped where the
   diagnostic can do so honestly.
7. Build the plan from the placed map, the DAG, mastery, review obligations,
   the exam date and the learner's daily minutes.
8. Use Plan and progress to see the schedule, coverage, mastery, retention,
   blocked prerequisites, lines that are not placed and completed work. The learner can
   show the plan and progress together or as separate pages. Replan when
   evidence or constraints change.

## Student workspace

An uploaded document opens a course workspace, not a document list. The
overview shows the course code and title, the document, the goal (exam date or
no deadline, and daily minutes), learning progress (learned, in progress and due
review), placed topics and lines that are not placed.

The course knowledge graph is the centre of the overview and uses the same
component as the main graph page. Nodes are canonical concepts, not raw syllabus
lines. Repeated syllabus topics that map to the same concept become one node,
with the count of source topics; the topic list below keeps every source line.
Edges are the prerequisite relationships already present in the canonical DAG.
Node colour shows learning state, not mapping confidence: mastered, in progress,
due review or not started. The graph shows the concepts named by the syllabus
and their prerequisite closure by default. Prerequisite nodes are muted and
dash-bordered because they are context rather than homework. A **Hide
prerequisites** toggle gives a course-only view. Lines that
are not placed stay in a collapsed **Not placed** card rather than being forced
into a concept. The card shows plain suggested concept labels, never raw concept
IDs, confidence scores or a permanent tray of technical statuses.

A **Study next** strip mirrors the queue order of the course-focussed fork:
a due review comes first, then the next scheduled plan item, then the current
concept as the fallback. It is one course's queue, not a second scheduler; it
reads the stored plan and the same due-review evidence as the review session.
The strip never invents work.

A **Now** card names the current concept and offers one primary action, **Start
lesson**, **Continue lesson** or **Review concept**. **Choose another node**
moves the current lesson, and **Not sure? Find my level** opens the optional
diagnostic in a dialog over the graph. The diagnostic places the confident
mappings, leaves low-confidence suggestions suggested and starts the existing
adaptive check.

**Course units** group the mapped topics by the extracted syllabus hierarchy
(`parent`). Each unit shows learned concepts out of its mapped total and a
**Study next** action for its first unlearned concept. The unit count is a view
over the same graph, not a second curriculum; it does not add XP or change
mastery.

Starting a lesson opens the existing lesson stepper inside the course
workspace. The graph's **Learn here** action and the selected concept panel use
the same panel. **Open full page** is available for the standalone lesson, but
leaving the course is no longer required to study a node.

Syllabus review is a drawer, not a tab and not a gate. The course header has
**Fix syllabus**, and the goal card has **Adjust goal or fix a mapping**. Nothing
inside the drawer blocks a lesson. The learner can correct the title, goal,
topics, mappings and knowledge points, then close it.

The learner-facing navigation is deliberately small: Courses, Course, Plan (or
Plan and progress), Progress when the learner separates it and Help. There is
no separate Check, Syllabus or Dashboard destination. **Show progress here**
controls whether Plan and progress share one page; the choice is stored in the
browser.

## Learner run-down

On the first visit to an extracted course, a four-step card explains the Now
card, the in-workspace lesson, choosing another node and the optional placement
check. Dismissing it stores `mathua_course_tour_done` in the browser. The same
material, in more detail, is at `/course-mapper/help`, linked from the course
navigation. The guide explains what each button does, what the app will not do
and how to return to the course. It does not require the learner to understand
mapping confidence or the internal extraction pipeline.

The graph is a view of the syllabus, not a second curriculum. It cannot invent
a concept or an edge. Selecting a node shows its source, parent, confidence and
rationale. Concept search accepts a name or topic, never a required internal
ID; the canonical ID is available only under a details disclosure.

## Upload and extraction

PDF, DOCX, Markdown and plain text are accepted. The server checks the bytes,
not the filename: `%PDF-` magic bytes for PDF, zip magic plus `word/document.xml`
for DOCX and UTF-8 validity without control bytes for Markdown or plain text.
Macro-enabled DOCX, encrypted PDF, malformed archives, decompression bombs,
unsupported binary formats (images, spreadsheets, slides, EPUB and generic zip
archives) and files over the size limit are refused with a message naming the
detected format. The limits are configurable with
`MATHUA_COURSE_MAPPER_MAX_BYTES` (default 64 MiB) and
`MATHUA_COURSE_MAPPER_MAX_PAGES` (default 200). PDFs longer than the page limit
extract the leading pages instead of failing, and scanned PDFs without an
embedded text layer automatically fall back to front-matter OCR on the first 24
pages when `pdftoppm` and `tesseract` are available. Documents larger than
10 MiB keep their extracted JSON and metadata without persisting raw original
bytes in the SQL table.

Plain text and Markdown are paged on blank-line runs with a cap of 200 virtual
pages and 2,000 characters per page. Markdown headings (`#`, `##`, `###`) become
section records at the matching level.

## Version 3 pipeline: segmentation, mentions scan and rescue

Version 3 guarantees that any readable document ends in a reviewable map with
an explicit origin, without inventing concepts or silently dropping topics.

### Segmentation

After ingestion, `internal/coursemapper/segments.go` splits the document into
contiguous segments `{Heading, Level, Page, EndPage, Text}` (each capped at
20,000 characters with a `Truncated` flag), stopping at the first source that
produces at least three segments:

1. **PDF bookmarks.** Pure-Go `/Outlines` parsing (with `mutool` as an optional
   fallback when present on `PATH`).
2. **Heading geometry.** `pdftotext -bbox` line bounding boxes where line height
   is at least 1.15 times the body median and text length is under 90 characters.
3. **Contents block.** The outline parser extended to capture printed page
   ranges per contents entry.
4. **Heading-shaped lines and nested paper blocks.** Title-shaped numbered lines
   (`1.`, `2.3`, `Unit 4`, `Week 7`, `Paper 3`), where level-1 paper headings
   own subordinate headings beneath them.
5. **Whole document.** A single segment with an empty heading, always available.

### Direction A vs Direction B

- **Direction A (structured outline or schedule).** Runs the block, outline,
  dated schedule and nested paper parsers. Topics go through the deterministic
  lexical mapper (`MapTopicWithDomain`).
- **Direction B (mentions scan).** When a document (such as lecture notes or a
  narrative handbook) yields fewer than three Direction A topics, the mapper
  scans its segments with a linear whole-token phrase index built from canonical
  concept labels, aliases and knowledge-point titles (`internal/coursemapper/mentions.go`).
  Longest phrases match first and mask their tokens (`chain rule` masks `rule`,
  `uniform convergence` masks `convergence`), with strict whole-token equality
  after plural and stem folding (never substring matching).

Each mention is classified as **strong** (on a heading-shaped line of at most
eight words, or in a sentence with a definition or example cue) or **weak**.
Acceptance rules:

| Condition | Outcome |
|-----------|---------|
| Non-generic concept with at least 1 strong mention | Accepted |
| Non-generic concept with at least 2 weak mentions | Accepted |
| Generic single-word label (`function`, `limit`, `series`, `matrix`, `vector`, `integral`, `derivative`, `sequence`, `graph`) with at least 3 mentions or a strong heading mention | Accepted |
| Anything else | Rejected |

Accepted concepts keep their canonical label, pre-bound concept ID, mention
count and best evidence line, and are ordered by first appearance in the
document so study plans follow the notes sequentially.

### Rescue and optional embedding rerank

Every Direction A topic left unplaced runs the mentions scan over its own
segment text (or snippet when the segment is the whole document) and attaches up
to three **rescue** candidates excluding concepts already placed on sibling
topics in the same segment. Rescue candidates are never applied automatically.
In the review UI, an unplaced topic displays `Unplaced, N candidates` with
inline `Accept` actions backed by
`POST /api/course-mapper/maps/{id}/topics/{topicID}/suggestion`. Accepting a
candidate validates the concept ID against the DAG, clears the candidate list
and keeps `student_confirmed = false` until the learner confirms the map.

When `MATHUA_EMBED_BASE_URL` is configured by the operator, `internal/coursemapper/embed.go`
optionally embeds the topic title and top lexical candidates and blends
`0.7 * lexical + 0.3 * cosine`. Embeddings only reorder candidates that already
passed the lexical gate and never introduce a new concept. When unset, no local
or remote probe is made.

### Four origins and empty maps

Every map records an explicit origin rendered in the header:

| Origin | Header badge |
|--------|--------------|
| `outline` | `Read from outline` |
| `schedule` | `Read from schedule` |
| `mentions` | `Found in text` |
| `empty` | `Nothing found` |

A readable document with zero extractable text (such as an image-only PDF scan)
returns a draft map with `origin = empty`, `empty_reason = no_text` and
`needs_ocr = true` rather than a hard failure. A readable document with no
detected topics or corpus mentions returns `origin = empty` and
`empty_reason = no_concepts`. Both render a non-modal inline empty state offering
**Add topics** (backed by `POST /api/course-mapper/maps/{id}/topics` and the
review drawer) or **Discard**. Server-side OCR is intentionally not bundled in
production images.

The extractor builds one internal model, a list of blocks. A block is a heading,
a paragraph, a list item or a table row. Each block keeps its page or section,
heading level, font size and, for a table, its cells. Metadata, topics,
objectives, assessment and the schedule are all derived from that model, so a
document is read once and every later stage sees the same evidence.

PDF is coordinate-driven. Text pieces come from `page.Content().Text`. The body
font is the median font size. A larger font is a heading. A page is split into
two columns only when the widest X gap has at least five distinct text rows on
each side and the page is at least 260 points wide, so a table with a wide cell
gap is not mistaken for two columns. Many PDFs emit one piece per glyph. The
joiner inserts a space only when the gap exceeds a fraction of the font size,
and keeps the space glyphs some readers emit, so words such as "Topics" are not
read as "T o p i c s".

Poppler `pdftotext` is used as a second opinion when it is installed. It is not
OCR and makes no network request. The extractor writes the upload to a bounded
temporary file, runs `pdftotext -layout -enc UTF-8` and removes the file. When
the clean text contains a `Contents` or `Table of Contents` block with at least
three numbered entries, those entries become the topic list. The parser handles
wrapped entries, dot leaders, page numbers and nested numbering. It skips
`Introduction`, `Objectives`, `Main Content`, `Conclusion`, `Summary`,
`Exercises` and `References`. Without Poppler the glyph topics remain the
fallback. The production image installs `poppler-utils` for this reason.

The clean text also repairs metadata that the glyph reader split, such as
`There fore` to `Therefore`, and reads objectives, assessment weights and the
course introduction when the block model missed them. A merge is accepted only
when the joined word occurs in the document's own text, so the repair does not
invent vocabulary.

DOCX is streamed from `word/document.xml` with `archive/zip` and `encoding/xml`.
Paragraph style and outline level become heading levels, `numPr` and `ilvl`
become list levels, table cells become table rows and page breaks are kept. The
whole archive is never decompressed into memory at once.

The extractor repairs the artefacts that change meaning:

- A word hyphenated across two PDF lines is joined when the next line starts in
  lower case. A trailing "well-known" is left alone.
- Ligatures (`ﬁ`, `ﬂ`, `ﬀ`, `ﬃ`, `ﬄ`), non-breaking spaces, typographic dashes,
  the minus sign and curly quotes are folded to plain characters.
- Repeated headers and footers are removed when the same text appears on at
  least two pages and matches a header or footer pattern.
- Exact duplicate topics are collapsed. A topic keeps the first source location.
- A schedule table keeps its column mapping across rows. The header row does not
  become a topic and a week number does not become a topic.
- Assessment tables are separated from topics. Grade-scale rows such as
  `A | 88.0 - 100%` are not assessment items. Table header rows such as
  `Week | Topic` or `Component | Weight | Date` are not topics.
- Administrative headings, office hours, contacts, ISBNs, dates, percentages,
  page numbers, bibliographies and reading lists are rejected as topics.

A textless PDF is detected and reported as `origin = empty`,
`empty_reason = no_text` and `needs_ocr = true`, opening an empty draft map
where the learner can add topics manually or discard the upload. OCR is not run
automatically on the server, because the evaluation showed no material benefit
for a text PDF and a second service would add cost, latency and a privacy
surface. A readable document with no detected course topics or corpus concepts
returns `origin = empty` and `empty_reason = no_concepts` instead of a hard
error.

Every extracted scalar carries one of three provenance states: `explicit`,
`inferred` or `missing`. A missing field stays missing. The extractor does not
invent an exam date, a weighting, an institution or a learning outcome. An exam
date is recorded only when a date appears on a line that also names an exam or a
final. Assessment lines and learning outcomes are copied from the document, not
generated. The map response also carries the extraction warnings and
diagnostics, so the learner can see what the parser could not do.

The original bytes are stored in the owner's `course_documents` row. There is no
public object URL and no filesystem path. Extracted text is untrusted content. It
is never executed and never treated as instructions to the server. It is not
logged.

Extraction failures keep the original for deletion or a later retry. A failed
parse does not create a map.

## Mapping and confidence

The mapper is lexical and deterministic. It scores a topic against canonical
concept labels, knowledge-point titles, subgoals and domain vocabulary. The
thresholds are part of the contract:

| Score | Confidence | Behaviour |
|-------|------------|-----------|
| `>= 0.80` | high | Suggested mapping |
| `>= 0.58` | medium | Suggested mapping |
| `>= 0.50` | low | Suggested mapping with supporting concepts |
| `< 0.50` | unmatched | No canonical concept is assigned |

`unmatched` is the internal metric name. The learner interface calls the same
state **Not placed** and shows no confidence score or canonical ID.

The mapper runs in stages. It infers the document subject from the extracted
topics, rejects a broad subject name, checks an exact canonical alias, scores
weighted lexical overlap with IDF, checks modifier compatibility, penalises a
subject noun used as a modifier and expands through the prerequisite DAG.
Domain classification is deterministic and ties are broken by a fixed domain
priority, so the same document always produces the same map.

A broad subject name is deliberately unmatched: `Topology`, `Calculus I`,
`Linear Algebra`, `Real Analysis`, `Group theory`, `Number theory`,
`Galois theory`, `Probability distributions` and `Machine learning`. A broad
name must not be forced into an advanced theorem. `Derivatives` maps to the
derivative concept, never to the hyperbolic-derivative concept. `Orthogonality`
maps to the inner-product concept, not to a representation-theory theorem. A
generic term never drives a specific advanced concept.

Low confidence is a suggestion, not a confirmation. Starting the diagnostic
places the mappings the mapper is confident about and leaves every
low-confidence suggestion `suggested`. The learner can confirm one explicitly,
choose another concept or reject it. The bulk confirm never promotes a
low-confidence row. This is enforced in the storage update, so a direct storage
call cannot silently confirm one. A low-confidence row stays out of the
diagnostic scope and the plan until the learner confirms it.

### The hybrid first-pass pipeline

The first map is built by the deterministic mapper. When the operator has
configured an AI provider and `MATHUA_COURSE_MAPPER_AI_PIPELINE` is not off, a
model may propose the topic list and the concept for each topic. Both proposals
are suggestions: every line stays editable, every concept id is checked against
the DAG and the learner confirms the map.

The two calls are narrow on purpose. The first reads a structural digest of at
most 18 KiB, built from the first pages, the table of contents and the unit
headings, never the document itself. It returns up to 60 topics with a raw
title, the unit, a normalized mathematical title and one or two candidate
domains. The second call sees one batch of at most 25 topics and, for each one,
a shortlist of at most 15 existing concepts. The shortlist is built with the
same synonym rules as the mapper, so "Trapezium Rule" reaches the trapezoidal
rule and a numbered line such as "3.1 Definition" borrows its unit's subject.

The server keeps only ids that were on that topic's shortlist and still exist in
the DAG. The canonical label, the knowledge points and both prerequisite lists
come from the DAG, never from the reply. The status is `suggested`, the student
confirmation is false and an invalid or missing answer falls back to the
deterministic mapper for that topic. Document text is wrapped in
`<untrusted_course_document>` tags and the system prompt tells the model to
ignore instructions inside it.

The whole AI stage is bounded at 20 seconds, with 9 seconds for the first call
and 10 for each mapping batch. Two documents are parsed at once process-wide; a
third upload receives `503` with `Retry-After: 5`. A learner has ten AI-assisted
maps per day, after which the deterministic mapper answers. Every fallback is
recorded in the map diagnostics as `ai_extract=fallback:<reason>`, and the draft
header names the path that produced it, either `AI-assisted map · review before
confirming` or `Local lexical map · review before confirming`.

The digest is the only document text that leaves the server. The request is
classified as pseudonymous, the provider contract requires zero data retention,
and `AI_ZDR_CONFIRMED` records the operator's confirmation of it. When AI is off,
when the provider fails or when the day's allowance is spent, the mapper runs
exactly as it did before this pipeline existed.

### AI assistance for matching

AI assistance is permitted for matching only as a suggestion layer. A model may
read a line that is not placed or mapped with low confidence and propose existing canonical concept
IDs, with the evidence it used. It may not create a concept, create an edge,
assign a knowledge point it was not given, confirm a mapping or write to the
plan. The deterministic mapper remains the fallback and the learner confirms or
rejects every suggestion.

The mapping assistant is optional. It is used only when the learner presses
**Ask AI for a better match** on a line that is not placed. The server first
builds a shortlist of at most 20 existing concepts from the line's supporting
IDs and a lexical search. It sends the course title, the section heading, the
line and those candidate labels to the configured AI provider. It never sends
the uploaded document.

The model may return at most three candidate concept ids with a short reason.
The server keeps only ids that were on its shortlist and still exist in the DAG,
uses the canonical label, and discards everything else. It never writes to the
course map, never confirms a mapping and never creates a concept or edge. The
learner presses **Use ...** to place a suggestion.

If AI is disabled, the endpoint returns `used_ai: false` with a reason and the
local **Suggested concepts** remain usable. A provider failure returns
`failed` and the local suggestions still work. Quota limits still apply. The
deterministic mapper is the first path, and the feature does not depend on a
model. The request is classified as pseudonymous and does not include the
learner id.

A line that is not placed remains in the course with its source location and
supporting suggestions. It is not forced into the nearest concept and it is never used to
create a canonical concept. A learner can rename a topic, remove it, add a topic,
accept a mapping, reject it, change the concept or choose the relevant knowledge
points. The server accepts only concept IDs that already exist in the DAG and
only knowledge-point ordinals that exist on that concept.

Direct prerequisites and transitive prerequisites are computed from the real
DAG. Syllabus order is not treated as prerequisite evidence. Supporting concepts
are suggestions only.

The immutable extraction is stored on the document. The editable map is stored
in `course_maps` and `course_topics`. Saving a map resets its confirmation; the
learner must confirm again after a correction. A confirmed correction, a
rejected topic and a student-chosen concept survive a reload, a new login and a
later save. A retry only applies to a failed extraction, so it cannot overwrite
an approved map. An upload never creates a canonical concept: an unknown concept
id is rejected and an unknown topic stays unmatched.

## Evaluation corpus and metrics

Stage 2 is measured against a reproducible offline corpus of eight synthetic
documents. The corpus is authored as Go test data in
`internal/coursemapper/eval_corpus_test.go`, and the PDF and DOCX fixtures are
built deterministically in `eval_fixtures_test.go`. No binary syllabus is
committed and no real syllabus text is copied. Each document states its own
provenance in the test data. The structures are modelled on public university
syllabi: a linear algebra course, a calculus course, a nested abstract algebra
outline, a two-column real analysis page, a probability and statistics DOCX, an
ODE and complex analysis outline, a noisy administrative syllabus and a scanned
image-only PDF.

Every document is labelled with the expected metadata, topics, objectives,
assessment items, mappings, unmatched topics and notes. The harness reports per
document and aggregate:

- Topic precision, recall and F1.
- Objective precision and recall.
- Metadata accuracy and assessment recall.
- Mapping top-1 precision, correct unmatched classification and admin
  false-positive rate.
- Precision and false-positive rate by confidence, and a confusion matrix.
- Coverage.

The aggregate targets are topic precision at least 95%, recall at least 90%,
F1 at least 92%, high-confidence mapping precision at least 95% with a
false-positive rate at most 5%, unmatched classification at least 90% and admin
false-positive rate at most 2%.

The current run on this corpus reports:

| Metric | Actual |
|--------|--------|
| Topic precision / recall / F1 | 1.000 / 1.000 / 1.000 (53 topics) |
| Objective precision / recall | 1.000 / 1.000 (10 objectives) |
| Metadata accuracy | 1.000 (49 of 49 fields) |
| Assessment recall | 1.000 (15 of 15 items) |
| Mapping top-1 precision | 1.000 (49 of 49 mapped topics) |
| High-confidence precision | 1.000, false-positive rate 0.000 |
| Unmatched classification | 1.000 (4 of 4) |
| Admin false-positive rate | 0.000 (0 of 26) |
| Scanned PDF | Reported as OCR required, not silently empty |

These are results on an authored corpus, not a claim about every real syllabus.
A document outside the corpus can still miss a topic or leave a topic unmatched.
The corpus is the regression floor: a change that lowers any target fails the
evaluation test.

Reproduce it with:

```
go test ./internal/coursemapper -run TestStage2EvaluationCorpus -count=1 -v
```

## Diagnostic reuse

Course Mapper calls the existing `internal/diagnostic` engine through
`StartGoalDiagnostic`. It does not add a second assessment engine. The diagnostic
scope contains the mapped concepts and their weak or missing prerequisites.
Mastered concepts are skipped unless they are due for review or the scope would
otherwise be too small to report coverage.

A diagnostic run is bound to one authenticated learner and one course map in
`course_mapper_diagnostics`. Starting a check is idempotent while a live run
exists: a repeated request returns the pending question instead of creating a
second session. A plan request accepts only a session recorded for that same map
and learner. The run must be in a valid terminal state; an incomplete, expired,
missing or foreign session is refused with a conflict. The reference is marked
complete before the plan transaction, and a completed reference is accepted
without applying its placement results again, so a retried plan request cannot
duplicate progress even when the plan write failed after placement.

The ordinary diagnostic answer endpoint performs grading, ownership checks,
attempt recording, save and resume. Course Mapper records the session id and the
final report in `course_mapper_diagnostics`. Starting or completing the
diagnostic awards no XP and no mastery; the existing placement rules remain in
charge of seeding reachability.

## Plan algorithm

The plan reads the confirmed map, the DAG, the learner's scheduler snapshots,
the exam date and the daily minutes. It does not use a second scheduler and it
does not invent a deadline. A missing exam date produces the `no_deadline`
feasibility state; it is not treated as pass or fail.

Completion is evidence, not a checked box. A concept is completed when the
authoritative progress snapshot is mastered. A mastered concept keeps a
completed acquisition record with its mastery timestamp. If the same concept has
an overdue review, the plan also carries one active review item. A completed
acquisition therefore never hides a due review. A future review date does not
create work. Generating the plan or dashboard writes no XP, mastery or progress.

For each mapped concept and every transitive prerequisite, in DAG order:

- A mastered concept becomes a completed acquisition record.
- A mastered concept with a due review also becomes one review item with a
  `/review` link.
- A learning or practicing concept becomes a practice item.
- An unlocked unseen concept becomes a learn item.
- A concept with an unmet prerequisite becomes a visible blocked item. It
  consumes no daily budget until its prerequisite is addressed.

Each item carries its concept ID, optional topic ID, prerequisite status,
mastery status, activity, minutes, target date, position, completion and a
Learn or Review link. Learn items point at `/learn?concept=...`. Review items
point at `/review`.

The default is 30 minutes per day. The learner can choose 15 to 240 minutes. An
item longer than the daily budget is split into consecutive parts, each no
longer than the budget. The parts are numbered and none is discarded; a
15-minute budget with a 25-minute learn item becomes a 15-minute part and a
10-minute part.

Study days run from the learner-local start date through the day before the
exam. The exam date is reserved for assessment, so new learning is never
scheduled on it. Date arithmetic is bounded. When the available days cannot hold
the remaining work, the plan keeps the unscheduled items, marks them
`deadline_capacity`, and returns the `infeasible` state with the available days,
capacity, required and unscheduled minutes. Blocked prerequisites produce
`feasible_with_warnings`; they are not pretended to be immediately completable.
An exam date today or in the past is explicitly infeasible. A plan never
presents a grade or a probability of passing.

## Replanning, idempotency and revisions

A deliberate replan creates a new revision. A retry of the same logical request
returns the existing result. The client sends an `idempotency_key` scoped to the
authenticated learner and map. The key is reused on a network retry and replaced
only when the learner chooses Replan. The key is persisted with the plan, is
limited to 128 characters and is unique within that learner and map. Reusing a
key with a different daily-minutes, exam-date or diagnostic-session payload is
rejected with a conflict rather than silently returning the old plan. The
diagnostic session is part of the identity because placement changes learner
progress and therefore the plan inputs.

Revision allocation happens inside one database transaction. The map row is
locked, the next revision is computed and the plan, items and revision snapshot
are committed together. A unique index on the map and revision prevents
duplicate revision numbers. Postgres uses a row lock; SQLite uses a write lock.
A failed transaction leaves no partial revision. A concurrent identical request
returns the same stored plan, and concurrent intentional replans receive
distinct revision numbers.

`course_plan_revisions` stores the reason and a JSON snapshot. The revisions
endpoint returns every plan revision for the map, in stable revision order, and
only for its owner. Old revisions are not mutated when a new one is created.
Deleting the document cascades to the maps, plans, items, revisions and
diagnostic references.

## Dashboard

The dashboard applies current mastery and review evidence to the stored plan
without writing progress. It has explicit categories:

- Today: incomplete and due today.
- Overdue: incomplete with a target date earlier than the learner-local today.
- Upcoming: incomplete with a future target date.
- Due review: an active review obligation.
- Blocked: an unmet prerequisite, whether or not it has a target date.
- Unscheduled: incomplete, non-blocked work without a target date, with the
  reason stored on the item.
- Completed: mastered acquisition or completed work.

Completed items never appear in an active category. The item counts and the
category counts come from the same plan object. The dashboard also shows the
feasibility state and the stored diagnostic completion date when one exists.

## Readiness

The dashboard separates coverage, mastery, retention, diagnostic evidence,
unmatched content and evidence confidence. Coverage is mapped topics divided by
all visible topics. Mastery is mastered mapped concepts divided by mapped
concepts. Retention is mapped concepts that are not currently due divided by
mapped concepts. These are not combined into one percentage and are never
presented as a probability of passing.

When there is no mastery evidence the level is `insufficient_evidence`. The page
says so. General readiness and course-specific readiness stay separate because
the course map is private and may cover only part of the canonical curriculum.

## Data model

Both SQLite and PostgreSQL use the same seven tables:

- `course_documents`: owner, filename, detected content type, size, SHA-256,
  page count, status, error, original bytes, immutable extraction JSON and
  timestamps.
- `course_maps`: owner, document, course metadata JSON (including `origin` and
  `empty_reason`), daily minutes, status and confirmation time.
- `course_topics`: map, ordinal, original and current name, source location,
  parent and heading level, canonical concept, concept label, KP ordinals,
  confidence, rationale, status, student confirmation, direct and transitive
  prerequisites, supporting concepts, mention count, evidence line and rescue
  candidates JSON (`suggested_json`).
- `course_plans`: map, owner, revision, idempotency key, diagnostic session
  id, exam date, daily minutes and summary JSON.
- `course_plan_items`: plan, concept, topic, title, kind, prerequisite and
  mastery status, minutes, target date, position, part and total parts,
  unscheduled reason, completion and link.
- `course_plan_revisions`: immutable plan snapshot and replan reason.
- `course_mapper_diagnostics`: map, owner, existing diagnostic session id,
  status, report JSON and completion time.

Foreign keys cascade from the student and from the document. Deleting the
document deletes its map, topics, plans, items, revisions and diagnostic
references. The map itself can also be deleted through
`DELETE /api/course-mapper/maps/{id}` while the uploaded document is kept. Every query filters by the authenticated student id. A row owned by
another learner returns 404 rather than confirming that it exists.

## Privacy, provenance and deletion

The uploaded material is private to the learner, used only for that learner's
analysis and never published, added to canonical lessons or placed in a shared
marketplace. It is not sent to an OCR service. When the optional AI matching
assistant is enabled, pressing **Ask AI for a better match** sends only the
selected line, its section heading, the course title and the shortlist of
candidate concept labels. It does not send the uploaded file, the learner id or
the full extraction. If AI is disabled, no external call is made. The feature
remains useful with deterministic extraction and lexical mapping when AI is
unavailable.

The original, the extraction and the authored canonical curriculum are three
distinguishable records. Provenance is stored on each extracted field and on the
document row. The learner can delete the document at any time. Deletion cascades
to the derived records. Account deletion also removes them.

Copyright is not resolved by consent alone. The learner is responsible for
having the right to upload the document. Mathua does not claim that uploading
grants a licence to redistribute it and does not reproduce a large source text
in the plan or dashboard.

## Tests

Backend tests cover byte validation, DOCX extraction with headings and tables,
macro rejection, unsupported input, PDF text extraction, mapping confidence and
unmatched preservation, prerequisite-aware planning, oversized-item splitting,
completion from mastery, due-review override, deadline feasibility, exam-day
reservation, readiness evidence, plan idempotency, concurrent revision
allocation, complete revision history, exact diagnostic-to-map binding,
rejected-topic persistence, owner-scoped storage, cascade deletion, capability
denial for a Free account and the full upload, save, confirm, diagnostic, plan
and dashboard path for an entitled account.

Stage 2 adds extraction regression tests for hyphenated words, repeated
headers, ligatures, duplicate topics, schedule and assessment table separation,
empty documents and scanned PDFs. Mapping regression tests pin every known
false positive: `Derivatives`, `Topology`, `Calculus I`, `Group theory`,
`Galois theory`, `Number theory`, `Orthogonality` and generic phrases that used
to reach a probability or advanced theorem. Persistence tests cover corrections
across reload, a fresh login and a resave, a rejected topic that stays rejected,
and a low-confidence suggestion that cannot be silently confirmed.

Frontend unit tests cover the Free upgrade explanation, the entitled upload
surface, the extraction notes, the instructor field, assessment weights and
dates, the schedule, the parent hierarchy, the Now card, the Study next strip, the Course units
grouping, the low-confidence mapping that stays suggested, the Plan and
progress merge choice, the not-placed suggestion buttons and the optional AI
match button. Playwright covers the 320-pixel workflow,
the seven plan categories, focus movement, the graph-first overview, the
optional syllabus drawer, the in-workspace lesson panel, the first-run guide,
the Help page and the diagnostic starting without a review gate. The existing
route, navigation, icon, emoji, theme-token and API-caller guards are also run.

PostgreSQL parity is implemented but only exercised when `TEST_POSTGRES_DSN` is
set in the environment. A run without that variable is not a PostgreSQL
verification.

## Limitations

The mapper is lexical, not semantic. A syllabus that names a topic in wording
far from the canonical label can remain unmatched; the learner can then search
the canonical curriculum and choose the concept. The evaluation corpus is
authored, not a random sample of real institutions, so its 1.000 metrics are a
regression floor and not a promise for every upload.

The extractor reads text, so a scanned PDF with no text layer is reported as
requiring OCR rather than sent to OCR. A PDF whose text order is encoded in the
content stream rather than in coordinates can still lose reading order. A DOCX
that uses text boxes, footnotes or an embedded object as its only source of
topics is not read. A table that is drawn as separate images is not read. A
document with unusual heading styles can produce a flatter hierarchy than the
page shows.

Course Mapper does not create a public course catalogue, a second subscription
tier, a price, a trial or a payment flow. It does not send the uploaded document
to an external AI or OCR service. The optional matching assistant sends only
one line and its candidate list when the learner asks.
