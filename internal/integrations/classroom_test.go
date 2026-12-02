package integrations

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/integrations/oauth"
)

func classroomTestProvider(t *testing.T, handler http.Handler) *classroomProvider {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	provider, err := NewClassroomProvider(ClassroomConfig{
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		RedirectURL:  "https://mathua.example/api/integrations/classroom/callback",
		HTTPClient:   &http.Client{Transport: rewriteTransport{target: target}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return provider
}

func TestClassroomProviderConfigIsNarrow(t *testing.T) {
	provider, err := NewClassroomProvider(ClassroomConfig{
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		RedirectURL:  "https://mathua.example/api/integrations/classroom/callback",
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg := provider.OAuthConfig()
	if cfg.Provider != "classroom" || cfg.AuthURL != googleAuthURL || cfg.TokenURL != googleTokenURL {
		t.Fatalf("unexpected OAuth endpoints: %+v", cfg)
	}
	if !cfg.UsePKCE || cfg.ClientAuth != oauth.ClientAuthPost {
		t.Fatalf("classroom must use PKCE and client_secret_post: %+v", cfg)
	}
	if cfg.ExtraAuthParams["access_type"] != "offline" {
		t.Fatalf("classroom must request offline access: %+v", cfg.ExtraAuthParams)
	}
	var courses, work bool
	for _, scope := range cfg.Scopes {
		switch scope {
		case ClassroomCoursesRead:
			courses = true
		case ClassroomCourseworkRead:
			work = true
		case "https://www.googleapis.com/auth/classroom.courses",
			"https://www.googleapis.com/auth/classroom.coursework.students",
			"https://www.googleapis.com/auth/classroom.rosters",
			"https://www.googleapis.com/auth/drive":
			t.Fatalf("classroom requested a write or roster scope: %s", scope)
		}
	}
	if !courses || !work {
		t.Fatalf("classroom is missing its read scopes: %v", cfg.Scopes)
	}
	cfg.Scopes[0] = "mutated"
	if provider.OAuthConfig().Scopes[0] == "mutated" {
		t.Fatal("OAuthConfig exposed the provider's scope slice")
	}
	if provider.Name() != "classroom" || provider.Label() != "Google Classroom" {
		t.Fatalf("unexpected provider identity: %s / %s", provider.Name(), provider.Label())
	}
	if _, err := NewClassroomProvider(ClassroomConfig{ClientID: "id"}); err == nil {
		t.Fatal("expected an error for an incomplete registration")
	}
}

func TestClassroomFetchesAccount(t *testing.T) {
	provider := classroomTestProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth2/v2/userinfo" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer access-token" {
			t.Errorf("unexpected authorization header %q", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"google-123","email":"ada@example.com","name":"Ada Lovelace"}`))
	}))
	account, err := provider.FetchAccount(context.Background(), oauth.Token{AccessToken: "access-token"})
	if err != nil {
		t.Fatal(err)
	}
	if account.ID != "google-123" || account.Email != "ada@example.com" || account.Name != "Ada Lovelace" {
		t.Fatalf("unexpected account: %+v", account)
	}
	if _, err := provider.FetchAccount(context.Background(), oauth.Token{}); err == nil {
		t.Fatal("an empty access token was accepted")
	}
}

func TestClassroomListsActiveCourses(t *testing.T) {
	var gotPath, gotQuery, gotToken string
	provider := classroomTestProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		gotToken = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"courses":[
			{"id":"123456789","name":"Algebra I","section":"Period 2","room":"12","courseState":"ACTIVE","alternateLink":"https://classroom.google.com/c/123456789"},
			{"id":"bad id","name":"Skipped"},
			{"id":"987654321","name":""}
		],"nextPageToken":"next-token_1"}`))
	}))
	page, err := provider.Classroom().ListCourses(context.Background(), "access-token", "")
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/v1/courses" {
		t.Fatalf("path = %q", gotPath)
	}
	if !strings.Contains(gotQuery, "courseStates=ACTIVE") || !strings.Contains(gotQuery, "pageSize=100") {
		t.Fatalf("query = %q", gotQuery)
	}
	if gotToken != "Bearer access-token" {
		t.Fatalf("authorization = %q", gotToken)
	}
	if len(page.Courses) != 1 {
		t.Fatalf("courses = %+v", page.Courses)
	}
	course := page.Courses[0]
	if course.ID != "123456789" || course.Name != "Algebra I" || course.Section != "Period 2" || course.State != "ACTIVE" {
		t.Fatalf("unexpected course: %+v", course)
	}
	if page.NextPageToken != "next-token_1" {
		t.Fatalf("next token = %q", page.NextPageToken)
	}
}

