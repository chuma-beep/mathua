package storage

const schema = `
CREATE TABLE IF NOT EXISTS students (
    id                   TEXT PRIMARY KEY,
    name                 TEXT NOT NULL,
    username             TEXT,
    password_hash        TEXT,
    created_at           TEXT NOT NULL DEFAULT (datetime('now')),
    xp_total             INTEGER NOT NULL DEFAULT 0,
    xp_today             INTEGER NOT NULL DEFAULT 0,
    xp_date              TEXT,
    diagnostic_completed INTEGER NOT NULL DEFAULT 0,
    diagnostic_completed_at TEXT NOT NULL DEFAULT '',
    daily_xp_goal        INTEGER NOT NULL DEFAULT 30,
    settings             TEXT NOT NULL DEFAULT '{}',
    league               TEXT NOT NULL DEFAULT 'bronze',
    league_week          TEXT NOT NULL DEFAULT '',
    league_moved         INTEGER NOT NULL DEFAULT 0,
    share_token          TEXT NOT NULL DEFAULT '',
    profile_id           TEXT NOT NULL DEFAULT '',
    friend_code          TEXT NOT NULL DEFAULT '',
    email                TEXT NOT NULL DEFAULT '',
    google_id            TEXT NOT NULL DEFAULT '',
    avatar_url           TEXT NOT NULL DEFAULT '',
    email_verified       INTEGER NOT NULL DEFAULT 0,
    token_version        INTEGER NOT NULL DEFAULT 0,
    country              TEXT NOT NULL DEFAULT '',
    country_at           TEXT NOT NULL DEFAULT '',
    device               TEXT NOT NULL DEFAULT '',
    last_seen_at         TEXT NOT NULL DEFAULT ''
);

-- One row per learner per UTC day, written when the learner is first seen that
-- day. The students row remembers only the latest country and device, so
-- without this table "where was activity last week" has no answer. The device
-- is a coarse class (mobile, tablet or desktop), never a user agent, and no IP
-- address is stored: the edge resolves the country and the origin keeps only
-- the code it was given.
CREATE TABLE IF NOT EXISTS learner_country_days (
    student_id TEXT NOT NULL,
    day        TEXT NOT NULL,
    country    TEXT NOT NULL,
    device     TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (student_id, day)
);
CREATE INDEX IF NOT EXISTS idx_learner_country_days_day ON learner_country_days(day);

-- The XP ledger. xp_total and xp_today are running counters for the profile;
-- this table is the history behind them, and the only honest source for "XP
-- earned this week". Without it a weekly board can only count mastered
-- concepts, which is not effort. UNIQUE(student_id, event_key) is the
-- duplicate-award guard: the key names the attempt, and the insert is part of
-- the same transaction that moves the counters.
CREATE TABLE IF NOT EXISTS xp_events (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    student_id TEXT NOT NULL,
    amount     INTEGER NOT NULL,
    reason     TEXT NOT NULL DEFAULT '',
    event_key  TEXT NOT NULL,
    created_at INTEGER NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_xp_events_event ON xp_events(student_id, event_key);
CREATE INDEX IF NOT EXISTS idx_xp_events_week ON xp_events(created_at);
CREATE INDEX IF NOT EXISTS idx_xp_events_student_week ON xp_events(student_id, created_at);

-- Effort-integrity observations for XP accountability. One row per graded
-- answer, keyed by the answer that produced it, so a retry cannot double count.
-- This is evidence for detection and an audit trail, not an XP system: the
-- ledger above remains the only place a balance moves. answer_signature is a
-- one-way digest, never the answer text.
CREATE TABLE IF NOT EXISTS effort_signals (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    student_id       TEXT    NOT NULL,
    task_kind        TEXT    NOT NULL,
    task_id          TEXT    NOT NULL,
    review_run_id    TEXT    NOT NULL DEFAULT '',
    concept_id       TEXT    NOT NULL DEFAULT '',
    attempt_key      TEXT    NOT NULL,
    correct          INTEGER NOT NULL DEFAULT 0,
    dont_know        INTEGER NOT NULL DEFAULT 0,
    mastered         INTEGER NOT NULL DEFAULT 0,
    legacy_penalty   INTEGER NOT NULL DEFAULT 0,
    elapsed_seconds  REAL    NOT NULL DEFAULT 0,
    difficulty       REAL    NOT NULL DEFAULT 0,
    answer_signature TEXT    NOT NULL DEFAULT '',
    xp_earned        INTEGER NOT NULL DEFAULT 0,
    created_at       INTEGER NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_effort_signals_attempt
    ON effort_signals(student_id, task_kind, task_id, attempt_key);
CREATE INDEX IF NOT EXISTS idx_effort_signals_student_time
    ON effort_signals(student_id, created_at);

-- One durable review run per review session. A run is completed and finalized
-- only when the scheduler reports no more due concepts; abandoned and partial
-- runs stay active and never receive a performance verdict.
CREATE TABLE IF NOT EXISTS review_runs (
    id               TEXT PRIMARY KEY,
    student_id       TEXT    NOT NULL,
    started_at       INTEGER NOT NULL,
    completed_at     INTEGER NOT NULL DEFAULT 0,
    finalized_at     INTEGER NOT NULL DEFAULT 0,
    status           TEXT    NOT NULL DEFAULT 'active',
    xp_adjustment    INTEGER NOT NULL DEFAULT 0,
    xp_note          TEXT    NOT NULL DEFAULT '',
    xp_reason_code   TEXT    NOT NULL DEFAULT '',
    xp_source        TEXT    NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_review_runs_student_status
    ON review_runs(student_id, status);

-- Weekly league membership. A row is a learner's seat in one league for one
-- week, written by the transition and never rewritten while the week is open:
-- the seat is what makes "my league" stable even as XP moves the standings.
-- league_weeks is the idempotency marker, the transition inserts it first in
-- the same transaction, so a retry after a crash sees it and stops instead of
-- promoting the same cohort twice.
CREATE TABLE IF NOT EXISTS league_members (
    week       TEXT    NOT NULL,
    student_id TEXT    NOT NULL,
    tier       TEXT    NOT NULL,
    league_no  INTEGER NOT NULL,
    xp         INTEGER NOT NULL DEFAULT 0,
    rank       INTEGER NOT NULL DEFAULT 0,
    movement   TEXT    NOT NULL DEFAULT 'new',
    from_tier  TEXT    NOT NULL DEFAULT '',
    PRIMARY KEY (week, student_id)
);

CREATE INDEX IF NOT EXISTS idx_league_members_cohort ON league_members(week, tier, league_no, xp DESC);

-- One row per answered diagnostic question, keyed by session and concept.
-- The diagnostic has no attempt token in its wire format, so the pair is the
-- identity; replaying it returns the same verdict instead of grading twice.
CREATE TABLE IF NOT EXISTS diagnostic_answers (
    attempt_id TEXT PRIMARY KEY,
    response   TEXT NOT NULL,
    created_at INTEGER NOT NULL
);

-- One row per accepted study answer, keyed by the client's submission id.
-- The row is inserted in the same transaction as the attempt, progress, topic
-- speed and XP award, so a retry either replays the stored response or sees no
-- row at all. request_hash rejects the same key carrying a different answer.
CREATE TABLE IF NOT EXISTS answer_submissions (
    student_id    TEXT    NOT NULL,
    operation     TEXT    NOT NULL,
    submission_id TEXT    NOT NULL,
    request_hash  TEXT    NOT NULL,
    response_json TEXT    NOT NULL DEFAULT '',
    attempt_id    INTEGER NOT NULL DEFAULT 0,
    created_at    INTEGER NOT NULL,
    PRIMARY KEY (student_id, operation, submission_id),
    FOREIGN KEY (student_id) REFERENCES students(id)
);

CREATE TABLE IF NOT EXISTS study_answer_effects (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    student_id    TEXT    NOT NULL,
    submission_id TEXT    NOT NULL,
    effect        TEXT    NOT NULL,
    payload_json  TEXT    NOT NULL DEFAULT '',
    created_at    INTEGER NOT NULL,
    attempts      INTEGER NOT NULL DEFAULT 0,
    next_attempt_at INTEGER NOT NULL,
    claimed_until INTEGER NOT NULL DEFAULT 0,
    processed_at  INTEGER NOT NULL DEFAULT 0,
    last_error    TEXT    NOT NULL DEFAULT '',
    UNIQUE (student_id, submission_id, effect),
    FOREIGN KEY (student_id) REFERENCES students(id)
);

CREATE INDEX IF NOT EXISTS idx_study_answer_effects_pending
    ON study_answer_effects (processed_at, next_attempt_at, claimed_until);

CREATE TABLE IF NOT EXISTS league_weeks (
    week      TEXT PRIMARY KEY,
    closed_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS concept_progress (
    student_id       TEXT    NOT NULL,
    concept_id       TEXT    NOT NULL,
    status           TEXT    NOT NULL DEFAULT 'UNSEEN',
    streak           INTEGER NOT NULL DEFAULT 0,
    best_streak      INTEGER NOT NULL DEFAULT 0,
    avg_response_time REAL   NOT NULL DEFAULT 0,
    attempts         INTEGER NOT NULL DEFAULT 0,
    last_attempted   TEXT,
    last_reviewed    TEXT,
    next_review_due  TEXT,
    sm2_repetitions  INTEGER NOT NULL DEFAULT 0,
    sm2_interval     INTEGER NOT NULL DEFAULT 0,
    sm2_efactor      REAL    NOT NULL DEFAULT 2.5,
    mastered_at      TEXT,
    weakness_score   REAL    NOT NULL DEFAULT 0,
    placement_seeded INTEGER NOT NULL DEFAULT 0,
    is_provisional   INTEGER NOT NULL DEFAULT 0,
    fsrs_stability   REAL,
    fsrs_difficulty  REAL,
    fsrs_last_review TEXT,
    PRIMARY KEY (student_id, concept_id),
    FOREIGN KEY (student_id) REFERENCES students(id)
);

CREATE TABLE IF NOT EXISTS sessions (
    id         TEXT PRIMARY KEY,
    student_id TEXT NOT NULL,
    started_at TEXT NOT NULL DEFAULT (datetime('now')),
    FOREIGN KEY (student_id) REFERENCES students(id)
);

CREATE TABLE IF NOT EXISTS attempts (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id      TEXT    NOT NULL,
    student_id      TEXT    NOT NULL,
    concept_id      TEXT    NOT NULL,
    answer          TEXT    NOT NULL,
    expected        TEXT    NOT NULL,
    correct         INTEGER NOT NULL DEFAULT 0,
    elapsed_seconds REAL    NOT NULL DEFAULT 0,
    timestamp       TEXT    NOT NULL DEFAULT (datetime('now')),
    question        TEXT    NOT NULL DEFAULT '',
    source          TEXT    NOT NULL DEFAULT '',
    explanation     TEXT    NOT NULL DEFAULT '',
    -- Difficulty the generator served this question at, 0.3-1.0. NULL means the attempt
    -- predates the column, or the question was not generated at all, so difficulty is
    -- *unknown* rather than zero. Evidence has to be able to tell those apart, so this is
    -- nullable and never backfilled with a plausible-looking number.
    difficulty      REAL,
    FOREIGN KEY (session_id) REFERENCES sessions(id),
    FOREIGN KEY (student_id) REFERENCES students(id)
);

CREATE INDEX IF NOT EXISTS idx_progress_student  ON concept_progress(student_id);
CREATE INDEX IF NOT EXISTS idx_progress_mastered ON concept_progress(student_id, status, mastered_at);
CREATE INDEX IF NOT EXISTS idx_sessions_student  ON sessions(student_id);
CREATE INDEX IF NOT EXISTS idx_attempts_session  ON attempts(session_id);
CREATE INDEX IF NOT EXISTS idx_attempts_student  ON attempts(student_id, timestamp);
CREATE INDEX IF NOT EXISTS idx_attempts_cover    ON attempts(student_id, concept_id, timestamp);
CREATE INDEX IF NOT EXISTS idx_attempts_timestamp ON attempts(timestamp);

CREATE TABLE IF NOT EXISTS questions (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    concept_id TEXT    NOT NULL,
    question   TEXT    NOT NULL,
    answer     TEXT    NOT NULL,
    explanation TEXT   NOT NULL DEFAULT '',
    source     TEXT    NOT NULL DEFAULT '',
    difficulty REAL   NOT NULL DEFAULT 0.5
);

CREATE INDEX IF NOT EXISTS idx_questions_concept ON questions(concept_id);

CREATE TABLE IF NOT EXISTS active_sessions (
    session_id      TEXT PRIMARY KEY REFERENCES sessions(id) ON DELETE CASCADE,
    student_id      TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    concept_id      TEXT NOT NULL,
    concept_name    TEXT NOT NULL DEFAULT '',
    expected_answer TEXT NOT NULL,
    attempt_id      TEXT NOT NULL UNIQUE,
    question        TEXT NOT NULL,
    explanation     TEXT NOT NULL DEFAULT '',
    diagram         TEXT NOT NULL DEFAULT '',
    is_review       INTEGER NOT NULL DEFAULT 0,
    answered        INTEGER NOT NULL DEFAULT 0,
    last_concept_id TEXT NOT NULL DEFAULT '',
    session_review  INTEGER NOT NULL DEFAULT 0,
    session_new     INTEGER NOT NULL DEFAULT 0,
    difficulty      REAL,
    kp_ordinal      INTEGER NOT NULL DEFAULT 0,
    item_grading_type TEXT NOT NULL DEFAULT '',
    updated_at      TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_active_sessions_student ON active_sessions(student_id);
CREATE INDEX IF NOT EXISTS idx_active_sessions_attempt ON active_sessions(attempt_id);

CREATE TABLE IF NOT EXISTS student_topic_speed (
    student_id    TEXT NOT NULL,
    concept_id    TEXT NOT NULL,
    efactor       REAL NOT NULL DEFAULT 2.5,
    interval      INTEGER NOT NULL DEFAULT 0,
    repetitions   INTEGER NOT NULL DEFAULT 0,
    learning_speed REAL NOT NULL DEFAULT 1.0,
    updated_at    TEXT NOT NULL DEFAULT (datetime('now')),
    PRIMARY KEY (student_id, concept_id),
    FOREIGN KEY (student_id) REFERENCES students(id)
);
CREATE INDEX IF NOT EXISTS idx_topic_speed_student ON student_topic_speed(student_id);

-- Batch 1 (Quiz 150 XP gate): one row per completed mastery-check quiz.
-- xp_total is the lifetime snapshot at completion; earned XP since then is
-- summed from positive xp_events so negative balances do not change the gate.
CREATE TABLE IF NOT EXISTS quiz_completions (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    student_id   TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    completed_at TEXT NOT NULL DEFAULT (datetime('now')),
    xp_total     INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_quiz_completions_student ON quiz_completions(student_id, completed_at);

-- Timed quizzes are separate from the 50 XP mastery check. baseline_at is
-- the rollout boundary: only positive XP ledger events at or after it count
-- toward the 150 XP gate.
CREATE TABLE IF NOT EXISTS timed_quiz_baselines (
    student_id   TEXT PRIMARY KEY REFERENCES students(id) ON DELETE CASCADE,
    baseline_xp  INTEGER NOT NULL DEFAULT 0,
    baseline_at  INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS timed_quiz_runs (
    id                TEXT PRIMARY KEY,
    student_id        TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    started_at        INTEGER NOT NULL,
    deadline_at       INTEGER NOT NULL,
    completed_at      INTEGER NOT NULL DEFAULT 0,
    status            TEXT NOT NULL DEFAULT 'active',
    question_count    INTEGER NOT NULL DEFAULT 0,
    correct_count     INTEGER NOT NULL DEFAULT 0,
    unanswered_count  INTEGER NOT NULL DEFAULT 0,
    xp_earned         INTEGER NOT NULL DEFAULT 0,
    created_at        INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_timed_quiz_runs_student
    ON timed_quiz_runs(student_id, status, deadline_at);
CREATE UNIQUE INDEX IF NOT EXISTS uidx_timed_quiz_active
    ON timed_quiz_runs(student_id) WHERE status = 'active';

CREATE TABLE IF NOT EXISTS timed_quiz_items (
    id               TEXT PRIMARY KEY,
    run_id           TEXT NOT NULL REFERENCES timed_quiz_runs(id) ON DELETE CASCADE,
    concept_id       TEXT NOT NULL,
    position         INTEGER NOT NULL,
    question         TEXT NOT NULL,
    expected_answer  TEXT NOT NULL,
    explanation      TEXT NOT NULL DEFAULT '',
    grading_type     TEXT NOT NULL DEFAULT '',
    difficulty       REAL,
    served_at        INTEGER NOT NULL,
    answered_at      INTEGER NOT NULL DEFAULT 0,
    elapsed_seconds  REAL NOT NULL DEFAULT 0,
    answer           TEXT NOT NULL DEFAULT '',
    correct          INTEGER NOT NULL DEFAULT 0,
    status           TEXT NOT NULL DEFAULT 'served',
    submission_id    TEXT NOT NULL DEFAULT '',
    xp_earned        INTEGER NOT NULL DEFAULT 0,
    UNIQUE(run_id, concept_id)
);
CREATE INDEX IF NOT EXISTS idx_timed_quiz_items_run
    ON timed_quiz_items(run_id, position);

-- One row per spaced-review attempt. attempt_id is the idempotency key.
CREATE TABLE IF NOT EXISTS review_events (
    id                INTEGER PRIMARY KEY AUTOINCREMENT,
    student_id        TEXT NOT NULL,
    concept_id        TEXT NOT NULL,
    attempt_id        TEXT NOT NULL UNIQUE,
    rating            INTEGER NOT NULL,
    correct           INTEGER NOT NULL,
    elapsed_seconds   REAL NOT NULL,
    reviewed_at       INTEGER NOT NULL,
    stability_before  REAL,
    difficulty_before REAL,
    due_before        TEXT,
    stability_after   REAL,
    difficulty_after  REAL,
    due_after         TEXT,
    created_at        INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_review_events_student
    ON review_events(student_id, reviewed_at);

CREATE TABLE IF NOT EXISTS avatar_images (
    student_id   TEXT PRIMARY KEY REFERENCES students(id) ON DELETE CASCADE,
    content_type TEXT NOT NULL,
    bytes        BLOB NOT NULL,
    updated_at   TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS password_resets (
    token_hash TEXT PRIMARY KEY,
    student_id TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    expires_at TEXT NOT NULL,
    used       INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS identities (
    provider       TEXT NOT NULL,
    provider_id    TEXT NOT NULL,
    student_id     TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    email          TEXT NOT NULL DEFAULT '',
    email_verified INTEGER NOT NULL DEFAULT 0,
    linked_at      TEXT NOT NULL DEFAULT (datetime('now')),
    PRIMARY KEY (provider, provider_id)
);
CREATE INDEX IF NOT EXISTS idx_identities_student ON identities(student_id);

CREATE TABLE IF NOT EXISTS email_verifications (
    token_hash TEXT PRIMARY KEY,
    student_id TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    expires_at TEXT NOT NULL,
    used       INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS link_tokens (
    token_hash TEXT PRIMARY KEY,
    student_id TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    expires_at TEXT NOT NULL,
    used       INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS question_reports (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    reporter_id TEXT NOT NULL DEFAULT '',
    concept_id  TEXT NOT NULL DEFAULT '',
    kind        TEXT NOT NULL DEFAULT 'question',
    question    TEXT NOT NULL DEFAULT '',
    expected    TEXT NOT NULL DEFAULT '',
    explanation TEXT NOT NULL DEFAULT '',
    lesson_id   TEXT NOT NULL DEFAULT '',
    source      TEXT NOT NULL DEFAULT '',
    session_id  TEXT NOT NULL DEFAULT '',
    attempt_id  TEXT NOT NULL DEFAULT '',
    answer_given     TEXT NOT NULL DEFAULT '',
    grading_type     TEXT NOT NULL DEFAULT '',
    answer_hint      TEXT NOT NULL DEFAULT '',
    answer_input_mode TEXT NOT NULL DEFAULT '',
    reason      TEXT NOT NULL DEFAULT 'other',
    detail      TEXT NOT NULL DEFAULT '',
    status      TEXT NOT NULL DEFAULT 'open',
    resolution  TEXT NOT NULL DEFAULT '',
    resolved_by TEXT NOT NULL DEFAULT '',
    resolved_at TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_reports_status  ON question_reports(status, created_at);
CREATE INDEX IF NOT EXISTS idx_reports_concept ON question_reports(concept_id);

-- The last time an account opened its own report history. A resolved report
-- newer than this is unread; one shared timestamp is enough because the page
-- lists every report at once. Deleting the account removes the marker.
CREATE TABLE IF NOT EXISTS report_views (
    student_id TEXT PRIMARY KEY REFERENCES students(id) ON DELETE CASCADE,
    seen_at    TEXT NOT NULL DEFAULT '',
    cleared_at TEXT NOT NULL DEFAULT ''
);

-- One optional screenshot per report. The bytes live beside the moderation
-- record so deleting an account removes the image with the report that named
-- it, and no upload can outlive the queue entry that explains it.
CREATE TABLE IF NOT EXISTS report_images (
    report_id    INTEGER PRIMARY KEY REFERENCES question_reports(id) ON DELETE CASCADE,
    content_type TEXT NOT NULL,
    bytes        BLOB NOT NULL,
    created_at   TEXT NOT NULL DEFAULT (datetime('now'))
);

-- Live diagnostic runs. The adaptive model is a graph of beliefs over the whole
-- path, so it cannot be rebuilt from the attempts table; it is stored as the
-- diagnostic package's own encoded snapshot. Before this table the run lived
-- only in memory and every deploy answered the next question with
-- "diagnostic session not found". student_id is indexed because ResetProgress
-- and account deletion must evict the rows, not just the map entries.
CREATE TABLE IF NOT EXISTS diagnostic_sessions (
    id           TEXT PRIMARY KEY,
    student_id   TEXT NOT NULL DEFAULT '',
    data         BLOB NOT NULL,
    updated_at   INTEGER NOT NULL,
    retry_counts TEXT NOT NULL DEFAULT '{}',
    retry_total  INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_diagnostic_sessions_student ON diagnostic_sessions(student_id);
CREATE INDEX IF NOT EXISTS idx_diagnostic_sessions_updated ON diagnostic_sessions(updated_at);

-- Staff invitations. The raw token is never stored, only its SHA-256 hash, so a database read
-- cannot yield a usable credential. A row is never deleted: a revoked or expired invitation is
-- history, and deleting it would erase the record of who offered production access and to whom.
CREATE TABLE IF NOT EXISTS admin_invitations (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    token_hash  TEXT NOT NULL,
    email       TEXT NOT NULL DEFAULT '',
    role        TEXT NOT NULL,
    invited_by  TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL DEFAULT (datetime('now')),
    expires_at  TEXT NOT NULL,
    accepted_at TEXT NOT NULL DEFAULT '',
    accepted_by TEXT NOT NULL DEFAULT '',
    revoked_at  TEXT NOT NULL DEFAULT '',
    revoked_by  TEXT NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_admin_invitations_token ON admin_invitations(token_hash);
CREATE INDEX IF NOT EXISTS idx_admin_invitations_email ON admin_invitations(email);

-- Product announcements. They are global rows, so ResetProgress and account
-- deletion never remove the announcement itself. Reads are per learner and are
-- removed with the account. Body is Markdown rendered through the lesson
-- sanitizer on the client.
CREATE TABLE IF NOT EXISTS announcements (
    id           TEXT PRIMARY KEY,
    title        TEXT NOT NULL,
    body         TEXT NOT NULL,
    published    INTEGER NOT NULL DEFAULT 0,
    created_at   INTEGER NOT NULL,
    published_at INTEGER NOT NULL DEFAULT 0,
    created_by   TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_announcements_published ON announcements(published, published_at);

CREATE TABLE IF NOT EXISTS announcement_reads (
    student_id      TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    announcement_id TEXT NOT NULL REFERENCES announcements(id) ON DELETE CASCADE,
    read_at         INTEGER NOT NULL,
    PRIMARY KEY (student_id, announcement_id)
);

CREATE INDEX IF NOT EXISTS idx_announcement_reads_announcement ON announcement_reads(announcement_id);

-- Announcement clears hide the current feed from one learner without deleting
-- the global announcement or another learner's feed.
CREATE TABLE IF NOT EXISTS announcement_views (
    student_id TEXT PRIMARY KEY REFERENCES students(id) ON DELETE CASCADE,
    cleared_at INTEGER NOT NULL
);

-- Notification preferences. Phase 1 stores the policy only; generation and
-- delivery live in later phases. Existing learners are backfilled by data
-- migration 7, and every account creation path ensures a row.
CREATE TABLE IF NOT EXISTS notification_preferences (
    student_id          TEXT PRIMARY KEY REFERENCES students(id) ON DELETE CASCADE,
    email_enabled       INTEGER NOT NULL DEFAULT 1,
    push_enabled        INTEGER NOT NULL DEFAULT 0,
    digest              TEXT NOT NULL DEFAULT 'immediate',
    in_app_enabled      INTEGER NOT NULL DEFAULT 1,
    reviews_enabled     INTEGER NOT NULL DEFAULT 1,
    study_enabled       INTEGER NOT NULL DEFAULT 0,
    milestones_enabled  INTEGER NOT NULL DEFAULT 1,
    inactivity_enabled  INTEGER NOT NULL DEFAULT 0,
    preferred_time_min  INTEGER NOT NULL DEFAULT 1080,
    study_days          TEXT NOT NULL DEFAULT '',
    study_time_min      INTEGER NOT NULL DEFAULT 1080,
    timezone            TEXT NOT NULL DEFAULT 'UTC',
    quiet_start_min     INTEGER NOT NULL DEFAULT 1320,
    quiet_end_min       INTEGER NOT NULL DEFAULT 420,
    paused_until        INTEGER NOT NULL DEFAULT 0,
    created_at          INTEGER NOT NULL,
    updated_at          INTEGER NOT NULL
);

-- A notification is the durable feed item. dedupe_key makes generation
-- idempotent, so a retried scan cannot create a second copy of one event.
CREATE TABLE IF NOT EXISTS notifications (
    id          TEXT PRIMARY KEY,
    student_id  TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    kind        TEXT NOT NULL,
    dedupe_key  TEXT NOT NULL,
    title       TEXT NOT NULL,
    body        TEXT NOT NULL,
    href        TEXT NOT NULL DEFAULT '',
    created_at  INTEGER NOT NULL,
    read_at     INTEGER NOT NULL DEFAULT 0,
    canceled_at INTEGER NOT NULL DEFAULT 0,
    UNIQUE (student_id, dedupe_key)
);

CREATE INDEX IF NOT EXISTS idx_notifications_student_created ON notifications(student_id, created_at);
CREATE INDEX IF NOT EXISTS idx_notifications_student_read ON notifications(student_id, read_at);

-- Per-channel delivery attempts. A row is created only when a channel is
-- considered, and the claim fields are the future worker's lease.
CREATE TABLE IF NOT EXISTS notification_deliveries (
    notification_id  TEXT NOT NULL REFERENCES notifications(id) ON DELETE CASCADE,
    channel          TEXT NOT NULL,
    status           TEXT NOT NULL DEFAULT 'pending',
    attempts         INTEGER NOT NULL DEFAULT 0,
    next_attempt_at  INTEGER NOT NULL DEFAULT 0,
    claimed_until    INTEGER NOT NULL DEFAULT 0,
    provider_id      TEXT NOT NULL DEFAULT '',
    last_error       TEXT NOT NULL DEFAULT '',
    suppressed_reason TEXT NOT NULL DEFAULT '',
    sent_at          INTEGER NOT NULL DEFAULT 0,
    opened_at        INTEGER NOT NULL DEFAULT 0,
    clicked_at       INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (notification_id, channel)
);

CREATE INDEX IF NOT EXISTS idx_notification_deliveries_due ON notification_deliveries(status, next_attempt_at);

-- Per-student scan watermarks for milestone and inactivity detection.
CREATE TABLE IF NOT EXISTS notification_scan_state (
    student_id  TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    kind        TEXT NOT NULL,
    watermark   INTEGER NOT NULL DEFAULT 0,
    updated_at  INTEGER NOT NULL,
    PRIMARY KEY (student_id, kind)
);

-- Browser push endpoints, one row per device. The endpoint is the primary key:
-- a browser hands the same endpoint to every tab and to a repeat subscribe, and
-- a device that clears storage simply stops being reachable.
CREATE TABLE IF NOT EXISTS notification_push_subscriptions (
    endpoint        TEXT PRIMARY KEY,
    student_id      TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    p256dh          TEXT NOT NULL,
    auth            TEXT NOT NULL,
    user_agent      TEXT NOT NULL DEFAULT '',
    created_at      INTEGER NOT NULL,
    updated_at      INTEGER NOT NULL,
    last_success_at INTEGER NOT NULL DEFAULT 0,
    failures        INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_notification_push_student ON notification_push_subscriptions(student_id);

-- Administration. The role column itself is added by the migration list below rather than
-- here: this DDL runs on every boot, and ALTER TABLE ADD COLUMN is not idempotent. The
-- default is 'student', so every existing row is a learner until an operator promotes it.
--
-- One row per privileged mutation. actor_id is deliberately not a foreign key: a trail that
-- is deleted along with the account it records is not a trail. before_json/after_json hold the
-- non-sensitive AdminUser projection only, a password hash cannot reach them because the
-- projection cannot express one.
CREATE TABLE IF NOT EXISTS admin_audit (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    actor_id    TEXT NOT NULL DEFAULT '',
    action      TEXT NOT NULL,
    entity_type TEXT NOT NULL DEFAULT '',
    entity_id   TEXT NOT NULL DEFAULT '',
    before_json TEXT NOT NULL DEFAULT '',
    after_json  TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_admin_audit_created ON admin_audit(created_at);
CREATE INDEX IF NOT EXISTS idx_admin_audit_actor   ON admin_audit(actor_id);
CREATE INDEX IF NOT EXISTS idx_admin_audit_entity   ON admin_audit(entity_type, entity_id);

-- Fix 6: durable server-side sessions (study anti-cheat expected answers,
-- admin triage logins). Short-lived diag/quiz sessions stay in memory by
-- design (capability UUIDs, 1h janitor; a restart just means a retake).
CREATE TABLE IF NOT EXISTS server_sessions (
    kind       TEXT NOT NULL,
    key        TEXT NOT NULL,
    value      TEXT NOT NULL DEFAULT '',
    expires_at TEXT NOT NULL DEFAULT '',
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    PRIMARY KEY (kind, key)
);

CREATE INDEX IF NOT EXISTS idx_server_sessions_expiry ON server_sessions(expires_at);

-- Per-identity daily AI request counters.
--
-- A counter is a day-scoped row keyed by an opaque usage_key, not a column on
-- students, for two reasons. A guest has no students row, and the guest's
-- identity is an IP rather than an id, so the key can not be a foreign key. And
-- a row per day lets the daily budget roll over without a reset job.
--
-- ResetProgress deliberately does not touch this table. A learner who could
-- refill their AI budget by resetting progress would have no budget at all;
-- DeleteAccount does clear it, because the account is gone.
CREATE TABLE IF NOT EXISTS ai_usage (
    usage_key TEXT NOT NULL,
    day       TEXT NOT NULL,
    requests  INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (usage_key, day)
);

CREATE INDEX IF NOT EXISTS idx_ai_usage_day ON ai_usage(day);

-- Fix 7: version tracking for one-time data backfills. DDL stays
-- idempotent (IF NOT EXISTS); data fixes below run exactly once.
-- NOTE: no UNIQUE constraints are added here on purpose, legacy username
-- colliding groups (same lower form twice) still exist and are renamed
-- manually; a UNIQUE would fail migration on real databases.
-- FIRe-inspired implicit credit, shadow only. These tables record what an
-- implicit repetition would have been worth; no query in the scheduler reads
-- them, so production due dates and review order are unchanged.
CREATE TABLE IF NOT EXISTS implicit_credit_targets (
    student_id        TEXT    NOT NULL,
    target_concept_id TEXT    NOT NULL,
    credit_epoch      INTEGER NOT NULL DEFAULT 1,
    created_at        INTEGER NOT NULL,
    PRIMARY KEY (student_id, target_concept_id)
);

CREATE TABLE IF NOT EXISTS implicit_credit_allocations (
    student_id        TEXT    NOT NULL,
    source_attempt_id TEXT    NOT NULL,
    raw_units         INTEGER NOT NULL,
    allocated_units   INTEGER NOT NULL,
    target_count      INTEGER NOT NULL,
    dropped_count     INTEGER NOT NULL,
    created_at        INTEGER NOT NULL,
    PRIMARY KEY (student_id, source_attempt_id)
);

CREATE TABLE IF NOT EXISTS implicit_credit_events (
    student_id        TEXT    NOT NULL,
    source_attempt_id TEXT    NOT NULL,
    target_concept_id TEXT    NOT NULL,
    credit_epoch      INTEGER NOT NULL,
    scaled_units      INTEGER NOT NULL,
    retained_units    INTEGER NOT NULL,
    discarded_units   INTEGER NOT NULL,
    discard_reason    TEXT    NOT NULL DEFAULT '',
    voided_at         INTEGER,
    voided_by         TEXT    NOT NULL DEFAULT '',
    void_reason       TEXT    NOT NULL DEFAULT '',
    created_at        INTEGER NOT NULL,
    PRIMARY KEY (student_id, source_attempt_id, target_concept_id)
);

CREATE INDEX IF NOT EXISTS idx_credit_events_target
    ON implicit_credit_events(student_id, target_concept_id, credit_epoch);

CREATE TABLE IF NOT EXISTS implicit_credit_ordinals (
    student_id          TEXT    NOT NULL,
    target_concept_id   TEXT    NOT NULL,
    credit_epoch        INTEGER NOT NULL,
    ordinal             INTEGER NOT NULL,
    state               TEXT    NOT NULL CHECK (state IN ('banked','projected','stale')),
    banked_at           INTEGER NOT NULL,
    projected_at        INTEGER,
    baseline_due        TEXT,
    counterfactual_due  TEXT,
    attempts            INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (student_id, target_concept_id, credit_epoch, ordinal)
);

-- Active FIRe applications. One row per ordinal actually applied to a real
-- due date. The unique keys make a retry or a second worker replay, never a
-- second scheduling transition.
CREATE TABLE IF NOT EXISTS implicit_credit_applications (
    student_id         TEXT    NOT NULL,
    target_concept_id  TEXT    NOT NULL,
    credit_epoch       INTEGER NOT NULL,
    ordinal            INTEGER NOT NULL,
    source_concept_id  TEXT    NOT NULL DEFAULT '',
    source_attempt_id  TEXT    NOT NULL,
    applied_at         INTEGER NOT NULL,
    actual_due         TEXT    NOT NULL DEFAULT '',
    proposed_due       TEXT    NOT NULL DEFAULT '',
    stability_before   REAL,
    stability_after    REAL,
    difficulty_before  REAL,
    difficulty_after   REAL,
    reviews_deferred   INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (student_id, target_concept_id, credit_epoch, ordinal),
    UNIQUE (student_id, source_attempt_id, target_concept_id, credit_epoch)
);

CREATE INDEX IF NOT EXISTS idx_credit_applications_attempt
    ON implicit_credit_applications(student_id, source_attempt_id);

-- Durable activation state. Environment configuration may request active
-- mode, but this row is the server-side acknowledgement an operator must
-- write before any credit can be applied.
CREATE TABLE IF NOT EXISTS fire_activations (
    id              TEXT PRIMARY KEY,
    mode            TEXT NOT NULL,
    cohort          TEXT NOT NULL,
    acknowledged_by TEXT NOT NULL,
    acknowledged_at INTEGER NOT NULL,
    updated_at      INTEGER NOT NULL,
    revision        INTEGER NOT NULL
);

-- Server-side subscription state. Mathua owns this row; no payment provider is
-- consulted at read time, and an anonymous or missing row resolves to Free in
-- internal/entitlements. valid_until is the end of the paid period as a Unix
-- nanosecond timestamp, with 0 meaning "not recorded", which the resolver
-- treats as Free rather than as a lifetime grant.
CREATE TABLE IF NOT EXISTS entitlements (
    student_id  TEXT PRIMARY KEY,
    plan        TEXT NOT NULL DEFAULT 'free',
    status      TEXT NOT NULL DEFAULT 'unknown',
    source      TEXT NOT NULL DEFAULT '',
    valid_until INTEGER NOT NULL DEFAULT 0,
    grace_until INTEGER NOT NULL DEFAULT 0,
    updated_at  INTEGER NOT NULL,
    revision    INTEGER NOT NULL DEFAULT 1,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_entitlements_plan_status
    ON entitlements(plan, status);

CREATE TABLE IF NOT EXISTS billing_subscriptions (
    student_id               TEXT PRIMARY KEY,
    provider                 TEXT NOT NULL DEFAULT '',
    provider_customer_id     TEXT NOT NULL DEFAULT '',
    provider_subscription_id TEXT NOT NULL DEFAULT '',
    price_id                 TEXT NOT NULL DEFAULT '',
    status                   TEXT NOT NULL DEFAULT 'unknown',
    current_period_end       INTEGER NOT NULL DEFAULT 0,
    trial_ends_at            INTEGER NOT NULL DEFAULT 0,
    cancel_at                INTEGER NOT NULL DEFAULT 0,
    canceled_at              INTEGER NOT NULL DEFAULT 0,
    grace_until              INTEGER NOT NULL DEFAULT 0,
    last_event_at            INTEGER NOT NULL DEFAULT 0,
    updated_at               INTEGER NOT NULL,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_billing_subscription_provider
    ON billing_subscriptions(provider, provider_subscription_id)
    WHERE provider_subscription_id != '';

CREATE TABLE IF NOT EXISTS billing_events (
    id                       INTEGER PRIMARY KEY AUTOINCREMENT,
    provider                 TEXT NOT NULL,
    event_id                 TEXT NOT NULL,
    event_type               TEXT NOT NULL,
    student_id               TEXT NOT NULL DEFAULT '',
    provider_subscription_id TEXT NOT NULL DEFAULT '',
    occurred_at              INTEGER NOT NULL,
    received_at              INTEGER NOT NULL,
    outcome                  TEXT NOT NULL DEFAULT 'received',
    detail                   TEXT NOT NULL DEFAULT '',
    UNIQUE(provider, event_id)
);

CREATE INDEX IF NOT EXISTS idx_billing_events_student_time
    ON billing_events(student_id, occurred_at);
CREATE INDEX IF NOT EXISTS idx_billing_events_type_time
    ON billing_events(event_type, occurred_at);

-- User payment and refund records. These are provider-reported money
-- movements, separate from infrastructure bills. Rows carry no card data.
CREATE TABLE IF NOT EXISTS billing_transactions (
    id                       INTEGER PRIMARY KEY AUTOINCREMENT,
    provider                 TEXT NOT NULL,
    provider_transaction_id  TEXT NOT NULL DEFAULT '',
    event_id                 TEXT NOT NULL DEFAULT '',
    student_id               TEXT NOT NULL DEFAULT '',
    provider_customer_id     TEXT NOT NULL DEFAULT '',
    provider_subscription_id TEXT NOT NULL DEFAULT '',
    kind                     TEXT NOT NULL,
    status                   TEXT NOT NULL DEFAULT '',
    currency                 TEXT NOT NULL DEFAULT 'USD',
    gross_minor              INTEGER NOT NULL DEFAULT 0,
    fee_minor                INTEGER NOT NULL DEFAULT 0,
    net_minor                INTEGER NOT NULL DEFAULT 0,
    occurred_at              INTEGER NOT NULL,
    source                   TEXT NOT NULL DEFAULT '',
    note                     TEXT NOT NULL DEFAULT '',
    record_hash              TEXT NOT NULL UNIQUE,
    created_at               INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_billing_transactions_provider_time
    ON billing_transactions(provider, occurred_at);
CREATE INDEX IF NOT EXISTS idx_billing_transactions_student_time
    ON billing_transactions(student_id, occurred_at);
CREATE INDEX IF NOT EXISTS idx_billing_transactions_currency_time
    ON billing_transactions(currency, occurred_at);
CREATE UNIQUE INDEX IF NOT EXISTS idx_billing_transactions_provider_payment
    ON billing_transactions(provider, provider_transaction_id)
    WHERE kind = 'payment' AND provider_transaction_id <> ''
      AND status NOT IN ('failed', 'pending', 'rejected', 'canceled');

-- Contributor registry. A record is keyed by immutable numeric GitHub id,
-- verified email or both, never a username. student_id is deliberately not a
-- foreign key: deleting a Mathua account detaches and revokes the record, it
-- does not delete the evidence that the person contributed. Partial unique
-- indexes allow at most one record per GitHub id, per email and per linked
-- learner while allowing empty values to repeat.
CREATE TABLE IF NOT EXISTS contributors (
    id                TEXT PRIMARY KEY,
    github_id         TEXT NOT NULL DEFAULT '',
    github_username   TEXT NOT NULL DEFAULT '',
    email             TEXT NOT NULL DEFAULT '',
    student_id        TEXT NOT NULL DEFAULT '',
    status            TEXT NOT NULL DEFAULT 'approved',
    approved_at       INTEGER NOT NULL DEFAULT 0,
    approved_by       TEXT NOT NULL DEFAULT '',
    approval_source   TEXT NOT NULL DEFAULT '',
    approval_reason   TEXT NOT NULL DEFAULT '',
    revoked_at        INTEGER NOT NULL DEFAULT 0,
    revoked_by        TEXT NOT NULL DEFAULT '',
    revocation_reason TEXT NOT NULL DEFAULT '',
    created_at        INTEGER NOT NULL,
    updated_at        INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_contributors_student ON contributors(student_id);
CREATE INDEX IF NOT EXISTS idx_contributors_status ON contributors(status);
CREATE UNIQUE INDEX IF NOT EXISTS idx_contributors_github_id_unique
    ON contributors(github_id) WHERE github_id != '';
CREATE UNIQUE INDEX IF NOT EXISTS idx_contributors_email_unique
    ON contributors(email) WHERE email != '';
CREATE UNIQUE INDEX IF NOT EXISTS idx_contributors_student_unique
    ON contributors(student_id) WHERE student_id != '';

CREATE TABLE IF NOT EXISTS contributor_audit (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    contributor_id TEXT NOT NULL,
    action         TEXT NOT NULL,
    actor          TEXT NOT NULL DEFAULT '',
    reason         TEXT NOT NULL DEFAULT '',
    detail         TEXT NOT NULL DEFAULT '',
    created_at     INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_contributor_audit_record
    ON contributor_audit(contributor_id, created_at);

-- First-party product analytics. The schema has no answer, expected-answer,
-- question, response or free-form property column, so an answer key cannot be
-- written here even by a caller that tries. UNIQUE(student_id, dedup_key) is
-- the retry guard: an event is identified by the thing that produced it, not
-- by the request that delivered it.
--
-- Migration history: dedup_key changed from client-visible literal values to
-- opaque hashes. This table is assumed never to have been deployed, so no
-- backfill is needed. If it was deployed before that change, drop the table (or
-- rehash every dedup_key once) before starting the opaque writers.
CREATE TABLE IF NOT EXISTS product_events (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    student_id  TEXT NOT NULL,
    event_name  TEXT NOT NULL,
    dedup_key   TEXT NOT NULL,
    occurred_at INTEGER NOT NULL,
    concept_id  TEXT NOT NULL DEFAULT '',
    source      TEXT NOT NULL DEFAULT '',
    value       INTEGER NOT NULL DEFAULT 0,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_product_events_dedup
    ON product_events(student_id, dedup_key);
CREATE INDEX IF NOT EXISTS idx_product_events_student_time
    ON product_events(student_id, occurred_at);
CREATE INDEX IF NOT EXISTS idx_product_events_name_time
    ON product_events(event_name, occurred_at);

-- Reasoning Lab attempts. These rows are not learning evidence: they award no
-- XP, do not move mastery and are not read by the scheduler. The submission is
-- stored so a moderator can replay a verdict, never the answer key, which never
-- leaves the server process.
CREATE TABLE IF NOT EXISTS reasoning_attempts (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    student_id  TEXT NOT NULL,
    exercise_id TEXT NOT NULL,
    kind        TEXT NOT NULL,
    concept_id  TEXT NOT NULL,
    submission  TEXT NOT NULL,
    attempt_key TEXT NOT NULL DEFAULT '',
    score       INTEGER NOT NULL,
    correct     INTEGER NOT NULL,
    feedback    TEXT NOT NULL,
    created_at  INTEGER NOT NULL,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_reasoning_attempts_student_time
    ON reasoning_attempts(student_id, created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_reasoning_attempts_key
    ON reasoning_attempts(student_id, attempt_key) WHERE attempt_key != '';

-- Socratic Tutor sessions. Persisted tutoring conversations with 0-5 subskill
-- mastery maps, spaced review tracking and final assessments. Deliberately
-- separate from learning evidence: never awards XP or mutates FSRS schedules.
CREATE TABLE IF NOT EXISTS socratic_sessions (
    id                 TEXT PRIMARY KEY,
    student_id         TEXT NOT NULL,
    surface            TEXT NOT NULL,
    topic_title        TEXT NOT NULL,
    source_ref_json    TEXT NOT NULL DEFAULT '{}',
    phase              TEXT NOT NULL,
    target_level       INTEGER NOT NULL DEFAULT 4,
    difficulty_bias    INTEGER NOT NULL DEFAULT 0,
    active_subskill_id TEXT NOT NULL DEFAULT '',
    state_json         TEXT NOT NULL DEFAULT '{}',
    turns_json         TEXT NOT NULL DEFAULT '[]',
    summary_notes      TEXT NOT NULL DEFAULT '',
    created_at         INTEGER NOT NULL,
    updated_at         INTEGER NOT NULL,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_socratic_sessions_student_updated
    ON socratic_sessions(student_id, updated_at DESC);

-- Global AI Provider Ecosystem. Non-secret metadata for learner-connected AI
-- providers, explicit routing/fallback preferences and per-user usage ledger.
-- Actual API keys live encrypted in internal/credentials keyed by (student_id,
-- provider, connection_id) so one student's credentials never touch another's.
CREATE TABLE IF NOT EXISTS ai_connections (
    id                 TEXT PRIMARY KEY,
    student_id         TEXT NOT NULL,
    provider_id        TEXT NOT NULL,
    label              TEXT NOT NULL,
    connection_type    TEXT NOT NULL DEFAULT 'direct_api_key',
    region             TEXT NOT NULL DEFAULT 'global',
    base_url           TEXT NOT NULL DEFAULT '',
    api_format         TEXT NOT NULL DEFAULT 'openai',
    execution_mode     TEXT NOT NULL DEFAULT 'server',
    default_model      TEXT NOT NULL DEFAULT '',
    key_hint           TEXT NOT NULL DEFAULT '',
    spending_limit_usd REAL NOT NULL DEFAULT 0,
    last_test_status   TEXT NOT NULL DEFAULT '',
    last_test_error    TEXT NOT NULL DEFAULT '',
    last_tested_at     INTEGER NOT NULL DEFAULT 0,
    created_at         INTEGER NOT NULL,
    updated_at         INTEGER NOT NULL,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_ai_connections_student
    ON ai_connections(student_id, updated_at DESC);

CREATE TABLE IF NOT EXISTS ai_routing_prefs (
    student_id                   TEXT PRIMARY KEY,
    default_connection_id        TEXT NOT NULL DEFAULT '',
    default_model                TEXT NOT NULL DEFAULT '',
    task_routes_json             TEXT NOT NULL DEFAULT '{}',
    explicit_fallback_enabled    INTEGER NOT NULL DEFAULT 0,
    fallback_connection_ids_json TEXT NOT NULL DEFAULT '[]',
    fallback_consent_at          INTEGER NOT NULL DEFAULT 0,
    data_disclosure_ack_at       INTEGER NOT NULL DEFAULT 0,
    updated_at                   INTEGER NOT NULL,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS ai_usage_events (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    student_id          TEXT NOT NULL,
    connection_id       TEXT NOT NULL,
    provider_id         TEXT NOT NULL,
    underlying_provider TEXT NOT NULL DEFAULT '',
    model_id            TEXT NOT NULL DEFAULT '',
    task_key            TEXT NOT NULL DEFAULT '',
    prompt_tokens       INTEGER NOT NULL DEFAULT 0,
    output_tokens       INTEGER NOT NULL DEFAULT 0,
    estimated_cost_usd  REAL NOT NULL DEFAULT 0,
    currency            TEXT NOT NULL DEFAULT 'USD',
    status              TEXT NOT NULL DEFAULT 'ok',
    latency_ms          INTEGER NOT NULL DEFAULT 0,
    created_at          INTEGER NOT NULL,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_ai_usage_events_student_time
    ON ai_usage_events(student_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ai_usage_events_conn_time
    ON ai_usage_events(student_id, connection_id, created_at DESC);

-- Course Mapper. Uploaded bytes are private to the owner and are never served
-- through a public object URL. The extraction record is immutable; the map is
-- an editable overlay and the plan is a separate revisioned record.
CREATE TABLE IF NOT EXISTS course_documents (
    id             TEXT PRIMARY KEY,
    student_id     TEXT NOT NULL,
    filename       TEXT NOT NULL,
    content_type   TEXT NOT NULL,
    size_bytes     INTEGER NOT NULL,
    sha256         TEXT NOT NULL,
    page_count     INTEGER NOT NULL DEFAULT 0,
    status         TEXT NOT NULL,
    error          TEXT NOT NULL DEFAULT '',
    original       BLOB NOT NULL,
    extracted_json TEXT NOT NULL DEFAULT '',
    created_at     INTEGER NOT NULL,
    updated_at     INTEGER NOT NULL,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_course_documents_student_time
    ON course_documents(student_id, created_at DESC);

CREATE TABLE IF NOT EXISTS course_maps (
    id            TEXT PRIMARY KEY,
    student_id    TEXT NOT NULL,
    document_id   TEXT NOT NULL,
    meta_json     TEXT NOT NULL,
    daily_minutes INTEGER NOT NULL DEFAULT 30,
    status        TEXT NOT NULL,
    created_at    INTEGER NOT NULL,
    updated_at    INTEGER NOT NULL,
    confirmed_at  INTEGER,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE,
    FOREIGN KEY (document_id) REFERENCES course_documents(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_course_maps_student_time
    ON course_maps(student_id, created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_course_maps_document
    ON course_maps(document_id);

CREATE TABLE IF NOT EXISTS course_topics (
    id                 TEXT PRIMARY KEY,
    map_id             TEXT NOT NULL,
    ordinal            INTEGER NOT NULL,
    original_name      TEXT NOT NULL,
    name               TEXT NOT NULL,
    source_location    TEXT NOT NULL DEFAULT '',
    parent             TEXT NOT NULL DEFAULT '',
    level              INTEGER NOT NULL DEFAULT 0,
    concept_id         TEXT NOT NULL DEFAULT '',
    concept_label      TEXT NOT NULL DEFAULT '',
    kp_ordinals        TEXT NOT NULL DEFAULT '[]',
    confidence         TEXT NOT NULL,
    rationale          TEXT NOT NULL DEFAULT '',
    status             TEXT NOT NULL,
    student_confirmed  INTEGER NOT NULL DEFAULT 0,
    direct_prereqs     TEXT NOT NULL DEFAULT '[]',
    transitive_prereqs TEXT NOT NULL DEFAULT '[]',
    supporting         TEXT NOT NULL DEFAULT '[]',
    mentions           INTEGER NOT NULL DEFAULT 0,
    evidence           TEXT NOT NULL DEFAULT '',
    suggested_json     TEXT NOT NULL DEFAULT '[]',
    created_at         INTEGER NOT NULL,
    updated_at         INTEGER NOT NULL,
    FOREIGN KEY (map_id) REFERENCES course_maps(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_course_topics_map
    ON course_topics(map_id, ordinal);

CREATE TABLE IF NOT EXISTS course_plans (
    id            TEXT PRIMARY KEY,
    map_id        TEXT NOT NULL,
    student_id      TEXT NOT NULL,
    revision        INTEGER NOT NULL,
    idempotency_key TEXT NOT NULL DEFAULT '',
    diagnostic_session_id TEXT NOT NULL DEFAULT '',
    exam_date       TEXT NOT NULL DEFAULT '',
    daily_minutes   INTEGER NOT NULL,
    summary_json    TEXT NOT NULL,
    created_at    INTEGER NOT NULL,
    updated_at    INTEGER NOT NULL,
    FOREIGN KEY (map_id) REFERENCES course_maps(id) ON DELETE CASCADE,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_course_plans_map_revision
    ON course_plans(map_id, revision DESC);
-- The partial idempotency and revision indexes are created by authMigrate
-- after the column migration. Creating them here would fail on a database
-- that still has the pre-remediation course_plans schema.

CREATE TABLE IF NOT EXISTS course_plan_items (
    id                  TEXT PRIMARY KEY,
    plan_id             TEXT NOT NULL,
    concept_id          TEXT NOT NULL,
    topic_id            TEXT NOT NULL DEFAULT '',
    title               TEXT NOT NULL,
    kind                TEXT NOT NULL,
    prerequisite_status TEXT NOT NULL DEFAULT '',
    mastery_status      TEXT NOT NULL DEFAULT '',
    minutes             INTEGER NOT NULL DEFAULT 0,
    target_date         TEXT NOT NULL DEFAULT '',
    position            INTEGER NOT NULL,
    part                INTEGER NOT NULL DEFAULT 1,
    parts               INTEGER NOT NULL DEFAULT 1,
    unscheduled_reason  TEXT NOT NULL DEFAULT '',
    completed_at        INTEGER,
    href                TEXT NOT NULL DEFAULT '',
    FOREIGN KEY (plan_id) REFERENCES course_plans(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_course_plan_items_plan
    ON course_plan_items(plan_id, position);

CREATE TABLE IF NOT EXISTS course_plan_revisions (
    id           TEXT PRIMARY KEY,
    plan_id      TEXT NOT NULL,
    revision     INTEGER NOT NULL,
    reason       TEXT NOT NULL DEFAULT '',
    snapshot_json TEXT NOT NULL,
    created_at   INTEGER NOT NULL,
    FOREIGN KEY (plan_id) REFERENCES course_plans(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_course_plan_revisions_plan
    ON course_plan_revisions(plan_id, revision DESC);

CREATE TABLE IF NOT EXISTS course_mapper_diagnostics (
    id           TEXT PRIMARY KEY,
    map_id       TEXT NOT NULL,
    student_id   TEXT NOT NULL,
    session_id   TEXT NOT NULL,
    status       TEXT NOT NULL,
    report_json  TEXT NOT NULL DEFAULT '',
    created_at   INTEGER NOT NULL,
    completed_at INTEGER,
    FOREIGN KEY (map_id) REFERENCES course_maps(id) ON DELETE CASCADE,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_course_mapper_diagnostics_map
    ON course_mapper_diagnostics(map_id, created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_course_mapper_diagnostics_session
    ON course_mapper_diagnostics(map_id, session_id);

-- OAuth credentials are ciphertext only. The key material lives in a KMS or
-- secret manager, never in this table, so a database backup cannot decrypt a
-- token by itself.
CREATE TABLE IF NOT EXISTS integration_credentials (
    id                  TEXT PRIMARY KEY,
    student_id          TEXT NOT NULL,
    provider            TEXT NOT NULL,
    external_account_id TEXT NOT NULL,
    key_version         INTEGER NOT NULL,
    nonce               BLOB NOT NULL,
    ciphertext          BLOB NOT NULL,
    scopes              TEXT NOT NULL DEFAULT '[]',
    expires_at          INTEGER NOT NULL DEFAULT 0,
    created_at          INTEGER NOT NULL,
    updated_at          INTEGER NOT NULL,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE,
    UNIQUE(student_id, provider, external_account_id)
);
CREATE INDEX IF NOT EXISTS idx_integration_credentials_student
    ON integration_credentials(student_id, provider);

-- One-time OAuth state. The browser carries the raw state; this table stores
-- only its SHA-256 hash, so a database leak does not reveal a usable state.
-- The PKCE verifier is server-side and is deleted when the callback consumes
-- the row.
CREATE TABLE IF NOT EXISTS integration_oauth_states (
    state_hash   TEXT PRIMARY KEY,
    student_id   TEXT NOT NULL,
    provider     TEXT NOT NULL,
    verifier     TEXT NOT NULL DEFAULT '',
    redirect_url TEXT NOT NULL,
    return_to    TEXT NOT NULL DEFAULT '',
    created_at   INTEGER NOT NULL,
    expires_at   INTEGER NOT NULL,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_integration_oauth_states_expiry
    ON integration_oauth_states(expires_at);

-- Append-only audit trail. The table has no update path in the application.
-- Metadata is a small JSON object and must never contain a token, code or state.
CREATE TABLE IF NOT EXISTS audit_events (
    id          TEXT PRIMARY KEY,
    student_id  TEXT NOT NULL,
    action      TEXT NOT NULL,
    target_type TEXT NOT NULL DEFAULT '',
    target_id   TEXT NOT NULL DEFAULT '',
    outcome     TEXT NOT NULL,
    metadata    TEXT NOT NULL DEFAULT '{}',
    created_at  INTEGER NOT NULL,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_audit_events_student
    ON audit_events(student_id, created_at DESC);

-- Durable background work. A worker holds one row under a lease; a failed
-- attempt returns it to the queue with a backoff, and the last attempt moves it
-- to the dead letter state instead of spinning forever.
CREATE TABLE IF NOT EXISTS background_jobs (
    id              TEXT PRIMARY KEY,
    student_id      TEXT NOT NULL,
    kind            TEXT NOT NULL,
    idempotency_key TEXT NOT NULL DEFAULT '',
    payload         BLOB NOT NULL,
    status          TEXT NOT NULL,
    attempts        INTEGER NOT NULL DEFAULT 0,
    max_attempts    INTEGER NOT NULL DEFAULT 5,
    run_after       INTEGER NOT NULL,
    lease_until     INTEGER NOT NULL DEFAULT 0,
    worker          TEXT NOT NULL DEFAULT '',
    last_error      TEXT NOT NULL DEFAULT '',
    created_at      INTEGER NOT NULL,
    updated_at      INTEGER NOT NULL,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_background_jobs_ready
    ON background_jobs(status, run_after, created_at);
CREATE INDEX IF NOT EXISTS idx_background_jobs_student
    ON background_jobs(student_id, created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_background_jobs_idempotency
    ON background_jobs(student_id, kind, idempotency_key) WHERE idempotency_key <> '';

-- Approved writes. A model may propose a change here but never perform one: a
-- row is inert until the learner approves it, and approval then runs one
-- deterministic executor the server registered. The payload is that executor's
-- input, so it is never rendered to a browser or a model; the browser sees the
-- summary and the explicit before/after changes only.
CREATE TABLE IF NOT EXISTS integration_approvals (
    id           TEXT PRIMARY KEY,
    student_id   TEXT NOT NULL,
    kind         TEXT NOT NULL,
    target_type  TEXT NOT NULL,
    target_id    TEXT NOT NULL,
    summary      TEXT NOT NULL,
    changes_json TEXT NOT NULL DEFAULT '[]',
    payload      BLOB NOT NULL,
    status       TEXT NOT NULL,
    proposed_by  TEXT NOT NULL,
    created_at   INTEGER NOT NULL,
    expires_at   INTEGER NOT NULL,
    decided_at   INTEGER NOT NULL DEFAULT 0,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_integration_approvals_student
    ON integration_approvals(student_id, status, created_at DESC);

-- Imported documents. The bytes live behind the blobs boundary, never in this
-- table; the row carries the source identity, digest and extraction version so
-- a re-import of the same bytes is idempotent and can never overwrite a
-- learner's corrections in a later extraction.
CREATE TABLE IF NOT EXISTS integration_documents (
    id                 TEXT PRIMARY KEY,
    student_id         TEXT NOT NULL,
    provider           TEXT NOT NULL,
    external_id        TEXT NOT NULL,
    name               TEXT NOT NULL,
    content_type       TEXT NOT NULL,
    size_bytes         INTEGER NOT NULL,
    sha256             TEXT NOT NULL,
    state              TEXT NOT NULL,
    source_modified_at INTEGER NOT NULL DEFAULT 0,
    extraction_version TEXT NOT NULL DEFAULT '',
    revision           INTEGER NOT NULL DEFAULT 1,
    previous_id        TEXT NOT NULL DEFAULT '',
    superseded_by      TEXT NOT NULL DEFAULT '',
    created_at         INTEGER NOT NULL,
    updated_at         INTEGER NOT NULL,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE,
    UNIQUE(student_id, provider, external_id, sha256)
);
CREATE INDEX IF NOT EXISTS idx_integration_documents_student
    ON integration_documents(student_id, created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_integration_documents_revision
    ON integration_documents(student_id, provider, external_id, revision);

-- Extraction versions. A row is written once and never updated, so a learner
-- correction or a confirmed Course Map edge can cite the version it was made
-- against. Re-extracting adds the next version; it never edits an earlier one.
CREATE TABLE IF NOT EXISTS integration_extractions (
    id           TEXT PRIMARY KEY,
    student_id   TEXT NOT NULL,
    document_id  TEXT NOT NULL,
    version      INTEGER NOT NULL,
    algorithm    TEXT NOT NULL,
    content_type TEXT NOT NULL,
    page_count   INTEGER NOT NULL DEFAULT 0,
    sha256       TEXT NOT NULL,
    created_at   INTEGER NOT NULL,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE,
    FOREIGN KEY (document_id) REFERENCES integration_documents(id) ON DELETE CASCADE,
    UNIQUE(document_id, version)
);
CREATE INDEX IF NOT EXISTS idx_integration_extractions_document
    ON integration_extractions(student_id, document_id, version DESC);

-- One citable page. student_id is repeated here so a page read is owner-scoped
-- by its own predicate rather than by trusting a join. page_number is the PDF
-- page and is 0 when the format does not paginate; ordinal is always 1-based and
-- orders the pages within a version.
CREATE TABLE IF NOT EXISTS integration_extraction_pages (
    extraction_id TEXT NOT NULL,
    student_id    TEXT NOT NULL,
    ordinal       INTEGER NOT NULL,
    page_number   INTEGER NOT NULL DEFAULT 0,
    heading       TEXT NOT NULL DEFAULT '',
    text          TEXT NOT NULL,
    sha256        TEXT NOT NULL,
    PRIMARY KEY (extraction_id, ordinal),
    FOREIGN KEY (extraction_id) REFERENCES integration_extractions(id) ON DELETE CASCADE,
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_integration_extraction_pages_student
    ON integration_extraction_pages(student_id, extraction_id, ordinal);

-- Targeted remedial queue: 2-miss halt remedial prerequisites survive Fly.io restarts.
CREATE TABLE IF NOT EXISTS student_remedial_queue (
    student_id TEXT NOT NULL,
    concept_id TEXT NOT NULL,
    priority   INTEGER NOT NULL,
    created_at INTEGER NOT NULL,
    PRIMARY KEY (student_id, concept_id),
    FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_remedial_queue_student ON student_remedial_queue(student_id, priority, created_at);

-- Mutual friendships. The pair is stored in lexicographic order so a request
-- in either direction collides on the same primary key instead of creating a
-- second row. requested_by preserves who asked; a reciprocal request promotes
-- the pending row to accepted.
CREATE TABLE IF NOT EXISTS friendships (
    student_a    TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    student_b    TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    status       TEXT NOT NULL CHECK (status IN ('pending', 'accepted')),
    requested_by TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    created_at   INTEGER NOT NULL,
    responded_at INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (student_a, student_b),
    CHECK (student_a < student_b),
    CHECK (requested_by = student_a OR requested_by = student_b)
);

CREATE INDEX IF NOT EXISTS idx_friendships_a_status ON friendships(student_a, status);
CREATE INDEX IF NOT EXISTS idx_friendships_b_status ON friendships(student_b, status);

CREATE TABLE IF NOT EXISTS friend_blocks (
    blocker_id TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    blocked_id TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    created_at INTEGER NOT NULL,
    PRIMARY KEY (blocker_id, blocked_id),
    CHECK (blocker_id <> blocked_id)
);

CREATE INDEX IF NOT EXISTS idx_friend_blocks_blocked ON friend_blocks(blocked_id);

-- Scoped personal access tokens for external read-only MCP clients (Claude
-- Desktop, Cursor and ChatGPT Custom Actions). Only the SHA-256 digest of the
-- token is stored; the plaintext is returned once on creation.
CREATE TABLE IF NOT EXISTS personal_access_tokens (
    id           TEXT PRIMARY KEY,
    student_id   TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    name         TEXT NOT NULL,
    token_prefix TEXT NOT NULL,
    token_hash   TEXT NOT NULL UNIQUE,
    scopes       TEXT NOT NULL DEFAULT 'read:study',
    created_at   INTEGER NOT NULL,
    last_used_at INTEGER NOT NULL DEFAULT 0,
    expires_at   INTEGER NOT NULL DEFAULT 0,
    revoked_at   INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_personal_access_tokens_student
    ON personal_access_tokens(student_id, revoked_at, created_at DESC);

-- Two-way direct message threads between Mathua staff and individual learners.
-- Staff start threads from /admin/users or /admin/messages; learners reply from
-- /messages while the thread is open.
CREATE TABLE IF NOT EXISTS direct_threads (
    id               TEXT PRIMARY KEY,
    student_id       TEXT NOT NULL REFERENCES students(id) ON DELETE CASCADE,
    subject          TEXT NOT NULL,
    status           TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    created_by       TEXT NOT NULL,
    admin_unread     INTEGER NOT NULL DEFAULT 0,
    student_unread   INTEGER NOT NULL DEFAULT 0,
    last_message_at  INTEGER NOT NULL,
    last_sender_role TEXT NOT NULL DEFAULT 'admin',
    created_at       INTEGER NOT NULL,
    updated_at       INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_direct_threads_student_updated
    ON direct_threads(student_id, last_message_at DESC);
CREATE INDEX IF NOT EXISTS idx_direct_threads_status_updated
    ON direct_threads(status, last_message_at DESC);

CREATE TABLE IF NOT EXISTS direct_messages (
    id          TEXT PRIMARY KEY,
    thread_id   TEXT NOT NULL REFERENCES direct_threads(id) ON DELETE CASCADE,
    sender_id   TEXT NOT NULL,
    sender_role TEXT NOT NULL CHECK (sender_role IN ('admin', 'student')),
    body        TEXT NOT NULL,
    created_at  INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_direct_messages_thread_created
    ON direct_messages(thread_id, created_at ASC);

CREATE TABLE IF NOT EXISTS usage_daily (
    day          TEXT NOT NULL,
    subject_kind TEXT NOT NULL,
    subject_hash TEXT NOT NULL DEFAULT '',
    plan         TEXT NOT NULL DEFAULT '',
    metric       TEXT NOT NULL,
    value        INTEGER NOT NULL DEFAULT 0,
    updated_at   INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (day, subject_kind, subject_hash, plan, metric)
);
CREATE INDEX IF NOT EXISTS idx_usage_daily_metric_day ON usage_daily(metric, day);
CREATE INDEX IF NOT EXISTS idx_usage_daily_subject ON usage_daily(subject_kind, subject_hash, day);

CREATE TABLE IF NOT EXISTS usage_monthly (
    month        TEXT NOT NULL,
    subject_kind TEXT NOT NULL,
    subject_hash TEXT NOT NULL DEFAULT '',
    plan         TEXT NOT NULL DEFAULT '',
    metric       TEXT NOT NULL,
    value        INTEGER NOT NULL DEFAULT 0,
    updated_at   INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (month, subject_kind, subject_hash, plan, metric)
);
CREATE INDEX IF NOT EXISTS idx_usage_monthly_metric_month ON usage_monthly(metric, month);
CREATE INDEX IF NOT EXISTS idx_usage_monthly_subject ON usage_monthly(subject_kind, subject_hash, month);

CREATE TABLE IF NOT EXISTS usage_gauges (
    day          TEXT NOT NULL,
    subject_kind TEXT NOT NULL,
    subject_hash TEXT NOT NULL DEFAULT '',
    plan         TEXT NOT NULL DEFAULT '',
    metric       TEXT NOT NULL,
    value        INTEGER NOT NULL DEFAULT 0,
    updated_at   INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (day, subject_kind, subject_hash, plan, metric)
);
CREATE INDEX IF NOT EXISTS idx_usage_gauges_metric_day ON usage_gauges(metric, day);

CREATE TABLE IF NOT EXISTS infra_usage_samples (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    provider     TEXT NOT NULL,
    resource     TEXT NOT NULL,
    metric       TEXT NOT NULL,
    period_start TEXT NOT NULL,
    period_end   TEXT NOT NULL,
    value        REAL NOT NULL DEFAULT 0,
    unit         TEXT NOT NULL DEFAULT '',
    source       TEXT NOT NULL DEFAULT '',
    record_hash  TEXT NOT NULL UNIQUE,
    imported_at  INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_infra_usage_period ON infra_usage_samples(period_start, period_end);
CREATE INDEX IF NOT EXISTS idx_infra_usage_provider ON infra_usage_samples(provider, resource);

CREATE TABLE IF NOT EXISTS infra_billing_records (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    provider     TEXT NOT NULL,
    period_start TEXT NOT NULL,
    period_end   TEXT NOT NULL,
    currency     TEXT NOT NULL DEFAULT 'USD',
    amount_minor INTEGER NOT NULL DEFAULT 0,
    category     TEXT NOT NULL DEFAULT '',
    source       TEXT NOT NULL DEFAULT '',
    note         TEXT NOT NULL DEFAULT '',
    imported_by  TEXT NOT NULL DEFAULT '',
    record_hash  TEXT NOT NULL UNIQUE,
    imported_at  INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_infra_billing_period ON infra_billing_records(period_start, period_end);

CREATE TABLE IF NOT EXISTS schema_migrations (
    version    INTEGER PRIMARY KEY,
    applied_at TEXT NOT NULL DEFAULT (datetime('now'))
);
`
