package storage

import (
	"sort"
	"strings"
	"testing"
	"time"
)

func entitlementStore(t *testing.T, repo Repository) EntitlementStore {
	t.Helper()
	store, ok := repo.(EntitlementStore)
	if !ok {
		t.Fatalf("%T does not implement EntitlementStore", repo)
	}
	return store
}

func productEventStore(t *testing.T, repo Repository) ProductEventStore {
	t.Helper()
	store, ok := repo.(ProductEventStore)
	if !ok {
		t.Fatalf("%T does not implement ProductEventStore", repo)
	}
	return store
}

func TestEntitlementMigrationIsIdempotent(t *testing.T) {
	repo := newTestStore(t)
	student, err := repo.CreateStudent("entitlement-migrate")
	if err != nil {
		t.Fatalf("create student: %v", err)
	}
	store := entitlementStore(t, repo)
	now := time.Now().UTC().Truncate(time.Second)
	if _, err := store.SetEntitlement(EntitlementRecord{
		StudentID: student.ID, Plan: "premium", Status: "active",
		Source: "test", ValidUntil: now.Add(time.Hour), UpdatedAt: now,
	}); err != nil {
		t.Fatalf("seed entitlement: %v", err)
	}

	for i := 0; i < 3; i++ {
		if err := repo.Migrate(); err != nil {
			t.Fatalf("migrate %d: %v", i+1, err)
		}
	}
	got, err := store.GetEntitlement(student.ID)
	if err != nil {
		t.Fatalf("get entitlement after migrations: %v", err)
	}
	if got == nil || got.Plan != "premium" {
		t.Fatalf("migration lost the entitlement row: %+v", got)
	}
	if !hasIndex(t, repo, "idx_entitlements_plan_status") {
		t.Error("entitlements index is missing")
	}
	if !hasIndex(t, repo, "idx_product_events_dedup") {
		t.Error("product_events dedup index is missing")
	}
	if !hasIndex(t, repo, "idx_product_events_student_time") {
		t.Error("product_events student/time index is missing")
	}
	if !hasIndex(t, repo, "idx_product_events_name_time") {
		t.Error("product_events name/time index is missing")
	}
}

