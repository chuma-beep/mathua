package audit

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type memoryStore struct {
	events []Event
	err    error
}

func (m *memoryStore) Append(_ context.Context, event Event) error {
	if m.err != nil {
		return m.err
	}
	m.events = append(m.events, event)
	return nil
}

func (m *memoryStore) List(_ context.Context, studentID string, limit int) ([]Event, error) {
	var out []Event
	for _, event := range m.events {
		if event.StudentID == studentID {
			out = append(out, event)
			if len(out) == limit {
				break
			}
		}
	}
	return out, nil
}

func TestRecorderStoresNoSensitiveMetadata(t *testing.T) {
	store := &memoryStore{}
	rec, err := NewRecorder(store)
	if err != nil {
		t.Fatal(err)
	}
	rec.now = func() time.Time { return time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC) }
	rec.newID = func() (string, error) { return "evt_1", nil }
	err = rec.Record(context.Background(), Event{
		StudentID:  "s1",
		Action:     "integration.connect",
		TargetType: "provider",
		TargetID:   "google",
		Outcome:    "ok",
		Metadata:   map[string]string{"scope_count": "3"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(store.events) != 1 {
		t.Fatalf("stored %d events, want 1", len(store.events))
	}
	got := store.events[0]
	if got.ID != "evt_1" || got.CreatedAt.IsZero() {
		t.Fatalf("event not stamped: %+v", got)
	}
	if got.Metadata["scope_count"] != "3" {
		t.Fatalf("metadata lost: %+v", got.Metadata)
	}
}

func TestRecorderRejectsTokenBearingMetadata(t *testing.T) {
	rec, err := NewRecorder(&memoryStore{})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"access_token", "refresh_token", "oauth_code", "state", "authorization"} {
		err := rec.Record(context.Background(), Event{
			StudentID: "s1",
			Action:    "integration.connect",
			Outcome:   "ok",
			Metadata:  map[string]string{key: "value"},
		})
		if err == nil {
			t.Errorf("metadata key %q was accepted", key)
		}
	}
}

func TestRecorderValidationAndListClamp(t *testing.T) {
	store := &memoryStore{}
	rec, err := NewRecorder(store)
	if err != nil {
		t.Fatal(err)
	}
	cases := []Event{
		{Action: "x", Outcome: "ok"},
		{StudentID: "s1", Action: "", Outcome: "ok"},
		{StudentID: "s1", Action: "x", Outcome: "maybe"},
	}
	for _, event := range cases {
		if err := rec.Record(context.Background(), event); err == nil {
			t.Errorf("accepted invalid event %+v", event)
		}
	}
	for i := 0; i < 205; i++ {
		store.events = append(store.events, Event{StudentID: "s1"})
	}
	got, err := rec.List(context.Background(), "s1", 5000)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 200 {
		t.Fatalf("list returned %d events, want 200", len(got))
	}
	if _, err := rec.List(context.Background(), "", 10); err == nil {
		t.Fatal("empty student was accepted")
	}
}

func TestRecorderDoesNotStoreWhenRandomFails(t *testing.T) {
	store := &memoryStore{}
	rec, err := NewRecorder(store)
	if err != nil {
		t.Fatal(err)
	}
	rec.newID = func() (string, error) { return "", errors.New("no entropy") }
	err = rec.Record(context.Background(), Event{StudentID: "s1", Action: "x", Outcome: "ok"})
	if err == nil || !strings.Contains(err.Error(), "event id") {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(store.events) != 0 {
		t.Fatal("event was stored without an id")
	}
}
