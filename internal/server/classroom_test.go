package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/audit"
	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/credentials"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/integrations"
	"github.com/chuma-beep/mathua/internal/integrations/oauth"
	"github.com/chuma-beep/mathua/internal/storage"
)

type fakeClassroomAPI struct {
	token    string
	page     string
	courseID string
	courses  []integrations.ClassroomCourse
	work     []integrations.ClassroomCoursework
	next     string
	err      error
}

func (f *fakeClassroomAPI) ListCourses(_ context.Context, accessToken, pageToken string) (integrations.ClassroomCoursePage, error) {
	f.token = accessToken
	f.page = pageToken
	if f.err != nil {
		return integrations.ClassroomCoursePage{}, f.err
	}
	return integrations.ClassroomCoursePage{Courses: f.courses, NextPageToken: f.next}, nil
}

func (f *fakeClassroomAPI) ListCoursework(_ context.Context, accessToken, courseID, pageToken string) (integrations.ClassroomCourseworkPage, error) {
	f.token = accessToken
	f.courseID = courseID
	f.page = pageToken
	if f.err != nil {
		return integrations.ClassroomCourseworkPage{}, f.err
	}
	return integrations.ClassroomCourseworkPage{Coursework: f.work, NextPageToken: f.next}, nil
}

type fakeClassroomProvider struct {
	tokenURL string
	api      *fakeClassroomAPI
	// name lets one fake stand in for a second course provider, so the shared
	// routes are exercised without a second adapter.
	name string
}

func (p *fakeClassroomProvider) Name() string {
	if p.name == "" {
		return "classroom"
	}
	return p.name
}

func (p *fakeClassroomProvider) Label() string {
	if p.name == "canvas" {
		return "Canvas LMS"
	}
	return "Google Classroom"
}

func (p *fakeClassroomProvider) OAuthConfig() oauth.Config {
	return oauth.Config{
		ClientID:    "client-id",
		AuthURL:     "https://auth.example/authorize",
		TokenURL:    p.tokenURL,
		RedirectURL: "https://mathua.example/api/integrations/" + p.Name() + "/callback",
		Scopes:      []string{integrations.ClassroomCoursesRead},
		UsePKCE:     true,
		ClientAuth:  oauth.ClientAuthNone,
	}
}

func (p *fakeClassroomProvider) FetchAccount(_ context.Context, token oauth.Token) (integrations.Account, error) {
	if token.AccessToken != "access-token" {
		return integrations.Account{}, fmt.Errorf("unexpected token")
	}
	return integrations.Account{ID: "teacher-account", Name: "Ada"}, nil
}

func (p *fakeClassroomProvider) Courses() integrations.CourseAPI { return p.api }

func newClassroomTestServer(t *testing.T) (*http.ServeMux, *storage.SQLiteStore, *fakeClassroomAPI) {
	t.Helper()
	return newCourseTestServer(t, "classroom")
}

