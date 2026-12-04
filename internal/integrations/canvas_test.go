package integrations

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/integrations/oauth"
)

func canvasTestProvider(t *testing.T, handler http.HandlerFunc) (*canvasProvider, *httptest.Server) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	provider, err := NewCanvasProvider(CanvasConfig{
		BaseURL:      server.URL,
		ClientID:     "canvas-client",
		ClientSecret: "canvas-secret",
		RedirectURL:  "https://mathua.example/api/integrations/canvas/callback",
	})
	if err != nil {
		t.Fatalf("NewCanvasProvider: %v", err)
	}
	return provider, server
}

func TestCanvasProviderDerivesEndpointsFromTheInstitution(t *testing.T) {
	provider, server := canvasTestProvider(t, func(w http.ResponseWriter, r *http.Request) {})
	cfg := provider.OAuthConfig()
	if cfg.Provider != "canvas" {
		t.Fatalf("provider = %q", cfg.Provider)
	}
	if cfg.AuthURL != server.URL+"/login/oauth2/auth" {
		t.Fatalf("auth URL = %q", cfg.AuthURL)
	}
	if cfg.TokenURL != server.URL+"/login/oauth2/token" {
		t.Fatalf("token URL = %q", cfg.TokenURL)
	}
	if !cfg.UsePKCE || cfg.ClientAuth != oauth.ClientAuthPost {
		t.Fatalf("canvas must use PKCE and client_secret_post: %+v", cfg)
	}
	if len(cfg.Scopes) != 0 {
		t.Fatalf("canvas must not request a scope list: %v", cfg.Scopes)
	}
	if cfg.ExtraAuthParams["access_type"] != "offline" {
		t.Fatalf("canvas must request offline access: %v", cfg.ExtraAuthParams)
	}
	cfg.ExtraAuthParams["access_type"] = "mutated"
	if provider.OAuthConfig().ExtraAuthParams["access_type"] != "offline" {
		t.Fatal("OAuthConfig exposed the provider's parameter map")
	}
}

