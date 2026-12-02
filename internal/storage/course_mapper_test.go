package storage

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCourseMapperStoreOwnerScopeAndCascade(t *testing.T) {
	store, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	owner, err := store.CreateStudent("Owner")
	if err != nil {
		t.Fatalf("owner: %v", err)
	}
	other, err := store.CreateStudent("Other")
	if err != nil {
		t.Fatalf("other: %v", err)
	}
	cm := store.CourseMapper()
	now := time.Now().UTC()
	doc := CourseDocument{
		ID:            "doc-1",
		StudentID:     owner.ID,
		Filename:      "syllabus.docx",
		ContentType:   "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		SizeBytes:     12,
		SHA256:        "abc",
		PageCount:     1,
		Status:        "extracted",
		Original:      []byte("private bytes"),
		ExtractedJSON: `{"topics":[]}`,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := cm.CreateCourseDocument(doc); err != nil {
		t.Fatalf("create document: %v", err)
	}
	if got, err := cm.GetCourseDocument(other.ID, doc.ID, true); err != nil || got != nil {
		t.Fatalf("other owner read document: got=%+v err=%v", got, err)
	}
	if got, err := cm.GetCourseDocument(owner.ID, doc.ID, true); err != nil || got == nil || string(got.Original) != "private bytes" {
		t.Fatalf("owner read document: got=%+v err=%v", got, err)
	}

	mapRec := CourseMapRecord{
		ID:           "map-1",
		StudentID:    owner.ID,
		DocumentID:   doc.ID,
		MetaJSON:     `{"title":{"value":"Linear Algebra","status":"explicit"}}`,
		DailyMinutes: 30,
		Status:       "draft",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	topics := []CourseTopicRecord{{
		ID: "topic-1", MapID: "map-1", Ordinal: 0, OriginalName: "Vector spaces", Name: "Vector spaces",
		ConceptID: "linalg.vector.space", ConceptLabel: "Vector spaces", KPOrdinals: "[1]",
		Confidence: "high", Status: "suggested", CreatedAt: now, UpdatedAt: now,
	}}
	if err := cm.CreateCourseMap(mapRec, topics); err != nil {
		t.Fatalf("create map: %v", err)
	}
	if got, _, err := cm.GetCourseMap(other.ID, "map-1"); err != nil || got != nil {
		t.Fatalf("other owner read map: got=%+v err=%v", got, err)
	}
	gotMap, gotTopics, err := cm.GetCourseMap(owner.ID, "map-1")
	if err != nil || gotMap == nil || len(gotTopics) != 1 {
		t.Fatalf("owner read map: %+v %+v %v", gotMap, gotTopics, err)
	}
	if gotTopics[0].ConceptID != "linalg.vector.space" {
		t.Fatalf("topic round trip: %+v", gotTopics[0])
	}
	if err := cm.ConfirmCourseMap(other.ID, "map-1", now); err == nil {
		t.Fatal("other owner confirmed the map")
	}
	if err := cm.ConfirmCourseMap(owner.ID, "map-1", now); err != nil {
		t.Fatalf("owner confirm: %v", err)
	}

	plan := CoursePlanRecord{
		ID: "plan-1", MapID: "map-1", StudentID: owner.ID, Revision: 1, IdempotencyKey: "storage-test-key",
		ExamDate: "2026-12-15", DailyMinutes: 30, SummaryJSON: `{"total_items":1}`,
		CreatedAt: now, UpdatedAt: now,
	}
	items := []CoursePlanItemRecord{{
		ID: "item-1", PlanID: "plan-1", ConceptID: "linalg.vector.space", Title: "Vector spaces",
		Kind: "learn", Position: 1, Part: 1, Parts: 1, Minutes: 25, Href: "/learn?concept=linalg.vector.space",
	}}
	rev := CoursePlanRevisionRecord{ID: "rev-1", PlanID: "plan-1", Revision: 1, SnapshotJSON: `{}`, CreatedAt: now}
	allocated, err := cm.SaveCoursePlan(plan, items, rev)
	if err != nil {
		t.Fatalf("save plan: %v", err)
	}
	if allocated != 1 {
		t.Fatalf("allocated revision = %d, want 1", allocated)
	}
	gotPlan, gotItems, err := cm.GetCoursePlan(owner.ID, "map-1")
	if err != nil || gotPlan == nil || len(gotItems) != 1 {
		t.Fatalf("get plan: %+v %+v %v", gotPlan, gotItems, err)
	}
	if _, _, err := cm.GetCoursePlan(other.ID, "map-1"); err != nil {
		t.Fatalf("other owner plan query: %v", err)
	}
	if revisions, err := cm.ListCoursePlanRevisions(other.ID, "plan-1"); err != nil || len(revisions) != 0 {
		t.Fatalf("other owner read revisions: %+v %v", revisions, err)
	}
	if revisions, err := cm.ListCoursePlanRevisions(owner.ID, "plan-1"); err != nil || len(revisions) != 1 {
		t.Fatalf("owner read revisions: %+v %v", revisions, err)
	}

	deleted, err := cm.DeleteCourseDocument(other.ID, doc.ID)
	if err != nil || deleted {
		t.Fatalf("other owner delete: deleted=%v err=%v", deleted, err)
	}
	deleted, err = cm.DeleteCourseDocument(owner.ID, doc.ID)
	if err != nil || !deleted {
		t.Fatalf("owner delete: deleted=%v err=%v", deleted, err)
	}
	if m, _, err := cm.GetCourseMap(owner.ID, "map-1"); err != nil || m != nil {
		t.Fatalf("map survived document deletion: %+v %v", m, err)
	}
	if p, _, err := cm.GetCoursePlan(owner.ID, "map-1"); err != nil || p != nil {
		t.Fatalf("plan survived document deletion: %+v %v", p, err)
	}
}

func TestCourseMapperStorePostgresParity(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; skipping Postgres Course Mapper check")
	}
	store, err := NewPostgresStore(dsn)
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	student, err := store.CreateStudent("Course Mapper Postgres")
	if err != nil {
		t.Fatalf("create student: %v", err)
	}
	now := time.Now().UTC()
	cm := store.CourseMapper()
	doc := CourseDocument{
		ID: "pg-doc-" + student.ID, StudentID: student.ID, Filename: "syllabus.pdf",
		ContentType: "application/pdf", SizeBytes: 4, SHA256: "sha", PageCount: 1,
		Status: "extracted", Original: []byte("%PDF"), CreatedAt: now, UpdatedAt: now,
	}
	if err := cm.CreateCourseDocument(doc); err != nil {
		t.Fatalf("create document: %v", err)
	}
	if got, err := cm.GetCourseDocument(student.ID, doc.ID, true); err != nil || got == nil || string(got.Original) != "%PDF" {
		t.Fatalf("get document: %+v %v", got, err)
	}
	mapRec := CourseMapRecord{ID: "pg-map-" + student.ID, StudentID: student.ID, DocumentID: doc.ID, MetaJSON: `{}`, DailyMinutes: 30, Status: "confirmed", CreatedAt: now, UpdatedAt: now}
	if err := cm.CreateCourseMap(mapRec, nil); err != nil {
		t.Fatalf("create map: %v", err)
	}
	p, items, rev := courseMapperPlanRecord("pg-plan-"+student.ID, mapRec.ID, student.ID, "pg-key", 1)
	allocated, err := cm.SaveCoursePlan(p, items, rev)
	if err != nil || allocated != 1 {
		t.Fatalf("save plan: rev=%d err=%v", allocated, err)
	}
	if _, err := cm.SaveCoursePlan(p, items, rev); err != nil {
		t.Fatalf("idempotent plan: %v", err)
	}
	if revs, err := cm.ListCoursePlanRevisionsForMap(student.ID, mapRec.ID); err != nil || len(revs) != 1 {
		t.Fatalf("plan history: %+v %v", revs, err)
	}
	if _, err := cm.DeleteCourseDocument(student.ID, doc.ID); err != nil {
		t.Fatalf("delete document: %v", err)
	}
}

func courseMapperPlanFixture(t *testing.T) (*SQLiteStore, CourseMapperStore, string) {
	t.Helper()
	store, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	owner, err := store.CreateStudent("Plan Owner")
	if err != nil {
		t.Fatalf("owner: %v", err)
	}
	now := time.Now().UTC()
	cm := store.CourseMapper()
	doc := CourseDocument{ID: "plan-doc-" + owner.ID, StudentID: owner.ID, Filename: "s.docx", ContentType: "text/plain", SizeBytes: 1, SHA256: "x", PageCount: 1, Status: "extracted", Original: []byte("x"), CreatedAt: now, UpdatedAt: now}
	if err := cm.CreateCourseDocument(doc); err != nil {
		t.Fatalf("doc: %v", err)
	}
	m := CourseMapRecord{ID: "plan-map-" + owner.ID, StudentID: owner.ID, DocumentID: doc.ID, MetaJSON: `{}`, DailyMinutes: 30, Status: "confirmed", CreatedAt: now, UpdatedAt: now}
	if err := cm.CreateCourseMap(m, nil); err != nil {
		t.Fatalf("map: %v", err)
	}
	return store, cm, owner.ID
}

func courseMapperPlanRecord(id, mapID, owner, key string, revision int) (CoursePlanRecord, []CoursePlanItemRecord, CoursePlanRevisionRecord) {
	now := time.Now().UTC()
	p := CoursePlanRecord{ID: id, MapID: mapID, StudentID: owner, Revision: revision, IdempotencyKey: key, ExamDate: "2026-12-15", DailyMinutes: 30, SummaryJSON: `{"total_items":1}`, CreatedAt: now, UpdatedAt: now}
	it := CoursePlanItemRecord{ID: id + "-i1", PlanID: id, ConceptID: "a", Title: "A", Kind: "learn", Position: 1, Part: 1, Parts: 1, Minutes: 25, Href: "/learn?concept=a"}
	r := CoursePlanRevisionRecord{ID: id + "-r1", PlanID: id, Revision: revision, Reason: "test", SnapshotJSON: `{"id":"` + id + `"}`, CreatedAt: now}
	return p, []CoursePlanItemRecord{it}, r
}

func TestCourseMapperPlanIdempotencyAndMapHistory(t *testing.T) {
	_, cm, owner := courseMapperPlanFixture(t)
	mapID := "plan-map-" + owner
	p1, i1, r1 := courseMapperPlanRecord("p1", mapID, owner, "key-1", 1)
	alloc, err := cm.SaveCoursePlan(p1, i1, r1)
	if err != nil || alloc != 1 {
		t.Fatalf("first save: rev=%d err=%v", alloc, err)
	}
	p2, i2, r2 := courseMapperPlanRecord("p2", mapID, owner, "key-1", 0)
	alloc, err = cm.SaveCoursePlan(p2, i2, r2)
	if err != nil || alloc != 1 {
		t.Fatalf("idempotent save: rev=%d err=%v", alloc, err)
	}
	got, items, err := cm.GetCoursePlanByIdempotencyKey(owner, mapID, "key-1")
	if err != nil || got == nil || got.ID != "p1" || len(items) != 1 {
		t.Fatalf("key lookup: %+v %+v %v", got, items, err)
	}

	for n, key := range []string{"key-2", "key-3"} {
		p, its, rv := courseMapperPlanRecord("p"+key, mapID, owner, key, 0)
		alloc, err := cm.SaveCoursePlan(p, its, rv)
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		if alloc != n+2 {
			t.Fatalf("%s revision=%d want %d", key, alloc, n+2)
		}
	}
	revs, err := cm.ListCoursePlanRevisionsForMap(owner, mapID)
	if err != nil || len(revs) != 3 {
		t.Fatalf("history: %+v %v", revs, err)
	}
	for i, rev := range revs {
		if rev.Revision != i+1 {
			t.Fatalf("history order at %d: %+v", i, revs)
		}
	}
}

func TestCourseMapperPlanConcurrentSameKeyAndIntentionalKeys(t *testing.T) {
	_, cm, owner := courseMapperPlanFixture(t)
	mapID := "plan-map-" + owner
	const n = 6
	ids := make([]string, n)
	revs := make([]int, n)
	errs := make([]error, n)
	done := make(chan struct{}, n)
	for i := 0; i < n; i++ {
		go func(i int) {
			id := "same-" + string(rune('a'+i))
			p, its, rv := courseMapperPlanRecord(id, mapID, owner, "same-key", 0)
			revs[i], errs[i] = cm.SaveCoursePlan(p, its, rv)
			ids[i] = id
			done <- struct{}{}
		}(i)
	}
	for i := 0; i < n; i++ {
		<-done
	}
	for i, err := range errs {
		if err != nil {
			t.Fatalf("same key %d: %v", i, err)
		}
	}
	got, _, err := cm.GetCoursePlanByIdempotencyKey(owner, mapID, "same-key")
	if err != nil || got == nil {
		t.Fatalf("same key lookup: %+v %v", got, err)
	}
	for i := range ids {
		if ids[i] == got.ID {
			break
		}
		if i == n-1 {
			t.Fatalf("stored plan %s not one of the concurrent ids %v", got.ID, ids)
		}
	}
	for i, rev := range revs {
		if rev != 1 {
			t.Fatalf("concurrent same key %d allocated %d", i, rev)
		}
	}

	// Different keys are intentional replans and must receive distinct revisions.
	for i := 0; i < 3; i++ {
		id := "intentional-" + string(rune('a'+i))
		p, its, rv := courseMapperPlanRecord(id, mapID, owner, "intentional-"+string(rune('a'+i)), 0)
		rev, err := cm.SaveCoursePlan(p, its, rv)
		if err != nil {
			t.Fatalf("intentional %d: %v", i, err)
		}
		if rev != i+2 {
			t.Fatalf("intentional %d revision=%d want %d", i, rev, i+2)
		}
	}
}

func TestCourseMapperDiagnosticExactSessionAndContentType(t *testing.T) {
	store, cm, owner := courseMapperPlanFixture(t)
	mapID := "plan-map-" + owner
	now := time.Now().UTC()
	rec := CourseDiagnosticRecord{ID: "d1", MapID: mapID, StudentID: owner, SessionID: "sess-1", Status: "started", CreatedAt: now}
	if err := cm.SaveCourseDiagnostic(rec); err != nil {
		t.Fatalf("save diag: %v", err)
	}
	if err := cm.SaveCourseDiagnostic(rec); err != nil {
		t.Fatalf("idempotent diag: %v", err)
	}
	got, err := cm.GetCourseDiagnosticBySession(owner, mapID, "sess-1")
	if err != nil || got == nil || got.Status != "started" {
		t.Fatalf("exact diag: %+v %v", got, err)
	}
	if wrong, err := cm.GetCourseDiagnosticBySession(owner, mapID, "other"); err != nil || wrong != nil {
		t.Fatalf("wrong session: %+v %v", wrong, err)
	}
	if other, err := cm.GetCourseDiagnosticBySession("other-owner", mapID, "sess-1"); err != nil || other != nil {
		t.Fatalf("wrong owner: %+v %v", other, err)
	}
	if err := cm.CompleteCourseDiagnostic(owner, mapID, "other", "{}", now); err == nil {
		t.Fatal("completed a missing session")
	}

	doc, err := cm.GetCourseDocument(owner, "plan-doc-"+owner, false)
	if err != nil || doc == nil {
		t.Fatalf("doc: %+v %v", doc, err)
	}
	doc.ContentType = "application/pdf"
	if err := cm.UpdateCourseDocument(*doc); err != nil {
		t.Fatalf("update doc: %v", err)
	}
	gotDoc, err := cm.GetCourseDocument(owner, doc.ID, false)
	if err != nil || gotDoc == nil || gotDoc.ContentType != "application/pdf" {
		t.Fatalf("content type not persisted: %+v %v", gotDoc, err)
	}
	_ = store
}

func TestCourseMapperPlanTransactionRollsBack(t *testing.T) {
	_, cm, owner := courseMapperPlanFixture(t)
	mapID := "plan-map-" + owner
	p, items, rev := courseMapperPlanRecord("rollback", mapID, owner, "rollback-key", 1)
	// A duplicate item primary key makes the second insert fail after the plan
	// header and the first item were written. The whole revision must disappear.
	second := items[0]
	second.ID = items[0].ID
	items = append(items, second)
	if _, err := cm.SaveCoursePlan(p, items, rev); err == nil {
		t.Fatal("SaveCoursePlan accepted duplicate item ids")
	}
	if got, _, err := cm.GetCoursePlanByIdempotencyKey(owner, mapID, "rollback-key"); err != nil || got != nil {
		t.Fatalf("failed transaction left a plan: %+v %v", got, err)
	}
	if got, _, err := cm.GetCoursePlan(owner, mapID); err != nil || got != nil {
		t.Fatalf("failed transaction left a latest plan: %+v %v", got, err)
	}
	if revs, err := cm.ListCoursePlanRevisionsForMap(owner, mapID); err != nil || len(revs) != 0 {
		t.Fatalf("failed transaction left revisions: %+v %v", revs, err)
	}
}

func TestCourseMapperLegacyPlanMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy-course-mapper.db")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`CREATE TABLE course_plans (id TEXT PRIMARY KEY, map_id TEXT NOT NULL, student_id TEXT NOT NULL, revision INTEGER NOT NULL, exam_date TEXT NOT NULL DEFAULT '', daily_minutes INTEGER NOT NULL, summary_json TEXT NOT NULL, created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL)`,
		`CREATE TABLE course_plan_items (id TEXT PRIMARY KEY, plan_id TEXT NOT NULL, concept_id TEXT NOT NULL, topic_id TEXT NOT NULL DEFAULT '', title TEXT NOT NULL, kind TEXT NOT NULL, prerequisite_status TEXT NOT NULL DEFAULT '', mastery_status TEXT NOT NULL DEFAULT '', minutes INTEGER NOT NULL DEFAULT 0, target_date TEXT NOT NULL DEFAULT '', position INTEGER NOT NULL, completed_at INTEGER, href TEXT NOT NULL DEFAULT '')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()
	store, err := NewSQLiteStore(path)
	if err != nil {
		t.Fatalf("legacy migration failed: %v", err)
	}
	store.Close()

	check, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer check.Close()
	for table, cols := range map[string][]string{
		"course_plans":      {"idempotency_key"},
		"course_plan_items": {"part", "parts", "unscheduled_reason"},
	} {
		for _, col := range cols {
			rows, err := check.Query(`PRAGMA table_info(` + table + `)`)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for rows.Next() {
				var cid int
				var name, typ string
				var notnull, pk int
				var dflt any
				if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
					t.Fatal(err)
				}
				if name == col {
					found = true
				}
			}
			rows.Close()
			if !found {
				t.Fatalf("legacy migration did not add %s.%s", table, col)
			}
		}
	}
	for _, name := range []string{"idx_course_plans_key", "idx_course_plans_revision_new", "idx_course_mapper_diagnostics_session"} {
		var got string
		if err := check.QueryRow(`SELECT name FROM sqlite_master WHERE type='index' AND name=?`, name).Scan(&got); err != nil {
			t.Fatalf("missing index %s: %v", name, err)
		}
	}
}

func TestCourseMapperConfirmKeepsLowConfidenceSuggested(t *testing.T) {
	store, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	owner, err := store.CreateStudent("Owner")
	if err != nil {
		t.Fatalf("owner: %v", err)
	}
	cm := store.CourseMapper()
	now := time.Now().UTC()
	doc := CourseDocument{
		ID: "doc-low", StudentID: owner.ID, Filename: "syllabus.docx", SizeBytes: 1,
		Status: "extracted", Original: []byte("x"), CreatedAt: now, UpdatedAt: now,
	}
	if err := cm.CreateCourseDocument(doc); err != nil {
		t.Fatalf("create document: %v", err)
	}
	mapRec := CourseMapRecord{
		ID: "map-low", StudentID: owner.ID, DocumentID: doc.ID, DailyMinutes: 30,
		Status: "draft", CreatedAt: now, UpdatedAt: now,
	}
	topics := []CourseTopicRecord{
		{ID: "t1", MapID: "map-low", OriginalName: "Derivatives", Name: "Derivatives", Parent: "Calculus", Level: 2, ConceptID: "calc.deriv.concept", Confidence: "low", Status: "suggested", CreatedAt: now, UpdatedAt: now},
		{ID: "t2", MapID: "map-low", OriginalName: "Vector spaces", Name: "Vector spaces", ConceptID: "linalg.vector.space", Confidence: "high", Status: "suggested", CreatedAt: now, UpdatedAt: now},
		{ID: "t3", MapID: "map-low", OriginalName: "Topology", Name: "Topology", Confidence: "unmatched", Status: "unmatched", CreatedAt: now, UpdatedAt: now},
	}
	if err := cm.CreateCourseMap(mapRec, topics); err != nil {
		t.Fatalf("create map: %v", err)
	}
	if err := cm.ConfirmCourseMap(owner.ID, "map-low", now); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	_, got, err := cm.GetCourseMap(owner.ID, "map-low")
	if err != nil || len(got) != 3 {
		t.Fatalf("get map: %+v %v", got, err)
	}
	byID := map[string]CourseTopicRecord{}
	for _, topic := range got {
		byID[topic.ID] = topic
	}
	if byID["t1"].Status != "suggested" || byID["t1"].StudentConfirmed {
		t.Fatalf("low-confidence suggestion was silently confirmed: %+v", byID["t1"])
	}
	if byID["t2"].Status != "confirmed" || !byID["t2"].StudentConfirmed {
		t.Fatalf("high-confidence suggestion was not confirmed: %+v", byID["t2"])
	}
	if byID["t1"].Parent != "Calculus" || byID["t1"].Level != 2 {
		t.Fatalf("hierarchy did not round trip: %+v", byID["t1"])
	}
	if byID["t3"].Status != "unmatched" {
		t.Fatalf("unmatched topic changed: %+v", byID["t3"])
	}
}
