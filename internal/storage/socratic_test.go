package storage

import (
	"testing"
	"time"
)

func TestSocraticSessionCRUDAndIsolation(t *testing.T) {
	store, err := NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("new sqlite store: %v", err)
	}
	defer store.Close()

	alice, err := store.CreateStudent("Alice")
	if err != nil {
		t.Fatalf("create alice: %v", err)
	}
	bob, err := store.CreateStudent("Bob")
	if err != nil {
		t.Fatalf("create bob: %v", err)
	}

	s := store.Socratic()
	created, err := s.CreateSocraticSession(SocraticSessionRecord{
		ID:               "soc_1",
		StudentID:        alice.ID,
		Surface:          "concept",
		TopicTitle:       "Intermediate Value Theorem",
		SourceRefJSON:    `{"concept_id":"calc1.continuity.ivt"}`,
		Phase:            "diagnostic",
		TargetLevel:      4,
		DifficultyBias:   0,
		ActiveSubskillID: "sub_1",
		StateJSON:        `{"subskills":[]}`,
		TurnsJSON:        `[]`,
	})
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	if created.ID != "soc_1" || created.TargetLevel != 4 {
		t.Fatalf("unexpected created record: %+v", created)
	}

	// Owner can read; another student cannot.
	got, err := s.GetSocraticSession(alice.ID, "soc_1")
	if err != nil || got == nil {
		t.Fatalf("get owner session: got=%v err=%v", got, err)
	}
	other, err := s.GetSocraticSession(bob.ID, "soc_1")
	if err != nil || other != nil {
		t.Fatalf("expected nil for non-owner, got=%v err=%v", other, err)
	}

	// Update phase and state.
	got.Phase = "teaching"
	got.DifficultyBias = 1
	got.SummaryNotes = "Needs work on closed-interval boundary cases."
	got.UpdatedAt = time.Now().UTC().Add(time.Second)
	if err := s.UpdateSocraticSession(*got); err != nil {
		t.Fatalf("update session: %v", err)
	}

	list, err := s.ListSocraticSessions(alice.ID, 10)
	if err != nil || len(list) != 1 || list[0].Phase != "teaching" || list[0].DifficultyBias != 1 {
		t.Fatalf("unexpected list: %+v err=%v", list, err)
	}

	// Non-owner cannot delete.
	deleted, err := s.DeleteSocraticSession(bob.ID, "soc_1")
	if err != nil || deleted {
		t.Fatalf("non-owner delete should return false, got=%v err=%v", deleted, err)
	}

	// Owner can delete.
	deleted, err = s.DeleteSocraticSession(alice.ID, "soc_1")
	if err != nil || !deleted {
		t.Fatalf("owner delete failed: deleted=%v err=%v", deleted, err)
	}
}
