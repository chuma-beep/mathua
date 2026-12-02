package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/integrations"
)

// TestCanvasCoursesUseTheSharedCourseRoutes proves the course surface is
// provider-neutral: a Canvas connection lists classes through the same routes
// Classroom uses, and the response carries no token.
func TestCanvasCoursesUseTheSharedCourseRoutes(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	mux, store, api := newCourseTestServer(t, "canvas")
	alice, _ := integrationGuest(t, mux, store)

	start := integrationRequest(t, mux, http.MethodPost, "/api/integrations/canvas/start", alice, `{"return_to":"/settings/integrations"}`)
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
	callback := integrationRequest(t, mux, http.MethodGet, "/api/integrations/canvas/callback?state="+url.QueryEscape(state)+"&code=good-code", "", "")
	if callback.Code != http.StatusFound {
		t.Fatalf("callback: %d %s", callback.Code, callback.Body.String())
	}

	api.courses = []integrations.Course{{ID: "101", Name: "Linear Algebra", Section: "MATH 201"}}
	api.work = []integrations.Coursework{{ID: "9001", CourseID: "101", Title: "Problem set 1"}}

	courses := integrationRequest(t, mux, http.MethodGet, "/api/integrations/canvas/courses", alice, "")
	if courses.Code != http.StatusOK {
		t.Fatalf("courses: %d %s", courses.Code, courses.Body.String())
	}
	var page struct {
		Courses []integrations.Course `json:"courses"`
	}
	if err := json.Unmarshal(courses.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Courses) != 1 || page.Courses[0].Name != "Linear Algebra" {
		t.Fatalf("courses = %+v", page.Courses)
	}
	if api.token != "access-token" {
		t.Fatalf("adapter token = %q", api.token)
	}
	for _, secret := range []string{"access-token", "refresh-token", "good-code"} {
		if strings.Contains(courses.Body.String(), secret) {
			t.Fatalf("courses response leaked %q", secret)
		}
	}

	work := integrationRequest(t, mux, http.MethodGet, "/api/integrations/canvas/coursework?course=101", alice, "")
	if work.Code != http.StatusOK {
		t.Fatalf("coursework: %d %s", work.Code, work.Body.String())
	}
	if api.courseID != "101" {
		t.Fatalf("coursework course id = %q", api.courseID)
	}
}
