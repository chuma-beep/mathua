package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/admin"
	"github.com/chuma-beep/mathua/internal/storage"
)

const adminPlusGrantSource = "admin_grant"

// indefinitePlusGrantUntil is the sentinel expiry stored for a direct admin Plus
// grant with no fixed end date. entitlements.Resolver stays fail-closed on zero
// ValidUntil, while billing and admin surfaces hide dates >= 2090 as no-expiry.
var indefinitePlusGrantUntil = time.Date(2099, 12, 31, 23, 59, 59, 0, time.UTC)

func isIndefinitePlusGrant(rfc3339 string) bool {
	t, err := time.Parse(time.RFC3339, rfc3339)
	if err != nil {
		return false
	}
	return t.UTC().Year() >= 2090
}

// Role-based administration. Every route under /api/admin is gated by requirePermission,
// which reads the caller's role from the database on each request and checks it against the
// permission the route names. The shared-password content triage V1 had is gone: Admin V2 folds
// moderation into the same role model, so there is exactly one administrative mechanism.

// requireAdmin is the floor of the administrative security boundary: it lets through any staff
// member (moderator or above) and injects the caller's identity and role into the request
// context. It is `requirePermission(admin.Access, …)` under the old name, kept because most
// routes mean exactly "any staff member" and should not have to name a permission to say so.
//
// The role is read from the database on **every** request rather than trusted from the token.
// A role baked into a token keeps granting access until the token expires, so demoting someone
// would leave them able to act for the life of their session, the failure this boundary exists
// to prevent. The cost is one indexed lookup, which is cheaper than the mistake.
func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return s.requirePermission(admin.Access, next)
}

// requirePermission is the real boundary. The sequence is authenticate → identify → load role →
// check the permission → allow, and every staff route names the permission it needs.
//
// Status codes are distinguishable on purpose: 401 means "we do not know who you are", 403 means
// "we know, and the answer is no". Collapsing them tells a prober that a token of any kind is
// getting closer.
func (s *Server) requirePermission(perm admin.Permission, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// With auth disabled there is no identity to authorize, so the surface is closed rather
		// than open. `-no-auth` is a development convenience; it must not become an
		// unauthenticated admin.
		if s.auth == nil {
			writeError(w, "authentication is disabled", 401)
			return
		}
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if token == "" {
			writeError(w, "missing authorization", 401)
			return
		}
		studentID, err := s.auth.ValidateToken(token)
		if err != nil || studentID == "" {
			writeError(w, "invalid token", 401)
			return
		}
		role, err := s.repo.GetStudentRole(studentID)
		if err != nil {
			writeError(w, "could not read role", 500)
			return
		}
		if !admin.Permitted(role, perm) {
			// A learner who is authenticated but not staff gets 403, the same as a staff member
			// who lacks one permission. The two are not distinguished because the reason is the
			// same to the caller: this account may not do this.
			writeError(w, "insufficient permission", 403)
			return
		}
		ctx := context.WithValue(r.Context(), authStudentKey{}, studentID)
		ctx = context.WithValue(ctx, authRoleKey{}, role)
		next(w, r.WithContext(ctx))
	}
}

// actor is the authenticated caller as a handler sees them: the account id the middleware
// resolved and the role it read for this request.
type actor struct {
	ID   string
	Role storage.Role
}

// actorFrom returns the authenticated caller the middleware injected. Both fields are present on
// every request that reached a handler through requirePermission. It returns one value rather
// than (id, role) because a two-value return ending in a named type reads like (value, error) at
// the call site, and the `_` that follows hides which of the two was dropped.
func actorFrom(r *http.Request) actor {
	id, _ := r.Context().Value(authStudentKey{}).(string)
	role, _ := r.Context().Value(authRoleKey{}).(storage.Role)
	return actor{ID: id, Role: role}
}

// adminLimit clamps a paging parameter. A client asking for 100000 rows gets the cap, not an
// unbounded read: these endpoints are read by a human on a page.
func adminLimit(q string, def, max int) int {
	n, err := strconv.Atoi(strings.TrimSpace(q))
	if err != nil || n <= 0 {
		return def
	}
	if n > max {
		return max
	}
	return n
}