func TestClassroomRejectsUnsafeTokensAndIDs(t *testing.T) {
	provider := classroomTestProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("no request should be sent for an invalid token or id")
	}))
	classroom := provider.Classroom()
	if _, err := classroom.ListCourses(context.Background(), "", ""); !errors.Is(err, ErrClassroomForbidden) {
		t.Fatalf("empty token = %v, want ErrClassroomForbidden", err)
	}
	if _, err := classroom.ListCourses(context.Background(), "t", "bad token/?x=1"); !errors.Is(err, ErrClassroomQuery) {
		t.Fatalf("bad page token = %v, want ErrClassroomQuery", err)
	}
	if _, err := classroom.ListCoursework(context.Background(), "t", "../../admin", ""); !errors.Is(err, ErrClassroomQuery) {
		t.Fatalf("bad course id = %v, want ErrClassroomQuery", err)
	}
	if _, err := classroom.ListCoursework(context.Background(), "t", "123", "%zz"); !errors.Is(err, ErrClassroomQuery) {
		t.Fatalf("bad coursework token = %v, want ErrClassroomQuery", err)
	}
}

func TestClassroomListsPublishedCoursework(t *testing.T) {
	var gotPath, gotQuery string
	provider := classroomTestProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		long := strings.Repeat("x", maxCourseworkChars+50)
		_, _ = w.Write([]byte(`{"courseWork":[
			{"id":"555","title":"Week 1 problem set","description":"` + long + `","workType":"ASSIGNMENT","state":"PUBLISHED","alternateLink":"https://classroom.google.com/w/555","dueDate":{"year":2026,"month":9,"day":14}},
			{"id":"556","title":"Reading","workType":"SHORT_ANSWER_QUESTION","state":"PUBLISHED"},
			{"id":"557","title":""}
		],"nextPageToken":"more"}`))
	}))
	page, err := provider.Classroom().ListCoursework(context.Background(), "access-token", "123456789", "")
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/v1/courses/123456789/coursework" {
		t.Fatalf("path = %q", gotPath)
	}
	if !strings.Contains(gotQuery, "courseWorkStates=PUBLISHED") {
		t.Fatalf("query = %q", gotQuery)
	}
	if len(page.Coursework) != 2 {
		t.Fatalf("coursework = %+v", page.Coursework)
	}
	first := page.Coursework[0]
	if first.ID != "555" || first.CourseID != "123456789" || first.Title != "Week 1 problem set" {
		t.Fatalf("unexpected coursework: %+v", first)
	}
	if first.DueDate != "2026-09-14" {
		t.Fatalf("due date = %q", first.DueDate)
	}
	if len([]rune(first.Description)) != maxCourseworkChars+1 {
		t.Fatalf("description was not truncated to the bound: %d runes", len([]rune(first.Description)))
	}
	if page.Coursework[1].DueDate != "" {
		t.Fatalf("missing due date became %q", page.Coursework[1].DueDate)
	}
	if page.NextPageToken != "more" {
		t.Fatalf("next token = %q", page.NextPageToken)
	}
}

func TestClassroomMapsStatusCodes(t *testing.T) {
	cases := []struct {
		status int
		want   error
	}{
		{http.StatusNotFound, ErrClassroomNotFound},
		{http.StatusUnauthorized, ErrClassroomForbidden},
		{http.StatusForbidden, ErrClassroomForbidden},
		{http.StatusBadRequest, ErrClassroomQuery},
	}
	for _, tc := range cases {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			provider := classroomTestProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
			}))
			_, err := provider.Classroom().ListCourses(context.Background(), "t", "")
			if !errors.Is(err, tc.want) {
				t.Fatalf("status %d mapped to %v, want %v", tc.status, err, tc.want)
			}
		})
	}
	provider := classroomTestProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	if _, err := provider.Classroom().ListCourses(context.Background(), "t", ""); err == nil {
		t.Fatal("a 500 was mapped to success")
	}
}
