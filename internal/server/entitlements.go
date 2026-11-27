package server

import (
	"log"
	"net/http"

	"github.com/chuma-beep/mathua/internal/entitlements"
	"github.com/chuma-beep/mathua/internal/storage"
)

// entitlementForStudent resolves one learner's plan from Mathua's own storage.
//
// Every failure path is Free. A repository that does not implement
// EntitlementStore, a missing row, a database error and an unrecognised plan
// all produce the same safe answer, because a billing or storage problem must
// not remove the learning loop.
func (s *Server) entitlementForStudent(studentID string) entitlements.Entitlement {
	resolver := s.entitlementResolver
	if resolver == nil {
		resolver = entitlements.NewResolver()
	}
	if studentID == "" {
		return resolver.Resolve(nil)
	}
	store, ok := s.repo.(storage.EntitlementStore)
	if !ok {
		return resolver.Resolve(nil)
	}
	record, err := store.GetEntitlement(studentID)
	if err != nil {
		log.Printf("warning: entitlement lookup for %s: %v", studentID, err)
		return resolver.Resolve(nil)
	}
	if record == nil {
		return resolver.Resolve(nil)
	}
	return resolver.Resolve(&entitlements.State{
		Plan:       entitlements.ParsePlan(record.Plan),
		Status:     entitlements.ParseStatus(record.Status),
		ValidUntil: record.ValidUntil,
	})
}

// entitlementForRequest resolves the caller. Anonymous requests are Free.
func (s *Server) entitlementForRequest(r *http.Request) entitlements.Entitlement {
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	return s.entitlementForStudent(studentID)
}

// requireCapability is the server-side enforcement seam for a future premium
// capability. A handler wrapped with it is refused before it runs, so a client
// cannot reach a premium path by hiding or editing a button.
//
// No existing learning route is wrapped. Every capability the current loop
// needs is Free by construction, and the resolver's tests pin that.
func (s *Server) requireCapability(cap entitlements.Capability, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.entitlementForRequest(r).Allows(cap) {
			writeError(w, "capability not available on this plan", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

// handleEntitlements returns the caller's own resolved plan and capabilities.
// It never returns another learner's state, and it has no write method: a plan
// is changed by an operator or a verified provider webhook, not by the client
// that benefits from it.
func (s *Server) handleEntitlements(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, s.entitlementForRequest(r))
}