func adminOffset(q string) int {
	n, err := strconv.Atoi(strings.TrimSpace(q))
	if err != nil || n < 0 {
		return 0
	}
	return n
}

// GET /api/admin/overview, counts, and nothing else.
//
// Every figure here is read live from the system on request. Nothing is precomputed into a
// dashboard table, because a number that has to be refreshed is a number that will be stale in
// the screenshot someone later uses to argue about something. Concepts and domains come from
// the loaded corpus rather than the database: the corpus is the definition of what Mathua
// teaches, so a count taken from a query would report what has been visited.
func (s *Server) handleAdminOverview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", 405)
		return
	}
	users, err := s.repo.CountAdminUsers()
	if err != nil {
		writeError(w, "failed to count users", 500)
		return
	}
	staff, err := s.repo.CountStaff()
	if err != nil {
		writeError(w, "failed to count staff", 500)
		return
	}
	owners, err := s.repo.CountOwners()
	if err != nil {
		writeError(w, "failed to count owners", 500)
		return
	}
	questions, err := s.repo.CountStoredQuestions()
	if err != nil {
		writeError(w, "failed to count questions", 500)
		return
	}
	reportCounts, err := s.repo.CountReportsByStatus()
	if err != nil {
		writeError(w, "failed to count reports", 500)
		return
	}
	// Outstanding moderation work, split so the dashboard can answer "what needs me now".
	recent, err := s.repo.ListAdminAudit(5, 0)
	if err != nil {
		writeError(w, "failed to read audit log", 500)
		return
	}
	conceptCount, domainCount := s.eng.CorpusSize()
	// Active learners are read from this deployment's own tables. A
	// third-party traffic counter cannot tell a learner from a crawler or a
	// static asset request, and it knows nothing about accounts.
	now := time.Now().UTC()
	activeNow, activeNowGuests, activeToday, activeTodayGuests, err := s.repo.ActiveLearnerCounts(
		now.Add(-15*time.Minute),
		time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC),
	)
	if err != nil {
		writeError(w, "failed to count active learners", 500)
		return
	}
	// Signed-in learners seen on any request, not only on an answer. The
	// answer-based count above is the longer window; this one says who is
	// browsing right now.
	onlineNow := s.presence.Count(now)
	writeJSON(w, map[string]interface{}{
		"users":                 users,
		"active_now":            activeNow,
		"active_now_guests":     activeNowGuests,
		"active_today":          activeToday,
		"active_today_guests":   activeTodayGuests,
		"online_now":            onlineNow,
		"online_window_seconds": int(onlineWindow.Seconds()),
		"staff":                 staff,
		"owners":                owners,
		"concepts":              conceptCount,
		"domains":               domainCount,
		"questions":             questions,
		"reports": map[string]int{
			"open":      reportCounts["open"],
			"reviewing": reportCounts["reviewing"],
			"resolved":  reportCounts["resolved"],
			"dismissed": reportCounts["dismissed"],
			// outstanding is what the operator must still act on.
			"outstanding": reportCounts["open"] + reportCounts["reviewing"],
		},
		"recent_activity": recent,
	})
}

// adminUserPlusState is the operator-facing summary of an account's Mathua Plus
// access. It is computed from the live entitlement resolver rather than copied
// into storage.AdminUser so role-change audit snapshots stay focused on roles.
type adminUserPlusState struct {
	Active       bool   `json:"active"`
	AccessSource string `json:"access_source"`
	Status       string `json:"status,omitempty"`
	ValidUntil   string `json:"valid_until,omitempty"`
	CanGrant     bool   `json:"can_grant"`
	CanRevoke    bool   `json:"can_revoke"`
}

