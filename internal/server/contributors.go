package server

import (
	"errors"
	"net/http"
	"strings"

	"github.com/chuma-beep/mathua/internal/admin"
	"github.com/chuma-beep/mathua/internal/storage"
)

// contributorJSON is the administrative view. It is only reachable under
// contributors.read; no learner-facing endpoint returns a contributor record.
func contributorJSON(c storage.ContributorRecord) map[string]any {
	return map[string]any{
		"id":                c.ID,
		"github_id":         c.GithubID,
		"github_username":   c.GithubUsername,
		"email":             c.Email,
		"student_id":        c.StudentID,
		"status":            c.Status,
		"approved_at":       formatBillingTime(c.ApprovedAt),
		"approved_by":       c.ApprovedBy,
		"approval_source":   c.ApprovalSource,
		"approval_reason":   c.ApprovalReason,
		"revoked_at":        formatBillingTime(c.RevokedAt),
		"revoked_by":        c.RevokedBy,
		"revocation_reason": c.RevocationReason,
		"created_at":        formatBillingTime(c.CreatedAt),
		"updated_at":        formatBillingTime(c.UpdatedAt),
	}
}

func contributorStore(s *Server) (storage.ContributorStore, bool) {
	store, ok := s.repo.(storage.ContributorStore)
	return store, ok
}

