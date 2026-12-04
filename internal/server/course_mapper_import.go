package server

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/chuma-beep/mathua/internal/audit"
	"github.com/chuma-beep/mathua/internal/coursemapper"
	"github.com/chuma-beep/mathua/internal/documents"
	"github.com/chuma-beep/mathua/internal/extractions"
	"github.com/chuma-beep/mathua/internal/storage"
)

const maxCourseImportBody = 2 << 10

// handleCourseMapperImport builds a course map from a document already in the
// library and its most recent extraction. It never re-parses the file, and it
// never rewrites a map that already exists: a second import answers 409 with
// the existing map id, so a learner correction or a confirmed topic cannot be
// replaced by a new reading of the same file.
func (s *Server) handleCourseMapperImport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	if s.documents == nil || s.extractions == nil || s.courseMapperStore() == nil {
		writeError(w, "course import is not enabled", http.StatusServiceUnavailable)
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	var req struct {
		DocumentID string `json:"document_id"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCourseImportBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, "invalid request", http.StatusBadRequest)
		return
	}
	if req.DocumentID == "" {
		writeError(w, "document_id is required", http.StatusBadRequest)
		return
	}

	document, err := s.documents.Get(r.Context(), studentID, req.DocumentID)
	if err != nil {
		if errors.Is(err, documents.ErrNotFound) {
			writeError(w, "that document is not in your library", http.StatusNotFound)
			return
		}
		log.Printf("course import: read document: %v", err)
		writeError(w, "could not read the document", http.StatusInternalServerError)
		return
	}
	result, err := s.extractions.Latest(r.Context(), studentID, document.ID)
	if err != nil {
		if errors.Is(err, extractions.ErrNotFound) {
			writeError(w, "read the text of this file first", http.StatusConflict)
			return
		}
		log.Printf("course import: read extraction: %v", err)
		writeError(w, "could not read the extracted text", http.StatusInternalServerError)
		return
	}

	store := s.courseMapperStore()
	if existing, _, err := store.GetCourseMapByDocument(studentID, document.ID); err == nil && existing != nil {
		writeJSONWithStatus(w, map[string]any{
			"error":        "a course map already exists for this file",
			"map_id":       existing.ID,
			"status":       existing.Status,
			"no_overwrite": true,
		}, http.StatusConflict)
		return
	}

	src := coursemapper.Source{
		DocumentID:        document.ID,
		DocumentName:      document.Name,
		ContentType:       document.ContentType,
		ExtractionVersion: result.Extraction.Version,
		Algorithm:         result.Extraction.Algorithm,
	}
	extracted, err := coursemapper.FromExtraction(src, result.Pages)
	if err != nil {
		writeError(w, "the extracted text has no usable sections", http.StatusUnprocessableEntity)
		return
	}

	now := time.Now().UTC()
	extractedJSON, _ := json.Marshal(extracted)
	record := storage.CourseDocument{
		ID:          document.ID,
		StudentID:   studentID,
		Filename:    document.Name,
		ContentType: document.ContentType,
		SizeBytes:   document.Size,
		SHA256:      document.SHA256,
		PageCount:   result.Extraction.PageCount,
		Status:      storage.CourseDocumentImported,
		// A non-nil empty blob keeps the NOT NULL column satisfied without
		// copying the library bytes into this table.
		Original:      []byte{},
		ExtractedJSON: string(extractedJSON),
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := store.CreateCourseDocument(record); err != nil {
		// A retry after a partially finished import finds its own document row.
		existing, getErr := store.GetCourseDocument(studentID, document.ID, false)
		if getErr != nil || existing == nil {
			log.Printf("course import: store document: %v", err)
			writeError(w, "could not store the imported document", http.StatusInternalServerError)
			return
		}
	}

	if !acquireCourseMapperSlot() {
		w.Header().Set("Retry-After", "5")
		writeError(w, "course mapping is busy; try again in a moment", http.StatusServiceUnavailable)
		return
	}
	defer releaseCourseMapperSlot()

	topics, mapDiagnostics := s.mapCourseDocument(r.Context(), studentID, extracted)
	extracted.Diagnostics = mapDiagnostics
	if updatedJSON, err := json.Marshal(extracted); err == nil {
		record.ExtractedJSON = string(updatedJSON)
		_ = store.UpdateCourseDocument(record)
	}
	m := &coursemapper.CourseMap{
		ID:          newUUID(),
		DocumentID:  document.ID,
		StudentID:   studentID,
		Meta:        extracted.Meta,
		Topics:      topics,
		Status:      "draft",
		Origin:      extracted.Origin,
		EmptyReason: extracted.EmptyReason,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if m.Meta.DailyMinutes <= 0 {
		m.Meta.DailyMinutes = 30
	}
	m.Warnings = extracted.Warnings
	m.Diagnostics = mapDiagnostics
	m.NeedsOCR = extracted.NeedsOCR
	scopeTopicIDs(m)
	mapRecord, topicRecords := mapToRecords(m)
	if err := store.CreateCourseMap(mapRecord, topicRecords); err != nil {
		log.Printf("course import: create map: %v", err)
		writeError(w, "the document was imported but the course map could not be created", http.StatusInternalServerError)
		return
	}
	s.recordCourseImportAudit(r, studentID, document.ID, "ok", nil)
	writeJSONWithStatus(w, mapJSON(m), http.StatusCreated)
}

// recordCourseImportAudit records that a map was built from a library file.
// The filename is not recorded; the document id is enough to find the row the
// learner already owns.
func (s *Server) recordCourseImportAudit(r *http.Request, studentID, documentID, outcome string, metadata map[string]string) {
	if s.audit == nil || studentID == "" {
		return
	}
	if err := s.audit.Record(r.Context(), audit.Event{
		StudentID:  studentID,
		Action:     "course_map.import",
		TargetType: "document",
		TargetID:   documentID,
		Outcome:    outcome,
		Metadata:   metadata,
	}); err != nil {
		log.Printf("audit: course_map.import: %v", err)
	}
}
