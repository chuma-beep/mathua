package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/audit"
	"github.com/chuma-beep/mathua/internal/integrations"
	"github.com/chuma-beep/mathua/internal/storage"
)

// TestKillSwitchPausesProviderAccessWithoutRestart proves the runtime switch:
// provider actions are refused while the file exists, the catalog still answers
// so the page can explain why, a callback is redirected without consuming its
// state, and lifting the pause restores service in the same process.
func TestKillSwitchPausesProviderAccessWithoutRestart(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	path := filepath.Join(t.TempDir(), "pause")
	sw := integrations.NewKillSwitch(path)
	mux, repo, drive, _ := newIntegrationTestServer(t, WithIntegrationKillSwitch(sw))
	sqlite, ok := repo.(*storage.SQLiteStore)
	if !ok {
		t.Fatalf("store is %T, want *storage.SQLiteStore", repo)
	}
	alice, aliceID := integrationGuest(t, mux, sqlite)
	connectFake(t, mux, alice)
	drive.files = nil

	if err := os.WriteFile(path, []byte("paused"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Drop the cached stat answer so the test does not sleep through it.
	sw.Release()

	start := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/start", alice, `{}`)
	if start.Code != http.StatusServiceUnavailable {
		t.Fatalf("start while paused = %d %s", start.Code, start.Body.String())
	}
	if !strings.Contains(start.Body.String(), "paused") {
		t.Fatalf("start refusal = %s", start.Body.String())
	}
	browse := integrationRequest(t, mux, http.MethodGet, "/api/integrations/fake/files", alice, "")
	if browse.Code != http.StatusServiceUnavailable {
		t.Fatalf("browse while paused = %d %s", browse.Code, browse.Body.String())
	}
	if drive.token != "" {
		t.Fatal("the drive was called while provider access was paused")
	}

	list := integrationRequest(t, mux, http.MethodGet, "/api/integrations", alice, "")
	if list.Code != http.StatusOK {
		t.Fatalf("list while paused = %d %s", list.Code, list.Body.String())
	}
	var catalog struct {
		Paused bool `json:"paused"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &catalog); err != nil {
		t.Fatal(err)
	}
	if !catalog.Paused {
		t.Fatalf("the catalog did not report the pause: %s", list.Body.String())
	}

	// A paused callback is redirected and must not consume its state.
	connected := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/start", alice, `{}`)
	if connected.Code != http.StatusServiceUnavailable {
		t.Fatalf("start used to make a state while paused = %d", connected.Code)
	}

	// One engagement records one event, not one per refused request.
	recorder, err := audit.NewRecorder(sqlite.AuditEvents())
	if err != nil {
		t.Fatal(err)
	}
	events, err := recorder.List(context.Background(), aliceID, 50)
	if err != nil {
		t.Fatal(err)
	}
	pauses := 0
	for _, event := range events {
		if event.Action == "integration.pause" {
			pauses++
			if event.Outcome != "denied" || event.TargetID != "integration" {
				t.Fatalf("pause event = %+v", event)
			}
		}
	}
	if pauses != 1 {
		t.Fatalf("recorded %d pause events, want 1: %+v", pauses, events)
	}

	// Removing the file restores service without a restart.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	sw.Release()
	browse = integrationRequest(t, mux, http.MethodGet, "/api/integrations/fake/files", alice, "")
	if browse.Code != http.StatusOK {
		t.Fatalf("browse after release = %d %s", browse.Code, browse.Body.String())
	}
	if drive.token != "access-token" {
		t.Fatalf("drive token after release = %q", drive.token)
	}
}

// TestPausedCallbackKeepsItsState checks the callback half separately: a paused
// switch redirects with an error and leaves the one-time state usable.
func TestPausedCallbackKeepsItsState(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	path := filepath.Join(t.TempDir(), "pause")
	sw := integrations.NewKillSwitch(path)
	mux, repo, _, _ := newIntegrationTestServer(t, WithIntegrationKillSwitch(sw))
	alice, _ := integrationGuest(t, mux, repo)

	start := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/start", alice, `{"return_to":"/settings/integrations"}`)
	if start.Code != http.StatusOK {
		t.Fatalf("start: %d %s", start.Code, start.Body.String())
	}
	var started struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(start.Body.Bytes(), &started); err != nil {
		t.Fatal(err)
	}
	state := mustParseQuery(t, started.URL).Get("state")

	if err := os.WriteFile(path, []byte("paused"), 0o600); err != nil {
		t.Fatal(err)
	}
	sw.Release()
	paused := integrationRequest(t, mux, http.MethodGet,
		"/api/integrations/fake/callback?state="+url.QueryEscape(state)+"&code=good-code", "", "")
	if paused.Code != http.StatusFound {
		t.Fatalf("paused callback = %d %s", paused.Code, paused.Body.String())
	}
	if got := paused.Header().Get("Location"); got != "/settings/integrations?error=paused" {
		t.Fatalf("paused callback location = %q", got)
	}

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	sw.Release()
	retried := integrationRequest(t, mux, http.MethodGet,
		"/api/integrations/fake/callback?state="+url.QueryEscape(state)+"&code=good-code", "", "")
	if retried.Code != http.StatusFound {
		t.Fatalf("retried callback = %d %s", retried.Code, retried.Body.String())
	}
	if got := retried.Header().Get("Location"); got != "/settings/integrations?connected=fake" {
		t.Fatalf("retried callback location = %q", got)
	}
}
