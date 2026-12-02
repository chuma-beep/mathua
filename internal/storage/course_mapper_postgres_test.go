package storage

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func pgCourseFixture(t *testing.T) (CourseMapperStore, string, string) {
	t.Helper()
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; skipping Postgres Course Mapper acceptance")
	}
	store, err := NewPostgresStore(dsn)
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	owner, err := store.CreateStudent("Course Mapper PG")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	cm := store.CourseMapper()
	doc := CourseDocument{ID: "pg-doc-" + owner.ID, StudentID: owner.ID, Filename: "s.pdf", ContentType: "application/pdf", SizeBytes: 4, SHA256: "sha", PageCount: 1, Status: "extracted", Original: []byte("%PDF"), CreatedAt: now, UpdatedAt: now}
	if err := cm.CreateCourseDocument(doc); err != nil {
		t.Fatal(err)
	}
	m := CourseMapRecord{ID: "pg-map-" + owner.ID, StudentID: owner.ID, DocumentID: doc.ID, MetaJSON: `{}`, DailyMinutes: 30, Status: "confirmed", CreatedAt: now, UpdatedAt: now}
	if err := cm.CreateCourseMap(m, nil); err != nil {
		t.Fatal(err)
	}
	return cm, owner.ID, m.ID
}

func TestCourseMapperPostgresPlanIdempotencyConcurrency(t *testing.T) {
	cm, owner, mapID := pgCourseFixture(t)
	const n = 6
	revs := make([]int, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := fmt.Sprintf("pg-concurrent-%s-%d", owner, i)
			p, items, rev := courseMapperPlanRecord(id, mapID, owner, "pg-concurrent-key", 0)
			revs[i], errs[i] = cm.SaveCoursePlan(p, items, rev)
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("concurrent same key %d: %v", i, err)
		}
		if revs[i] != 1 {
			t.Fatalf("concurrent same key %d revision = %d, want 1", i, revs[i])
		}
	}
	if got, _, err := cm.GetCoursePlanByIdempotencyKey(owner, mapID, "pg-concurrent-key"); err != nil || got == nil || got.Revision != 1 {
		t.Fatalf("stored plan: %+v %v", got, err)
	}
	if revs, err := cm.ListCoursePlanRevisionsForMap(owner, mapID); err != nil || len(revs) != 1 {
		t.Fatalf("same-key history: %+v %v", revs, err)
	}

	for i := 0; i < 3; i++ {
		id := fmt.Sprintf("pg-intentional-%s-%d", owner, i)
		p, items, rev := courseMapperPlanRecord(id, mapID, owner, fmt.Sprintf("pg-intentional-key-%d", i), 0)
		got, err := cm.SaveCoursePlan(p, items, rev)
		if err != nil {
			t.Fatal(err)
		}
		if got != i+2 {
			t.Fatalf("intentional %d revision = %d, want %d", i, got, i+2)
		}
	}
	if revs, err := cm.ListCoursePlanRevisionsForMap(owner, mapID); err != nil || len(revs) != 4 {
		t.Fatalf("intentional history: %+v %v", revs, err)
	}
}

