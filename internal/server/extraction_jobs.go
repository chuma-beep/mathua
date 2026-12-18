package server

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/chuma-beep/mathua/internal/audit"
	"github.com/chuma-beep/mathua/internal/extract"
	"github.com/chuma-beep/mathua/internal/extractions"
	"github.com/chuma-beep/mathua/internal/jobs"
	"github.com/chuma-beep/mathua/internal/metering"
)

// maxListedJobs bounds how many of the caller's jobs the status route reads
// before it gives up. The queue lists newest first, so a document's most recent
// run is near the front; the cap only guards against an account with a long
// history.
const maxListedJobs = 200

// extractionJobResponse is the whole surface a browser sees of a queued
// extraction. It carries no payload, owner or token.
type extractionJobResponse struct {
	JobID     string `json:"job_id"`
	Status    string `json:"status"`
	Attempts  int    `json:"attempts"`
	LastError string `json:"last_error,omitempty"`
}

// handleDocumentExtractionJob serves the background form of extraction.
//
//	POST /api/documents/{id}/extraction-job  queue a run instead of waiting
//	GET  /api/documents/{id}/extraction-job  report the newest run
//
// The inline POST /api/documents/{id}/extract route stays in place: a queue
// outage must not remove the deterministic path.
func (s *Server) handleDocumentExtractionJob(w http.ResponseWriter, r *http.Request, studentID, documentID string) {
	if s.extractions == nil {
		writeError(w, "extraction is not enabled", http.StatusNotFound)
		return
	}
	switch r.Method {
	case http.MethodPost:
		s.enqueueDocumentExtraction(w, r, studentID, documentID)
	case http.MethodGet:
		s.reportDocumentExtractionJob(w, r, studentID, documentID)
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) enqueueDocumentExtraction(w http.ResponseWriter, r *http.Request, studentID, documentID string) {
	if !s.reserveQuota(w, r, metering.MetricCourseExtractions) {
		return
	}
	if s.jobQueue == nil || !s.jobsEnabled {
		s.recordIntegrationAudit(r, studentID, "document.extract", "document", "failed", metricsOnly("reason", "queue_unavailable"))
		writeError(w, "background work is not enabled", http.StatusServiceUnavailable)
		return
	}
	job, err := s.extractions.Enqueue(r.Context(), s.jobQueue, studentID, documentID)
	if err != nil {
		status, message := extractionErrorStatus(err)
		if errors.Is(err, extractions.ErrInvalidQueue) {
			status, message = http.StatusServiceUnavailable, "background work is not enabled"
		}
		if status >= http.StatusInternalServerError {
			log.Printf("extractions: enqueue %s: %v", documentID, err)
		}
		s.recordIntegrationAudit(r, studentID, "document.extract", "document", "failed", metricsOnly("reason", extractionAuditReason(err)))
		writeError(w, message, status)
		return
	}
	s.recordIntegrationAudit(r, studentID, "document.extract", "document", "ok", metricsOnly("queued", "1"))
	writeJSONWithStatus(w, extractionJobResponse{
		JobID:    job.ID,
		Status:   job.Status,
		Attempts: job.Attempts,
	}, http.StatusAccepted)
}

// reportDocumentExtractionJob finds the newest job whose payload names this
// document. Jobs are owner-scoped by the store, so another learner's row cannot
// appear in the list at all.
func (s *Server) reportDocumentExtractionJob(w http.ResponseWriter, r *http.Request, studentID, documentID string) {
	if s.jobQueue == nil || !s.jobsEnabled {
		writeError(w, "background work is not enabled", http.StatusServiceUnavailable)
		return
	}
	if !validImportFileID(documentID) {
		writeError(w, "not found", http.StatusNotFound)
		return
	}
	stored, err := s.jobQueue.List(r.Context(), studentID, maxListedJobs)
	if err != nil {
		log.Printf("extractions: list jobs: %v", err)
		writeError(w, "could not read the background work", http.StatusInternalServerError)
		return
	}
	for _, job := range stored {
		if job == nil || job.Kind != extractions.JobKind {
			continue
		}
		if jobDocumentID(job.Payload) != documentID {
			continue
		}
		writeJSON(w, extractionJobResponse{
			JobID:     job.ID,
			Status:    job.Status,
			Attempts:  job.Attempts,
			LastError: job.LastError,
		})
		return
	}
	writeError(w, "no background run for that document", http.StatusNotFound)
}

// jobDocumentID reads the document id out of a queued payload without trusting
// it. A row that does not decode is simply not a match.
func jobDocumentID(payload []byte) string {
	if len(payload) == 0 {
		return ""
	}
	var envelope struct {
		DocumentID string `json:"document_id"`
	}
	if err := json.Unmarshal(payload, &envelope); err != nil {
		return ""
	}
	return envelope.DocumentID
}

// JobHandlers returns the worker registry for this server. The wrapper records
// the audit event, so the queue stays a transport and audit stays a server
// concern. A server without extraction returns an empty map, and a worker
// started with an empty registry cannot be built, which is why main only starts
// one when this map is non-empty.
func (s *Server) JobHandlers() map[string]jobs.Handler {
	if s.extractions == nil {
		return map[string]jobs.Handler{}
	}
	service := s.extractions
	recorder := s.audit
	return map[string]jobs.Handler{
		extractions.JobKind: func(ctx context.Context, job jobs.Job) error {
			result, err := service.Extract(ctx, job.StudentID, jobDocumentID(job.Payload), extract.Limits{})
			if recorder != nil && job.StudentID != "" {
				event := auditEventForJob(job, result, err)
				if recordErr := recorder.Record(ctx, event); recordErr != nil {
					log.Printf("audit: document.extract worker: %v", recordErr)
				}
			}
			return err
		},
	}
}

func auditEventForJob(job jobs.Job, result *extractions.Result, err error) audit.Event {
	event := audit.Event{
		StudentID:  job.StudentID,
		Action:     "document.extract",
		TargetType: "document",
		TargetID:   jobDocumentID(job.Payload),
		Outcome:    "ok",
	}
	if err != nil {
		event.Outcome = "failed"
		event.Metadata = metricsOnly("reason", extractionAuditReason(err))
		return event
	}
	if result != nil {
		event.Metadata = metricsOnly("version", strconv.Itoa(result.Extraction.Version))
	}
	return event
}
