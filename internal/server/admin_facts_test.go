package server

import (
	"encoding/json"
	"testing"

	"github.com/chuma-beep/mathua/internal/storage"
)

func TestAdminUserListBatchFactsMatchPerAccountSummary(t *testing.T) {
	e := newAdminEnv(t)
	contributors := e.store.(storage.ContributorStore)
	if _, err := contributors.ApproveContributor(storage.ContributorRecord{GithubID: "303030", GithubUsername: "third-gh"}, "owner-1", "merged corrections"); err != nil {
		t.Fatalf("approve contributor: %v", err)
	}
	if _, err := contributors.LinkContributor(e.thirdID, "303030", "third-gh"); err != nil {
		t.Fatalf("link contributor: %v", err)
	}

	rec := e.do(t, "GET", "/api/admin/users", e.adminTok, "")
	if rec.Code != 200 {
		t.Fatalf("list: %d %s", rec.Code, rec.Body.String())
	}
	var list struct {
		Users []struct {
			ID   string             `json:"id"`
			Role storage.Role       `json:"role"`
			Plus adminUserPlusState `json:"plus"`
		} `json:"users"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(list.Users) != 3 {
		t.Fatalf("list returned %d users, want 3", len(list.Users))
	}
	byID := map[string]struct {
		Role storage.Role
		Plus adminUserPlusState
	}{}
	for _, u := range list.Users {
		byID[u.ID] = struct {
			Role storage.Role
			Plus adminUserPlusState
		}{Role: u.Role, Plus: u.Plus}
	}

	third, ok := byID[e.thirdID]
	if !ok {
		t.Fatal("third account missing from list")
	}
	if !third.Plus.Active || third.Plus.AccessSource != "contributor" {
		t.Fatalf("third plus = %+v, want active contributor", third.Plus)
	}
	ada, ok := byID[e.studentID]
	if !ok {
		t.Fatal("ada missing from list")
	}
	if ada.Plus.Active || !ada.Plus.CanGrant || ada.Plus.AccessSource != "free" {
		t.Fatalf("ada plus = %+v, want free with grant", ada.Plus)
	}
	root, ok := byID[e.adminID]
	if !ok {
		t.Fatal("root missing from list")
	}
	if !root.Plus.Active || root.Plus.AccessSource != "owner" {
		t.Fatalf("root plus = %+v, want active owner", root.Plus)
	}

	for id, row := range byID {
		want := e.srv.adminUserPlusSummary(id)
		if row.Plus != want {
			t.Errorf("%s list plus = %+v, per-account summary = %+v", id, row.Plus, want)
		}
	}
}