func TestCourseMapperPostgresDiagnosticUniquenessAndCascade(t *testing.T) {
	cm, owner, mapID := pgCourseFixture(t)
	now := time.Now().UTC()
	rec := CourseDiagnosticRecord{ID: "pg-diag-" + owner, MapID: mapID, StudentID: owner, SessionID: "pg-session-" + owner, Status: "started", CreatedAt: now}
	if err := cm.SaveCourseDiagnostic(rec); err != nil {
		t.Fatal(err)
	}
	if err := cm.SaveCourseDiagnostic(rec); err != nil {
		t.Fatal(err)
	}
	pg := cm.(courseMapperAccess)
	var count int
	if err := pg.db.QueryRow(`SELECT COUNT(*) FROM course_mapper_diagnostics WHERE map_id = $1 AND session_id = $2`, mapID, "pg-session-"+owner).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("diagnostic rows = %d, want 1", count)
	}

	p, items, rev := courseMapperPlanRecord("pg-cascade-plan-"+owner, mapID, owner, "pg-cascade-key", 1)
	if _, err := cm.SaveCoursePlan(p, items, rev); err != nil {
		t.Fatal(err)
	}
	m, _, err := cm.GetCourseMap(owner, mapID)
	if err != nil || m == nil {
		t.Fatalf("read map for cascade: %+v %v", m, err)
	}
	if ok, err := cm.DeleteCourseDocument(owner, m.DocumentID); err != nil || !ok {
		t.Fatalf("delete document: %v %v", ok, err)
	}
	checks := []struct {
		table string
		where string
		arg   string
	}{
		{"course_maps", "id = $1", mapID},
		{"course_topics", "map_id = $1", mapID},
		{"course_plans", "map_id = $1", mapID},
		{"course_plan_items", "plan_id = $1", p.ID},
		{"course_plan_revisions", "plan_id = $1", p.ID},
		{"course_mapper_diagnostics", "map_id = $1", mapID},
	}
	for _, c := range checks {
		var n int
		if err := pg.db.QueryRow("SELECT COUNT(*) FROM "+c.table+" WHERE "+c.where, c.arg).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("%s survived cascade: %d rows", c.table, n)
		}
	}
}

func TestCourseMapperPostgresFreshSchemaIndexes(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; skipping Postgres Course Mapper schema check")
	}
	store, err := NewPostgresStore(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.Migrate(); err != nil {
		t.Fatalf("migration rerun: %v", err)
	}
	for _, col := range []string{"idempotency_key", "diagnostic_session_id"} {
		var n int
		if err := store.db.QueryRow(`SELECT COUNT(*) FROM information_schema.columns WHERE table_name='course_plans' AND column_name=$1`, col).Scan(&n); err != nil || n != 1 {
			t.Fatalf("course_plans.%s: count=%d err=%v", col, n, err)
		}
	}
	for _, col := range []string{"part", "parts", "unscheduled_reason"} {
		var n int
		if err := store.db.QueryRow(`SELECT COUNT(*) FROM information_schema.columns WHERE table_name='course_plan_items' AND column_name=$1`, col).Scan(&n); err != nil || n != 1 {
			t.Fatalf("course_plan_items.%s: count=%d err=%v", col, n, err)
		}
	}
	// The topic hierarchy is persisted on both backends. The fresh schema must
	// carry it even though the SQLite migration list is not used here.
	for _, col := range []string{"parent", "level"} {
		var n int
		if err := store.db.QueryRow(`SELECT COUNT(*) FROM information_schema.columns WHERE table_name='course_topics' AND column_name=$1`, col).Scan(&n); err != nil || n != 1 {
			t.Fatalf("course_topics.%s: count=%d err=%v", col, n, err)
		}
	}
	assertColumnOrder(t, store, "course_plans", []string{"idempotency_key", "diagnostic_session_id"})
	assertColumnOrder(t, store, "course_plan_items", []string{"part", "parts", "unscheduled_reason"})
	for _, idx := range []string{"idx_course_plans_key", "idx_course_plans_revision_new", "idx_course_mapper_diagnostics_session"} {
		var def string
		if err := store.db.QueryRow(`SELECT indexdef FROM pg_indexes WHERE schemaname='public' AND indexname=$1`, idx).Scan(&def); err != nil {
			t.Fatalf("index %s: %v", idx, err)
		}
		if idx != "idx_course_mapper_diagnostics_session" && !strings.Contains(def, "WHERE") {
			t.Fatalf("index %s is not partial: %s", idx, def)
		}
	}
}

func pgDSNForDatabase(dsn, database string) (string, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return "", err
	}
	u.Path = "/" + database
	return u.String(), nil
}

