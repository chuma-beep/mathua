package storage

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/audit"
)

func TestAuditStoreAppendsAndScopesByStudent(t *testing.T) {
	store := newSQLiteStore(t)
	owner, err := store.CreateStudent("audit owner")
	if err != nil {
		t.Fatalf("create owner: %v", err)
	}
	other, err := store.CreateStudent("audit other")
	if err != nil {
		t.Fatalf("create other: %v", err)
	}
	recorder, err := audit.NewRecorder(store.AuditEvents())
	if err != nil {
		t.Fatalf("recorder: %v", err)
	}
	ctx := context.Background()
	for i, action := range []string{"integration.start", "integration.connect"} {
		if err := recorder.Record(ctx, audit.Event{
			StudentID:  owner.ID,
			Action:     action,
			TargetType: "provider",
			TargetID:   "google",
			Outcome:    "ok",
			Metadata:   map[string]string{"step": fmt.Sprintf("%d", i)},
		}); err != nil {
			t.Fatalf("record %s: %v", action, err)
		}
	}
	if err := recorder.Record(ctx, audit.Event{
		StudentID: other.ID,
		Action:    "integration.connect",
		Outcome:   "failed",
	}); err != nil {
		t.Fatalf("record other: %v", err)
	}

	got, err := recorder.List(ctx, owner.ID, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("owner sees %d events, want 2", len(got))
	}
	if got[0].Action != "integration.connect" {
		t.Fatalf("events are not newest first: %+v", got)
	}
	if got[0].Metadata["step"] != "1" {
		t.Fatalf("metadata lost: %+v", got[0].Metadata)
	}
	for _, event := range got {
		if event.StudentID != owner.ID {
			t.Fatalf("cross-student event leaked: %+v", event)
		}
		if event.ID == "" || event.CreatedAt.IsZero() {
			t.Fatalf("event not stamped: %+v", event)
		}
	}
}

func TestAuditStorePostgresParity(t *testing.T) {
	store := newPostgresStore(t)
	owner, err := store.CreateStudent(fmt.Sprintf("audit pg owner %d", time.Now().UnixNano()))
	if err != nil {
		t.Fatalf("create owner: %v", err)
	}
	other, err := store.CreateStudent(fmt.Sprintf("audit pg other %d", time.Now().UnixNano()))
	if err != nil {
		t.Fatalf("create other: %v", err)
	}
	recorder, err := audit.NewRecorder(store.AuditEvents())
	if err != nil {
		t.Fatalf("recorder: %v", err)
	}
	ctx := context.Background()
	if err := recorder.Record(ctx, audit.Event{
		StudentID:  owner.ID,
		Action:     "integration.disconnect",
		TargetType: "provider",
		TargetID:   "google",
		Outcome:    "ok",
	}); err != nil {
		t.Fatalf("record owner: %v", err)
	}
	if err := recorder.Record(ctx, audit.Event{
		StudentID: other.ID,
		Action:    "integration.disconnect",
		Outcome:   "ok",
	}); err != nil {
		t.Fatalf("record other: %v", err)
	}
	got, err := recorder.List(ctx, owner.ID, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != 1 || got[0].StudentID != owner.ID || got[0].Action != "integration.disconnect" {
		t.Fatalf("unexpected owner events: %+v", got)
	}
}