func TestSetEntitlementIsAnIdempotentUpsert(t *testing.T) {
	repo := newTestStore(t)
	student, err := repo.CreateStudent("entitlement-upsert")
	if err != nil {
		t.Fatalf("create student: %v", err)
	}
	store := entitlementStore(t, repo)
	now := time.Now().UTC().Truncate(time.Second)
	first, err := store.SetEntitlement(EntitlementRecord{
		StudentID: student.ID, Plan: "premium", Status: "active",
		Source: "operator", ValidUntil: now.Add(24 * time.Hour), UpdatedAt: now,
	})
	if err != nil {
		t.Fatalf("first set: %v", err)
	}
	if first.Revision != 1 {
		t.Fatalf("first revision = %d, want 1", first.Revision)
	}

	// The same write with a later clock is still the same grant. It must not
	// create a row, move the revision or rewrite the stored timestamp.
	second, err := store.SetEntitlement(EntitlementRecord{
		StudentID: student.ID, Plan: "premium", Status: "active",
		Source: "operator", ValidUntil: now.Add(24 * time.Hour), UpdatedAt: now.Add(time.Minute),
	})
	if err != nil {
		t.Fatalf("repeat set: %v", err)
	}
	if second.Revision != first.Revision {
		t.Fatalf("repeat changed revision from %d to %d", first.Revision, second.Revision)
	}
	if !second.UpdatedAt.Equal(first.UpdatedAt) {
		t.Fatalf("repeat changed updated_at from %s to %s", first.UpdatedAt, second.UpdatedAt)
	}
	if n := seedInt(t, repo, `SELECT COUNT(*) FROM entitlements WHERE student_id = ?`, student.ID); n != 1 {
		t.Fatalf("entitlement rows = %d, want 1", n)
	}

	changed, err := store.SetEntitlement(EntitlementRecord{
		StudentID: student.ID, Plan: "free", Status: "canceled",
		Source: "operator", UpdatedAt: now.Add(2 * time.Minute),
	})
	if err != nil {
		t.Fatalf("changed set: %v", err)
	}
	if changed.Revision != 2 {
		t.Fatalf("changed revision = %d, want 2", changed.Revision)
	}
	got, err := store.GetEntitlement(student.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got == nil || got.Plan != "free" || got.Status != "canceled" {
		t.Fatalf("stored entitlement = %+v, want free/canceled", got)
	}
	if n := seedInt(t, repo, `SELECT COUNT(*) FROM entitlements WHERE student_id = ?`, student.ID); n != 1 {
		t.Fatalf("entitlement rows after update = %d, want 1", n)
	}
}

func TestResetKeepsPlanButClearsProductEvents(t *testing.T) {
	repo := newTestStore(t)
	student, err := repo.CreateStudent("entitlement-reset")
	if err != nil {
		t.Fatalf("create student: %v", err)
	}
	store := entitlementStore(t, repo)
	if _, err := store.SetEntitlement(EntitlementRecord{
		StudentID: student.ID, Plan: "premium", Status: "active",
		Source: "test", ValidUntil: time.Now().UTC().Add(time.Hour),
	}); err != nil {
		t.Fatalf("seed entitlement: %v", err)
	}
	if _, err := productEventStore(t, repo).RecordProductEvent(ProductEvent{
		StudentID: student.ID, Name: "learning_progression",
		DedupKey: "submission:reset", Source: "study",
	}); err != nil {
		t.Fatalf("seed event: %v", err)
	}

	if err := repo.ResetProgress(student.ID); err != nil {
		t.Fatalf("reset progress: %v", err)
	}
	plan, err := store.GetEntitlement(student.ID)
	if err != nil {
		t.Fatalf("get entitlement after reset: %v", err)
	}
	if plan == nil || plan.Plan != "premium" {
		t.Fatalf("reset removed the paid plan: %+v", plan)
	}
	if n := seedInt(t, repo, `SELECT COUNT(*) FROM product_events WHERE student_id = ?`, student.ID); n != 0 {
		t.Fatalf("product events after reset = %d, want 0", n)
	}
}

func TestDeleteAccountClearsPlanAndProductEvents(t *testing.T) {
	repo := newTestStore(t)
	student, err := repo.CreateStudent("entitlement-delete")
	if err != nil {
		t.Fatalf("create student: %v", err)
	}
	store := entitlementStore(t, repo)
	if _, err := store.SetEntitlement(EntitlementRecord{
		StudentID: student.ID, Plan: "premium", Status: "active",
		Source: "test", ValidUntil: time.Now().UTC().Add(time.Hour),
	}); err != nil {
		t.Fatalf("seed entitlement: %v", err)
	}
	if _, err := productEventStore(t, repo).RecordProductEvent(ProductEvent{
		StudentID: student.ID, Name: "learning_progression",
		DedupKey: "submission:delete", Source: "study",
	}); err != nil {
		t.Fatalf("seed event: %v", err)
	}

	if err := repo.DeleteAccount(student.ID); err != nil {
		t.Fatalf("delete account: %v", err)
	}
	if got := seedInt(t, repo, `SELECT COUNT(*) FROM entitlements WHERE student_id = ?`, student.ID); got != 0 {
		t.Fatalf("entitlement rows after delete = %d, want 0", got)
	}
	if got := seedInt(t, repo, `SELECT COUNT(*) FROM product_events WHERE student_id = ?`, student.ID); got != 0 {
		t.Fatalf("product event rows after delete = %d, want 0", got)
	}
}

func TestGetEntitlementMissingIsNil(t *testing.T) {
	repo := newTestStore(t)
	got, err := entitlementStore(t, repo).GetEntitlement("no-such-student")
	if err != nil {
		t.Fatalf("get missing entitlement: %v", err)
	}
	if got != nil {
		t.Fatalf("missing entitlement = %+v, want nil", got)
	}
}

func TestProductEventDedup(t *testing.T) {
	repo := newTestStore(t)
	student, err := repo.CreateStudent("event-dedup")
	if err != nil {
		t.Fatalf("create student: %v", err)
	}
	other, err := repo.CreateStudent("event-dedup-other")
	if err != nil {
		t.Fatalf("create second student: %v", err)
	}
	store := productEventStore(t, repo)
	now := time.Now().UTC().Truncate(time.Second)
	event := ProductEvent{
		StudentID: student.ID, Name: "learning_progression",
		DedupKey: "submission:sub-1", OccurredAt: now,
		ConceptID: "a", Source: "study", Value: 5,
	}
	inserted, err := store.RecordProductEvent(event)
	if err != nil {
		t.Fatalf("record first event: %v", err)
	}
	if !inserted {
		t.Fatal("first event was not inserted")
	}
	inserted, err = store.RecordProductEvent(event)
	if err != nil {
		t.Fatalf("record duplicate event: %v", err)
	}
	if inserted {
		t.Fatal("duplicate event was inserted")
	}
	if n := seedInt(t, repo, `SELECT COUNT(*) FROM product_events WHERE student_id = ? AND dedup_key = ?`,
		student.ID, event.DedupKey); n != 1 {
		t.Fatalf("event rows = %d, want 1", n)
	}

	// The key is scoped to the learner: the same submission id from another
	// account is a different event, not a duplicate of this one.
	event.StudentID = other.ID
	inserted, err = store.RecordProductEvent(event)
	if err != nil {
		t.Fatalf("record cross-student event: %v", err)
	}
	if !inserted {
		t.Fatal("same dedup key for another student was treated as a duplicate")
	}
}

func TestProductEventsAreScopedAndOrdered(t *testing.T) {
	repo := newTestStore(t)
	student, err := repo.CreateStudent("event-list")
	if err != nil {
		t.Fatalf("create student: %v", err)
	}
	other, err := repo.CreateStudent("event-list-other")
	if err != nil {
		t.Fatalf("create second student: %v", err)
	}
	store := productEventStore(t, repo)
	base := time.Now().UTC().Truncate(time.Second)
	for i, name := range []string{"first_mastery", "return_review", "diagnostic_completed"} {
		if _, err := store.RecordProductEvent(ProductEvent{
			StudentID: student.ID, Name: name, DedupKey: name,
			OccurredAt: base.Add(time.Duration(i) * time.Minute),
			ConceptID:  "a", Source: "test", Value: int64(i),
		}); err != nil {
			t.Fatalf("record %s: %v", name, err)
		}
	}
	if _, err := store.RecordProductEvent(ProductEvent{
		StudentID: other.ID, Name: "learning_progression",
		DedupKey: "other", OccurredAt: base, Source: "test",
	}); err != nil {
		t.Fatalf("record other student: %v", err)
	}

	events, err := store.ListProductEvents(student.ID, 10)
	if err != nil {
		t.Fatalf("list events: %v", err)
	}
	if len(events) != 3 {
		t.Fatalf("event count = %d, want 3", len(events))
	}
	wantOrder := []string{"diagnostic_completed", "return_review", "first_mastery"}
	for i, want := range wantOrder {
		if events[i].Name != want {
			t.Errorf("event %d = %q, want %q", i, events[i].Name, want)
		}
		if events[i].StudentID != student.ID {
			t.Errorf("event %d belongs to %q, want %q", i, events[i].StudentID, student.ID)
		}
	}
}

func TestProductEventRequiresIdentityAndKeys(t *testing.T) {
	repo := newTestStore(t)
	store := productEventStore(t, repo)
	cases := []ProductEvent{
		{Name: "x", DedupKey: "k"},
		{StudentID: "s", DedupKey: "k"},
		{StudentID: "s", Name: "x"},
	}
	for i, event := range cases {
		if _, err := store.RecordProductEvent(event); err == nil {
			t.Errorf("case %d (missing identity, name or key) was accepted", i)
		}
	}
}

// TestProductEventSchemaHasNoAnswerFields pins the privacy control structurally.
// A future migration that adds a free-form payload or an answer column fails
// here rather than depending on a reviewer noticing.
func TestProductEventSchemaHasNoAnswerFields(t *testing.T) {
	repo := newTestStore(t)
	columns := productEventColumns(t, repo)
	want := []string{"concept_id", "dedup_key", "event_name", "id", "occurred_at", "source", "student_id", "value"}
	if strings.Join(columns, ",") != strings.Join(want, ",") {
		t.Fatalf("product_events columns = %v, want %v", columns, want)
	}
	for _, name := range columns {
		lower := strings.ToLower(name)
		for _, forbidden := range []string{"answer", "expected", "question", "response", "solution", "email", "ip"} {
			if strings.Contains(lower, forbidden) {
				t.Errorf("product_events column %q contains forbidden field name %q", name, forbidden)
			}
		}
	}
}

func productEventColumns(t *testing.T, repo Repository) []string {
	t.Helper()
	var query string
	if _, ok := repo.(*PostgresStore); ok {
		query = `SELECT column_name FROM information_schema.columns
			WHERE table_schema = current_schema() AND table_name = 'product_events'`
	} else {
		query = `PRAGMA table_info(product_events)`
	}
	rows := querySeed(t, repo, query)
	defer rows.Close()
	var out []string
	for rows.Next() {
		if _, ok := repo.(*PostgresStore); ok {
			var name string
			if err := rows.Scan(&name); err != nil {
				t.Fatalf("scan column name: %v", err)
			}
			out = append(out, name)
			continue
		}
		// PRAGMA table_info: cid, name, type, notnull, dflt_value, pk.
		var (
			cid     int
			name    string
			typ     string
			notNull int
			dflt    *string
			pk      int
		)
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
			t.Fatalf("scan pragma: %v", err)
		}
		out = append(out, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read columns: %v", err)
	}
	if len(out) == 0 {
		t.Fatal("product_events has no columns; the schema did not migrate")
	}
	sort.Strings(out)
	return out
}