// GET /api/admin/contributors?q=&status=&limit=&offset=
// POST /api/admin/contributors {github_id, github_username, student_id, reason}
func (s *Server) handleAdminContributors(w http.ResponseWriter, r *http.Request) {
	store, ok := contributorStore(s)
	if !ok {
		writeError(w, "contributor registry unavailable", http.StatusServiceUnavailable)
		return
	}
	switch r.Method {
	case http.MethodGet:
		q := r.URL.Query()
		records, total, err := store.ListContributors(
			q.Get("q"), q.Get("status"),
			adminLimit(q.Get("limit"), 50, 200), adminOffset(q.Get("offset")),
		)
		if err != nil {
			writeError(w, "could not list contributors", http.StatusInternalServerError)
			return
		}
		out := make([]map[string]any, 0, len(records))
		for _, rec := range records {
			out = append(out, contributorJSON(rec))
		}
		writeJSON(w, map[string]any{"contributors": out, "total": total})
	case http.MethodPost:
		if !hasPermission(r, admin.ContributorsManage) {
			writeError(w, "insufficient permission", http.StatusForbidden)
			return
		}
		var req struct {
			GithubID       string `json:"github_id"`
			GithubUsername string `json:"github_username"`
			Email          string `json:"email"`
			StudentID      string `json:"student_id"`
			Reason         string `json:"reason"`
		}
		if err := decodeJSON(w, r, &req); err != nil {
			writeError(w, "invalid request", http.StatusBadRequest)
			return
		}
		githubID := strings.TrimSpace(req.GithubID)
		if githubID != "" && !numericID(githubID) {
			writeError(w, "github_id must be the numeric account id", http.StatusBadRequest)
			return
		}
		email := strings.ToLower(strings.TrimSpace(req.Email))
		if email != "" && !validContributorEmail(email) {
			writeError(w, "email must be a valid email address", http.StatusBadRequest)
			return
		}
		studentID := strings.TrimSpace(req.StudentID)
		if githubID == "" && email == "" && studentID == "" {
			writeError(w, "github_id, email or student_id is required", http.StatusBadRequest)
			return
		}
		actorID := actorFrom(r).ID
		if studentID != "" && studentID == actorID {
			writeError(w, "you cannot approve your own contributor record", http.StatusForbidden)
			return
		}
		if studentID != "" {
			student, err := s.repo.GetStudent(studentID)
			if err != nil {
				writeError(w, "could not read that Mathua account", http.StatusInternalServerError)
				return
			}
			if student == nil {
				writeError(w, "that Mathua account does not exist", http.StatusBadRequest)
				return
			}
		}
		// A contributor could otherwise approve a record for a GitHub account
		// or email they already control. The stored account and identity list
		// are the server-side links between this actor and those identifiers.
		if email != "" {
			if actorStudent, err := s.repo.GetStudent(actorID); err == nil && actorStudent != nil {
				if strings.EqualFold(strings.TrimSpace(actorStudent.Email), email) {
					writeError(w, "you cannot approve your own contributor record", http.StatusForbidden)
					return
				}
			}
		}
		identities, _ := s.repo.ListIdentities(actorID)
		for _, id := range identities {
			if githubID != "" && id.Provider == "github" && id.ProviderID == githubID {
				writeError(w, "you cannot approve your own contributor record", http.StatusForbidden)
				return
			}
			if email != "" && strings.EqualFold(strings.TrimSpace(id.Email), email) {
				writeError(w, "you cannot approve your own contributor record", http.StatusForbidden)
				return
			}
		}
		// If an existing registered learner already verified this email, bind
		// the grant right away so they do not need to log out and back in.
		if studentID == "" && email != "" {
			if existing, err := s.repo.FindByEmail(email); err == nil && existing != nil && existing.EmailVerified && existing.ID != actorID {
				studentID = existing.ID
			}
		}
		record, err := store.ApproveContributor(storage.ContributorRecord{
			GithubID:       githubID,
			GithubUsername: strings.TrimSpace(req.GithubUsername),
			Email:          email,
			StudentID:      studentID,
		}, actorID, strings.TrimSpace(req.Reason))
		if errors.Is(err, storage.ErrContributorLinked) {
			writeError(w, "that GitHub id, email or Mathua account is linked to another contributor record", http.StatusConflict)
			return
		}
		if err != nil {
			writeError(w, "could not approve contributor", http.StatusInternalServerError)
			return
		}
		s.invalidateEntitlementCache(record.StudentID)
		writeJSON(w, map[string]any{"contributor": contributorJSON(record)})
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// GET /api/admin/contributors/{id}
// POST /api/admin/contributors/{id}/revoke {reason}
// POST /api/admin/contributors/{id}/restore {reason}
// GET /api/admin/contributors/{id}/audit
func (s *Server) handleAdminContributor(w http.ResponseWriter, r *http.Request) {
	store, ok := contributorStore(s)
	if !ok {
		writeError(w, "contributor registry unavailable", http.StatusServiceUnavailable)
		return
	}
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/admin/contributors/"), "/")
	parts := strings.Split(rest, "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, "contributor id is required", http.StatusBadRequest)
		return
	}
	id := parts[0]
	action := ""
	if len(parts) > 1 {
		action = parts[1]
	}
	switch {
	case action == "" && r.Method == http.MethodGet:
		record, err := store.GetContributor(id)
		if err != nil {
			writeError(w, "could not read contributor", http.StatusInternalServerError)
			return
		}
		if record == nil {
			writeError(w, "contributor not found", http.StatusNotFound)
			return
		}
		writeJSON(w, map[string]any{"contributor": contributorJSON(*record)})
	case action == "audit" && r.Method == http.MethodGet:
		audit, err := store.ListContributorAudit(id, adminLimit(r.URL.Query().Get("limit"), 100, 200))
		if err != nil {
			writeError(w, "could not read contributor audit", http.StatusInternalServerError)
			return
		}
		out := make([]map[string]any, 0, len(audit))
		for _, a := range audit {
			out = append(out, map[string]any{
				"id": a.ID, "contributor_id": a.ContributorID, "action": a.Action,
				"actor": a.Actor, "reason": a.Reason, "detail": a.Detail,
				"created_at": formatBillingTime(a.CreatedAt),
			})
		}
		writeJSON(w, map[string]any{"audit": out})
	case (action == "revoke" || action == "restore") && r.Method == http.MethodPost:
		if !hasPermission(r, admin.ContributorsManage) {
			writeError(w, "insufficient permission", http.StatusForbidden)
			return
		}
		record, err := store.GetContributor(id)
		if err != nil {
			writeError(w, "could not read contributor", http.StatusInternalServerError)
			return
		}
		if record == nil {
			writeError(w, "contributor not found", http.StatusNotFound)
			return
		}
		if record.StudentID != "" && record.StudentID == actorFrom(r).ID {
			writeError(w, "you cannot change your own contributor record", http.StatusForbidden)
			return
		}
		var req struct {
			Reason string `json:"reason"`
		}
		_ = decodeJSON(w, r, &req)
		if strings.TrimSpace(req.Reason) == "" {
			writeError(w, "a reason is required", http.StatusBadRequest)
			return
		}
		var updated storage.ContributorRecord
		if action == "revoke" {
			updated, err = store.RevokeContributor(id, actorFrom(r).ID, strings.TrimSpace(req.Reason))
		} else {
			updated, err = store.RestoreContributor(id, actorFrom(r).ID, strings.TrimSpace(req.Reason))
		}
		if err != nil {
			writeError(w, "could not update contributor", http.StatusInternalServerError)
			return
		}
		s.invalidateEntitlementCache(updated.StudentID)
		writeJSON(w, map[string]any{"contributor": contributorJSON(updated)})
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func numericID(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func validContributorEmail(s string) bool {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" || strings.ContainsAny(s, " \t\r\n") {
		return false
	}
	at := strings.IndexByte(s, '@')
	if at <= 0 || at != strings.LastIndexByte(s, '@') {
		return false
	}
	domain := s[at+1:]
	dot := strings.IndexByte(domain, '.')
	return dot > 0 && dot < len(domain)-1 && !strings.HasPrefix(domain, ".") && !strings.HasSuffix(domain, ".")
}
