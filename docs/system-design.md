# Mathua System Design

Mathua is an open-source adaptive mathematics learning platform. A single Go binary with web delivery mode  --  Next.js/React static export  --  sharing one engine core.

---

## Table of Contents

1. [High-Level Architecture](#1-high-level-architecture)
2. [Technology Choices](#2-technology-choices)
3. [Database Design](#3-database-design)
4. [Core Engine](#4-core-engine)
5. [FSRS-6 Review & Mastery](#5-fsrs-6-review--mastery)
6. [Grading System](#6-grading-system)
7. [API Layer](#7-api-layer)
8. [Frontend Architecture](#8-frontend-architecture)
9. [End-to-End Data Flow](#9-end-to-end-data-flow)
10. [Computerized Adaptive Testing (CAT)](#10-computerized-adaptive-testing-cat)
11. [Key Design Decisions & Trade-offs](#11-key-design-decisions--trade-offs)
12. [Mathua Plus, Entitlements and Billing](#12-mathua-plus-entitlements-and-billing)
13. [Production Operations and Backup](#13-production-operations-and-backup)
14. [Diagnostic and Placement](#14-diagnostic-and-placement)
15. [Mastery, Mastery Units and Checks](#15-mastery-mastery-units-and-checks)
16. [FSRS-6 Review and the 70/30 Scheduler](#16-fsrs-6-review-and-the-7030-scheduler)
17. [XP, Streaks, Levels, Leagues and Goals](#17-xp-streaks-levels-leagues-and-goals)
18. [Study Plans and Replanning](#18-study-plans-and-replanning)
19. [Quizzes and Timed Quizzes](#19-quizzes-and-timed-quizzes)
20. [Repair and FIRe](#20-repair-and-fire)
21. [Course Mapper, Reasoning Lab and Readiness](#21-course-mapper-reasoning-lab-and-readiness)
22. [Appendix: Learning Capability Map](#22-appendix-learning-capability-map)

---

## 1. High-Level Architecture

Mathua follows a five-layer architecture. All layers are compiled into a single Go binary. The UI layer has a single implementation  --  the web frontend (React/Next.js served as a static export)  --  calling into the same engine through the REST API.

![System Architecture](diagrams/system-design-architecture-dark.svg)

### Layer Breakdown

| Layer | Technology | Responsibility |
|-------|-----------|----------------|
| **UI** | React/Next.js (static export) | Rendering, user interaction, client state |
| **API** | `net/http` (Go stdlib) | REST endpoints, JWT auth, rate limiting, CORS |
| **Core Engine** | Go | DAG loading, FSRS-6 review scheduling, problem generation, mastery tracking, scoring, weakness propagation, CAT diagnostic |
| **Grading** | Go + SymPy (Python subprocess, shipped in the image) | 11 grading types: 8 pure-Go graders + SymPy for symbolic/polynomial/expression |
| **Storage** | SQLite on the Fly volume with Litestream replication; PostgreSQL supported | Persistence via `Repository` interface; production is SQLite plus object-storage backup, not a managed Postgres |

The architecture is streamlined with a single UI delivery method through the REST API.

---

## 2. Technology Choices

| Component | Choice | Rationale |
|-----------|--------|-----------|
| **Language** | Go | Single binary, fast compilation, excellent concurrency for subprocess management |
| **Database** | SQLite / PostgreSQL | SQLite is the production database on the Fly volume; PostgreSQL remains supported for multi-user or self-hosted deployments |
| **ORM** | None (raw SQL with `database/sql`) | Maximum control over query performance; schema is small enough that an ORM adds unnecessary abstraction |
| **Problem Generation** | Go functions + SymPy | All problems are procedurally generated  --  no static question bank. SymPy handles symbolic math equivalence checking |
| **Frontend** | Next.js 16 (static export) | Server-rendered React, static files served by the Go binary itself |
| **Styling** | Tailwind CSS + CSS custom properties | Dark/light theme through CSS variables, no runtime JS for theming |
| **Auth** | JWT (HS256) with bcrypt | Stateless auth, 30-day tokens, rate-limited endpoints |
| **Diagrams** | D2 | Declarative, auto-layout, pre-rendered to SVG for use in docs and the web app |

---

## 3. Database Design

### Schema Overview

The schema has 87 tables. The five that carry the learning loop are `students`, `concept_progress`,
`sessions`, `attempts` and `questions`. The rest support the product around them, including
`active_sessions`, `student_topic_speed`, `quiz_completions`, `avatar_images`,
`password_resets`, `identities`, `email_verifications`, `link_tokens`, `question_reports`,
`admin_invitations`, `admin_audit`, `server_sessions`, `schema_migrations`,
`personal_access_tokens`, `ai_connections`, `ai_routing_prefs`, `ai_usage_events` and the seven
Course Mapper tables described below.

![Data Model](diagrams/system-design-data-model-dark.svg)

### Table Details

**`students`**  --  User accounts

| Column | Type | Notes |
|--------|------|-------|
| `id` | TEXT PK | UUID |
| `name` | TEXT | Display name |
| `username` | TEXT | Unique login identifier |
| `password_hash` | TEXT | bcrypt hash |
| `course_id` | TEXT | Active course filter |
| `xp_total` | INTEGER | Lifetime XP, signed; negative balances are valid |
| `xp_today` | INTEGER | Signed daily net XP; resets via `xp_date` check |
| `xp_date` | TEXT | Date of `xp_today` bucket (`YYYY-MM-DD`) |
| `daily_xp_goal` | INTEGER | Daily goal (default 30, `xp.DefaultDailyGoal`; migrated from legacy 150 via versioned backfill `sqlite.go`) |
| `settings` | TEXT (JSON) | Arbitrary key-value settings (`pause_until`, `accommodations.extra_time`) |
| `diagnostic_completed` | INTEGER | Boolean flag |
| `share_token` | TEXT | `s_` + 12 random bytes (`internal/engine/engine.go`) |
| `league` | TEXT | `bronze`→`diamond` (`leaderboard`) |
| `league_week` | TEXT | ISO week |
| `league_moved` | INTEGER | Promotion/demotion flag |
| `created_at` | TEXT | ISO 8601 |

**`concept_progress`**  --  Per-concept student state with FSRS-6 review state

| Column | Type | Notes |
|--------|------|-------|
| `student_id` | TEXT PK FK | Composite with concept_id |
| `concept_id` | TEXT PK | Maps to DAG concept |
| `status` | TEXT | UNSEEN → LEARNING → PRACTICING → MASTERED |
| `streak` | INTEGER | Consecutive correct answers |
| `sm2_repetitions` | INTEGER | legacy SM-2 seed count; the active scheduler uses FSRS-6 |
| `sm2_interval` | INTEGER | Days until next review |
| `sm2_efactor` | REAL | Easiness factor (≥ 1.3) |
| `next_review_due` | TEXT | ISO 8601 date for spaced repetition |
| `weakness_score` | REAL | 0.0–1.0, propagated to dependents |
| `fsrs_stability` | REAL | FSRS-6 stability in days |
| `fsrs_difficulty` | REAL | FSRS-6 difficulty (1.0–10.0) |
| `fsrs_last_review` | TEXT | ISO 8601 timestamp of last review |

**`sessions`**  --  Practice sessions

| Column | Type | Notes |
|--------|------|-------|
| `id` | TEXT PK | UUID |
| `student_id` | TEXT FK | |
| `started_at` | TEXT | ISO 8601 timestamp |

**`attempts`**  --  Individual answer records

| Column | Type | Notes |
|--------|------|-------|
| `id` | INTEGER PK | Auto-increment |
| `session_id` | TEXT FK | |
| `concept_id` | TEXT | |
| `answer` | TEXT | Raw student input |
| `expected` | TEXT | Correct answer |
| `correct` | INTEGER | Boolean (0/1) |
| `elapsed_seconds` | REAL | Response time |
| `timestamp` | TEXT | |

**`questions`**  --  Optional pre-seeded bank

| Column | Type | Notes |
|--------|------|-------|
| `id` | INTEGER PK | |
| `concept_id` | TEXT | |
| `question` | TEXT | |
| `answer` | TEXT | |
| `explanation` | TEXT | |
| `difficulty` | REAL | 0.0–1.0 |

### Indexes

- `concept_progress(student_id)`  --  Fast progress lookups
- `concept_progress(student_id, status, mastered_at)`  --  Weekly leaderboard (`GetWeeklyLeaderboard` in `internal/storage/sqlite.go`)
- `sessions(student_id)`  --  Session history
- `attempts(session_id)`  --  Attempts per session
- `attempts(student_id, timestamp)`  --  Time-series queries
- `attempts(student_id, concept_id, timestamp)`  --  Aggregate efficacy `GetAllAttempts` (`sqlite.go:1924`)
- `questions(concept_id)`  --  Question lookup
- `students(share_token)`  --  Share link lookup (`migrate.go:69`)
- `active_sessions(student_id)`, `active_sessions(attempt_id)`  --  Session recovery
- `student_topic_speed(student_id)`  --  Per-topic learning speed

### SQLite Configuration

```sql
PRAGMA journal_mode=WAL;      -- Concurrent reads during writes
PRAGMA foreign_keys=ON;       -- Referential integrity
PRAGMA busy_timeout=5000;     -- 5s wait before locking error
```

### Migrations

Migrations are embedded directly in the application binary  --  no external migration tool. All DDL uses `CREATE TABLE IF NOT EXISTS`. Incremental migrations use `ALTER TABLE ... ADD COLUMN` guarded by error-checking for duplicate column names.

### Dual-Database Strategy

The `Repository` interface abstracts the storage layer (`store.go:1125`):

- **SQLiteStore**  --  Fully implemented (`sqlite.go:1`, `WAL` `migrate.go:23`), used for local dev and `DATABASE_URL=sqlite:mathua.db` / `:memory:` tests
- **PostgresStore**  --  Fully implemented via `pgx/v5/stdlib` (`postgres.go:21` `pgSchema`, `$1` placeholders, `STRING_AGG` for activity, `RANDOM()` for questions), used when `DATABASE_URL=postgres://` `main.go:80`

The codebase checks `DATABASE_URL` at startup and opens `pgx` for `postgres://` else `SQLite` (`mathua.db`).

### Course Mapper tables

The Plus Course Mapper adds seven owner-scoped tables: `course_documents`,
`course_maps`, `course_topics`, `course_plans`, `course_plan_items`,
`course_plan_revisions` and `course_mapper_diagnostics`. The document row holds
private original bytes and the immutable extraction. A map is an editable
overlay on the canonical DAG. Plans are revisioned snapshots, not a second
scheduler. A plan owns an idempotency key scoped to the learner and map, and a
unique map/revision index is allocated inside the write transaction. Diagnostic
references are bound to one map and one session and are never applied twice.
Foreign keys cascade from the student and from the document, so deleting an
upload removes every derived record. See
[`docs/course-mapper.md`](course-mapper.md).

---

## 4. Core Engine

The engine is the central orchestrator. It holds references to every subsystem and coordinates the full practice loop.

### Modules

| Module | File | Responsibility |
|--------|------|----------------|
| **DAG Loader** | `internal/concepts/` (`loader.go:13`, `dag.go`) | Loads `data/concepts/*.json` + `enrichment.json` heuristics (`Encompasses`, `InterferenceGroup`, `Variants`), validates no cycles/orphans/dup IDs, no singletons, encompass cycles, produces topological sort via Kahn's algorithm |
| **Scheduler** | `internal/scheduler/` (`computePriority`, `NextSmart` in `internal/scheduler/`) | Selects next concept using priority `0.5×days +0.2×(1-mastery)+0.3×weakness +5 if DECAYING +2 layering −3 interference`, interleaving window (no same subdomain in last 2), top-3 dissimilar + 70/30 new/review balance; FSRS-6 decides which reviews are due |
| **Generators** | 24 domain registries (`internal/generator/*`) | Every problem is generated on demand by a parameterized Go function via `Registry.GenerateContext(ctx{Seed,Difficulty})` `generator/registry.go:122`, no static question bank |
| **Mastery Machine** | `internal/mastery/` (`mastery/machine.go:41`, `sm2.go:34`) | State machine: UNSEEN → LEARNING → PRACTICING → MASTERED (with DECAYING at read time `14d` `mastery/status.go:24`), FSRS-6 review scheduling; legacy SM-2 fields seed the first interval |
| **Scoring** | `internal/scoring/` | Two scores: lifetime topic score (permanent) and weekly score (resets Monday) + `30` daily XP goal `xp.DefaultDailyGoal` (`xp/policy.go`) |
| **Weakness Propagation** | `Engine.PropagateWeakness` in `internal/engine/engine.go` | If a concept's weakness > 0.3, propagates `w × 0.3` to dependents |
| **Diagnostic** | `internal/diagnostic/` (`cat.go:1`, `report.go:11`) | Compressed covering set + info-gain CAT with `±0.3` evidence propagation, per-concept `KnowledgeConfidence 0–1`, frontier at max belief drop, supplemental when `<0.7` |
| **Planner** | `internal/planning/` | Course paths loaded from `data/courses.json` (30 courses) |
| **Lessons** | `internal/lessons/` | Markdown lesson content from `data/lessons/` + 3030 KP shards `data/lessons/kp/*.json` ×3 `audit_lessons.py:191` |

### DAG (Concept Graph)

Concept relationships are defined as JSON files:

```json
{
  "id": "algebra.quadratic-formula",
  "label": "Quadratic Formula",
  "domain": "algebra",
  "subdomain": "equations",
  "grading_type": "numeric",
  "prerequisites": ["algebra.quadratic-equations", "algebra.square-roots"],
  "mastery_threshold": { "streak": 3, "avg_time_seconds": 0 }
}
```

The DAG loader:
1. Loads all JSON files from `data/concepts/`
2. Validates: no cycles (DFS cycle detection), no orphaned prerequisites, no duplicate IDs
3. Produces a topological sort (Kahn's algorithm)
4. Builds bidirectional maps for `prereqsOf` and `dependentsOf`

### Scheduler

The scheduler selects the next concept using a priority formula:

```
priority = 0.5 × daysSinceLastSeen
         + 0.2 × (1 - masteryScore)
         + 0.3 × weaknessScore
```

Decaying concepts (≥14 days since last review) get `+5` priority bonus. The scheduler then maintains a **due-review-first selection** when selecting from the candidate pool  --  70% of questions should be new material, 30% should be spaced repetition reviews.

---

## 5. FSRS-6 Review & Mastery

![FSRS-6 & Mastery](diagrams/system-design-sm2-mastery-dark.svg)

### Mastery State Machine

Four stored states, one computed state. Advancement is decided by evidence, not by a streak.

| State | Transition | Condition |
|-------|-----------|-----------|
| **UNSEEN** → LEARNING | First correct answer | Evidence reaches the first rung |
| **LEARNING** → PRACTICING | Consistent across attempts | Evidence reaches the next rung |
| **PRACTICING** → MASTERED | Demonstrated and transferable | Evidence reaches the mastery rung |
| **MASTERED** → DECAYING | 14+ days idle | Computed at read time, never stored |

The evidence score is assembled from the last six attempts (`EvidenceWindow`). Each attempt
contributes by correctness, the difficulty it was served at, the variety of problem instance,
and elapsed time. A concept counts as demonstrated at `MasteryThreshold = 0.6` once at least
`MasteryEvidenceFloor = 6` attempts support it. An attempt with no recorded difficulty is
credited at `NeutralDifficulty = 0.55`, the difficulty the engine serves with no learner
information, rather than dropped.

**Status only moves forward.** A miss lowers the evidence score but does not un-learn a concept:
`MASTERED` is an exit, and decay asks about retention, not attainment. The `required_streak` and
`time_threshold` fields still exist, the FSRS-6 scheduler reads the review history to grade the next interval, but they no
longer gate the ladder.

This replaced a streak-based ladder, and the cost of the old one is worth recording because it
was invisible for months. All three tiers were gated on the single condition
`streak >= required AND avg time <= threshold`, so the ladder was one test repeated until the
streak was long enough: for the 3030 concepts whose `required_streak` is 10, `MASTERED` cost 30
consecutive correct answers, all-or-nothing, because one miss zeroed the streak. See
`docs/mastery-semantics.md` for the measurements and ADR-038 for the decision.

### FSRS-6 Spaced Repetition

Reviews are scheduled by FSRS-6, not SM-2. Each card carries stability (how long
retrievability stays high), difficulty (how hard the item is for this learner) and a
last-review timestamp. The scheduler computes current retrievability from elapsed time
and stability, grades the review from the learner's evidence and updates stability and
difficulty. The next due date is the point where retrievability falls to the target
retention, which is 0.90 by default, scaled by the learner's measured speed where the
policy allows.

SM-2 survives only as the seed for existing rows: a card with no FSRS state is
initialised from its SM-2 ease and interval once, then follows FSRS-6. New cards never
enter the SM-2 path. This preserves existing review history without keeping two
schedulers.


### XP Scoring

The task type does not change the base. Speed is not rewarded. There is no streak bonus.
Each of those three was removed on purpose, and `internal/xp/policy.go` records why in its
package comment.

The removed time multiplier paid for guessing and penalised careful work. The removed streak
bonus let a learner on a long run out-earn the same work done carefully.

```
base = EffortBase(timeThreshold)      # clamped to 1-5 XP, from expected effort
XP = int(base × PerformanceMultiplier)  # correct answers only
```

`PerformanceMultiplier` is 1.1 inside the concept's own time threshold and 1.0 outside it.
Because the base is clamped to 1-5 and the award truncates, `int(base × 1.1) == base` for every
base in range: on the integer award the tier is absorbed by rounding. It is still real in the
model, and `ExpectedXP` returns it as a float for the workload estimator to read.

The accountability rules, task-completion requirements and the calculated-versus-actual ledger
distinction are documented in [xp-accountability.md](architecture/xp-accountability.md).

### Levels

| Concepts Mastered | Title |
|-----------------|-------|
| 0 | Novice |
| 32 | Apprentice |
| 64 | Student |
| 96 | Scholar |
| 128 | Adept |
| 160 | Expert |
| 192 | Master |
| 224 | Grandmaster |
| 256 | Math Architect |

---

## 6. Grading System

The grading system uses a strategy pattern with a central Router that dispatches to the correct grader based on `grading_type`.

![Grading Pipeline](diagrams/system-design-grading-pipeline-dark.svg)

### Grader Strategies

| Grader | Grading Types | Implementation |
|--------|--------------|----------------|
| **Numeric** | `numeric` | Parses integers, decimals, fractions (`3/4`), mixed numbers (`1 1/2`, also the spoken `1 and 1/2`), scientific notation (`1e2`). Strips commas and leading `+`. Uses `big.Rat` for exact rational arithmetic. Float tolerance `1e-9`. Negative mixed numbers subtract their fraction (`-1 1/2` = -1.5). |
| **Multiple Choice** | `multiple_choice` | Case-insensitive equality + single-letter matching (e.g., `"B"` matches `"Option B"`). |
| **Comparison** | `comparison` | Operator matching: `>`, `<`, `=`, `>=`, `<=`, `!=`, `==`. |
| **Ordering** | `ordering` | Splits on whitespace/comma/semicolon/pipe. Positional exact match (order-sensitive). |
| **Tuple** | `tuple` | Strips parentheses and semicolons, splits on comma. Positional exact match. |
| **Complex** | `complex` | Preprocesses polar form `r(cos + i sin)`, handles `±`, converts `i` → `I`, delegates to SymPy. |
| **SymPy** | `symbolic`, `polynomial`, `expression` (and `complex`) | Long-lived Python subprocess. Sends JSON via stdin, reads JSON from stdout. |

There is no pure-Go fallback for the SymPy types: the production image installs Python + SymPy from `grading/requirements.txt` and the build fails if grading is unavailable, so this path is always present.

### SymPy Subprocess Integration

For symbolic math (polynomial simplification, expression equivalence), Mathua spawns a Python subprocess running `grading/sympy_service.py`:

1. **Input**: JSON line on stdin `{id, expected, answer}`
2. **Preprocessing**: Strip variable assignments (`y = ...`), strip `+ C` constants, normalize `e^x` → `exp(x)`, `ln` → `log`, `|x|` → `Abs(x)`, handle implicit multiplication (`2sin(x)` → `2*sin(x)`)
3. **Parsing**: `sympy.parsing.sympy_parser` with implicit multiplication support
4. **Symbolic equivalence**: `simplify(diff) == 0`, `expand(diff) == 0`, `trigsimp`, `radsimp`, `powsimp`, `factor`, `ee.equals(ea)`
5. **Numerical verification**: 10 random points checked within `1e-6` tolerance
6. **Output**: JSON line on stdout `{id, correct, feedback}`
7. **Safeguards**: 3-second `SIGALRM` timeout, 500-character input limit, character allowlist

The service is bundled into the production image (pinned `grading/requirements.txt`) and self-tested at build time; there is no pure-Go fallback for these types.

---

## 7. API Layer

The web server exposes a REST API through Go's standard `net/http` package. No external HTTP framework.

### Middleware Stack

| Middleware | Purpose |
|-----------|---------|
| `cors` | Sets `Access-Control-Allow-Origin` from `CORS_ALLOWED_ORIGINS` allowlist (`server.go:141`), handles OPTIONS (204), `Vary: Origin` |
| `mcpPublicCORS` | Wildcard CORS without credentials for public `.well-known/oauth-*`, `/api/mcp` and OAuth register/token/revoke routes, exposing `WWW-Authenticate`, `MCP-Protocol-Version` and `Mcp-Session-Id` |
| `logRequest` | Logs method and path |
| `authMiddleware` | Reads `Authorization: Bearer <token>`, validates `HS256` JWT (`auth.go:98`), injects `studentID` into context |
| `authLimiter` | Token-bucket rate limiter (5 rate, 10 burst, 1 min window) on auth endpoints `server.go:209` |
| `mcpLimiter` | Per-learner token-bucket limiter (120 rate, 40 burst, 1 min window) on `/api/mcp` keyed after PAT verification |
| `writeLimiter` | 20 burst, 3s window on write endpoints (`/api/study/answer`, `/api/quiz/*`, `/api/goal/*`, `/api/reviews/*`) `server.go:215` |
| `shareLimiter` | 10 burst, 6s window on `GET /api/share/*` `server.go:216` |

### All Routes

| Method | Path | Auth | Purpose |
|--------|------|------|---------|
| POST | `/api/auth/signup` | write: authLimiter | Create account → JWT |
| POST | `/api/auth/login` | write: authLimiter | Login → JWT |
| GET | `/api/auth/me` | Bearer | Current user + scores |
| GET | `/api/progress/{student_id}` | optional | All concept progress |
| GET | `/api/scores/{student_id}` | optional | Aggregated scores |
| GET | `/api/config` | no | `{auth_enabled: bool}` |
| GET | `/api/graph` | no | Full DAG node list |
| GET | `/api/leaderboard` | no | Weekly leaderboard |
| GET | `/api/leagues` | auth | Weekly leagues with promotion/demotion |
| POST | `/api/share` | auth | Enable/disable share link (`s_` token `internal/engine/engine.go`) |
| GET | `/api/share/{token}` | shareLimiter, public | Read-only parent/teacher report |
| GET | `/api/courses` | auth | Available courses (22) |
| GET | `/api/courses/{id}` | auth | Course detail + progress |
| POST | `/api/courses/{id}/diagnostic` | auth | Set course + activate path |
| GET | `/api/transcript` | auth | Transcript JSON or `?format=csv` |
| GET | `/api/course-mapper` | auth + `course_mapper` | Course documents and map headers for the caller |
| POST | `/api/course-mapper/documents` | auth + `course_mapper` | Private PDF/DOCX upload, extraction and draft map |
| GET | `/api/course-mapper/documents/{id}` | auth + `course_mapper` | Owner-scoped document metadata and map |
| DELETE | `/api/course-mapper/documents/{id}` | auth + `course_mapper` | Delete the document and every derived map, plan and diagnostic reference |
| POST | `/api/course-mapper/documents/{id}/retry` | auth + `course_mapper` | Retry extraction from the stored original |
| GET | `/api/course-mapper/maps/{id}` | auth + `course_mapper` | Read a map and its topics |
| PUT | `/api/course-mapper/maps/{id}` | auth + `course_mapper` | Save course metadata and topic/mapping corrections |
| POST | `/api/course-mapper/maps/{id}/confirm` | auth + `course_mapper` | Confirm the map without awarding XP or mastery |
| POST | `/api/course-mapper/maps/{id}/diagnostic` | auth + `course_mapper` | Start the existing CAT over mapped and weak prerequisite concepts |
| GET | `/api/course-mapper/maps/{id}/plan` | auth + `course_mapper` | Read the latest plan with current evidence and feasibility |
| POST | `/api/course-mapper/maps/{id}/plan` | auth + `course_mapper` | Build or replan; accepts an idempotency key and binds only this map's diagnostic |
| GET | `/api/course-mapper/maps/{id}/dashboard` | auth + `course_mapper` | Coverage, mastery, retention, weak prerequisites and not placed lines |
| GET | `/api/course-mapper/maps/{id}/revisions` | auth + `course_mapper` | Revision history for the plan |
| POST | `/api/goal` | auth | Prerequisite chain for concept_ids |
| POST | `/api/goal/diagnostic` | write: writeLimiter, optional | Start goal diagnostic |
| POST | `/api/goal/diagnostic/answer` | write: writeLimiter, optional | Submit goal diagnostic answer (graded via stored problem) |
| POST | `/api/goal/plan` | write: writeLimiter, optional | Persist diagnostic + readiness report |
| GET | `/api/weaknesses` | auth | Weakness scores by domain (`weakness >0.2`) |
| POST | `/api/goals/xp` | auth | Set daily XP goal (10–100, `xp.MinDailyGoal`–`xp.MaxDailyGoal`) |
| GET/PUT | `/api/settings` | auth | Student settings JSON (`pause_until`, `accommodations.extra_time`) |
| GET | `/api/reviews/due` | auth | Count due reviews (paused → 0) |
| POST | `/api/reviews/session` | write: writeLimiter, auth | Create review-only session |
| POST | `/api/reviews/answer` | write: writeLimiter, auth | Submit review answer |
| GET | `/api/lessons` | no | All lessons with progress (`?student_id=`) |
| GET | `/api/lessons/body` | no | Single lesson markdown body |
| GET | `/api/lessons/{id}/practice` | no | Generated/curated practice questions (`?count=5`), also writes the study anchor (expected answer + explanation) that `/api/study/answer` grades against, so a client cannot grade itself |
| GET | `/api/lessons/{id}/kp` | no | KP shards (3 per concept) with worked example |
| POST | `/api/study/answer` | write: writeLimiter, optional | Study seam `LessonQuiz→SubmitAnswer` (`CONTEXT.md` Seam), graded against the server-side anchor, never a client-supplied expected; 409 + re-serve when no anchor exists, `student_id` impersonation guard |
| POST | `/api/quiz/session` | write: writeLimiter, optional | Quiz every 50 XP at 80% difficulty (`quiz.go:1`) |
| POST | `/api/quiz/answer` | write: writeLimiter, optional | Submit quiz answer; a correct answer earns 20 XP through `QuizXP` (`internal/engine/engine.go`) |
| GET | `/api/admin/overview` | **admin** | Counts for the admin landing page: accounts, administrators, corpus size, stored questions, recent audit events |
| GET | `/api/admin/users` | **admin** | Search accounts by email / id / username / name (`?q=&limit=&offset=`). Projects `storage.AdminUser`, which has no field for a credential or for learning state |
| PATCH | `/api/admin/users/{id}` | **admin** | `{"role":"owner"\|"admin"\|"moderator"\|"student"}`, the only mutation. The body contributes one field; every other key is ignored. Refuses 409 when it would leave zero administrators and audits the change. See `docs/administration.md` for the permission matrix and `CanAssign` |
| GET | `/api/admin/audit` | **admin** | Audit trail, newest first. Read-only: no PUT/PATCH/DELETE route and no update or delete method on either store |
| GET | `/api/activity` | auth | Daily activity heatmap (`?days=365`) |
| GET | `/api/efficacy` | auth | First-pass/second-pass efficacy |
| GET | `/api/efficacy/all` | no | Aggregate efficacy across students |
| GET/POST/DELETE | `/api/tokens`, `/api/tokens/{id}` | auth (non-guest) | Create, list and revoke SHA-256 hashed Personal Access Tokens (`mth_pat_*`, `read:study` scope) |
| POST/DELETE | `/api/mcp` | PAT (`read:study`), `mcpPublicCORS`, `mcpLimiter` | Stateless read-only Streamable HTTP MCP JSON-RPC 2.0 server exposing 10 study tools (`docs/mcp-integrations.md`) |
| GET | `/.well-known/oauth-protected-resource`, `/.well-known/oauth-protected-resource/api/mcp`, `/.well-known/oauth-authorization-server` | public, `mcpPublicCORS` | RFC 9728 and RFC 8414 OAuth 2.1 discovery metadata (proxied by Cloudflare Worker on `mathua.com`) |
| POST/GET | `/api/mcp/oauth/{register,client,token,revoke}` | public, `mcpPublicCORS` | RFC 7591 DCR, PKCE S256 + RFC 8707 resource token exchange and RFC 7009 token revocation |
| POST | `/api/mcp/oauth/authorize` | auth (non-guest), strict `cors` | Learner approval/denial of an external MCP client request |
| GET/POST/PUT/DELETE | `/api/ai/providers`, `/api/ai/connections`, `/api/ai/routing`, `/api/ai/usage` | auth (providers public) | Global 30-provider AI ecosystem catalog, encrypted BYOK connections, per-task capability routing and usage logs |
| GET/POST | `/api/socratic/sessions`, `/api/socratic/turn` | auth, `aiLimiter`, `slowConcurrency` | Socratic Tutor studio and Course Mapper Socratic workspace sessions |
| GET | `/metrics` | `MATHUA_METRICS_TOKEN` or admin JWT | Prometheus text metrics (HTTP latency histograms, SQL pool stats, SymPy stats, rate-limiter keys/rejections and Go runtime) |
| GET | `/api/health` | no | `{"status":"ok"}` |

### Auth Flow

```
Signup: POST /auth/signup {name, username, password}
  → bcrypt hash password
  → CreateUser in SQLite
  → Generate HS256 JWT with 30-day expiry
  → Return {token, student_id, name}

Login: POST /auth/login {username, password}
  → FindByUsername
  → bcrypt.Compare
  → Generate JWT
  → Return token

Validate: Authorization: Bearer <token>
  → Parse HS256 JWT
  → Extract "sub" → studentID
  → Inject into context
```

JWT secret is from `JWT_SECRET` env var (hex-decoded 32 bytes or raw string ≥ 32 chars), or randomly generated each run.

---

## 8. Frontend Architecture

### Web App (Next.js 16  --  Static Export)

The frontend uses Next.js in static export mode  --  meaning the Go binary serves pre-built HTML/JS/CSS files with no Node.js runtime. This keeps deployment simple: a single Go binary that is both API server and file server.

**Directory structure:**

```
web/next-app/
├── app/                    # Next.js pages (App Router)
│   ├── page.tsx            # Home page
│   ├── diagnose/           # CAT diagnostic flow
│   ├── practice/           # Practice session
│   ├── progress/           # Progress visualization
│   ├── lessons/            # Lesson content
│   ├── leaderboard/        # Weekly scores
│   └── docs/               # Documentation
├── components/             # Shared React components
│   ├── Header.tsx          # Sticky nav bar
│   ├── FormulaBlock.tsx    # KaTeX formula display
│   └── ...
├── diagrams/               # D2 source files
├── public/diagrams/        # Pre-rendered SVGs
└── tailwind.config.js      # Custom theme
```

**State management:** Each page manages its own state with React hooks (`useState`, `useEffect`). No global state library  --  the API is the source of truth.

**API client:** Axios-based, with a thin wrapper in `lib/`.

**Theming:** CSS custom properties for dark/light mode. Uses a warm palette: dark backgrounds are `#0b0f1a` (not pure black), light surfaces are `#fefcf4` (warm parchment). Gold accent (`#c8a96e`) marks mastery and structure.

---

## 9. End-to-End Data Flow

Here's the complete flow when a student submits an answer:

![Request Flow](diagrams/system-design-request-flow-dark.svg)

### Step-by-Step

1. **Client** sends `POST /api/study/answer` with `{concept_id, answer, question}`
2. **Auth middleware** validates JWT, injects `studentID` into request context
3. **Handler** looks the question up in the server-side anchor, written when the question was served and calls `Engine.SubmitStudyAnswer(studentID, conceptID, answer, elapsed)`. There is no client-supplied expected answer to fall back on: no anchor means a 409 and a re-serve, not a guess.
4. **Grading**  --  route to the correct grader based on `grading_type`: numeric graders parse the answer, SymPy handles symbolic equivalence, etc.
5. **Machine**  --  `mastery.Machine.Next()` determines if the student's performance qualifies for a state transition (UNSEEN → LEARNING → etc.)
6. **FSRS-6**  --  `scheduler` computes stability, difficulty and the next due date from the target retention; legacy SM-2 fields seed a migrated learner
7. **Upsert**  --  `repo.UpsertProgress()` saves all state, including FSRS review state and legacy seed fields with an SQLite `ON CONFLICT ... DO UPDATE` query
8. **Weakness**  --  if the concept's weakness score exceeds 0.3, propagate to dependent concepts at `w × 0.3`
9. **Attempt**  --  `repo.RecordAttempt()` inserts a row into the `attempts` table
10. **XP**  --  `xp.Award()` computes the award from the concept's own effort base, then `repo.AddXP()` updates the student record
11. **Next**  --  the client refetches the practice set, which generates the next problem and writes its anchor. The scheduler picks the next concept on the following turn.
12. **Response**  --  JSON response with result, next question and session state

Total latency target: under 100ms for numeric grading, under 500ms for SymPy-based grading (including subprocess round-trip).

---

## 10. Computerized Adaptive Testing (CAT)

Mathua implements a compressed-covering + info-gain CAT to locate a student's knowledge frontier quickly. Instead of testing all 3030 concepts, the diagnostic asks two probes per concept in the covering set, bounded above by `maxTotalQuestions=45`. A wide scope reaches `minTotalQuestions=25`; a narrow one runs out of cover first and ends below it.

![CAT Diagnostic](diagrams/system-design-cat-diagnostic-dark.svg)

### Algorithm (`internal/diagnostic/cat.go:1`, `report.go:11`)

1. Load all concepts in topological order (from the DAG)
2. Build a minimal covering set via `compressedCover()` over the DAG’s prerequisite closure
3. Repeatedly pick the concept with maximal `infoGain()` (max entropy reduction at `~0.5` belief)
4. Generate a question; grade `correct+fast` vs `correct` vs `wrong`
5. Propagate evidence: **correct** → `+0.3` belief to all prerequisites; **wrong** → `-0.3` to all dependents + related (Bayes conflict weighting)
6. Track per-concept `KnowledgeConfidence 0–1`; `Frontier` is the highest belief drop between sorted beliefs
7. Stop when every concept has `≥2` probes and `confidence ≥0.7`; otherwise run `supplementalDiagnostic()` to probe low-confidence concepts
8. Report `DiagnosticReport{PlacementCourseID, FrontierIdx, GapsByDomain, UnassessedByDomain, InsufficientEvidenceByDomain, MasteryLevels, CompletionEstimates}` (`report.go:11`) with `50/100/300 XP` completion estimates (`report.go:43`). A demonstrated gap needs two probes; an unprobed concept is unassessed, and a single-probe low-belief concept is insufficient evidence.

### Key Properties

- **Covering-set + info-gain efficiency**: `2 × |cover|` probes, `≤ 45` total, vs `666` exhaustive; `80%` difficulty targeting via `engine.computeDifficulty` `engine.go:873`
- **Evidence propagation**: correct boosts prereqs, wrong penalizes postrequisites, finds frontier even with conflicting evidence
- **Mastery + automaticity**: `fast` (`elapsed < timeThreshold`) distinguishes `PRACTICING` vs `LEARNING` placement
- **Optimistic merge**: Retaking does not delete progress; `ApplyGoalResults` in `internal/engine/engine.go` merges with `Practicing/Learning` vs `Unseen`
- **Time-bounded**: Per-concept `AvgTimeSeconds` threshold; slow answers are `!fast` for diagnostic purposes

### Goal-Oriented Diagnostic

A variant that targets a specific set of concept goals. `StartWithPath` runs the same
info-gain CAT, restricted to the caller's path rather than the whole graph:
1. Collects all prerequisite chains for the target concepts
2. Picks each question by information gain over the covering set, within that path
3. Produces a readiness assessment: which prerequisites are mastered and which need work

---

## 11. Key Design Decisions & Trade-offs

### Why Go over Python or Node.js?

| Factor | Go | Python | Node.js |
|--------|-------|--------|---------|
| Single binary deploy | Yes | Requires runtime | Requires runtime |
| SymPy subprocess | Natural with `os/exec` | Native | Indirect |
| Concurrency | Goroutines | GIL | Event loop |
| Compile-time safety | Strong | Runtime | Runtime |
| Startup time | ~5ms | ~500ms | ~100ms |

The biggest win: a single ~15MB binary that is both API server and static file server. Deploy with `scp mathua user@server: && ./mathua --serve`.

### Why SQLite + PostgreSQL (not just one)?

| Scenario | Database | Reason |
|----------|----------|--------|
| Student running locally | SQLite | Zero config, no server, file-based |
| Self-hosted / homelab | SQLite | Same binary, just point at a path |
| Multi-user web deployment | PostgreSQL | Concurrent writes, connection pooling |
| CI / Tests | SQLite (`:memory:`) | Fast, isolated, reproducible |

The `Repository` interface makes this transparent. The schema is identical across both databases.

### Why Generated Questions (not a static bank)?

- **Infinite variety**: Every session is unique
- **No cheating**: A static bank can be memorized and shared
- **Adaptive difficulty**: Parameters can be tuned in real-time based on student performance
- **No storage**: Questions are generated on-demand and never persisted

Trade-off: generation latency. Complex polynomial questions require a SymPy subprocess round-trip (typically 50–200ms). Simple numeric questions are pure Go and take <1ms.

### Why No ORM?

The schema has 87 tables with straightforward relationships. Raw SQL with `database/sql` gives:
- Full control over query optimization (especially the FSRS-6 review upsert and leaderboard queries)
- No query generation overhead
- Transparent SQL for debugging
- Easy to port between SQLite and PostgreSQL

Trade-off: more boilerplate for CRUD operations. Worth it for the control over the FSRS-6 review upsert query and leaderboard computation.

### Why D2 over alternatives?

The project previously used Mermaid. D2 provides:
- Superior auto-layout (especially for directed graphs with many nodes)
- Cleaner syntax  --  declarative, readable, version-control friendly
- First-class theme support (light/dark themes via `-t 0` / `-t 200`)
- Pre-rendered SVGs  --  no runtime rendering cost

### Why Static Next.js Export (not SSR)?

The Go binary serves the Next.js static export directly. This means:
- No Node.js server needed in production
- A single port for both API and static files
- Simpler deployment  --  just the Go binary plus the `out/` directory
- Trade-off: no server-side rendering, but for a learning app this is acceptable

---

## 12. Mathua Plus, Entitlements and Billing

The free learning loop is not gated: lessons, diagnostic, practice, mastery, review,
quizzes and history remain available to every eligible account. Mathua Plus adds three
server-enforced capabilities:

| Capability | Surface | Enforcement |
|---|---|---|
| `reasoning_lab` | `/reasoning`, `/api/reasoning/*` | `authMiddleware(requireCapability(...))` |
| `course_mapper` | `/course-mapper`, `/api/course-mapper/*` | `authMiddleware(requireCapability(...))` |
| `readiness_retention` | Course Mapper dashboard | additional check inside the dashboard handler |
| `integrations` | `/api/ai/connections`, `/api/ai/routing`, `/api/ai/usage` | `authMiddleware(requireCapability(...))` |

The capability vocabulary and the resolver live in `internal/entitlements`. The resolver
is fail-closed: a premium plan needs a future `ValidUntil` for active, trialing or
canceled-but-paid-through state, or a future `GraceUntil` for past due. A missing row,
unknown plan or unreadable store resolves to Free. `advanced_analytics`,
`unlimited_practice` and `export` are declared but have no route; they are reserved seams,
not advertised capabilities.

An approved contributor receives every premium capability at entitlement-read time. The
grant is not a subscription row and a billing webhook cannot overwrite it. Revocation
falls back to any valid paid state and then to Free. The registry is keyed by the
immutable numeric GitHub id, and the username is display data only.

Billing is provider-independent. `internal/billing` owns the subscription state machine;
`internal/storage` applies a verified event, the subscription row and the entitlement row
in one transaction. The Paddle adapter under `internal/billing/paddle` supports both sandbox
and production and is live in production with one active product. The production prices are
USD 10 monthly and USD 84 annual, and the production configuration rejects a sandbox key. It
verifies the `Paddle-Signature` HMAC over the raw body, deduplicates by `event_id`, rejects
stale events and maps subscription, transaction and adjustment events onto the same state
machine. Only approved adjustments revoke access; `chargeback_reverse` restores a stored
paid period, and `subscription.updated` with a scheduled cancellation records `CancelAt`
without ending access early. The adapter also mints customer portal sessions and schedules
cancellation at the next billing period. `checkout_available` requires a configured adapter
and `MATHUA_BILLING_CHECKOUT_ENABLED`; `prices_approved` requires available production
checkout. Provider-reported payments, refunds and
chargebacks are recorded in `billing_transactions` with integer minor units and provider fee
and earnings; the operator command `mathua admin reconcile-paddle-transactions [--apply]`
imports completed payments idempotently, dry-run by default. Reconciliation is not automatic
and no automatic dunning or proration exists.

The commercial tables are `entitlements`, `billing_subscriptions`, `billing_events`,
`billing_transactions`, `contributors` and `contributor_audit`. Course Mapper adds seven
owner-scoped tables, and MCP plus the global AI ecosystem add `personal_access_tokens`,
`ai_connections`, `ai_routing_prefs` and `ai_usage_events`. All are included in the
87-table count.

## 13. Production Operations and Backup

Production is a Fly app with one machine, a SQLite database on the `mathua_data` volume
and Litestream replicating to Cloudflare R2 every ten seconds with thirty-day history.
The entrypoint restores the newest generation when the local database is missing, then
resumes replication. The restore drill is documented in `docs/backups.md` and automated
by `scripts/verify-litestream-restore.sh`, which restores to an isolated temporary
directory and checks `PRAGMA integrity_check` and application counts before printing
PASS.

A snapshot listing and a restored file are not proof of a usable restore. The integrity
query and application read queries must pass. If the replica or credentials are
unavailable, record the exact dependency and do not claim a production restore.

For horizontal multi-replica scaling, the same binary supports process role separation
(`--role=web|worker` or `MATHUA_ROLE`), PostgreSQL pool tuning (`MATHUA_DB_MAX_OPEN`,
`MATHUA_DB_MAX_IDLE`, `MATHUA_DB_CONN_MAX_LIFETIME`) with optional read-replica routing
(`DATABASE_READ_URL`), Redis shared caching and distributed token-bucket rate limiting
(`REDIS_URL`), standalone HTTP SymPy grading with an ADR-006 circuit breaker
(`SYMPY_SERVICE_URL` and `grading/sympy_http_server.py`), per-replica load shedding
(`MATHUA_MAX_INFLIGHT`) and Prometheus metrics (`GET /metrics` with
`MATHUA_METRICS_TOKEN`). Multi-process Fly manifests live in `deploy/fly.scale.toml`,
`deploy/Dockerfile.sympy` and `deploy/fly.sympy.toml`.

## 14. Diagnostic and Placement

The diagnostic is a computerised adaptive test, not a quiz. It exists to place a learner
at the edge of what they can do, so the first lesson is neither trivial nor unreachable.

The session selects the item with the highest expected information gain for the current
ability estimate, updates that estimate after each answer and stops when the estimate is
precise enough or the item budget is spent. The result is a placement course, per-domain
mastery levels, completion estimates and a gap list. It is stored as a diagnostic session
and a mastery snapshot; it awards no XP and does not write practice attempts. The learner
can retake it, and a retake replaces the placement rather than stacking a second one.

The important invariant is that a diagnostic answer changes placement, not mastery
evidence. A learner cannot master a concept by guessing on the diagnostic. A failed or
interrupted session remains recoverable, and the same session id is bound to the course
map that requested it so a retry cannot attach a diagnostic to the wrong map.

Tests cover item selection, the stopping rule, report shape, recovery and the
diagnostic-to-map binding. The implementation is `internal/diagnostic`, the learner
surface is `/onboard`, and the durable state is the diagnostic session plus the mastery
snapshot.

## 15. Mastery, Mastery Units and Checks

Mastery is evidence over a window, not a streak of correct answers. The engine records
attempts with a concept id, correctness, elapsed time and task type. The mastery machine
reads the recent window, requires a minimum number of correct answers inside the time
threshold and refuses to advance while a prerequisite is unmastered.

A mastery unit is the quiz-sized group a check draws from. Units partition the concept
graph by domain and depth band. A unit normally holds several concepts; a small number of
singleton units are explicit exceptions rather than accidental one-question quizzes. The
unit rules live in `internal/concepts` and are validated by
`cmd/validate-mastery-units`.

The gate is deliberately conservative: new material stays locked until prerequisites are
mastered, a mastered concept can still return for review, and a review never grants
acquisition of a new prerequisite. The repair path exists because a learner can lose
mastery after a gap, and the system must offer a targeted route back rather than a full
reset.

Tests pin the window, the time threshold, prerequisite blocking, unit partitioning,
singleton exceptions and the mastery-derived completion state.

## 16. FSRS-6 Review and the 70/30 Scheduler

Two different questions are easy to confuse: when a mastered concept is due for review,
and which item the next session should show.

FSRS-6 answers the first. Each review state carries stability, difficulty, the last review
time and a retrievability estimate. The scheduler computes the next due date from current
stability and the target retention of 0.90. A successful review raises stability; a lapse
lowers it and brings the concept back sooner. SM-2 fields remain in the schema only as the
migration seed for old rows; they are not the active scheduler.

The session scheduler answers the second. It ranks candidate concepts by days since last
seen, weakness, mastery, decay, prerequisite layering and an interference penalty. It then
maintains the 70/30 balance: roughly 70% new or practising material and 30% spaced
reviews, with reviews of mastered concepts allowed through the prerequisite gate. FSRS-6
decides which reviews are due; it does not replace the 70/30 selection rule.

The invariant is that a review cannot introduce a concept whose prerequisites are
unmastered, and a new concept cannot jump the queue merely because it is interesting.
Tests cover due-date computation, lapse handling, the 70/30 split and the interference
rule. The implementation is `internal/scheduler` with FSRS state in the review tables.

## 17. XP, Streaks, Levels, Leagues and Goals

XP is an effort signal, not a score. The award starts from an effort base for the task
type, applies a performance multiplier inside the time threshold and caps the result. A
miss does not award XP, a rush costs a small amount and the diagnostic awards none. The
daily goal is `xp.DefaultDailyGoal` (30), and the profile and progress surfaces read the
same constant.

Streaks count consecutive study days in the learner's local date, not UTC. Levels are
derived from lifetime XP. Leagues compare a weekly score inside a cohort, with privacy
settings for named, anonymous and hidden participation. Goals and plans are separate from
XP: a plan says what to study, a goal says how much, and XP records what happened.

The invariants are that XP is idempotent per submission, a retry cannot award twice, and
changing a display surface cannot change the stored total. Tests cover the award table,
the rush and miss cases, the daily reset, streak boundaries and league privacy.

## 18. Study Plans and Replanning

A study plan turns a course map and an exam date into dated work. It expands the confirmed
concepts, respects the prerequisite DAG, estimates minutes from the learner's speed and
available daily time, reserves the exam day and splits oversized items into parts. Items
that cannot fit are shown as unscheduled with a reason, not silently dropped.

The plan is persisted with a revision. A replan preserves approved corrections, keeps the
old revision as an immutable snapshot and allocates a new revision. Completing an item is
derived from mastery, not from a button, and a due review can override the next planned
item without destroying the plan.

The invariants are that no plan contains a contradictory prerequisite order, no learner
loses a correction on replan and idempotent retries cannot create duplicate plans. Tests
cover feasibility, oversized items, due-review override, revision history and the
diagnostic binding.

## 19. Quizzes and Timed Quizzes

A mastery check is a short closed-book quiz over a mastery unit. It draws diverse items,
uses the same graders as practice and gates advancement on the result. A timed quiz is a
separate timed run with its own items, baseline and replay record; it does not silently
change mastery when the timer expires.

Both surfaces use the same answer grading, LaTeX normalization and proof handling as
ordinary practice. A retake is allowed only when the gate is due again. Immediate remedial
work is offered after a failed check, and a failed run remains visible in history rather
than being erased.

Tests cover item selection, the gate, timing, replay, remedial routing and the rule that a
timed quiz cannot award mastery outside its own result.

## 20. Repair and FIRe

Repair is the targeted path after a lapse. It identifies the weak prerequisite or concept,
offers a short sequence of focused items and returns the learner to the main plan when the
evidence recovers. FIRe is the scheduling policy that decides when a repair sequence is
worth starting; it is not a second mastery model.

The invariant is that repair changes the same mastery evidence as practice. It cannot
create a parallel progress record, and it cannot bypass the prerequisite graph. Tests
cover replay fallback, streak reset, the review clock and the no-op case where the concept
is already healthy.

## 21. Course Mapper, Reasoning Lab and Readiness

Course Mapper is a private overlay on the canonical graph. An uploaded PDF or DOCX is
parsed into blocks, topics are mapped with a confidence and rationale, the learner
confirms or corrects the map, and the existing diagnostic and planner run over confirmed
concepts. Lines that are not placed stay visible; an unconfirmed mapping is never counted as
covered. The original document is owner-scoped and deletable.

Reasoning Lab is a separate assessment surface. Its exercises are original, mapped to a
concept and knowledge point and graded on assumptions, counterexamples or proof order. An
attempt writes a reasoning row, not XP or mastery, and the answer key never leaves the
server.

Readiness and Retention is the Course Mapper dashboard. It reports coverage, mastery,
retention risk, review debt, recent accuracy and prerequisite weaknesses with the evidence
and sample size behind each figure. It does not claim an exam-pass probability.

The invariant across all three is that Plus adds analysis and practice, not a second
curriculum. Concept ids and prerequisite edges are shared; no Plus feature rewrites a
canonical lesson or creates a canonical concept from an upload.

## 22. Appendix: Learning Capability Map

The numbered sections above describe the original engine in depth. This map is the
short index to the capabilities a learner actually sees, including the ones added
after the first design document was written. Each row names the owner package, the
learner surface and the state it reads or writes.

| Capability | Owner | Learner surface | Durable state |
|---|---|---|---|
| Checked prerequisite graph | `internal/concepts` | `/graph`, `/domains`, `/concept/[id]` | `data/concepts`, concept edges |
| Lessons and provenance | `internal/lessons` | `/study`, `/learn` | lesson shards, `data/lessons` |
| Adaptive diagnostic | `internal/diagnostic` | `/onboard`, `/diagnose` | diagnostic session and report |
| Generated practice | `internal/generator` | `/study`, `/learn`, `/session` | generated item, attempt |
| Answer grading | `internal/grader`, `internal/exact`, `internal/proof` | practice, review, quiz | `attempts`, `answer_submissions` |
| Mastery evidence | `internal/mastery`, `internal/engine` | practice, review, profile | `concept_progress`, mastery window |
| FSRS-6 review | `internal/scheduler`, FSRS state | `/review`, `/plan` | due date, stability, difficulty, retrievability |
| XP, levels, streaks, leagues | `internal/xp`, `internal/levels`, `internal/leaderboard` | `/profile`, `/leaderboard` | XP events, student totals, league week |
| Daily goal and study plan | `internal/planning`, goals | `/plan`, `/profile` | plan and goal rows |
| Quizzes and timed quizzes | `internal/quiz`, `internal/timedquiz` | `/timed-quiz`, `/session` | quiz run, item, baseline |
| Repair and FIRe | `internal/repair`, `internal/fire` | review and admin surfaces | remedial queue, policy state |
| Authored solution schemas | `internal/solutions` | lesson explanation | `data/lessons/solutions` |
| Reasoning Lab | `internal/reasoning` | `/reasoning` (Plus) | `reasoning_attempts` |
| Readiness dashboard | `internal/coursemapper` | `/course-mapper` dashboard (Plus) | map, diagnostic, plan, mastery snapshots |
| Course Mapper | `internal/coursemapper` | `/course-mapper` (Plus) | private document, map, topics, plan |
| Notifications | `internal/notifications` | `/notifications`, push | delivery, subscription, preferences |
| Friends | friends feature flag | `/friends` | friendship and block rows |
| AI assistant | `internal/ai` | assistant dock | quota only; message text is not stored |
| Efficacy analytics | efficacy handlers | `/efficacy`, `/profile` | aggregate event and attempt data |
| Admin and moderation | `internal/admin`, `internal/server/adminv2.go` | `/admin` | staff roles, reports, audit |
| Privacy and deletion | `internal/storage` | `/settings`, `/privacy` | account-scoped rows, contributor detach |
| Accessibility and PWA | `components/SkipLink`, service worker | every route | no learner data |
| Media and diagrams | `internal/lessons`, diagram assets | lesson figures | diagram metadata and assets |

The table is deliberately a map, not a second specification. The package and the
tests remain the authority for behavior. It exists so a reader can see that the
learning system is broader than diagnostic, grading, mastery and review alone.

Narrative detail: the learning capabilities in this table are expanded in
sections 14-21. Diagnostic and placement is §14, mastery and mastery units are
§15, FSRS-6 review and the 70/30 scheduler are §16, XP, streaks, levels, leagues
and goals are §17, study plans and replanning are §18, quizzes and timed quizzes
are §19, repair and FIRe are §20, and Course Mapper, Reasoning Lab and readiness
are §21. The remaining rows are infrastructure or surface inventories; the
package and its tests are authoritative for them.

## Summary

Mathua is an intentionally simple system. One language (Go), production SQLite on a Fly volume with Litestream to Cloudflare R2, plus PostgreSQL support (SQLite + PostgreSQL via `pgx/v5` `storage/postgres.go:21` / `storage/sqlite.go:1`, same `Repository` `internal/storage/store.go`), one engine core with a single delivery method through the REST API. The complexity is in the algorithms  --  FSRS-6 spaced repetition at the 0.90 target retention, CAT compressed-cover + info-gain diagnostics, 24 generator registries covering 3030 concepts across 25 domains, 11 grading types via `Router`  --  not in the infrastructure. Every component can be understood by reading its source file start to finish.