func TestNewCanvasProviderRequiresHostAndRegistration(t *testing.T) {
	base := CanvasConfig{
		BaseURL:      "https://school.instructure.test",
		ClientID:     "id",
		ClientSecret: "secret",
		RedirectURL:  "https://mathua.example/cb",
	}
	if _, err := NewCanvasProvider(base); err != nil {
		t.Fatalf("valid configuration: %v", err)
	}
	cases := map[string]CanvasConfig{
		"no base":       {ClientID: "id", ClientSecret: "secret", RedirectURL: "https://mathua.example/cb"},
		"no client":     {BaseURL: "https://school.test", ClientSecret: "secret", RedirectURL: "https://mathua.example/cb"},
		"no secret":     {BaseURL: "https://school.test", ClientID: "id", RedirectURL: "https://mathua.example/cb"},
		"no redirect":   {BaseURL: "https://school.test", ClientID: "id", ClientSecret: "secret"},
		"path in base":  {BaseURL: "https://school.test/canvas", ClientID: "id", ClientSecret: "secret", RedirectURL: "https://mathua.example/cb"},
		"query in base": {BaseURL: "https://school.test?x=1", ClientID: "id", ClientSecret: "secret", RedirectURL: "https://mathua.example/cb"},
		"bad scheme":    {BaseURL: "ftp://school.test", ClientID: "id", ClientSecret: "secret", RedirectURL: "https://mathua.example/cb"},
	}
	for name, cfg := range cases {
		if _, err := NewCanvasProvider(cfg); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if base.BaseURL != "https://school.instructure.test" {
		t.Fatal("NewCanvasProvider mutated the caller's configuration")
	}
}

func TestCanvasFetchesTheAccountIdentity(t *testing.T) {
	provider, _ := canvasTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/users/self" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer canvas-token" {
			t.Errorf("authorization = %q", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":1234567,"name":"Ada Lovelace","login_id":"ada@school.test"}`))
	})
	account, err := provider.FetchAccount(context.Background(), oauth.Token{AccessToken: "canvas-token"})
	if err != nil {
		t.Fatal(err)
	}
	if account.ID != "1234567" || account.Name != "Ada Lovelace" || account.Email != "ada@school.test" {
		t.Fatalf("account = %+v", account)
	}
}

func TestCanvasRejectsAnEmptyAccountResponse(t *testing.T) {
	provider, _ := canvasTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"name":"No id"}`))
	})
	if _, err := provider.FetchAccount(context.Background(), oauth.Token{AccessToken: "t"}); err == nil {
		t.Fatal("an account without an id was accepted")
	}
	if _, err := provider.FetchAccount(context.Background(), oauth.Token{}); err == nil {
		t.Fatal("an empty access token was accepted")
	}
}

func TestCanvasListsActiveCoursesAndPages(t *testing.T) {
	var sawQuery string
	provider, _ := canvasTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/courses" {
			t.Errorf("path = %q", r.URL.Path)
		}
		sawQuery = r.URL.RawQuery
		w.Header().Set("Link", "<"+server2URL(r)+`/api/v1/courses?page=2&per_page=100>; rel="next", <`+server2URL(r)+`/api/v1/courses?page=2&per_page=100>; rel="last"`)
		_, _ = w.Write([]byte(`[
			{"id":101,"name":"Linear Algebra","course_code":"MATH 201","workflow_state":"available","html_url":"https://school.test/courses/101"},
			{"id":0,"name":"Unusable","course_code":"","workflow_state":"available","html_url":""},
			{"id":102,"name":"","course_code":"","workflow_state":"available","html_url":""}
		]`))
	})
	page, err := provider.Courses().ListCourses(context.Background(), "canvas-token", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"enrollment_state=active", "enrollment_type=student", "per_page=100", "page=1"} {
		if !strings.Contains(sawQuery, want) {
			t.Errorf("query %q is missing %q", sawQuery, want)
		}
	}
	if page.NextPageToken != "2" {
		t.Fatalf("next page = %q, want 2", page.NextPageToken)
	}
	if len(page.Courses) != 1 {
		t.Fatalf("courses = %+v", page.Courses)
	}
	course := page.Courses[0]
	if course.ID != "101" || course.Name != "Linear Algebra" || course.Section != "MATH 201" || course.State != "available" {
		t.Fatalf("course = %+v", course)
	}
	if course.AlternateLink != "https://school.test/courses/101" {
		t.Fatalf("link = %q", course.AlternateLink)
	}
}

// server2URL recovers the request origin so a Link header can be absolute, as
// Canvas sends it.
func server2URL(r *http.Request) string {
	return "https://" + r.Host
}

func TestCanvasRejectsAnUnusablePageToken(t *testing.T) {
	provider, _ := canvasTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("an unusable page token must not reach the network")
	})
	for _, token := range []string{"two", "0", "-1", "10001"} {
		if _, err := provider.Courses().ListCourses(context.Background(), "t", token); !errors.Is(err, ErrCourseQuery) {
			t.Errorf("page token %q: %v", token, err)
		}
	}
}

func TestCanvasListsAssignmentsAsPlainText(t *testing.T) {
	var sawPath, sawQuery string
	provider, _ := canvasTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		sawPath = r.URL.Path
		sawQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(`[
			{"id":9001,"course_id":101,"name":"Problem set 1","description":"<p>Solve <strong>every</strong> part.</p>","due_at":"2026-09-14T23:59:00Z","html_url":"https://school.test/assignments/9001","published":true},
			{"id":9002,"course_id":101,"name":"","description":"","due_at":"","html_url":"","published":false}
		]`))
	})
	page, err := provider.Courses().ListCoursework(context.Background(), "canvas-token", "101", "")
	if err != nil {
		t.Fatal(err)
	}
	if sawPath != "/api/v1/courses/101/assignments" {
		t.Fatalf("path = %q", sawPath)
	}
	if !strings.Contains(sawQuery, "per_page=100") || !strings.Contains(sawQuery, "page=1") {
		t.Fatalf("query = %q", sawQuery)
	}
	if len(page.Coursework) != 1 {
		t.Fatalf("coursework = %+v", page.Coursework)
	}
	work := page.Coursework[0]
	if work.Title != "Problem set 1" || work.CourseID != "101" || work.WorkType != "ASSIGNMENT" {
		t.Fatalf("work = %+v", work)
	}
	if work.Description != "Solve every part." {
		t.Fatalf("description = %q", work.Description)
	}
	if work.DueDate != "2026-09-14" || work.State != "published" {
		t.Fatalf("work = %+v", work)
	}
}

func TestCanvasRefusesAnUnsafeCourseID(t *testing.T) {
	provider, _ := canvasTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("an unsafe course id must not reach the network")
	})
	for _, id := range []string{"", "../../etc", "101/assignments", "abc", strings.Repeat("9", 21)} {
		if _, err := provider.Courses().ListCoursework(context.Background(), "t", id, ""); !errors.Is(err, ErrCourseQuery) {
			t.Errorf("course id %q: %v", id, err)
		}
	}
}

func TestCanvasMapsHTTPFailuresToCourseErrors(t *testing.T) {
	cases := []struct {
		status int
		want   error
	}{
		{http.StatusNotFound, ErrCourseNotFound},
		{http.StatusUnauthorized, ErrCourseForbidden},
		{http.StatusForbidden, ErrCourseForbidden},
		{http.StatusBadRequest, ErrCourseQuery},
	}
	for _, tc := range cases {
		provider, _ := canvasTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
		})
		if _, err := provider.Courses().ListCourses(context.Background(), "t", ""); !errors.Is(err, tc.want) {
			t.Errorf("status %d: got %v, want %v", tc.status, err, tc.want)
		}
	}
	provider, _ := canvasTestProvider(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	if _, err := provider.Courses().ListCourses(context.Background(), "t", ""); err == nil {
		t.Fatal("a 500 was treated as success")
	}
}

func TestCanvasStripsMarkupAndKeepsOnlyHttpLinks(t *testing.T) {
	if got := stripMarkup("<p>Limits &amp; continuity</p>"); got != "Limits &amp; continuity" {
		t.Fatalf("stripMarkup = %q", got)
	}
	if got := stripMarkup("no markup"); got != "no markup" {
		t.Fatalf("stripMarkup = %q", got)
	}
	if got := safeCanvasLink("javascript:alert(1)"); got != "" {
		t.Fatalf("unsafe link survived: %q", got)
	}
	if got := safeCanvasLink("https://school.test/a/1"); got != "https://school.test/a/1" {
		t.Fatalf("safe link lost: %q", got)
	}
	if got := canvasDueDate("not a date"); got != "" {
		t.Fatalf("bad date = %q", got)
	}
}


func TestCanvasGetCourseSyllabusConvertsHTMLToMarkdown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/courses/42" || r.URL.RawQuery != "include[]=syllabus_body" {
			t.Errorf("unexpected request: %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":42,"syllabus_body":"<script>alert(1)</script><h2>Week 1 &amp; 2</h2><ul><li>Limits &amp; Continuity</li><li>Derivatives</li></ul>"}`))
	}))
	defer srv.Close()

	c := newCanvasCourses(srv.URL+"/api/v1", srv.Client())
	got, err := c.GetCourseSyllabus(context.Background(), "tok", "42")
	if err != nil {
		t.Fatalf("GetCourseSyllabus: %v", err)
	}
	if strings.Contains(got, "alert") || strings.Contains(got, "<") {
		t.Fatalf("raw script or html survived: %q", got)
	}
	if !strings.Contains(got, "## Week 1 & 2") || !strings.Contains(got, "- Limits & Continuity") || !strings.Contains(got, "- Derivatives") {
		t.Fatalf("unexpected syllabus markdown: %q", got)
	}
}
