package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/chuma-beep/mathua/internal/ai"
	"github.com/chuma-beep/mathua/internal/storage"
)

func TestSocraticSessionLifecycleAndIsolation(t *testing.T) {
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("NewSQLiteStore: %v", err)
	}
	defer func() { _ = store.Close() }()

	s, mux, _, aliceToken, aliceID := courseMapperServerOn(t, store, "alicesess", "Engine!n1")
	bobToken, bobUser, err := s.auth.Signup("Bob Sess", "bobsess", "Engine!n1")
	if err != nil {
		t.Fatalf("signup bob: %v", err)
	}
	seedPremium(t, store, aliceID)
	seedPremium(t, store, bobUser.ID)

	replies := []string{
		`{"reply":"Diagnostic Q1: Why must $f$ be continuous on the closed interval $[a,b]$?","assessment":"neutral","move":"diagnostic"}`,
		`{"reply":"Diagnostic Q2: What if $f(a)$ and $f(b)$ have the same sign?","assessment":"correct","move":"diagnostic"}`,
		`{"reply":"Diagnostic Q3: Give a boundary example where IVT fails.","assessment":"correct","move":"diagnostic"}`,
		`{"reply":"Here is your initial skill map. Ready to start on your lowest subskill?","assessment":"correct","move":"skill_map","diagnostic_placements":[{"id":"sub_1","level":2},{"id":"sub_2","level":1}]}`,
		`{"reply":"Prove why an open interval $(0,1)$ is not enough.","assessment":"neutral","move":"probe"}`,
	}
	idx := 0
	s.aiChain = stubChain(t, func(_ context.Context, _ ai.Request) (ai.Response, error) {
		text := replies[idx%len(replies)]
		idx++
		return ai.Response{Text: text}, nil
	})

	doReq := func(method, path, token, body string) *httptest.ResponseRecorder {
		var rdr *bytes.Buffer
		if body != "" {
			rdr = bytes.NewBufferString(body)
		} else {
			rdr = bytes.NewBuffer(nil)
		}
		req := httptest.NewRequest(method, path, rdr)
		req.Header.Set("Authorization", "Bearer "+token)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, req)
		return rr
	}

	// 1. Create a structured session for a custom topic.
	rr := doReq(http.MethodPost, "/api/socratic/sessions", aliceToken, `{"surface":"custom","custom_topic":"Intermediate Value Theorem","target_level":4}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("create session status=%d body=%s", rr.Code, rr.Body.String())
	}
	var created socraticSessionView
	if err := json.Unmarshal(rr.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created: %v", err)
	}
	if created.ID == "" || created.Phase != "diagnostic" || len(created.Subskills) < 4 || !created.UsedAI {
		t.Fatalf("unexpected created view: %+v", created)
	}

	// 2. Non-owner Bob cannot read Alice's session.
	rr = doReq(http.MethodGet, "/api/socratic/sessions/"+created.ID, bobToken, "")
	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for non-owner read, got %d", rr.Code)
	}

	// 3. Complete 3 diagnostic turns -> transitions to skill_map.
	var latest socraticSessionView
	for i := 0; i < 3; i++ {
		rr = doReq(http.MethodPost, "/api/socratic/sessions/"+created.ID+"/turn", aliceToken, `{"message":"Because jumps let the function skip intermediate values."}`)
		if rr.Code != http.StatusOK {
			t.Fatalf("turn %d status=%d body=%s", i+1, rr.Code, rr.Body.String())
		}
		if err := json.Unmarshal(rr.Body.Bytes(), &latest); err != nil {
			t.Fatalf("decode turn %d: %v", i+1, err)
		}
	}
	if latest.Phase != "skill_map" {
		t.Fatalf("expected skill_map after 3 diagnostic turns, got %s", latest.Phase)
	}

	// 4. Start teaching command -> transitions to teaching.
	rr = doReq(http.MethodPost, "/api/socratic/sessions/"+created.ID+"/turn", aliceToken, `{"command":"start_teaching"}`)
	if rr.Code != http.StatusOK {
		t.Fatalf("start_teaching status=%d body=%s", rr.Code, rr.Body.String())
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &latest); err != nil {
		t.Fatalf("decode teaching: %v", err)
	}
	if latest.Phase != "teaching" {
		t.Fatalf("expected teaching phase, got %s", latest.Phase)
	}

	// 5. List returns Alice's session and not Bob's.
	rr = doReq(http.MethodGet, "/api/socratic/sessions", aliceToken, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("list status=%d", rr.Code)
	}
	var listResp struct {
		Sessions []socraticSessionSummary `json:"sessions"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &listResp)
	if len(listResp.Sessions) != 1 || listResp.Sessions[0].ID != created.ID {
		t.Fatalf("unexpected alice sessions: %+v", listResp.Sessions)
	}

	// 6. Owner deletes session.
	rr = doReq(http.MethodDelete, "/api/socratic/sessions/"+created.ID, aliceToken, "")
	if rr.Code != http.StatusOK {
		t.Fatalf("delete status=%d body=%s", rr.Code, rr.Body.String())
	}
}
