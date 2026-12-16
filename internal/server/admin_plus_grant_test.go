package server

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/storage"
)

func TestAdminUserPlusGrantAndRevoke(t *testing.T) {
	e := newAdminEnv(t)

	// Before grant, learner is Free and eligible for a direct Plus grant.
	listBefore := e.do(t, "GET", "/api/admin/users?q=ada@example.com", e.adminTok, "")
	if listBefore.Code != 200 {
		t.Fatalf("list before: %d %s", listBefore.Code, listBefore.Body.String())
	}
	var listRes struct {
		Users []struct {
			ID   string             `json:"id"`
			Plus adminUserPlusState `json:"plus"`
		} `json:"users"`
	}
	if err := json.Unmarshal(listBefore.Body.Bytes(), &listRes); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(listRes.Users) != 1 || listRes.Users[0].Plus.Active || !listRes.Users[0].Plus.CanGrant || listRes.Users[0].Plus.CanRevoke {
		t.Fatalf("unexpected initial plus state: %+v", listRes.Users)
	}

	// Grant indefinite Plus access directly from /admin/users.
	grantRec := e.do(t, "POST", "/api/admin/users/"+e.studentID+"/plus", e.adminTok, `{"duration_days":0,"reason":"Early supporter"}`)
	if grantRec.Code != 200 {
		t.Fatalf("grant plus: %d %s", grantRec.Code, grantRec.Body.String())
	}
	var grantRes struct {
		UserID  string             `json:"user_id"`
		Changed bool               `json:"changed"`
		Plus    adminUserPlusState `json:"plus"`
	}
	if err := json.Unmarshal(grantRec.Body.Bytes(), &grantRes); err != nil {
		t.Fatalf("decode grant: %v", err)
	}
	if !grantRes.Changed || !grantRes.Plus.Active || grantRes.Plus.AccessSource != adminPlusGrantSource || !grantRes.Plus.CanRevoke || grantRes.Plus.ValidUntil != "" {
		t.Fatalf("unexpected grant response: %+v", grantRes)
	}

	// Learner entitlement immediately reflects Plus access via admin_grant.
	entRec := e.do(t, "GET", "/api/entitlements", e.studentTok, "")
	if entRec.Code != 200 {
		t.Fatalf("entitlements: %d %s", entRec.Code, entRec.Body.String())
	}
	var ent struct {
		Plan         string `json:"plan"`
		Premium      bool   `json:"premium"`
		AccessSource string `json:"access_source"`
	}
	if err := json.Unmarshal(entRec.Body.Bytes(), &ent); err != nil {
		t.Fatalf("decode entitlements: %v", err)
	}
	if ent.Plan != "premium" || !ent.Premium || ent.AccessSource != adminPlusGrantSource {
		t.Fatalf("unexpected learner entitlement: %+v", ent)
	}

	// Billing status reports admin_grant cleanly without exposing sentinel 2099 dates.
	billRec := e.do(t, "GET", "/api/billing/status", e.studentTok, "")
	if billRec.Code != 200 {
		t.Fatalf("billing status: %d %s", billRec.Code, billRec.Body.String())
	}
	var bill struct {
		Plan       string `json:"plan"`
		Source     string `json:"source"`
		ValidUntil string `json:"valid_until"`
		Message    string `json:"message"`
	}
	if err := json.Unmarshal(billRec.Body.Bytes(), &bill); err != nil {
		t.Fatalf("decode billing: %v", err)
	}
	if bill.Plan != "premium" || bill.Source != adminPlusGrantSource || bill.ValidUntil != "" {
		t.Fatalf("unexpected billing status: %+v", bill)
	}

	// Revoke returns learner to Free and writes an audit record.
	revokeRec := e.do(t, "DELETE", "/api/admin/users/"+e.studentID+"/plus", e.adminTok, `{"reason":"Completed pilot"}`)
	if revokeRec.Code != 200 {
		t.Fatalf("revoke plus: %d %s", revokeRec.Code, revokeRec.Body.String())
	}
	var revokeRes struct {
		Changed bool               `json:"changed"`
		Plus    adminUserPlusState `json:"plus"`
	}
	if err := json.Unmarshal(revokeRec.Body.Bytes(), &revokeRes); err != nil {
		t.Fatalf("decode revoke: %v", err)
	}
	if !revokeRes.Changed || revokeRes.Plus.Active || !revokeRes.Plus.CanGrant || revokeRes.Plus.CanRevoke {
		t.Fatalf("unexpected revoke response: %+v", revokeRes)
	}

	// Audit log contains both user.plus_grant and user.plus_revoke.
	history, err := e.store.ListAdminAuditFor("user", e.studentID, 10)
	if err != nil {
		t.Fatalf("audit history: %v", err)
	}
	var sawGrant, sawRevoke bool
	for _, h := range history {
		if h.Action == "user.plus_grant" {
			sawGrant = true
		}
		if h.Action == "user.plus_revoke" {
			sawRevoke = true
		}
	}
	if !sawGrant || !sawRevoke {
		t.Fatalf("expected both user.plus_grant and user.plus_revoke in audit trail, got %+v", history)
	}
}

