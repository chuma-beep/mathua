package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/audit"
	"github.com/chuma-beep/mathua/internal/jobs"
	"github.com/chuma-beep/mathua/internal/storage"
)

// connectFake completes the fake provider flow so the learner has a stored
// grant the import path can download through.
func connectFake(t *testing.T, mux *http.ServeMux, token string) {
	t.Helper()
	start := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/start", token, `{"return_to":"/settings/integrations"}`)
	if start.Code != http.StatusOK {
		t.Fatalf("start: %d %s", start.Code, start.Body.String())
	}
	var started struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(start.Body.Bytes(), &started); err != nil {
		t.Fatal(err)
	}
	state := mustParseQuery(t, started.URL).Get("state")
	callback := integrationRequest(t, mux, http.MethodGet,
		"/api/integrations/fake/callback?state="+url.QueryEscape(state)+"&code=good-code", "", "")
	if callback.Code != http.StatusFound {
		t.Fatalf("callback: %d %s", callback.Code, callback.Body.String())
	}
}

// importMarkdown puts one Markdown file in the caller's library and returns its
// id.
func importMarkdown(t *testing.T, mux *http.ServeMux, drive *fakeDriveAPI, token string) string {
	t.Helper()
	drive.downloadBody = "# Week 1\n\nLimits and continuity.\n\n# Week 2\n\nDerivatives.\n"
	drive.downloadType = "text/markdown"
	rec := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/import", token,
		`{"account":"drive-account","file_id":"file-1","name":"syllabus.md"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("import: %d %s", rec.Code, rec.Body.String())
	}
	var document struct {
		ID                string `json:"id"`
		ExtractionVersion string `json:"extraction_version"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &document); err != nil {
		t.Fatal(err)
	}
	if document.ID == "" {
		t.Fatal("import returned no document id")
	}
	if document.ExtractionVersion != "" {
		t.Fatalf("a fresh import already claims an extraction version: %q", document.ExtractionVersion)
	}
	return document.ID
}

type queuedExtraction struct {
	JobID     string `json:"job_id"`
	Status    string `json:"status"`
	Attempts  int    `json:"attempts"`
	LastError string `json:"last_error"`
}