func assertColumnOrder(t *testing.T, store *PostgresStore, table string, want []string) {
	t.Helper()
	rows, err := store.db.Query(`SELECT column_name FROM information_schema.columns WHERE table_schema='public' AND table_name=$1 AND column_name = ANY($2) ORDER BY ordinal_position`, table, want)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var col string
		if err := rows.Scan(&col); err != nil {
			t.Fatal(err)
		}
		got = append(got, col)
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("%s column order = %v, want %v", table, got, want)
	}
}

func createLegacyPostgresDatabase(t *testing.T, dsn string) (string, func()) {
	t.Helper()
	name := fmt.Sprintf("mathua_legacy_%d", time.Now().UnixNano()%1_000_000_000)
	adminDSN, err := pgDSNForDatabase(dsn, "postgres")
	if err != nil {
		t.Fatal(err)
	}
	admin, err := sql.Open("pgx", adminDSN)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(`DROP DATABASE IF EXISTS ` + name + ` WITH (FORCE)`); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	if _, err := admin.Exec(`CREATE DATABASE ` + name); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	legacyDSN, err := pgDSNForDatabase(dsn, name)
	if err != nil {
		admin.Close()
		t.Fatal(err)
	}
	cleanup := func() {
		_, _ = admin.Exec(`DROP DATABASE IF EXISTS ` + name + ` WITH (FORCE)`)
		admin.Close()
	}
	return legacyDSN, cleanup
}

