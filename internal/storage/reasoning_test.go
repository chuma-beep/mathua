package storage

import (
	"os"
	"testing"
	"time"
)

func reasoningAttemptFixture(studentID, key string, now time.Time) ReasoningAttempt {
	return ReasoningAttempt{
		StudentID:  studentID,
		ExerciseID: "reason.proof.binary_search",
		Kind:       "proof_order",
		ConceptID:  "dsa.search.binary",
		Submission: `{"order":["s1","s2"]}`,
		AttemptKey: key,
		Score:      100,
		Correct:    true,
		Feedback:   "The order is a valid proof.",
		CreatedAt:  now,
	}
}

func testReasoningRoundTrip(t *testing.T, store interface {
	CreateStudent(string) (*Student, error)
	ReasoningStore
}) {
	t.Helper()
	student, err := store.CreateStudent("Reasoner")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	saved, duplicate, err := store.RecordReasoningAttempt(reasoningAttemptFixture(student.ID, "key-1", now))
	if err != nil {
		t.Fatal(err)
	}
	if duplicate {
		t.Fatal("first attempt was reported as a duplicate")
	}
	if saved.ID == 0 {
		t.Fatal("no attempt id")
	}
	rows, err := store.ListReasoningAttempts(student.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("got %d rows", len(rows))
	}
	got := rows[0]
	if got.ExerciseID != "reason.proof.binary_search" || got.Kind != "proof_order" || got.Score != 100 || !got.Correct {
		t.Fatalf("round trip = %+v", got)
	}
	if got.Submission != "" {
		t.Fatal("list exposed the submission")
	}
	if got.CreatedAt.Unix() != now.Unix() {
		t.Fatalf("created_at = %v, want %v", got.CreatedAt, now)
	}

	again, duplicate, err := store.RecordReasoningAttempt(reasoningAttemptFixture(student.ID, "key-1", now.Add(time.Second)))
	if err != nil {
		t.Fatal(err)
	}
	if !duplicate {
		t.Fatal("the idempotency key did not suppress a duplicate")
	}
	if again.ID != saved.ID || again.Feedback != saved.Feedback || again.Score != saved.Score {
		t.Fatalf("duplicate returned %+v, want stored row %+v", again, saved)
	}
	rows, err = store.ListReasoningAttempts(student.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("duplicate insert produced %d rows", len(rows))
	}
	summary, err := store.ListReasoningSummary(student.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(summary) != 1 || summary[0].ConceptID != "dsa.search.binary" || summary[0].Attempts != 1 || summary[0].BestScore != 100 {
		t.Fatalf("summary = %+v", summary)
	}
}

func TestReasoningAttemptsRoundTrip(t *testing.T) {
	store, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	testReasoningRoundTrip(t, store)
}

func TestReasoningAttemptsPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; skipping Postgres reasoning test")
	}
	store, err := NewPostgresStore(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	testReasoningRoundTrip(t, store)
}

func TestReasoningAttemptRejectsOutOfRangeScore(t *testing.T) {
	store, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	student, _ := store.CreateStudent("Reasoner")
	_, _, err = store.RecordReasoningAttempt(ReasoningAttempt{
		StudentID:  student.ID,
		ExerciseID: "x",
		Kind:       "proof_order",
		ConceptID:  "c",
		Score:      101,
	})
	if err == nil {
		t.Fatal("score 101 was accepted")
	}
}

// testReasoningRollupScope pins the rollup to one learner. The query aggregates
// with a correlated subquery, so an ungrouped student column is ambiguous on
// PostgreSQL and, worse, could mix two learners' histories. Both dialects run
// this when TEST_POSTGRES_DSN is set.
func testReasoningRollupScope(t *testing.T, store interface {
	CreateStudent(string) (*Student, error)
	ReasoningStore
}) {
	t.Helper()
	first, err := store.CreateStudent("First")
	if err != nil {
		t.Fatal(err)
	}
	second, err := store.CreateStudent("Second")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	rows := []ReasoningAttempt{
		reasoningAttemptFixture(first.ID, "a1", now),
		reasoningAttemptFixture(first.ID, "a2", now.Add(time.Minute)),
		reasoningAttemptFixture(second.ID, "b1", now.Add(2*time.Minute)),
	}
	rows[1].Score = 50
	rows[1].Correct = false
	rows[2].Score = 0
	rows[2].Correct = false
	for _, a := range rows {
		if _, _, err := store.RecordReasoningAttempt(a); err != nil {
			t.Fatalf("record: %v", err)
		}
	}
	rollup, err := store.ListReasoningRollup(first.ID)
	if err != nil {
		t.Fatalf("rollup: %v", err)
	}
	if len(rollup) != 1 {
		t.Fatalf("rollup has %d rows, want 1", len(rollup))
	}
	got := rollup[0]
	if got.Attempts != 2 || got.SolvedCount != 1 || got.BestScore != 100 || got.LastScore != 50 {
		t.Fatalf("rollup = %+v", got)
	}
}

func TestReasoningRollupScope(t *testing.T) {
	store, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	testReasoningRollupScope(t, store)
}

func TestReasoningRollupScopePostgres(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN not set; skipping Postgres rollup test")
	}
	store, err := NewPostgresStore(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	testReasoningRollupScope(t, store)
}
