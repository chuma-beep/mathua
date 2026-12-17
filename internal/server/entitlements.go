package server

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/entitlements"
	"github.com/chuma-beep/mathua/internal/storage"
)

const entitlementCacheTTL = 30 * time.Second

func (s *Server) invalidateEntitlementCache(studentID string) {
	if s.cache == nil || studentID == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()
	s.cache.Delete(ctx, "entitlement:"+studentID)
}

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
	if s.cache != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		raw, hit := s.cache.Get(ctx, "entitlement:"+studentID)
		cancel()
		if hit {
			var cached entitlements.Entitlement
			if err := json.Unmarshal(raw, &cached); err == nil && cached.Plan != "" {
				return cached
			}
		}
	}
	resolved := s.resolveEntitlementUncached(resolver, studentID)
	if s.cache != nil {
		if raw, err := json.Marshal(resolved); err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			s.cache.Set(ctx, "entitlement:"+studentID, raw, entitlementCacheTTL)
			cancel()
		}
	}
	return resolved
}

func (s *Server) resolveEntitlementUncached(resolver *entitlements.Resolver, studentID string) entitlements.Entitlement {
	// Owner and admin accounts always receive every Plus capability without a
	// paid subscription, so staff are never gated or prompted to upgrade.
	switch s.registeredStaffPlusRole(studentID) {
	case storage.RoleOwner:
		return entitlements.OwnerGrant()
	case storage.RoleAdmin:
		return entitlements.AdminGrant()
	}
	// A contributor grant is computed from the registry, never stored in the
	// subscription row. A billing webhook therefore cannot cancel it, and a
	// revoked contributor falls back to whatever paid state remains.
	if contributors, ok := s.repo.(storage.ContributorStore); ok {
		record, err := contributors.GetApprovedContributorByStudent(studentID)
		if err != nil {
			log.Printf("warning: contributor lookup for %s: %v", studentID, err)
		} else if record != nil && s.registeredAccount(studentID) {
			return entitlements.ContributorGrant()
		}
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
	if !s.registeredAccount(studentID) {
		return resolver.Resolve(nil)
	}
	resolved := resolver.Resolve(&entitlements.State{
		Plan:       entitlements.ParsePlan(record.Plan),
		Status:     entitlements.ParseStatus(record.Status),
		ValidUntil: record.ValidUntil,
		GraceUntil: record.GraceUntil,
	})
	if resolved.Premium && strings.EqualFold(strings.TrimSpace(record.Source), adminPlusGrantSource) {
		resolved.AccessSource = adminPlusGrantSource
	}
	return resolved
}

func (s *Server) registeredStaffPlusRole(studentID string) storage.Role {
	role, err := s.repo.GetStudentRole(studentID)
	if err != nil || (role != storage.RoleOwner && role != storage.RoleAdmin) {
		return ""
	}
	if !s.registeredAccount(studentID) {
		return ""
	}
	return role
}

// registeredAccount reports whether the learner has a durable credential or a
// linked provider. A paid plan and a contributor grant both belong to an
// account, not to a disposable guest row whose id can be claimed. Every
// failure path is false, so an unreadable account is Free.
func (s *Server) registeredAccount(studentID string) bool {
	student, err := s.repo.GetStudent(studentID)
	if err != nil || student == nil {
		if err != nil {
			log.Printf("warning: entitlement identity lookup for %s: %v", studentID, err)
		}
		return false
	}
	if strings.TrimSpace(student.PasswordHash) != "" ||
		strings.TrimSpace(student.Email) != "" ||
		strings.TrimSpace(student.GoogleID) != "" {
		return true
	}
	identities, err := s.repo.ListIdentities(studentID)
	if err != nil {
		log.Printf("warning: entitlement identity list for %s: %v", studentID, err)
		return false
	}
	return len(identities) > 0
}

// registeredAccountFromFacts mirrors registeredAccount using the batch facts
// read for the admin user list, so the list does not issue a per-row lookup.
func registeredAccountFromFacts(facts storage.AdminUserListFact) bool {
	if facts.Student == nil {
		return false
	}
	if strings.TrimSpace(facts.Student.PasswordHash) != "" ||
		strings.TrimSpace(facts.Student.Email) != "" ||
		strings.TrimSpace(facts.Student.GoogleID) != "" {
		return true
	}
	return facts.HasIdentity
}

// entitlementFromAdminFacts applies the same precedence as
// resolveEntitlementUncached, using the batch facts instead of per-row reads.
func (s *Server) entitlementFromAdminFacts(role storage.Role, facts storage.AdminUserListFact) entitlements.Entitlement {
	resolver := s.entitlementResolver
	if resolver == nil {
		resolver = entitlements.NewResolver()
	}
	registered := registeredAccountFromFacts(facts)
	if registered {
		switch role {
		case storage.RoleOwner:
			return entitlements.OwnerGrant()
		case storage.RoleAdmin:
			return entitlements.AdminGrant()
		}
		if _, ok := s.repo.(storage.ContributorStore); ok && facts.Contributor {
			return entitlements.ContributorGrant()
		}
	}
	_, ok := s.repo.(storage.EntitlementStore)
	if !ok || !registered || facts.Entitlement == nil {
		return resolver.Resolve(nil)
	}
	record := facts.Entitlement
	resolved := resolver.Resolve(&entitlements.State{
		Plan:       entitlements.ParsePlan(record.Plan),
		Status:     entitlements.ParseStatus(record.Status),
		ValidUntil: record.ValidUntil,
		GraceUntil: record.GraceUntil,
	})
	if resolved.Premium && strings.EqualFold(strings.TrimSpace(record.Source), adminPlusGrantSource) {
		resolved.AccessSource = adminPlusGrantSource
	}
	return resolved
}

// adminUserPlusSummaryFromFacts mirrors adminUserPlusSummary using batch facts.
func (s *Server) adminUserPlusSummaryFromFacts(role storage.Role, facts storage.AdminUserListFact) adminUserPlusState {
	ent := s.entitlementFromAdminFacts(role, facts)
	out := adminUserPlusState{
		Active:       ent.Premium,
		AccessSource: ent.AccessSource,
		Status:       string(ent.Status),
		CanGrant:     !ent.Premium && registeredAccountFromFacts(facts),
		CanRevoke:    ent.Premium && ent.AccessSource == adminPlusGrantSource,
	}
	if out.AccessSource == "" {
		out.AccessSource = "free"
	}
	if _, ok := s.repo.(storage.EntitlementStore); ok && ent.Premium && facts.Entitlement != nil && !facts.Entitlement.ValidUntil.IsZero() {
		formatted := facts.Entitlement.ValidUntil.UTC().Format(time.RFC3339)
		if !isIndefinitePlusGrant(formatted) {
			out.ValidUntil = formatted
		}
	}
	return out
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
		studentID, _ := r.Context().Value(authStudentKey{}).(string)
		if !s.entitlementForRequest(r).Allows(cap) {
			if studentID != "" {
				s.recordProductEvent(studentID, productEventPlusCapabilityDenied,
					opaqueEventKey("plus-denied", string(cap)+":"+time.Now().UTC().Format("2006-01-02")), "", string(cap), 0)
			}
			writeError(w, "capability not available on this plan", http.StatusForbidden)
			return
		}
		if studentID != "" {
			s.recordProductEvent(studentID, productEventPlusCapabilityAccessed,
				opaqueEventKey("plus-access", string(cap)+":"+time.Now().UTC().Format("2006-01-02")), "", string(cap), 0)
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

// courseLibraryAllowed reports whether the caller may use the document
// library, extraction and assistant. They are part of the Course Mapper
// capability because they only serve course material: a library nobody can map
// is storage without a purpose.
func (s *Server) courseLibraryAllowed(r *http.Request) bool {
	return s.entitlementForRequest(r).Allows(entitlements.CapabilityCourseMapper)
}
