package server

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/entitlements"
	"github.com/chuma-beep/mathua/internal/storage"
)

func TestContributorApprovalGrantsAllPlusAndIsAudited(t *testing.T) {
	env := newAdminEnv(t)

	// A normal learner cannot even read the registry.
	rec := env.do(t, "GET", "/api/admin/contributors", env.studentTok, "")
	if rec.Code != 403 {
		t.Fatalf("learner read registry: %d %s", rec.Code, rec.Body.String())
	}

	// Self-approval by Mathua account id is refused.
	rec = env.do(t, "POST", "/api/admin/contributors", env.adminTok,
		`{"github_id":"1001","student_id":"`+env.adminID+`","reason":"self"}`)
	if rec.Code != 403 {
		t.Fatalf("self approval: %d %s", rec.Code, rec.Body.String())
	}

	rec = env.do(t, "POST", "/api/admin/contributors", env.adminTok,
		`{"github_id":"1001","github_username":"ada-gh","student_id":"`+env.studentID+`","reason":"merged corrections"}`)
	if rec.Code != 200 {
		t.Fatalf("approve: %d %s", rec.Code, rec.Body.String())
	}
	var created struct {
		Contributor struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"contributor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Contributor.ID == "" || created.Contributor.Status != "approved" {
		t.Fatalf("unexpected approval response: %s", rec.Body.String())
	}

	// The linked learner resolves every premium capability without a
	// subscription row. This is the union the product promises.
	rec = env.do(t, "GET", "/api/entitlements", env.studentTok, "")
	if rec.Code != 200 {
		t.Fatalf("entitlements: %d %s", rec.Code, rec.Body.String())
	}
	var ent entitlements.Entitlement
	if err := json.Unmarshal(rec.Body.Bytes(), &ent); err != nil {
		t.Fatal(err)
	}
	if !ent.Contributor || !ent.Premium || ent.AccessSource != "contributor" {
		t.Fatalf("contributor entitlement not reflected: %+v", ent)
	}
	for _, cap := range []entitlements.Capability{
		entitlements.CapabilityReasoningLab,
		entitlements.CapabilityReadinessRetention,
		entitlements.CapabilityCourseMapper,
	} {
		if !ent.Allows(cap) {
			t.Errorf("contributor does not allow %s", cap)
		}
	}

	// Revocation removes only the contributor grant. There was no paid plan,
	// so the learner falls back to Free, not to someone else's subscription.
	rec = env.do(t, "POST", "/api/admin/contributors/"+created.Contributor.ID+"/revoke", env.adminTok,
		`{"reason":"policy review"}`)
	if rec.Code != 200 {
		t.Fatalf("revoke: %d %s", rec.Code, rec.Body.String())
	}
	rec = env.do(t, "GET", "/api/entitlements", env.studentTok, "")
	ent = entitlements.Entitlement{}
	_ = json.Unmarshal(rec.Body.Bytes(), &ent)
	if ent.Contributor || ent.Premium {
		t.Fatalf("revoked contributor still premium: %+v", ent)
	}

	// Restore is explicit and audited.
	rec = env.do(t, "POST", "/api/admin/contributors/"+created.Contributor.ID+"/restore", env.adminTok,
		`{"reason":"appeal upheld"}`)
	if rec.Code != 200 {
		t.Fatalf("restore: %d %s", rec.Code, rec.Body.String())
	}
	rec = env.do(t, "GET", "/api/admin/contributors/"+created.Contributor.ID+"/audit", env.adminTok, "")
	if rec.Code != 200 {
		t.Fatalf("audit: %d %s", rec.Code, rec.Body.String())
	}
	var audit struct {
		Audit []struct {
			Action string `json:"action"`
		} `json:"audit"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &audit); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, a := range audit.Audit {
		seen[a.Action] = true
	}
	for _, want := range []string{"approve", "revoke", "restore"} {
		if !seen[want] {
			t.Errorf("audit missing %q: %s", want, rec.Body.String())
		}
	}
}

func TestContributorGrantByStudentIDFromAccountDetail(t *testing.T) {
	env := newAdminEnv(t)

	readDetail := func() adminUserContributorState {
		t.Helper()
		rec := env.do(t, "GET", "/api/admin/users/"+env.studentID, env.adminTok, "")
		if rec.Code != 200 {
			t.Fatalf("account detail: %d %s", rec.Code, rec.Body.String())
		}
		var detail struct {
			Contributor adminUserContributorState `json:"contributor"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil {
			t.Fatalf("decode account detail: %v", err)
		}
		return detail.Contributor
	}

	before := readDetail()
	if before.Active || !before.CanGrant || before.CanRevoke {
		t.Fatalf("initial contributor state = %+v, want inactive with grant", before)
	}

	rec := env.do(t, "POST", "/api/admin/contributors", env.adminTok,
		`{"student_id":"`+env.studentID+`","reason":"donated books"}`)
	if rec.Code != 200 {
		t.Fatalf("student-only approve: %d %s", rec.Code, rec.Body.String())
	}
	var created struct {
		Contributor struct {
			ID        string `json:"id"`
			StudentID string `json:"student_id"`
			Status    string `json:"status"`
		} `json:"contributor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Contributor.StudentID != env.studentID || created.Contributor.Status != "approved" {
		t.Fatalf("student-only contributor = %s", rec.Body.String())
	}

	after := readDetail()
	if !after.Active || after.CanGrant || !after.CanRevoke || after.ContributorID != created.Contributor.ID {
		t.Fatalf("active contributor state = %+v", after)
	}

	rec = env.do(t, "POST", "/api/admin/contributors/"+created.Contributor.ID+"/revoke", env.adminTok,
		`{"reason":"grant corrected"}`)
	if rec.Code != 200 {
		t.Fatalf("revoke: %d %s", rec.Code, rec.Body.String())
	}
	revoked := readDetail()
	if revoked.Active || !revoked.CanGrant {
		t.Fatalf("revoked contributor state = %+v", revoked)
	}
}

func TestContributorApprovalRefusesTheApproversOwnGitHubIdentity(t *testing.T) {
	env := newAdminEnv(t)
	if err := env.store.CreateIdentity("github", "3003", env.adminID, "root@example.com", true); err != nil {
		t.Fatalf("create identity: %v", err)
	}
	rec := env.do(t, "POST", "/api/admin/contributors", env.adminTok,
		`{"github_id":"3003","reason":"self through github"}`)
	if rec.Code != 403 {
		t.Fatalf("self approval through GitHub identity: %d %s", rec.Code, rec.Body.String())
	}
}

func TestRevokedContributorFallsBackToPaidSubscription(t *testing.T) {
	env := newAdminEnv(t)
	entStore := env.store.(storage.EntitlementStore)
	if _, err := entStore.SetEntitlement(storage.EntitlementRecord{
		StudentID: env.studentID, Plan: "premium", Status: "active", Source: "billing:paddle",
		ValidUntil: time.Now().UTC().Add(24 * time.Hour),
	}); err != nil {
		t.Fatal(err)
	}
	rec := env.do(t, "POST", "/api/admin/contributors", env.adminTok,
		`{"github_id":"3003","student_id":"`+env.studentID+`","reason":"merged a fix"}`)
	if rec.Code != 200 {
		t.Fatalf("approve: %d %s", rec.Code, rec.Body.String())
	}
	var created struct {
		Contributor struct {
			ID string `json:"id"`
		} `json:"contributor"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &created)

	rec = env.do(t, "POST", "/api/admin/contributors/"+created.Contributor.ID+"/revoke", env.adminTok, `{"reason":"review"}`)
	if rec.Code != 200 {
		t.Fatalf("revoke: %d %s", rec.Code, rec.Body.String())
	}
	rec = env.do(t, "GET", "/api/entitlements", env.studentTok, "")
	var ent entitlements.Entitlement
	_ = json.Unmarshal(rec.Body.Bytes(), &ent)
	if !ent.Premium || ent.Contributor || ent.AccessSource != "subscription" {
		t.Fatalf("paid access did not survive contributor revocation: %+v", ent)
	}
}

