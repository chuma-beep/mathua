package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/coursemapper"
)

func postCourseMapperURL(t *testing.T, mux *http.ServeMux, token, rawURL string) *httptest.ResponseRecorder {
	t.Helper()
	payload, _ := json.Marshal(map[string]string{"url": rawURL})
	req := httptest.NewRequest(http.MethodPost, "/api/course-mapper/documents/from-url", bytes.NewReader(payload))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestCourseMapperFromURLRequiresAuthAndPlus(t *testing.T) {
	_, mux, _, token, _ := courseMapperServer(t)

	rec := postCourseMapperURL(t, mux, "", "https://example.edu/syllabus.md")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, want 401", rec.Code)
	}

	rec = postCourseMapperURL(t, mux, token, "https://example.edu/syllabus.md")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("free learner status = %d, want 403", rec.Code)
	}
}

func TestCourseMapperFromURLRejectsUnsafeLinksWithoutNetwork(t *testing.T) {
	_, mux, store, token, sid := courseMapperServer(t)
	seedPremium(t, store, sid)

	for _, raw := range []string{
		"",
		"http://example.edu/syllabus.pdf",
		"https://127.0.0.1/syllabus.pdf",
		"https://169.254.169.254/latest/meta-data/",
		"https://localhost/syllabus.pdf",
	} {
		rec := postCourseMapperURL(t, mux, token, raw)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("url %q: status = %d, want 400: %s", raw, rec.Code, rec.Body.String())
		}
	}
}

func TestCourseMapperFromURLMapsErrorsCleanly(t *testing.T) {
	srv, mux, store, token, sid := courseMapperServer(t)
	seedPremium(t, store, sid)

	srv.courseMapperURLFetch = func(_ context.Context, _ string, _ int64) (*coursemapper.FetchedDocument, error) {
		return nil, coursemapper.ErrSignInRequired
	}
	rec := postCourseMapperURL(t, mux, token, "https://docs.google.com/document/d/1234567890abcdef/edit")
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("sign-in status = %d, want 422: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(strings.ToLower(rec.Body.String()), "sign-in") {
		t.Fatalf("expected sign-in guidance, got %s", rec.Body.String())
	}

	srv.courseMapperURLFetch = func(_ context.Context, _ string, _ int64) (*coursemapper.FetchedDocument, error) {
		return nil, coursemapper.ErrDocumentTooLarge
	}
	rec = postCourseMapperURL(t, mux, token, "https://example.edu/huge.pdf")
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("too large status = %d, want 413: %s", rec.Code, rec.Body.String())
	}
}

func TestCourseMapperFromURLCreatesDocumentAndMap(t *testing.T) {
	srv, mux, store, token, sid := courseMapperServer(t)
	seedPremium(t, store, sid)

	syllabus := []byte(`# MATH 240: Linear Algebra

## Course Outline
- Week 1: Vector spaces and subspaces
- Week 2: Matrix operations and linear transformations
- Week 3: Eigenvalues and eigenvectors
`)
	var seenURL string
	srv.courseMapperURLFetch = func(_ context.Context, rawURL string, _ int64) (*coursemapper.FetchedDocument, error) {
		seenURL = rawURL
		return &coursemapper.FetchedDocument{
			Data:        syllabus,
			Filename:    "MATH 240 Linear Algebra.md",
			ContentType: "text/markdown",
			FinalURL:    rawURL,
			WasHTML:     true,
		}, nil
	}

	rec := postCourseMapperURL(t, mux, token, "https://math.example.edu/courses/math240")
	if rec.Code != http.StatusOK {
		t.Fatalf("from-url status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if seenURL != "https://math.example.edu/courses/math240" {
		t.Fatalf("fetcher saw %q", seenURL)
	}

	var res struct {
		Document struct {
			ID       string `json:"id"`
			Filename string `json:"filename"`
			Status   string `json:"status"`
		} `json:"document"`
		Map coursemapper.CourseMap `json:"map"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if res.Document.ID == "" || res.Document.Status != "extracted" {
		t.Fatalf("unexpected document: %+v", res.Document)
	}
	if res.Document.Filename != "MATH 240 Linear Algebra.md" {
		t.Fatalf("unexpected filename: %q", res.Document.Filename)
	}
	if res.Map.ID == "" || len(res.Map.Topics) < 2 {
		t.Fatalf("expected mapped topics, got %+v", res.Map)
	}
}

func TestGooglePickerPublicConfigDerivesAppIDAndNeverLeaksSecrets(t *testing.T) {
	t.Setenv("INTEGRATIONS_GOOGLE_CLIENT_ID", "123456789012-abcxyz.apps.googleusercontent.com")
	t.Setenv("INTEGRATIONS_GOOGLE_CLIENT_SECRET", "super-secret-value")
	t.Setenv("INTEGRATIONS_GOOGLE_PICKER_API_KEY", "AIzaPublicPickerKey")
	t.Setenv("INTEGRATIONS_GOOGLE_APP_ID", "")

	if got := googlePickerPublicConfig(false); got != nil {
		t.Fatalf("expected nil when integrations are inactive, got %+v", got)
	}
	got := googlePickerPublicConfig(true)
	if got == nil {
		t.Fatalf("expected picker config when integrations are active")
	}
	if got["app_id"] != "123456789012" {
		t.Fatalf("app_id = %q, want 123456789012", got["app_id"])
	}
	if got["api_key"] != "AIzaPublicPickerKey" || got["client_id"] != "123456789012-abcxyz.apps.googleusercontent.com" {
		t.Fatalf("unexpected picker config: %+v", got)
	}
	for k, v := range got {
		if strings.Contains(k, "secret") || strings.Contains(v, "super-secret-value") {
			t.Fatalf("picker config leaked secret in %s=%s", k, v)
		}
	}

	t.Setenv("INTEGRATIONS_GOOGLE_APP_ID", "999888777666")
	if override := googlePickerPublicConfig(true); override["app_id"] != "999888777666" {
		t.Fatalf("explicit app_id override = %q, want 999888777666", override["app_id"])
	}
}