const legacyCourseSchema = `
CREATE TABLE students (id TEXT PRIMARY KEY, name TEXT NOT NULL);
CREATE TABLE course_documents (
  id TEXT PRIMARY KEY, student_id TEXT NOT NULL, filename TEXT NOT NULL, content_type TEXT NOT NULL,
  size_bytes BIGINT NOT NULL, sha256 TEXT NOT NULL, page_count INTEGER NOT NULL DEFAULT 0,
  status TEXT NOT NULL, error TEXT NOT NULL DEFAULT '', original BYTEA NOT NULL,
  extracted_json TEXT NOT NULL DEFAULT '', created_at BIGINT NOT NULL, updated_at BIGINT NOT NULL,
  FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);
CREATE TABLE course_maps (
  id TEXT PRIMARY KEY, student_id TEXT NOT NULL, document_id TEXT NOT NULL, meta_json TEXT NOT NULL,
  daily_minutes INTEGER NOT NULL DEFAULT 30, status TEXT NOT NULL, created_at BIGINT NOT NULL,
  updated_at BIGINT NOT NULL, confirmed_at BIGINT,
  FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE,
  FOREIGN KEY (document_id) REFERENCES course_documents(id) ON DELETE CASCADE
);
CREATE TABLE course_topics (
  id TEXT PRIMARY KEY, map_id TEXT NOT NULL, ordinal INTEGER NOT NULL, original_name TEXT NOT NULL,
  name TEXT NOT NULL, source_location TEXT NOT NULL DEFAULT '', concept_id TEXT NOT NULL DEFAULT '',
  concept_label TEXT NOT NULL DEFAULT '', kp_ordinals TEXT NOT NULL DEFAULT '[]', confidence TEXT NOT NULL,
  rationale TEXT NOT NULL DEFAULT '', status TEXT NOT NULL, student_confirmed INTEGER NOT NULL DEFAULT 0,
  direct_prereqs TEXT NOT NULL DEFAULT '[]', transitive_prereqs TEXT NOT NULL DEFAULT '[]',
  supporting TEXT NOT NULL DEFAULT '[]', created_at BIGINT NOT NULL, updated_at BIGINT NOT NULL,
  FOREIGN KEY (map_id) REFERENCES course_maps(id) ON DELETE CASCADE
);
CREATE TABLE course_plans (
  id TEXT PRIMARY KEY, map_id TEXT NOT NULL, student_id TEXT NOT NULL, revision INTEGER NOT NULL,
  exam_date TEXT NOT NULL DEFAULT '', daily_minutes INTEGER NOT NULL, summary_json TEXT NOT NULL,
  created_at BIGINT NOT NULL, updated_at BIGINT NOT NULL,
  FOREIGN KEY (map_id) REFERENCES course_maps(id) ON DELETE CASCADE,
  FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);
CREATE TABLE course_plan_items (
  id TEXT PRIMARY KEY, plan_id TEXT NOT NULL, concept_id TEXT NOT NULL, topic_id TEXT NOT NULL DEFAULT '',
  title TEXT NOT NULL, kind TEXT NOT NULL, prerequisite_status TEXT NOT NULL DEFAULT '',
  mastery_status TEXT NOT NULL DEFAULT '', minutes INTEGER NOT NULL DEFAULT 0,
  target_date TEXT NOT NULL DEFAULT '', position INTEGER NOT NULL, completed_at BIGINT,
  href TEXT NOT NULL DEFAULT '', FOREIGN KEY (plan_id) REFERENCES course_plans(id) ON DELETE CASCADE
);
CREATE TABLE course_plan_revisions (
  id TEXT PRIMARY KEY, plan_id TEXT NOT NULL, revision INTEGER NOT NULL, reason TEXT NOT NULL DEFAULT '',
  snapshot_json TEXT NOT NULL, created_at BIGINT NOT NULL,
  FOREIGN KEY (plan_id) REFERENCES course_plans(id) ON DELETE CASCADE
);
CREATE TABLE course_mapper_diagnostics (
  id TEXT PRIMARY KEY, map_id TEXT NOT NULL, student_id TEXT NOT NULL, session_id TEXT NOT NULL,
  status TEXT NOT NULL, report_json TEXT NOT NULL DEFAULT '', created_at BIGINT NOT NULL, completed_at BIGINT,
  FOREIGN KEY (map_id) REFERENCES course_maps(id) ON DELETE CASCADE,
  FOREIGN KEY (student_id) REFERENCES students(id) ON DELETE CASCADE
);
INSERT INTO students (id,name) VALUES ('legacy-owner','Legacy');
INSERT INTO course_documents (id,student_id,filename,content_type,size_bytes,sha256,status,original,created_at,updated_at)
  VALUES ('legacy-doc','legacy-owner','old.pdf','application/pdf',4,'sha','extracted',decode('00','hex'),1,1);
INSERT INTO course_maps (id,student_id,document_id,meta_json,daily_minutes,status,created_at,updated_at)
  VALUES ('legacy-map','legacy-owner','legacy-doc','{}',30,'confirmed',1,1);
INSERT INTO course_plans (id,map_id,student_id,revision,exam_date,daily_minutes,summary_json,created_at,updated_at)
  VALUES ('legacy-plan','legacy-map','legacy-owner',1,'2026-12-15',30,'{"total_items":1}',1,1);
INSERT INTO course_plan_items (id,plan_id,concept_id,title,kind,position,minutes)
  VALUES ('legacy-item','legacy-plan','linalg.vector.space','Vector spaces','learn',1,25);
INSERT INTO course_plan_revisions (id,plan_id,revision,reason,snapshot_json,created_at)
  VALUES ('legacy-rev','legacy-plan',1,'initial','{}',1);
`