func TestContributorSelfApprovalByGitHubIdentityIsRefused(t *testing.T) {
	env := newAdminEnv(t)
	if err := env.store.CreateIdentity("github", "4004", env.adminID, "root@example.com", true); err != nil {
		t.Fatal(err)
	}
	rec := env.do(t, "POST", "/api/admin/contributors", env.adminTok,
		`{"github_id":"4004","reason":"self"}`)
	if rec.Code != 403 {
		t.Fatalf("self approval by linked GitHub id = %d: %s", rec.Code, rec.Body.String())
	}
}

func TestOwnerReceivesPlusWithoutSubscription(t *testing.T) {
	env := newAdminEnv(t)

	// Owner resolves all Plus capabilities without a subscription or contributor row.
	rec := env.do(t, "GET", "/api/entitlements", env.adminTok, "")
	if rec.Code != 200 {
		t.Fatalf("owner entitlements: %d %s", rec.Code, rec.Body.String())
	}
	var ent entitlements.Entitlement
	if err := json.Unmarshal(rec.Body.Bytes(), &ent); err != nil {
		t.Fatal(err)
	}
	if !ent.Premium || ent.Plan != entitlements.PlanPremium || ent.Status != entitlements.StatusOwner || ent.AccessSource != "owner" {
		t.Fatalf("owner entitlement = %+v, want owner premium grant", ent)
	}
	if !ent.Allows(entitlements.CapabilityCourseMapper) || !ent.Allows(entitlements.CapabilityReasoningLab) {
		t.Fatalf("owner missing Plus capabilities: %+v", ent.Capabilities)
	}

	// Billing status reports owner access clearly without prompting to subscribe.
	rec = env.do(t, "GET", "/api/billing/status", env.adminTok, "")
	if rec.Code != 200 {
		t.Fatalf("owner billing status: %d %s", rec.Code, rec.Body.String())
	}
	var billing billingStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &billing); err != nil {
		t.Fatal(err)
	}
	if billing.Plan != "premium" || billing.Status != "owner" || billing.Source != "owner" {
		t.Fatalf("owner billing status = %+v", billing)
	}
}