// adminUserListRow is one account in the search list, with the same avatar
// projection the account page uses. The picture is not part of storage.AdminUser
// because that projection is also written into audit snapshots, and a role
// change has no reason to record a picture.
type adminUserListRow struct {
	storage.AdminUser
	Avatar     adminAccountAvatar `json:"avatar"`
	Plus       adminUserPlusState `json:"plus"`
	ShowBadges bool               `json:"show_badges"`
	LeagueTier string             `json:"league_tier,omitempty"`
	XPTotal    int                `json:"xp_total,omitempty"`
	Country    string             `json:"country,omitempty"`
	Device     string             `json:"device,omitempty"`
	LastSeenAt string             `json:"last_seen_at,omitempty"`
}

// showBadgesEnabled mirrors the client's `show_badges !== false` rule. A missing key, a
// malformed blob or a non-boolean value counts as shown.
func showBadgesEnabled(settings string) bool {
	if strings.TrimSpace(settings) == "" {
		return true
	}
	var parsed struct {
		ShowBadges *bool `json:"show_badges"`
	}
	if err := json.Unmarshal([]byte(settings), &parsed); err != nil {
		return true
	}
	return parsed.ShowBadges == nil || *parsed.ShowBadges
}

// adminUserContributorState is the account-detail summary of the contributor
// grant. Contributor access is stored as a contributor record rather than an
// entitlement row, so it is read from the contributor store.
type adminUserContributorState struct {
	Active         bool   `json:"active"`
	ContributorID  string `json:"contributor_id,omitempty"`
	GithubID       string `json:"github_id,omitempty"`
	GithubUsername string `json:"github_username,omitempty"`
	Email          string `json:"email,omitempty"`
	ApprovalReason string `json:"approval_reason,omitempty"`
	CanGrant       bool   `json:"can_grant"`
	CanRevoke      bool   `json:"can_revoke"`
}

func (s *Server) adminUserContributorSummary(studentID, actorID string) adminUserContributorState {
	out := adminUserContributorState{}
	store, ok := s.repo.(storage.ContributorStore)
	if !ok {
		return out
	}
	rec, err := store.GetApprovedContributorByStudent(studentID)
	if err != nil {
		log.Printf("admin: contributor summary for %s: %v", studentID, err)
		return out
	}
	if rec == nil {
		out.CanGrant = studentID != actorID
		return out
	}
	out.Active = true
	out.ContributorID = rec.ID
	out.GithubID = rec.GithubID
	out.GithubUsername = rec.GithubUsername
	out.Email = rec.Email
	out.ApprovalReason = rec.ApprovalReason
	out.CanRevoke = studentID != actorID
	return out
}

func (s *Server) adminUserPlusSummary(studentID string) adminUserPlusState {
	ent := s.entitlementForStudent(studentID)
	out := adminUserPlusState{
		Active:       ent.Premium,
		AccessSource: ent.AccessSource,
		Status:       string(ent.Status),
		CanGrant:     !ent.Premium && s.registeredAccount(studentID),
		CanRevoke:    ent.Premium && ent.AccessSource == adminPlusGrantSource,
	}
	if out.AccessSource == "" {
		out.AccessSource = "free"
	}
	if store, ok := s.repo.(storage.EntitlementStore); ok && ent.Premium {
		if rec, err := store.GetEntitlement(studentID); err == nil && rec != nil && !rec.ValidUntil.IsZero() {
			formatted := rec.ValidUntil.UTC().Format(time.RFC3339)
			if !isIndefinitePlusGrant(formatted) {
				out.ValidUntil = formatted
			}
		}
	}
	return out
}