func TestCourseMapperPostgresLegacyMigration(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; skipping Postgres legacy migration")
	}
	legacyDSN, cleanup := createLegacyPostgresDatabase(t, dsn)
	defer cleanup()
	raw, err := sql.Open("pgx", legacyDSN)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(legacyCourseSchema); err != nil {
		raw.Close()
		t.Fatalf("create legacy schema: %v", err)
	}
	raw.Close()

	store, err := NewPostgresStore(legacyDSN)
	if err != nil {
		t.Fatalf("migrate legacy database: %v", err)
	}
	defer store.Close()
	if err := store.Migrate(); err != nil {
		t.Fatalf("legacy migration rerun: %v", err)
	}
	for _, col := range []string{"idempotency_key", "diagnostic_session_id"} {
		var n int
		if err := store.db.QueryRow(`SELECT COUNT(*) FROM information_schema.columns WHERE table_name='course_plans' AND column_name=$1`, col).Scan(&n); err != nil || n != 1 {
			t.Fatalf("legacy migration missing course_plans.%s: count=%d err=%v", col, n, err)
		}
	}
	assertColumnOrder(t, store, "course_plans", []string{"idempotency_key", "diagnostic_session_id"})
	assertColumnOrder(t, store, "course_plan_items", []string{"part", "parts", "unscheduled_reason"})
	for _, idx := range []string{"idx_course_plans_key", "idx_course_plans_revision_new", "idx_course_mapper_diagnostics_session"} {
		var n int
		if err := store.db.QueryRow(`SELECT COUNT(*) FROM pg_indexes WHERE schemaname='public' AND indexname=$1`, idx).Scan(&n); err != nil || n != 1 {
			t.Fatalf("legacy migration missing index %s: count=%d err=%v", idx, n, err)
		}
	}
	cm := store.CourseMapper()
	p, items, err := cm.GetCoursePlan("legacy-owner", "legacy-map")
	if err != nil || p == nil || p.Revision != 1 || len(items) != 1 {
		t.Fatalf("legacy plan readable: %+v %+v %v", p, items, err)
	}
	if items[0].Part != 1 || items[0].Parts != 1 || items[0].UnscheduledReason != "" {
		t.Fatalf("legacy item defaults: %+v", items[0])
	}
	newPlan, newItems, rev := courseMapperPlanRecord("legacy-new-plan", "legacy-map", "legacy-owner", "legacy-new-key", 0)
	newPlan.DiagnosticSessionID = "legacy-session"
	allocated, err := cm.SaveCoursePlan(newPlan, newItems, rev)
	if err != nil || allocated != 2 {
		t.Fatalf("new plan after migration: rev=%d err=%v", allocated, err)
	}
	if history, err := cm.ListCoursePlanRevisionsForMap("legacy-owner", "legacy-map"); err != nil || len(history) != 2 {
		t.Fatalf("legacy history: %+v %v", history, err)
	}
}

func TestCourseMapperPostgresConcurrentIntentionalReplans(t *testing.T) {
	cm, owner, mapID := pgCourseFixture(t)
	const n = 6
	revs := make([]int, n)
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := fmt.Sprintf("pg-replan-%s-%d", owner, i)
			p, items, rev := courseMapperPlanRecord(id, mapID, owner, fmt.Sprintf("pg-replan-key-%d", i), 0)
			revs[i], errs[i] = cm.SaveCoursePlan(p, items, rev)
		}(i)
	}
	wg.Wait()
	seen := map[int]bool{}
	for i, err := range errs {
		if err != nil {
			t.Fatalf("intentional replan %d: %v", i, err)
		}
		if revs[i] < 1 || revs[i] > n {
			t.Fatalf("intentional replan %d revision = %d", i, revs[i])
		}
		if seen[revs[i]] {
			t.Fatalf("duplicate revision %d", revs[i])
		}
		seen[revs[i]] = true
	}
	history, err := cm.ListCoursePlanRevisionsForMap(owner, mapID)
	if err != nil || len(history) != n {
		t.Fatalf("history = %d err=%v, want %d", len(history), err, n)
	}
	for i, rev := range history {
		if rev.Revision != i+1 {
			t.Fatalf("history order at %d: %+v", i, history)
		}
	}
}