func TestAdminReceivesPlusWithoutSubscription(t *testing.T) {
	env := newAdminEnv(t)
	if err := env.store.SetStudentRole(env.studentID, storage.RoleAdmin); err != nil {
		t.Fatalf("promote admin: %v", err)
	}

	rec := env.do(t, "GET", "/api/entitlements", env.studentTok, "")
	if rec.Code != 200 {
		t.Fatalf("admin entitlements: %d %s", rec.Code, rec.Body.String())
	}
	var ent entitlements.Entitlement
	if err := json.Unmarshal(rec.Body.Bytes(), &ent); err != nil {
		t.Fatal(err)
	}
	if !ent.Premium || ent.Plan != entitlements.PlanPremium || ent.Status != entitlements.StatusAdmin || ent.AccessSource != "admin" {
		t.Fatalf("admin entitlement = %+v, want admin premium grant", ent)
	}
	if !ent.Allows(entitlements.CapabilityCourseMapper) || !ent.Allows(entitlements.CapabilityReasoningLab) || !ent.Allows(entitlements.CapabilityIntegrations) {
		t.Fatalf("admin missing Plus capabilities: %+v", ent.Capabilities)
	}

	rec = env.do(t, "GET", "/api/billing/status", env.studentTok, "")
	if rec.Code != 200 {
		t.Fatalf("admin billing status: %d %s", rec.Code, rec.Body.String())
	}
	var billing billingStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &billing); err != nil {
		t.Fatal(err)
	}
	if billing.Plan != "premium" || billing.Status != "admin" || billing.Source != "admin" {
		t.Fatalf("admin billing status = %+v", billing)
	}
}

func TestContributorApprovalByVerifiedEmailAndSelfApprovalGuard(t *testing.T) {
	env := newAdminEnv(t)

	// Self-approval by the admin's own email is refused.
	if err := env.store.SetEmail(env.adminID, "owner@example.com"); err != nil {
		t.Fatalf("set admin email: %v", err)
	}
	rec := env.do(t, "POST", "/api/admin/contributors", env.adminTok,
		`{"email":"owner@example.com","reason":"self by email"}`)
	if rec.Code != 403 {
		t.Fatalf("self approval by email: %d %s", rec.Code, rec.Body.String())
	}

	// Pre-approving a donor by email succeeds before they have signed in.
	rec = env.do(t, "POST", "/api/admin/contributors", env.adminTok,
		`{"email":"BessPhillip@gmail.com","reason":"donation and contribution"}`)
	if rec.Code != 200 {
		t.Fatalf("approve by email: %d %s", rec.Code, rec.Body.String())
	}
	var created struct {
		Contributor struct {
			ID    string `json:"id"`
			Email string `json:"email"`
		} `json:"contributor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Contributor.Email != "bessphillip@gmail.com" {
		t.Fatalf("normalised email = %q, want bessphillip@gmail.com", created.Contributor.Email)
	}

	// An unverified OAuth email must NOT claim the record.
	env.srv.linkContributorIdentity(env.studentID, auth.OAuthProfile{
		Provider: "google", ProviderID: "g-unverified", Email: "bessphillip@gmail.com", EmailVerified: false,
	})
	rec = env.do(t, "GET", "/api/entitlements", env.studentTok, "")
	var ent entitlements.Entitlement
	_ = json.Unmarshal(rec.Body.Bytes(), &ent)
	if ent.Contributor || ent.Premium {
		t.Fatalf("unverified email claimed contributor grant: %+v", ent)
	}

	// A verified Google OAuth login links the account and unlocks every Plus capability.
	env.srv.linkContributorIdentity(env.studentID, auth.OAuthProfile{
		Provider: "google", ProviderID: "g-verified", Email: "BessPhillip@gmail.com", EmailVerified: true,
	})
	rec = env.do(t, "GET", "/api/entitlements", env.studentTok, "")
	ent = entitlements.Entitlement{}
	_ = json.Unmarshal(rec.Body.Bytes(), &ent)
	if !ent.Contributor || !ent.Premium || ent.AccessSource != "contributor" {
		t.Fatalf("verified email login did not unlock contributor Plus: %+v", ent)
	}
}