func newCourseTestServer(t *testing.T, providerName string) (*http.ServeMux, *storage.SQLiteStore, *fakeClassroomAPI) {
	t.Helper()
	d, err := concepts.Build([]concepts.Concept{{
		ID: "a", Label: "A", Domain: "d", GradingType: "numeric",
		Prerequisites:    []string{},
		MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60},
	}})
	if err != nil {
		t.Fatal(err)
	}
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	reg := generator.NewRegistry()
	reg.Register("a", &testGen{})
	ring, err := credentials.NewStaticKeyring(1, map[int][]byte{1: []byte("0123456789abcdef0123456789abcdef")})
	if err != nil {
		t.Fatal(err)
	}
	vault, err := credentials.NewVault(ring, store.Credentials())
	if err != nil {
		t.Fatal(err)
	}
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("token form: %v", err)
			return
		}
		if r.FormValue("code") != "good-code" {
			t.Errorf("code = %q", r.FormValue("code"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"access-token","refresh_token":"refresh-token","token_type":"Bearer","expires_in":3600,"scope":"classroom.courses.readonly"}`))
	}))
	t.Cleanup(tokenServer.Close)
	api := &fakeClassroomAPI{}
	manager, err := integrations.NewManager(
		[]integrations.Provider{&fakeClassroomProvider{tokenURL: tokenServer.URL, api: api, name: providerName}},
		store.OAuthStates(), vault,
	)
	if err != nil {
		t.Fatal(err)
	}
	recorder, err := audit.NewRecorder(store.AuditEvents())
	if err != nil {
		t.Fatal(err)
	}
	s := New(engine.New(store, d, reg, nil, nil), store, auth.New(store), WithIntegrations(manager, true), WithAudit(recorder))
	mux := http.NewServeMux()
	s.Register(mux)
	return mux, store, api
}

func connectFakeClassroom(t *testing.T, mux *http.ServeMux, token string) {
	t.Helper()
	start := integrationRequest(t, mux, http.MethodPost, "/api/integrations/classroom/start", token, `{"return_to":"/settings/integrations"}`)
	if start.Code != http.StatusOK {
		t.Fatalf("start: %d %s", start.Code, start.Body.String())
	}
	var started struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(start.Body.Bytes(), &started); err != nil {
		t.Fatal(err)
	}
	authorize, err := url.Parse(started.URL)
	if err != nil {
		t.Fatal(err)
	}
	state := authorize.Query().Get("state")
	callback := integrationRequest(t, mux, http.MethodGet, "/api/integrations/classroom/callback?state="+url.QueryEscape(state)+"&code=good-code", "", "")
	if callback.Code != http.StatusFound {
		t.Fatalf("callback: %d %s", callback.Code, callback.Body.String())
	}
}

func TestClassroomBrowseListsClassesAndWorkWithoutTokens(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	mux, store, api := newClassroomTestServer(t)
	alice, _ := integrationGuest(t, mux, store)

	before := integrationRequest(t, mux, http.MethodGet, "/api/integrations/classroom/courses", alice, "")
	if before.Code != http.StatusConflict {
		t.Fatalf("browse before connect = %d %s", before.Code, before.Body.String())
	}

	connectFakeClassroom(t, mux, alice)
	api.courses = []integrations.ClassroomCourse{
		{ID: "123", Name: "Algebra I", Section: "Period 2", State: "ACTIVE"},
	}
	api.next = "next-token_1"
	courses := integrationRequest(t, mux, http.MethodGet, "/api/integrations/classroom/courses?page_token=abc_-1", alice, "")
	if courses.Code != http.StatusOK {
		t.Fatalf("courses = %d %s", courses.Code, courses.Body.String())
	}
	var coursePage struct {
		Courses []integrations.ClassroomCourse `json:"courses"`
		Next    string                         `json:"next_page_token"`
	}
	if err := json.Unmarshal(courses.Body.Bytes(), &coursePage); err != nil {
		t.Fatal(err)
	}
	if len(coursePage.Courses) != 1 || coursePage.Courses[0].Name != "Algebra I" || coursePage.Next != "next-token_1" {
		t.Fatalf("unexpected courses: %+v", coursePage)
	}
	if api.token != "access-token" || api.page != "abc_-1" {
		t.Fatalf("drive saw token %q page %q", api.token, api.page)
	}

	api.work = []integrations.ClassroomCoursework{
		{ID: "555", CourseID: "123", Title: "Week 1 problem set", WorkType: "ASSIGNMENT", DueDate: "2026-09-14"},
	}
	work := integrationRequest(t, mux, http.MethodGet, "/api/integrations/classroom/coursework?course=123", alice, "")
	if work.Code != http.StatusOK {
		t.Fatalf("coursework = %d %s", work.Code, work.Body.String())
	}
	var workPage struct {
		Coursework []integrations.ClassroomCoursework `json:"coursework"`
	}
	if err := json.Unmarshal(work.Body.Bytes(), &workPage); err != nil {
		t.Fatal(err)
	}
	if len(workPage.Coursework) != 1 || workPage.Coursework[0].Title != "Week 1 problem set" {
		t.Fatalf("unexpected coursework: %+v", workPage)
	}
	if api.courseID != "123" {
		t.Fatalf("course id = %q", api.courseID)
	}

	for _, body := range []string{courses.Body.String(), work.Body.String()} {
		for _, secret := range []string{"access-token", "refresh-token", "good-code"} {
			if strings.Contains(body, secret) {
				t.Fatalf("browse response leaked %q: %s", secret, body)
			}
		}
	}

	other, _ := integrationGuest(t, mux, store)
	if rec := integrationRequest(t, mux, http.MethodGet, "/api/integrations/classroom/courses", other, ""); rec.Code != http.StatusConflict {
		t.Fatalf("cross-learner browse = %d %s", rec.Code, rec.Body.String())
	}
}

func TestClassroomBrowseRefusals(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	mux, store, api := newClassroomTestServer(t)
	alice, aliceID := integrationGuest(t, mux, store)
	connectFakeClassroom(t, mux, alice)

	if rec := integrationRequest(t, mux, http.MethodGet, "/api/integrations/classroom/coursework", alice, ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("missing course = %d %s", rec.Code, rec.Body.String())
	}
	if rec := integrationRequest(t, mux, http.MethodPost, "/api/integrations/classroom/courses", alice, "{}"); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("post courses = %d", rec.Code)
	}

	api.err = integrations.ErrClassroomForbidden
	rec := integrationRequest(t, mux, http.MethodGet, "/api/integrations/classroom/courses", alice, "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("forbidden = %d %s", rec.Code, rec.Body.String())
	}
	if got := rec.Body.String(); !strings.Contains(got, "reconnect") {
		t.Fatalf("forbidden message should ask for a reconnect: %s", got)
	}

	recorder, err := audit.NewRecorder(store.AuditEvents())
	if err != nil {
		t.Fatal(err)
	}
	events, err := recorder.List(context.Background(), aliceID, 20)
	if err != nil {
		t.Fatal(err)
	}
	var browseFailures int
	for _, event := range events {
		if event.Action == "integration.browse" && event.Outcome == "failed" {
			browseFailures++
			if event.Metadata["reason"] != "forbidden" {
				t.Fatalf("audit reason = %q", event.Metadata["reason"])
			}
		}
	}
	if browseFailures != 1 {
		t.Fatalf("browse failure events = %d, want 1: %+v", browseFailures, events)
	}
}

func TestClassroomRejectsAProviderWithoutCourses(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	mux, repo, _, _ := newIntegrationTestServer(t)
	alice, _ := integrationGuest(t, mux, repo)
	connectFakeDrive(t, mux, alice)
	rec := integrationRequest(t, mux, http.MethodGet, "/api/integrations/fake/courses", alice, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("courses on a file provider = %d %s", rec.Code, rec.Body.String())
	}
}
