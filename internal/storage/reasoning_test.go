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
