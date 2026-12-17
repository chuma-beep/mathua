package storage

import (
	"testing"
	"time"
)

func TestAdminUserListFactsBatch(t *testing.T) {
	repo := newTestStore(t)
	store, ok := repo.(AdminUserListFactsStore)
	if !ok {
		t.Fatalf("%T does not implement AdminUserListFactsStore", repo)
	}
	contributors := contributorStoreFor(t, repo)
	entitlements := repo.(EntitlementStore)

	ada, err := repo.CreateStudent("Facts Ada")
	if err != nil {
		t.Fatalf("create ada: %v", err)
	}
	grace, err := repo.CreateStudent("Facts Grace")
	if err != nil {
		t.Fatalf("create grace: %v", err)
	}
	revoked, err := repo.CreateStudent("Facts Revoked")
	if err != nil {
		t.Fatalf("create revoked: %v", err)
	}

	if err := repo.CreateIdentity("google", "facts-google-1", ada.ID, "ada@example.com", true); err != nil {
		t.Fatalf("create identity: %v", err)
	}
	validUntil := time.Date(2027, 1, 2, 3, 4, 5, 0, time.UTC)
	if _, err := entitlements.SetEntitlement(EntitlementRecord{
		StudentID:  ada.ID,
		Plan:       "premium",
		Status:     "active",
		Source:     "admin_grant",
		ValidUntil: validUntil,
	}); err != nil {
		t.Fatalf("set entitlement: %v", err)
	}
	if _, err := contributors.ApproveContributor(ContributorRecord{GithubID: "424242", GithubUsername: "facts-ada"}, "owner-1", "merged corrections"); err != nil {
		t.Fatalf("approve ada: %v", err)
	}
	if _, err := contributors.LinkContributor(ada.ID, "424242", "facts-ada"); err != nil {
		t.Fatalf("link ada: %v", err)
	}
	rec, err := contributors.ApproveContributor(ContributorRecord{GithubID: "999999", GithubUsername: "facts-revoked"}, "owner-1", "merged corrections")
	if err != nil {
		t.Fatalf("approve revoked: %v", err)
	}
	if _, err := contributors.LinkContributor(revoked.ID, "999999", "facts-revoked"); err != nil {
		t.Fatalf("link revoked: %v", err)
	}
	if _, err := contributors.RevokeContributor(rec.ID, "owner-1", "policy violation"); err != nil {
		t.Fatalf("revoke: %v", err)
	}

	facts, err := store.AdminUserListFacts([]string{ada.ID, grace.ID, revoked.ID, ada.ID, "", "missing"})
	if err != nil {
		t.Fatalf("admin user list facts: %v", err)
	}
	if len(facts) != 3 {
		t.Fatalf("facts has %d entries, want 3", len(facts))
	}

	a, ok := facts[ada.ID]
	if !ok {
		t.Fatal("ada missing from facts")
	}
	if a.Student == nil || a.Student.Name != "Facts Ada" {
		t.Fatalf("ada student = %+v", a.Student)
	}
	if !a.Contributor {
		t.Error("ada Contributor = false, want true")
	}
	if !a.HasIdentity {
		t.Error("ada HasIdentity = false, want true")
	}
	if a.Entitlement == nil {
		t.Fatal("ada Entitlement = nil")
	}
	if a.Entitlement.Plan != "premium" || a.Entitlement.Status != "active" || a.Entitlement.Source != "admin_grant" {
		t.Errorf("ada entitlement = %+v", a.Entitlement)
	}
	if !a.Entitlement.ValidUntil.Equal(validUntil) {
		t.Errorf("ada ValidUntil = %s, want %s", a.Entitlement.ValidUntil, validUntil)
	}

	g, ok := facts[grace.ID]
	if !ok {
		t.Fatal("grace missing from facts")
	}
	if g.Student == nil || g.Student.Name != "Facts Grace" {
		t.Fatalf("grace student = %+v", g.Student)
	}
	if g.Contributor || g.HasIdentity || g.Entitlement != nil {
		t.Errorf("grace facts = %+v, want only Student", g)
	}

	r, ok := facts[revoked.ID]
	if !ok {
		t.Fatal("revoked missing from facts")
	}
	if r.Contributor {
		t.Error("revoked Contributor = true, want false")
	}

	empty, err := store.AdminUserListFacts(nil)
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty facts = %v, %v", empty, err)
	}
}