// GET /api/admin/users?q=&limit=&offset=, search and list accounts.
func (s *Server) handleAdminUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", 405)
		return
	}
	q := r.URL.Query()
	badges := storage.BadgeFilter(strings.ToLower(strings.TrimSpace(q.Get("badges"))))
	switch badges {
	case storage.BadgeFilterAll, storage.BadgeFilterShown, storage.BadgeFilterHidden:
	default:
		writeError(w, "invalid badges filter", 400)
		return
	}
	users, err := s.repo.SearchAdminUsers(q.Get("q"), badges, adminLimit(q.Get("limit"), 50, 200), adminOffset(q.Get("offset")))
	if err != nil {
		writeError(w, "failed to search users", 500)
		return
	}
	// The list reads its remaining per-account facts (student profile, approved
	// contributor, entitlement and identity) in four batched queries instead of
	// resolving each account's plan and avatar one row at a time. The search
	// projection has no avatar or settings fields, and widening the audit
	// snapshot to carry them would put a picture in every role-change record.
	// Stores that do not implement the batch interface keep the per-row path.
	//
	// Country, device and last-seen come from one batch read instead: they are
	// three short strings per row, and a column each on the audit projection
	// would record a learner's location in every role-change snapshot.
	ids := make([]string, len(users))
	for i, u := range users {
		ids[i] = u.ID
	}
	activity, err := s.repo.StudentActivities(ids)
	if err != nil {
		log.Printf("admin user list activity: %v", err)
		activity = nil
	}
	var leagueTiers map[string]string
	if lookup, ok := s.repo.(storage.LeagueTierLookup); ok {
		if tiers, err := lookup.LatestLeagueTiers(ids); err == nil {
			leagueTiers = tiers
		}
	}
	var facts map[string]storage.AdminUserListFact
	if batch, ok := s.repo.(storage.AdminUserListFactsStore); ok {
		got, err := batch.AdminUserListFacts(ids)
		if err != nil {
			log.Printf("admin user list facts: %v", err)
		} else {
			facts = got
		}
	}
	rows := make([]adminUserListRow, 0, len(users))
	for _, u := range users {
		row := adminUserListRow{
			AdminUser:  u,
			ShowBadges: true,
			LeagueTier: leagueTiers[u.ID],
		}
		if f, ok := facts[u.ID]; ok {
			row.Plus = s.adminUserPlusSummaryFromFacts(u.Role, f)
			if f.Student != nil {
				row.XPTotal = f.Student.XPTotal
				row.ShowBadges = showBadgesEnabled(f.Student.Settings)
				row.Avatar.AvatarURL, row.Avatar.AvatarDicebear, row.Avatar.AvatarPreset =
					adminAvatar(f.Student.ID, f.Student.AvatarURL, f.Student.Settings)
			}
		} else {
			row.Plus = s.adminUserPlusSummary(u.ID)
			student, err := s.repo.GetStudent(u.ID)
			if err != nil {
				log.Printf("admin user list avatar %s: %v", u.ID, err)
			} else if student != nil {
				row.XPTotal = student.XPTotal
				row.ShowBadges = showBadgesEnabled(student.Settings)
				row.Avatar.AvatarURL, row.Avatar.AvatarDicebear, row.Avatar.AvatarPreset =
					adminAvatar(student.ID, student.AvatarURL, student.Settings)
			}
		}
		if a, ok := activity[u.ID]; ok {
			row.Country = a.Country
			row.Device = a.Device
			row.LastSeenAt = a.LastSeenAt
		}
		rows = append(rows, row)
	}
	writeJSON(w, map[string]interface{}{"users": rows})
}