// TestExtractionJobIsQueuedAndTheWorkerCompletesIt proves the background form
// of extraction end to end: the route queues without doing the work, a repeated
// tap collapses onto the same job, the status route reports the run, and the
// worker performs the extraction and records the version.
func TestExtractionJobIsQueuedAndTheWorkerCompletesIt(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	mux, repo, drive, srv := newIntegrationTestServer(t)
	sqlite, ok := repo.(*storage.SQLiteStore)
	if !ok {
		t.Fatalf("store is %T, want *storage.SQLiteStore", repo)
	}
	alice, aliceID := integrationGuest(t, mux, sqlite)
	bob, _ := integrationGuest(t, mux, sqlite)
	connectFake(t, mux, alice)
	documentID := importMarkdown(t, mux, drive, alice)

	// Queuing must not do the work in the request.
	queued := integrationRequest(t, mux, http.MethodPost, "/api/documents/"+documentID+"/extraction-job", alice, "")
	if queued.Code != http.StatusAccepted {
		t.Fatalf("queue: %d %s", queued.Code, queued.Body.String())
	}
	var job queuedExtraction
	if err := json.Unmarshal(queued.Body.Bytes(), &job); err != nil {
		t.Fatal(err)
	}
	if job.JobID == "" || job.Status != jobs.StatusQueued {
		t.Fatalf("queued job = %+v", job)
	}
	if strings.Contains(queued.Body.String(), "access-token") || strings.Contains(queued.Body.String(), "refresh-token") {
		t.Fatalf("queue response leaked a token: %s", queued.Body.String())
	}
	latest := integrationRequest(t, mux, http.MethodGet, "/api/documents/"+documentID+"/extraction", alice, "")
	if latest.Code != http.StatusNotFound {
		t.Fatalf("extraction ran inside the queue request: %d %s", latest.Code, latest.Body.String())
	}

	// A second tap is the same job, not a second unit of work.
	again := integrationRequest(t, mux, http.MethodPost, "/api/documents/"+documentID+"/extraction-job", alice, "")
	var repeat queuedExtraction
	if err := json.Unmarshal(again.Body.Bytes(), &repeat); err != nil {
		t.Fatal(err)
	}
	if repeat.JobID != job.JobID {
		t.Fatalf("a repeated tap created a second job: %s vs %s", repeat.JobID, job.JobID)
	}

	status := integrationRequest(t, mux, http.MethodGet, "/api/documents/"+documentID+"/extraction-job", alice, "")
	if status.Code != http.StatusOK {
		t.Fatalf("status: %d %s", status.Code, status.Body.String())
	}
	var reported queuedExtraction
	if err := json.Unmarshal(status.Body.Bytes(), &reported); err != nil {
		t.Fatal(err)
	}
	if reported.JobID != job.JobID || reported.Status != jobs.StatusQueued {
		t.Fatalf("reported job = %+v", reported)
	}

	// Another learner sees neither the job nor the document.
	if rec := integrationRequest(t, mux, http.MethodGet, "/api/documents/"+documentID+"/extraction-job", bob, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant status = %d %s", rec.Code, rec.Body.String())
	}
	if rec := integrationRequest(t, mux, http.MethodPost, "/api/documents/"+documentID+"/extraction-job", bob, ""); rec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant queue = %d %s", rec.Code, rec.Body.String())
	}

	worker, err := jobs.NewWorker(sqlite.Jobs(), jobs.WorkerOptions{
		WorkerID:   "test-worker",
		Handlers:   srv.JobHandlers(),
		Lease:      time.Minute,
		JobTimeout: 30 * time.Second,
	})
	if err != nil {
		t.Fatalf("worker: %v", err)
	}
	ran, err := worker.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("run once: %v", err)
	}
	if !ran {
		t.Fatal("the worker claimed no job")
	}

	status = integrationRequest(t, mux, http.MethodGet, "/api/documents/"+documentID+"/extraction-job", alice, "")
	if err := json.Unmarshal(status.Body.Bytes(), &reported); err != nil {
		t.Fatal(err)
	}
	if reported.Status != jobs.StatusSucceeded || reported.Attempts != 1 {
		t.Fatalf("job after the worker = %+v", reported)
	}

	latest = integrationRequest(t, mux, http.MethodGet, "/api/documents/"+documentID+"/extraction", alice, "")
	if latest.Code != http.StatusOK {
		t.Fatalf("extraction after the worker: %d %s", latest.Code, latest.Body.String())
	}
	var extraction struct {
		Version   int `json:"version"`
		PageCount int `json:"page_count"`
	}
	if err := json.Unmarshal(latest.Body.Bytes(), &extraction); err != nil {
		t.Fatal(err)
	}
	if extraction.Version != 1 || extraction.PageCount != 2 {
		t.Fatalf("extraction = %+v", extraction)
	}

	// The queue route leaves one audit event and the worker leaves the version
	// event; neither carries a token or the extracted text.
	recorder, err := audit.NewRecorder(sqlite.AuditEvents())
	if err != nil {
		t.Fatalf("audit recorder: %v", err)
	}
	events, err := recorder.List(context.Background(), aliceID, 50)
	if err != nil {
		t.Fatalf("list audit: %v", err)
	}
	var queuedEvent, versionEvent bool
	for _, event := range events {
		if event.Action != "document.extract" {
			continue
		}
		if event.Metadata["queued"] == "1" {
			queuedEvent = true
		}
		if event.Metadata["version"] == "1" {
			versionEvent = true
		}
	}
	if !queuedEvent || !versionEvent {
		t.Fatalf("audit events = %+v", events)
	}
}

// TestExtractionJobRouteIsUnavailableWithoutAQueue keeps the background path
// honest: a server without a queue must say so rather than accept work nothing
// drains.
func TestExtractionJobRouteIsUnavailableWithoutAQueue(t *testing.T) {
	mux, repo, _, _ := newIntegrationTestServer(t)
	alice, _ := integrationGuest(t, mux, repo)

	anonymous := integrationRequest(t, mux, http.MethodPost, "/api/documents/abc/extraction-job", "", "")
	if anonymous.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous queue route = %d %s", anonymous.Code, anonymous.Body.String())
	}
	rec := integrationRequest(t, mux, http.MethodPost, "/api/documents/abc/extraction-job", alice, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("queue-less route = %d %s", rec.Code, rec.Body.String())
	}
}
