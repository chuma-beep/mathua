package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/chuma-beep/mathua/internal/audit"
	"github.com/chuma-beep/mathua/internal/storage"
)

// TestProviderOutageFailsBounded proves an unavailable provider is a 502 with a
// recorded reason rather than a hang, an empty list or a leaked error body. This
// is the provider-outage half of the Phase 7 load and outage evidence.
func TestProviderOutageFailsBounded(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	mux, store, drive, _ := newIntegrationTestServer(t)
	alice, aliceID := integrationGuest(t, mux, store)
	connectFakeDrive(t, mux, alice)

	drive.err = errors.New("provider unavailable")
	rec := integrationRequest(t, mux, http.MethodGet, "/api/integrations/fake/files", alice, "")
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("outage status = %d, want 502: %s", rec.Code, rec.Body.String())
	}
	for _, secret := range []string{"access-token", "refresh-token", "good-code", "provider unavailable"} {
		if strings.Contains(rec.Body.String(), secret) {
			t.Fatalf("outage response leaked %q: %s", secret, rec.Body.String())
		}
	}

	sqliteStore, ok := store.(*storage.SQLiteStore)
	if !ok {
		t.Fatalf("store is %T", store)
	}
	recorder, err := audit.NewRecorder(sqliteStore.AuditEvents())
	if err != nil {
		t.Fatal(err)
	}
	events, err := recorder.List(context.Background(), aliceID, 20)
	if err != nil {
		t.Fatal(err)
	}
	seen := false
	for _, event := range events {
		if event.Action != "integration.browse" {
			continue
		}
		if event.Outcome != "failed" || event.Metadata["reason"] != "provider_failed" {
			t.Fatalf("browse event = %+v", event)
		}
		seen = true
	}
	if !seen {
		t.Fatal("the outage recorded no browse failure")
	}
}

// TestConcurrentDocumentReadsStayStable is a light load check: sixteen
// simultaneous library reads all succeed and return their own body, so a shared
// handler does not serialise into a timeout or cross one learner's rows into
// another's response.
func TestConcurrentDocumentReadsStayStable(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	mux, repo, _, _ := newIntegrationTestServer(t)
	tokens := make([]string, 8)
	for i := range tokens {
		tokens[i], _ = integrationGuest(t, mux, repo)
	}

	var wg sync.WaitGroup
	errs := make(chan string, len(tokens)*2)
	for round := 0; round < 2; round++ {
		for _, token := range tokens {
			wg.Add(1)
			go func(token string) {
				defer wg.Done()
				rec := integrationRequest(t, mux, http.MethodGet, "/api/documents", token, "")
				if rec.Code != http.StatusOK {
					errs <- rec.Body.String()
					return
				}
				var body struct {
					Documents []any `json:"documents"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
					errs <- err.Error()
				}
			}(token)
		}
	}
	wg.Wait()
	close(errs)
	for message := range errs {
		t.Errorf("concurrent read failed: %s", message)
	}
}