// PATCH /api/admin/users/{id} {"role":"admin"|"student"}, plus subroute
// POST/DELETE /api/admin/users/{id}/plus for direct administrator Plus grants.
//
// The role body contributes exactly one field. `role` is read and validated; every other key in the
// payload is ignored rather than applied, so a request carrying `{"role":"admin","xp_total":0,
// "password_hash":"..."}` changes the role and nothing else. That is asserted by a test rather
// than left to review, because mass assignment is the failure this endpoint is most able to
// have: it already holds the ability to write to an arbitrary row.
func (s *Server) handleAdminUser(w http.ResponseWriter, r *http.Request) {
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/admin/users/"), "/")
	if rest == "" {
		writeError(w, "invalid user id", 400)
		return
	}
	if id, ok := strings.CutSuffix(rest, "/plus"); ok {
		id = strings.Trim(id, "/")
		if id == "" || strings.Contains(id, "/") {
			writeError(w, "invalid user id", 400)
			return
		}
		s.handleAdminUserPlus(w, r, id)
		return
	}
	if strings.Contains(rest, "/") {
		writeError(w, "not found", 404)
		return
	}
	id := rest
	if r.Method == http.MethodGet {
		s.adminUserDetail(w, r, id)
		return
	}
	if r.Method != http.MethodPatch && r.Method != http.MethodPut {
		writeError(w, "method not allowed", 405)
		return
	}
	// The route's floor permission is UsersRead (so a moderator-area caller can be told apart
	// from a stranger), but changing a role is stricter. Re-checked here because the same path
	// serves the read.
	if !hasPermission(r, admin.AdminsManage) {
		writeError(w, "insufficient permission", 403)
		return
	}
	var req struct {
		Role string `json:"role"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, "invalid request", 400)
		return
	}
	role, ok := storage.ParseRole(req.Role)
	if !ok {
		writeError(w, "role must be student, moderator, admin or owner", 400)
		return
	}

	a := actorFrom(r)
	// Read the target first: the authorization decision is a comparison between the actor, the
	// target's *current* role and the requested one, so it needs all three before it can allow
	// anything. A missing target is 404 here rather than a student-shaped default.
	target, err := s.repo.GetAdminUser(id)
	if err != nil {
		writeError(w, "failed to read user", 500)
		return
	}
	if target == nil {
		writeError(w, "user not found", 404)
		return
	}
	// Self-promotion is the specific self-change worth naming. Everything else about acting on
	// yourself is either harmless or already blocked by the rank rule (you cannot outrank
	// yourself), but "I made myself an owner" is the escalation to refuse in so many words.
	if id == a.ID && admin.CouldEscalate(target.Role, role) {
		writeError(w, "you cannot change your own role", 403)
		return
	}
	if !admin.CanAssign(a.Role, target.Role, role) {
		writeError(w, "you cannot assign that role", 403)
		return
	}

	// One call. The repository applies the mutation and writes the audit event in a single
	// transaction, so there is no window in which the role has changed and the record has not
	// and no code path in which this handler could forget to record.
	res, err := s.repo.SetRoleAudited(a.ID, id, role)
	switch {
	case errors.Is(err, storage.ErrLastOwner):
		// 409 rather than 400: the request was well-formed and permitted in general, and it
		// conflicted with current state. A client can retry it after creating another owner.
		writeError(w, "cannot remove the last owner", 409)
		return
	case errors.Is(err, storage.ErrRoleUnchanged):
		writeJSON(w, map[string]interface{}{"user": res.After, "changed": false})
		return
	case errors.Is(err, sql.ErrNoRows):
		writeError(w, "user not found", 404)
		return
	case err != nil:
		log.Printf("admin: role change for %s failed: %v", id, err)
		writeError(w, "failed to change role", 500)
		return
	}

	s.invalidateEntitlementCache(id)
	writeJSON(w, map[string]interface{}{"user": res.After, "changed": true})
}

func decodeOptionalJSON(w http.ResponseWriter, r *http.Request, dst interface{}) error {
	if r.Body == nil {
		return nil
	}
	err := decodeJSON(w, r, dst)
	if errors.Is(err, io.EOF) {
		return nil
	}
	return err
}

// POST /api/admin/users/{id}/plus grants direct complimentary Mathua Plus access.
// DELETE /api/admin/users/{id}/plus revokes an active admin_grant without touching
// paid subscriptions, contributor records or staff roles.
func (s *Server) handleAdminUserPlus(w http.ResponseWriter, r *http.Request, id string) {
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		writeError(w, "method not allowed", 405)
		return
	}
	if !hasPermission(r, admin.ContributorsManage) {
		writeError(w, "insufficient permission", 403)
		return
	}
	store, ok := s.repo.(storage.EntitlementStore)
	if !ok {
		writeError(w, "entitlement store unavailable", 503)
		return
	}
	target, err := s.repo.GetAdminUser(id)
	if err != nil {
		writeError(w, "failed to read user", 500)
		return
	}
	if target == nil {
		writeError(w, "user not found", 404)
		return
	}

	a := actorFrom(r)
	beforeSummary := s.adminUserPlusSummary(id)
	beforeJSON, _ := json.Marshal(beforeSummary)

	if r.Method == http.MethodPost {
		var req struct {
			DurationDays int    `json:"duration_days"`
			Reason       string `json:"reason"`
		}
		if err := decodeOptionalJSON(w, r, &req); err != nil {
			writeError(w, "invalid request", 400)
			return
		}
		if req.DurationDays < 0 || req.DurationDays > 3650 {
			writeError(w, "duration_days must be between 0 and 3650", 400)
			return
		}
		reason := strings.TrimSpace(req.Reason)
		if len(reason) > 240 {
			reason = reason[:240]
		}
		if !s.registeredAccount(id) {
			writeError(w, "cannot grant Plus to an unclaimed guest account", 400)
			return
		}
		if beforeSummary.Active && beforeSummary.AccessSource != adminPlusGrantSource {
			writeError(w, "account already has Plus access via "+beforeSummary.AccessSource, 409)
			return
		}

		validUntil := indefinitePlusGrantUntil
		if req.DurationDays > 0 {
			validUntil = time.Now().UTC().Add(time.Duration(req.DurationDays) * 24 * time.Hour)
		}
		if _, err := store.SetEntitlement(storage.EntitlementRecord{
			StudentID:  id,
			Plan:       "premium",
			Status:     "active",
			Source:     adminPlusGrantSource,
			ValidUntil: validUntil,
			UpdatedAt:  time.Now().UTC(),
		}); err != nil {
			log.Printf("admin: plus grant for %s failed: %v", id, err)
			writeError(w, "failed to grant Plus access", 500)
			return
		}
		s.invalidateEntitlementCache(id)

		afterSummary := s.adminUserPlusSummary(id)
		afterJSON, _ := json.Marshal(map[string]interface{}{
			"plus":          afterSummary,
			"duration_days": req.DurationDays,
			"reason":        reason,
		})
		if _, err := s.repo.RecordAdminAudit(storage.AdminAuditRecord{
			ActorID:    a.ID,
			Action:     "user.plus_grant",
			EntityType: "user",
			EntityID:   id,
			BeforeJSON: string(beforeJSON),
			AfterJSON:  string(afterJSON),
		}); err != nil {
			log.Printf("admin: audit plus grant for %s: %v", id, err)
		}

		writeJSON(w, map[string]interface{}{
			"user_id": id,
			"plus":    afterSummary,
			"changed": true,
		})
		return
	}

	// DELETE: revoke a direct admin_grant only.
	var req struct {
		Reason string `json:"reason"`
	}
	if err := decodeOptionalJSON(w, r, &req); err != nil {
		writeError(w, "invalid request", 400)
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if len(reason) > 240 {
		reason = reason[:240]
	}

	if beforeSummary.Active && beforeSummary.AccessSource != adminPlusGrantSource {
		writeError(w, "Plus access comes from "+beforeSummary.AccessSource+" and cannot be revoked here", 409)
		return
	}
	if !beforeSummary.Active {
		writeJSON(w, map[string]interface{}{
			"user_id": id,
			"plus":    beforeSummary,
			"changed": false,
		})
		return
	}

	now := time.Now().UTC()
	if _, err := store.SetEntitlement(storage.EntitlementRecord{
		StudentID:  id,
		Plan:       "free",
		Status:     "canceled",
		Source:     adminPlusGrantSource,
		ValidUntil: now,
		UpdatedAt:  now,
	}); err != nil {
		log.Printf("admin: plus revoke for %s failed: %v", id, err)
		writeError(w, "failed to revoke Plus access", 500)
		return
	}
	s.invalidateEntitlementCache(id)

	afterSummary := s.adminUserPlusSummary(id)
	afterJSON, _ := json.Marshal(map[string]interface{}{
		"plus":   afterSummary,
		"reason": reason,
	})
	if _, err := s.repo.RecordAdminAudit(storage.AdminAuditRecord{
		ActorID:    a.ID,
		Action:     "user.plus_revoke",
		EntityType: "user",
		EntityID:   id,
		BeforeJSON: string(beforeJSON),
		AfterJSON:  string(afterJSON),
	}); err != nil {
		log.Printf("admin: audit plus revoke for %s: %v", id, err)
	}

	writeJSON(w, map[string]interface{}{
		"user_id": id,
		"plus":    afterSummary,
		"changed": true,
	})
}