func TestAdminUserPlusTimedGrantAndGuards(t *testing.T) {
	e := newAdminEnv(t)

	// Non-admin learner is rejected with 403.
	if rec := e.do(t, "POST", "/api/admin/users/"+e.thirdID+"/plus", e.studentTok, `{}`); rec.Code != 403 {
		t.Fatalf("expected 403 for learner, got %d", rec.Code)
	}

	// Timed 30-day grant sets a concrete valid_until.
	grantRec := e.do(t, "POST", "/api/admin/users/"+e.thirdID+"/plus", e.adminTok, `{"duration_days":30}`)
	if grantRec.Code != 200 {
		t.Fatalf("timed grant: %d %s", grantRec.Code, grantRec.Body.String())
	}
	var grantRes struct {
		Plus adminUserPlusState `json:"plus"`
	}
	if err := json.Unmarshal(grantRec.Body.Bytes(), &grantRes); err != nil {
		t.Fatalf("decode timed grant: %v", err)
	}
	if !grantRes.Plus.Active || grantRes.Plus.ValidUntil == "" {
		t.Fatalf("expected valid_until on timed grant, got %+v", grantRes.Plus)
	}

	// Paid subscription cannot be overwritten or revoked via /plus.
	entStore := e.store.(storage.EntitlementStore)
	if _, err := entStore.SetEntitlement(storage.EntitlementRecord{
		StudentID:  e.studentID,
		Plan:       "premium",
		Status:     "active",
		Source:     "paddle",
		ValidUntil: time.Now().UTC().Add(30 * 24 * time.Hour),
	}); err != nil {
		t.Fatalf("seed paddle entitlement: %v", err)
	}
	if rec := e.do(t, "POST", "/api/admin/users/"+e.studentID+"/plus", e.adminTok, `{}`); rec.Code != 409 {
		t.Fatalf("expected 409 overwriting paid subscription, got %d %s", rec.Code, rec.Body.String())
	}
	if rec := e.do(t, "DELETE", "/api/admin/users/"+e.studentID+"/plus", e.adminTok, `{}`); rec.Code != 409 {
		t.Fatalf("expected 409 revoking paid subscription, got %d %s", rec.Code, rec.Body.String())
	}

	// Staff owner cannot be revoked via /plus.
	if rec := e.do(t, "DELETE", "/api/admin/users/"+e.adminID+"/plus", e.adminTok, `{}`); rec.Code != 409 {
		t.Fatalf("expected 409 revoking owner staff Plus, got %d %s", rec.Code, rec.Body.String())
	}

	// Invalid duration_days is rejected with 400.
	if rec := e.do(t, "POST", "/api/admin/users/"+e.thirdID+"/plus", e.adminTok, `{"duration_days":-5}`); rec.Code != 400 {
		t.Fatalf("expected 400 for negative duration, got %d", rec.Code)
	}
}
