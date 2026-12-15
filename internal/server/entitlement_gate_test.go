package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/entitlements"
	"github.com/chuma-beep/mathua/internal/storage"
)

// TestCourseLibraryNeedsTheCourseMapperCapability proves the library, the
// assistant and an import are refused on a Free plan and reachable on a paid
// one. The refusal happens on the server, so hiding a button is not a bypass.
func TestCourseLibraryNeedsTheCourseMapperCapability(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	mux, store, _, srv := newIntegrationTestServer(t)
	alice, aliceID := freeGuest(t, mux)
	connectFakeDrive(t, mux, alice)

	freeCases := []struct {
		method string
		path   string
		body   string
	}{
		{method: http.MethodGet, path: "/api/documents"},
		{method: http.MethodGet, path: "/api/documents/anything"},
		{method: http.MethodPost, path: "/api/agent/ask", body: `{"question":"what is on page 1?"}`},
		{method: http.MethodPost, path: "/api/integrations/fake/import", body: `{"file_id":"file-1"}`},
	}
	for _, tc := range freeCases {
		rec := integrationRequest(t, mux, tc.method, tc.path, alice, tc.body)
		if rec.Code != http.StatusForbidden {
			t.Errorf("%s %s on Free = %d, want 403", tc.method, tc.path, rec.Code)
			continue
		}
		if !strings.Contains(rec.Body.String(), "capability not available") {
			t.Errorf("%s %s body = %s", tc.method, tc.path, rec.Body.String())
		}
	}

	// A paid plan belongs to a registered account, not a disposable guest row,
	// so the guest is adopted before the entitlement is stored.
	if _, err := store.AdoptGuestAsUser(aliceID, "Alice", "alice-"+time.Now().UTC().Format("150405.000000000"), "hash"); err != nil {
		t.Fatalf("adopt guest: %v", err)
	}
	seedPremium(t, store, aliceID)
	if got := srv.entitlementForStudent(aliceID); !got.Allows(entitlements.CapabilityCourseMapper) {
		t.Fatalf("seeded entitlement resolves to %+v", got)
	}
	list := integrationRequest(t, mux, http.MethodGet, "/api/documents", alice, "")
	if list.Code != http.StatusOK {
		t.Fatalf("entitled library = %d %s", list.Code, list.Body.String())
	}
}

// grantPlus turns a guest into a registered account and gives it an active paid
// plan. A paid plan belongs to an account, so the adoption is part of the grant.
func grantPlus(t *testing.T, store storage.Repository, studentID string) {
	t.Helper()
	_, _ = store.AdoptGuestAsUser(studentID, "Plus Learner", "plus-"+studentID, "hash")
	seedPremium(t, store, studentID)
}

// freeGuest creates a guest token without granting a plan, which is the state a
// learner is in before they pay.
func freeGuest(t *testing.T, mux *http.ServeMux) (string, string) {
	t.Helper()
	rec := postGuest(t, mux, `{}`, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("guest: %d %s", rec.Code, rec.Body.String())
	}
	var res struct {
		Token     string `json:"token"`
		StudentID string `json:"student_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	return res.Token, res.StudentID
}

// TestBringYourOwnAINeedsTheIntegrationsCapability proves connecting a learner's
// own AI provider is Plus. The provider catalogue stays public so a Free learner
// can see what Plus would connect, and the refusal happens on the server, so a
// hidden settings section is not the only protection.
func TestBringYourOwnAINeedsTheIntegrationsCapability(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	mux, store, _, srv := newIntegrationTestServer(t)
	alice, aliceID := freeGuest(t, mux)

	for _, path := range []string{"/api/ai/connections", "/api/ai/routing", "/api/ai/usage"} {
		rec := integrationRequest(t, mux, http.MethodGet, path, alice, "")
		if rec.Code != http.StatusForbidden {
			t.Errorf("GET %s on Free = %d, want 403", path, rec.Code)
			continue
		}
		if !strings.Contains(rec.Body.String(), "capability not available") {
			t.Errorf("GET %s body = %s", path, rec.Body.String())
		}
	}

	catalogue := integrationRequest(t, mux, http.MethodGet, "/api/ai/providers", "", "")
	if catalogue.Code != http.StatusOK {
		t.Fatalf("provider catalogue = %d %s", catalogue.Code, catalogue.Body.String())
	}

	grantPlus(t, store, aliceID)
	if got := srv.entitlementForStudent(aliceID); !got.Allows(entitlements.CapabilityIntegrations) {
		t.Fatalf("seeded entitlement resolves to %+v", got)
	}
	list := integrationRequest(t, mux, http.MethodGet, "/api/ai/connections", alice, "")
	if list.Code != http.StatusOK {
		t.Fatalf("entitled connections = %d %s", list.Code, list.Body.String())
	}
}