func TestCourseMapperPostgresPlanTransactionRollsBack(t *testing.T) {
	cm, owner, mapID := pgCourseFixture(t)
	p, items, rev := courseMapperPlanRecord("pg-rollback-"+owner, mapID, owner, "pg-rollback-key", 1)
	items = append(items, items[0])
	if _, err := cm.SaveCoursePlan(p, items, rev); err == nil {
		t.Fatal("SaveCoursePlan accepted duplicate item ids")
	}
	if got, _, err := cm.GetCoursePlanByIdempotencyKey(owner, mapID, "pg-rollback-key"); err != nil || got != nil {
		t.Fatalf("failed transaction left a plan: %+v %v", got, err)
	}
	if history, err := cm.ListCoursePlanRevisionsForMap(owner, mapID); err != nil || len(history) != 0 {
		t.Fatalf("failed transaction left history: %+v %v", history, err)
	}
}

func TestCourseMapperPostgresOwnerScope(t *testing.T) {
	cm, owner, mapID := pgCourseFixture(t)
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set")
	}
	store, err := NewPostgresStore(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	other, err := store.CreateStudent("Course Mapper Other")
	if err != nil {
		t.Fatal(err)
	}
	docID := "pg-doc-" + owner
	if got, err := cm.GetCourseDocument(other.ID, docID, true); err != nil || got != nil {
		t.Fatalf("other owner document: %+v %v", got, err)
	}
	if got, _, err := cm.GetCourseMap(other.ID, mapID); err != nil || got != nil {
		t.Fatalf("other owner map: %+v %v", got, err)
	}
	p, items, rev := courseMapperPlanRecord("pg-owner-plan-"+owner, mapID, owner, "pg-owner-key", 1)
	if _, err := cm.SaveCoursePlan(p, items, rev); err != nil {
		t.Fatal(err)
	}
	if got, _, err := cm.GetCoursePlan(other.ID, mapID); err != nil || got != nil {
		t.Fatalf("other owner plan: %+v %v", got, err)
	}
	if history, err := cm.ListCoursePlanRevisionsForMap(other.ID, mapID); err != nil || len(history) != 0 {
		t.Fatalf("other owner history: %+v %v", history, err)
	}
	if err := cm.ConfirmCourseMap(other.ID, mapID, time.Now().UTC()); err == nil {
		t.Fatal("other owner confirmed the map")
	}
	if got, err := cm.GetCourseDiagnosticBySession(other.ID, mapID, "missing"); err != nil || got != nil {
		t.Fatalf("other owner diagnostic: %+v %v", got, err)
	}
}

func TestCourseMapperPostgresConstraintBackstops(t *testing.T) {
	cm, owner, mapID := pgCourseFixture(t)
	p, items, rev := courseMapperPlanRecord("pg-unique-plan-"+owner, mapID, owner, "pg-unique-key", 1)
	if _, err := cm.SaveCoursePlan(p, items, rev); err != nil {
		t.Fatal(err)
	}
	pg := cm.(courseMapperAccess)
	insert := `INSERT INTO course_plans (id,map_id,student_id,revision,idempotency_key,diagnostic_session_id,exam_date,daily_minutes,summary_json,created_at,updated_at)
		VALUES ($1,$2,$3,$4,$5,'','',30,'{}',1,1)`
	if _, err := pg.db.Exec(insert, "pg-dup-key-"+owner, mapID, owner, 2, "pg-unique-key"); err == nil {
		t.Fatal("duplicate idempotency key was accepted")
	}
	if _, err := pg.db.Exec(insert, "pg-dup-revision-"+owner, mapID, owner, 1, "pg-other-key"); err == nil {
		t.Fatal("duplicate map/revision was accepted")
	}
	if _, err := pg.db.Exec(`INSERT INTO course_mapper_diagnostics (id,map_id,student_id,session_id,status,report_json,created_at) VALUES ('d1-' || $3,$1,$2,'same-' || $3,'started','',1)`, mapID, owner, owner); err != nil {
		t.Fatal(err)
	}
	if _, err := pg.db.Exec(`INSERT INTO course_mapper_diagnostics (id,map_id,student_id,session_id,status,report_json,created_at) VALUES ('d2-' || $3,$1,$2,'same-' || $3,'started','',1)`, mapID, owner, owner); err == nil {
		t.Fatal("duplicate diagnostic session was accepted")
	}
}
