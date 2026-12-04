package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/credentials"
	"github.com/chuma-beep/mathua/internal/integrations"
	"github.com/chuma-beep/mathua/internal/integrations/oauth"
	"github.com/chuma-beep/mathua/internal/storage"
)

type fakeLMSCourseAPI struct {
	courses    []integrations.Course
	coursework map[string][]integrations.Coursework
	syllabi    map[string]string
}

func (f *fakeLMSCourseAPI) ListCourses(_ context.Context, _, _ string) (integrations.CoursePage, error) {
	return integrations.CoursePage{Courses: f.courses}, nil
}

func (f *fakeLMSCourseAPI) ListCoursework(_ context.Context, _, courseID, _ string) (integrations.CourseworkPage, error) {
	items, ok := f.coursework[courseID]
	if !ok {
		return integrations.CourseworkPage{}, integrations.ErrCourseNotFound
	}
	return integrations.CourseworkPage{Coursework: items}, nil
}

func (f *fakeLMSCourseAPI) GetCourseSyllabus(_ context.Context, _, courseID string) (string, error) {
	return f.syllabi[courseID], nil
}

type fakeLMSProvider struct {
	name    string
	label   string
	courses integrations.CourseAPI
}

func (p *fakeLMSProvider) Name() string  { return p.name }
func (p *fakeLMSProvider) Label() string { return p.label }
func (p *fakeLMSProvider) OAuthConfig() oauth.Config {
	return oauth.Config{
		Provider:     p.name,
		ClientID:     "cid",
		ClientSecret: "csec",
		AuthURL:      "https://auth.example/authorize",
		TokenURL:     "https://auth.example/token",
		RedirectURL:  "https://mathua.example/callback",
		ClientAuth:   oauth.ClientAuthPost,
	}
}
func (p *fakeLMSProvider) FetchAccount(_ context.Context, _ oauth.Token) (integrations.Account, error) {
	return integrations.Account{ID: "acct-lms"}, nil
}
func (p *fakeLMSProvider) Courses() integrations.CourseAPI { return p.courses }

func TestCourseMapperImportFromCanvasAndClassroom(t *testing.T) {
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatalf("NewSQLiteStore: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	key := bytes.Repeat([]byte{0x55}, 32)
	ring, err := credentials.NewStaticKeyring(1, map[int][]byte{1: key})
	if err != nil {
		t.Fatalf("NewStaticKeyring: %v", err)
	}
	vault, err := credentials.NewVault(ring, store.Credentials())
	if err != nil {
		t.Fatalf("NewVault: %v", err)
	}

	canvasAPI := &fakeLMSCourseAPI{
		courses: []integrations.Course{
			{ID: "101", Name: "Linear Algebra I", Section: "MATH 201"},
			{ID: "202", Name: "Empty Seminar", Section: "SEM 100"},
		},
		coursework: map[string][]integrations.Coursework{
			"101": {
				{ID: "a1", CourseID: "101", Title: "Problem Set 1: Vector spaces", Description: "Closure under addition and scalar multiplication", DueDate: "2026-12-10"},
				{ID: "a2", CourseID: "101", Title: "Problem Set 2: Matrix operations", Description: "Matrix addition and multiplication", DueDate: "2026-12-17"},
			},
			"202": {},
		},
		syllabi: map[string]string{
			"101": "## Course Outline\n- Vector spaces and subspaces\n- Matrix operations",
		},
	}

	mgr, err := integrations.NewManager(
		[]integrations.Provider{&fakeLMSProvider{name: "canvas", label: "Canvas LMS", courses: canvasAPI}},
		store.OAuthStates(),
		vault,
	)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}

	_, mux, _, token, studentID := courseMapperServerOn(t, store, "lmslearner", "Engine!n1",
		WithIntegrations(mgr, true),
	)

	// Seed a connected Canvas grant for the learner.
	if err := vault.Put(context.Background(), credentials.Binding{
		StudentID:         studentID,
		Provider:          "canvas",
		ExternalAccountID: "acct-1",
	}, credentials.Tokens{AccessToken: "canvas-token"}, nil, time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("vault.Put: %v", err)
	}

	// Free learner is gated by CourseMapper Plus capability.
	freeReq := httptest.NewRequest(http.MethodPost, "/api/course-mapper/import-course", strings.NewReader(`{"provider":"canvas","course_id":"101"}`))
	freeReq.Header.Set("Authorization", "Bearer "+token)
	freeRec := httptest.NewRecorder()
	mux.ServeHTTP(freeRec, freeReq)
	if freeRec.Code != http.StatusForbidden {
		t.Fatalf("free import-course status = %d, want 403", freeRec.Code)
	}

	seedPremium(t, store, studentID)

	// Import course 101 directly into Course Mapper.
	req := httptest.NewRequest(http.MethodPost, "/api/course-mapper/import-course", strings.NewReader(`{
		"provider":"canvas",
		"course_id":"101",
		"course_name":"Linear Algebra I",
		"course_section":"MATH 201"
	}`))
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("import-course status = %d body=%s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Map struct {
			ID     string `json:"id"`
			Topics []struct {
				Name      string `json:"name"`
				ConceptID string `json:"concept_id"`
			} `json:"topics"`
		} `json:"map"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Map.ID == "" || len(resp.Map.Topics) == 0 {
		t.Fatalf("expected mapped topics from Canvas class, got %+v", resp.Map)
	}
	foundVectorSpace := false
	for _, topic := range resp.Map.Topics {
		if topic.ConceptID == "linalg.vector.space" {
			foundVectorSpace = true
		}
	}
	if !foundVectorSpace {
		t.Fatalf("expected linalg.vector.space among mapped topics, got %+v", resp.Map.Topics)
	}

	// Empty course returns 422.
	emptyReq := httptest.NewRequest(http.MethodPost, "/api/course-mapper/import-course", strings.NewReader(`{
		"provider":"canvas",
		"course_id":"202"
	}`))
	emptyReq.Header.Set("Authorization", "Bearer "+token)
	emptyRec := httptest.NewRecorder()
	mux.ServeHTTP(emptyRec, emptyReq)
	if emptyRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("empty course status = %d, want 422 (body=%s)", emptyRec.Code, emptyRec.Body.String())
	}
}
