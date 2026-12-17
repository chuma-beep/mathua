package server

import (
	"encoding/json"
	"testing"
)

func TestAdminUserListShowsAndFiltersBadgeVisibility(t *testing.T) {
	e := newAdminEnv(t)
	if err := e.store.UpdateSettings(e.studentID, `{"show_badges":false}`); err != nil {
		t.Fatalf("update settings: %v", err)
	}

	type listResp struct {
		Users []struct {
			ID         string `json:"id"`
			ShowBadges *bool  `json:"show_badges"`
		} `json:"users"`
	}
	list := func(path string) (int, listResp) {
		t.Helper()
		rec := e.do(t, "GET", path, e.adminTok, "")
		var out listResp
		if rec.Code == 200 {
			if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
				t.Fatalf("decode %s: %v", path, err)
			}
		}
		return rec.Code, out
	}

	code, all := list("/api/admin/users")
	if code != 200 || len(all.Users) != 3 {
		t.Fatalf("all = code %d, %d users", code, len(all.Users))
	}
	seen := map[string]bool{}
	for _, u := range all.Users {
		if u.ShowBadges == nil {
			t.Fatalf("row %s is missing show_badges", u.ID)
		}
		seen[u.ID] = *u.ShowBadges
	}
	if seen[e.studentID] {
		t.Errorf("student with show_badges false is reported as shown")
	}
	if !seen[e.adminID] || !seen[e.thirdID] {
		t.Errorf("default accounts should be shown: %v", seen)
	}

	code, hidden := list("/api/admin/users?badges=hidden")
	if code != 200 || len(hidden.Users) != 1 || hidden.Users[0].ID != e.studentID {
		t.Fatalf("hidden filter = code %d, users %+v", code, hidden.Users)
	}
	if hidden.Users[0].ShowBadges == nil || *hidden.Users[0].ShowBadges {
		t.Errorf("hidden row should carry show_badges=false")
	}

	code, shown := list("/api/admin/users?badges=shown")
	if code != 200 || len(shown.Users) != 2 {
		t.Fatalf("shown filter = code %d, %d users", code, len(shown.Users))
	}
	for _, u := range shown.Users {
		if u.ID == e.studentID {
			t.Errorf("hidden account leaked into shown filter")
		}
	}

	if code, _ := list("/api/admin/users?badges=bogus"); code != 400 {
		t.Errorf("invalid badges filter = %d, want 400", code)
	}
}
