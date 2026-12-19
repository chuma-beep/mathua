package storage

import (
	"bytes"
	"testing"
	"time"
)

func TestDiagnosticSessions_RoundTripAndSweep(t *testing.T) {
	s := newTestStore(t)

	data := []byte(`{"id":"run-1","state":"probing"}`)
	if err := s.SaveDiagnosticSession("run-1", "student-1", data); err != nil {
		t.Fatalf("save: %v", err)
	}
	got, found, err := s.LoadDiagnosticSession("run-1")
	if err != nil || !found {
		t.Fatalf("load: found=%v err=%v", found, err)
	}
	if !bytes.Equal(got, data) {
		t.Errorf("load = %s, want %s", got, data)
	}

	// Saving again replaces the snapshot rather than appending a second row:
	// one run has one current state.
	updated := []byte(`{"id":"run-1","state":"done"}`)
	if err := s.SaveDiagnosticSession("run-1", "student-1", updated); err != nil {
		t.Fatalf("resave: %v", err)
	}
	got, _, _ = s.LoadDiagnosticSession("run-1")
	if !bytes.Equal(got, updated) {
		t.Errorf("after resave = %s, want %s", got, updated)
	}

	// A sweep with a cutoff in the future collects it; one in the past does not.
	if n, err := s.SweepDiagnosticSessions(time.Now().Add(-time.Hour)); err != nil || n != 0 {
		t.Fatalf("sweep with past cutoff: n=%d err=%v", n, err)
	}
	if n, err := s.SweepDiagnosticSessions(time.Now().Add(time.Minute)); err != nil || n != 1 {
		t.Fatalf("sweep with future cutoff: n=%d err=%v", n, err)
	}
	if _, found, _ := s.LoadDiagnosticSession("run-1"); found {
		t.Error("swept session is still readable")
	}
}

func TestDiagnosticSessions_StudentDeleteLeavesOthers(t *testing.T) {
	s := newTestStore(t)
	mustSave := func(id, student string) {
		t.Helper()
		if err := s.SaveDiagnosticSession(id, student, []byte(`{"id":"`+id+`"}`)); err != nil {
			t.Fatalf("save %s: %v", id, err)
		}
	}
	mustSave("a", "student-1")
	mustSave("b", "student-2")

	if err := s.DeleteDiagnosticSessionsForStudent("student-1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, found, _ := s.LoadDiagnosticSession("a"); found {
		t.Error("deleted student's run remains")
	}
	if _, found, _ := s.LoadDiagnosticSession("b"); !found {
		t.Error("another student's run was deleted")
	}
}

func TestDiagnosticSessions_EmptyIDIsRefused(t *testing.T) {
	s := newTestStore(t)
	if err := s.SaveDiagnosticSession("", "student-1", []byte(`{}`)); err == nil {
		t.Error("saving a session without an id was accepted")
	}
}

func TestDiagnosticSessions_CrossReplicaLockSerializes(t *testing.T) {
	s := newTestStore(t)
	locker, ok := s.(DiagnosticSessionLocker)
	if !ok {
		t.Fatalf("store %T lacks DiagnosticSessionLocker", s)
	}
	unlock, err := locker.LockDiagnosticSession(t.Context(), "run-lock")
	if err != nil {
		t.Fatalf("first lock: %v", err)
	}
	acquired := make(chan struct{})
	go func() {
		unlock2, lockErr := locker.LockDiagnosticSession(t.Context(), "run-lock")
		if lockErr == nil {
			unlock2()
			close(acquired)
		}
	}()
	select {
	case <-acquired:
		t.Fatal("second replica acquired the same session lock before the first released it")
	case <-time.After(50 * time.Millisecond):
	}
	unlock()
	select {
	case <-acquired:
	case <-time.After(2 * time.Second):
		t.Fatal("second replica did not acquire the lock after release")
	}
}

// Retry counters live in dedicated columns so an older replica that rewrites
// only the original snapshot columns during a rolling deploy cannot erase
// counters written by a newer replica.
func TestDiagnosticSessions_RetryBudgetSurvivesOldSnapshotRewrite(t *testing.T) {
	s := newTestStore(t)
	stateStore, ok := s.(DiagnosticSessionStateStore)
	if !ok {
		t.Fatalf("store %T lacks DiagnosticSessionStateStore", s)
	}
	before := []byte(`{"id":"run-retry","state":"probing","retry_total":1}`)
	if err := stateStore.SaveDiagnosticSessionState("run-retry", "student-1", before, map[string]int{"a": 1}, 1); err != nil {
		t.Fatalf("save state: %v", err)
	}
	// Simulate an older binary rewriting the session payload and original
	// columns only.
	after := []byte(`{"id":"run-retry","state":"probing"}`)
	if err := s.SaveDiagnosticSession("run-retry", "student-1", after); err != nil {
		t.Fatalf("old save rewrite: %v", err)
	}
	state, found, err := stateStore.LoadDiagnosticSessionState("run-retry")
	if err != nil || !found {
		t.Fatalf("load state: found=%v err=%v", found, err)
	}
	if !bytes.Equal(state.Data, after) {
		t.Errorf("rewritten data = %s, want %s", state.Data, after)
	}
	if state.RetryCounts["a"] != 1 || state.RetryTotal != 1 {
		t.Errorf("retry budget after old rewrite = %v total=%d", state.RetryCounts, state.RetryTotal)
	}
	// A row created by the old writer has empty budget defaults.
	if err := s.SaveDiagnosticSession("legacy", "student-1", []byte(`{"id":"legacy"}`)); err != nil {
		t.Fatalf("legacy save: %v", err)
	}
	legacy, found, err := stateStore.LoadDiagnosticSessionState("legacy")
	if err != nil || !found {
		t.Fatalf("legacy load: found=%v err=%v", found, err)
	}
	if len(legacy.RetryCounts) != 0 || legacy.RetryTotal != 0 {
		t.Errorf("legacy budget = %v total=%d, want empty", legacy.RetryCounts, legacy.RetryTotal)
	}
}
