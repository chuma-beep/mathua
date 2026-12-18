package server

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/coursemapper"
	"github.com/chuma-beep/mathua/internal/diagnostic"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/entitlements"
	"github.com/chuma-beep/mathua/internal/mastery"
	"github.com/chuma-beep/mathua/internal/metering"
	"github.com/chuma-beep/mathua/internal/scheduler"
	"github.com/chuma-beep/mathua/internal/storage"
)

// Course Mapper is a Plus capability. Every route below is behind both the
// authenticated learner boundary and the course_mapper entitlement, including
// upload, extraction, mapping, diagnostic start and plan writes.
//
// The uploaded document is private to its owner. Original bytes live in the
// owner's row, no download URL is exposed, and every read and write filters by
// the authenticated student id. Extracted text is untrusted content; it is
// never executed and never used as instructions to the server.

const (
	defaultCourseMapperMaxBytes        = 64 << 20
	defaultCourseMapperMaxPages        = 200
	courseMapperMaxStoredOriginalBytes = 10 << 20
)

func (s *Server) courseMapperStore() storage.CourseMapperStore {
	if provider, ok := s.repo.(interface {
		CourseMapper() storage.CourseMapperStore
	}); ok {
		return provider.CourseMapper()
	}
	return nil
}

func courseMapperMaxBytes() int64 {
	n := int64(defaultCourseMapperMaxBytes)
	if raw := strings.TrimSpace(os.Getenv("MATHUA_COURSE_MAPPER_MAX_BYTES")); raw != "" {
		if v, err := strconv.ParseInt(raw, 10, 64); err == nil && v >= 1<<20 && v <= coursemapper.MaxDocumentBytes {
			n = v
		}
	}
	return n
}

func courseMapperMaxPages() int {
	n := defaultCourseMapperMaxPages
	if raw := strings.TrimSpace(os.Getenv("MATHUA_COURSE_MAPPER_MAX_PAGES")); raw != "" {
		if v, err := strconv.Atoi(raw); err == nil && v >= 1 && v <= 500 {
			n = v
		}
	}
	return n
}

// courseMapperExtractError turns parser internals into a bounded, learner-facing
// message. The same message is stored on a failed document.
func courseMapperExtractError(err error) string {
	if err == nil {
		return ""
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "encrypted"):
		return "The PDF is encrypted. Upload an unlocked copy."
	case strings.Contains(msg, "macro"):
		return "Macro-enabled documents are not supported."
	case strings.Contains(msg, "larger than"):
		return "The document is too large for the configured limit."
	case strings.Contains(msg, "no text"):
		return "No text could be extracted. This looks like a scan, so OCR is required; upload a text PDF or DOCX."
	case strings.Contains(msg, "no mathematical course topics"):
		return "The document was read but no mathematical topics were found. Check that it is a course syllabus."
	case strings.Contains(msg, "no pages"):
		return "The PDF has no pages."
	case strings.Contains(msg, "unsupported"):
		if detail := strings.TrimSpace(strings.TrimPrefix(err.Error(), coursemapper.ErrUnsupportedDocument.Error()+":")); detail != "" && detail != err.Error() {
			return "Unsupported document type: " + detail + "."
		}
		return "Only PDF, DOCX, Markdown and plain text documents are supported."
	case strings.Contains(msg, "docx") || strings.Contains(msg, "zip") || strings.Contains(msg, "archive"):
		return "The DOCX could not be read."
	default:
		return "The document could not be read."
	}
}

// handleCourseMapper routes the Course Mapper subtree. The middleware around
// this handler already authenticated the learner and checked the capability.
func (s *Server) handleCourseMapper(w http.ResponseWriter, r *http.Request) {
	// Course maps, plans and diagnostics are learner-private. Every response,
	// including writes, must stay out of shared caches.
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	if s.courseMapperStore() == nil {
		writeError(w, "course mapper storage is unavailable", http.StatusServiceUnavailable)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/course-mapper"), "/")
	if rest == "" {
		s.handleCourseMapperList(w, r, studentID)
		return
	}
	parts := strings.Split(rest, "/")
	switch {
	case len(parts) == 1 && parts[0] == "documents":
		s.handleCourseMapperDocuments(w, r, studentID)
	case len(parts) == 2 && parts[0] == "documents" && parts[1] == "from-url":
		s.handleCourseMapperFromURL(w, r, studentID)
	case len(parts) == 1 && parts[0] == "import-course":
		s.handleCourseMapperImportCourse(w, r, studentID)
	case len(parts) == 2 && parts[0] == "documents":
		s.handleCourseMapperDocument(w, r, studentID, parts[1])
	case len(parts) == 3 && parts[0] == "documents" && parts[2] == "retry":
		s.handleCourseMapperRetry(w, r, studentID, parts[1])
	case len(parts) == 2 && parts[0] == "maps":
		s.handleCourseMapperMap(w, r, studentID, parts[1])
	case len(parts) == 3 && parts[0] == "maps":
		switch parts[2] {
		case "confirm":
			s.handleCourseMapperConfirm(w, r, studentID, parts[1])
		case "diagnostic":
			s.handleCourseMapperDiagnostic(w, r, studentID, parts[1])
		case "suggest":
			s.handleCourseMapperSuggest(w, r, studentID, parts[1])
		case "resolve-unplaced":
			s.handleCourseMapperResolveUnplaced(w, r, studentID, parts[1])
		case "audit-ai":
			s.handleCourseMapperAuditAI(w, r, studentID, parts[1])
		case "reanalyze":
			s.handleCourseMapperReanalyze(w, r, studentID, parts[1])
		case "plan":
			s.handleCourseMapperPlan(w, r, studentID, parts[1])
		case "dashboard":
			s.handleCourseMapperDashboard(w, r, studentID, parts[1])
		case "revisions":
			s.handleCourseMapperRevisions(w, r, studentID, parts[1])
		case "topics":
			s.handleCourseMapperAddTopic(w, r, studentID, parts[1])
		default:
			writeError(w, "not found", http.StatusNotFound)
		}
	case len(parts) == 5 && parts[0] == "maps" && parts[2] == "topics" && parts[4] == "suggestion":
		s.handleCourseMapperAcceptSuggestion(w, r, studentID, parts[1], parts[3])
	default:
		writeError(w, "not found", http.StatusNotFound)
	}
}

func (s *Server) handleCourseMapperList(w http.ResponseWriter, r *http.Request, studentID string) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	store := s.courseMapperStore()
	docs, err := store.ListCourseDocuments(studentID)
	if err != nil {
		writeError(w, "could not list course documents", http.StatusInternalServerError)
		return
	}
	maps, err := store.ListCourseMaps(studentID)
	if err != nil {
		writeError(w, "could not list course maps", http.StatusInternalServerError)
		return
	}
	summaries, _ := store.ListCourseMapTopicSummaries(studentID)
	snapshots, _ := s.eng.LearnerSnapshots(studentID)
	now := time.Now().UTC()
	outDocs := make([]map[string]any, 0, len(docs))
	for _, d := range docs {
		outDocs = append(outDocs, documentJSON(d))
	}
	outMaps := make([]map[string]any, 0, len(maps))
	for _, m := range maps {
		outMaps = append(outMaps, mapHeaderJSON(m, summaries[m.ID], snapshots, now))
	}
	writeJSON(w, map[string]any{
		"documents": outDocs,
		"maps":      outMaps,
		"limits": map[string]any{
			"max_bytes": courseMapperMaxBytes(),
			"max_pages": courseMapperMaxPages(),
		},
	})
}

func (s *Server) handleCourseMapperDocuments(w http.ResponseWriter, r *http.Request, studentID string) {
	switch r.Method {
	case http.MethodGet:
		s.handleCourseMapperList(w, r, studentID)
	case http.MethodPost:
		s.handleCourseMapperUpload(w, r, studentID)
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleCourseMapperUpload(w http.ResponseWriter, r *http.Request, studentID string) {
	if !s.reserveQuota(w, r, metering.MetricCourseUploads) {
		return
	}
	maxBytes := courseMapperMaxBytes()
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes+(1<<20))
	if err := r.ParseMultipartForm(maxBytes + (1 << 20)); err != nil {
		writeError(w, "the upload is too large or malformed", http.StatusBadRequest)
		return
	}
	file, header, err := r.FormFile("document")
	if err != nil {
		writeError(w, "choose a PDF, DOCX, Markdown or plain text file", http.StatusBadRequest)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		writeError(w, "could not read the upload", http.StatusBadRequest)
		return
	}
	if len(data) == 0 {
		writeError(w, "the upload is empty", http.StatusBadRequest)
		return
	}
	if int64(len(data)) > maxBytes {
		writeError(w, fmt.Sprintf("the upload is larger than %d bytes", maxBytes), http.StatusRequestEntityTooLarge)
		return
	}
	filename := cleanUploadName(header.Filename)
	if filename == "" {
		writeError(w, "the upload needs a filename", http.StatusBadRequest)
		return
	}
	s.ingestCourseDocumentBytes(w, r, studentID, filename, data)
}

func (s *Server) ingestCourseDocumentBytes(w http.ResponseWriter, r *http.Request, studentID, filename string, data []byte) {
	now := time.Now().UTC()
	sum := sha256.Sum256(data)
	documentID := newUUID()
	if !acquireCourseMapperSlot() {
		// Parsing and mapping are the expensive part. One document at a time
		// per slot keeps a queue of uploads from starving the process.
		w.Header().Set("Retry-After", "5")
		writeError(w, "course mapping is busy; try again in a moment", http.StatusServiceUnavailable)
		return
	}
	defer releaseCourseMapperSlot()
	storedOriginal := data
	if len(storedOriginal) > courseMapperMaxStoredOriginalBytes {
		storedOriginal = []byte{}
	}
	doc, contentType, err := coursemapper.Extract(data, courseMapperMaxPages())
	if err != nil {
		// Keep small originals so the learner can retry after a transient parse
		// problem. Larger files skip raw blob persistence in SQL to avoid row
		// bloat. Only the bounded message leaves the server; parser internals
		// stay internal.
		safeError := courseMapperExtractError(err)
		record := storage.CourseDocument{
			ID:          documentID,
			StudentID:   studentID,
			Filename:    filename,
			ContentType: "",
			SizeBytes:   int64(len(data)),
			SHA256:      hex.EncodeToString(sum[:]),
			Status:      "failed",
			Error:       safeError,
			Original:    storedOriginal,
			CreatedAt:   now,
			UpdatedAt:   now,
		}
		_ = s.courseMapperStore().CreateCourseDocument(record)
		w.WriteHeader(http.StatusUnprocessableEntity)
		writeJSON(w, map[string]any{"error": safeError, "document": documentJSON(record)})
		return
	}
	// The extraction is immutable. The editable map is a separate row.
	extractedJSON, _ := json.Marshal(doc)
	record := storage.CourseDocument{
		ID:            documentID,
		StudentID:     studentID,
		Filename:      filename,
		ContentType:   contentType,
		SizeBytes:     int64(len(data)),
		SHA256:        hex.EncodeToString(sum[:]),
		PageCount:     doc.PageCount,
		Status:        "extracted",
		Original:      storedOriginal,
		ExtractedJSON: string(extractedJSON),
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	store := s.courseMapperStore()
	if err := store.CreateCourseDocument(record); err != nil {
		writeError(w, "could not store the course document", http.StatusInternalServerError)
		return
	}
	topics, mapDiagnostics := s.mapCourseDocument(r.Context(), studentID, doc)
	// Refresh stored extraction diagnostics/origin after Direction B mentions scan.
	doc.Diagnostics = mapDiagnostics
	if updatedExtractedJSON, err := json.Marshal(doc); err == nil {
		record.ExtractedJSON = string(updatedExtractedJSON)
		_ = store.UpdateCourseDocument(record)
	}
	m := &coursemapper.CourseMap{
		ID:          newUUID(),
		DocumentID:  documentID,
		StudentID:   studentID,
		Meta:        doc.Meta,
		Topics:      topics,
		Status:      "draft",
		Origin:      doc.Origin,
		EmptyReason: doc.EmptyReason,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if m.Meta.DailyMinutes <= 0 {
		m.Meta.DailyMinutes = 30
	}
	m.Warnings = doc.Warnings
	m.Diagnostics = mapDiagnostics
	m.NeedsOCR = doc.NeedsOCR
	scopeTopicIDs(m)
	mapRecord, topicRecords := mapToRecords(m)
	if err := store.CreateCourseMap(mapRecord, topicRecords); err != nil {
		// The document is already stored and can be retried. Do not pretend the
		// map exists.
		writeError(w, "the document was stored but the course map could not be created", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{
		"document": documentJSON(record),
		"map":      mapJSON(m),
	})
}

func (s *Server) handleCourseMapperDocument(w http.ResponseWriter, r *http.Request, studentID, id string) {
	store := s.courseMapperStore()
	switch r.Method {
	case http.MethodGet:
		doc, err := store.GetCourseDocument(studentID, id, false)
		if err != nil {
			writeError(w, "could not read the course document", http.StatusInternalServerError)
			return
		}
		if doc == nil {
			writeError(w, "course document not found", http.StatusNotFound)
			return
		}
		m, topics, err := store.GetCourseMapByDocument(studentID, id)
		if err != nil {
			writeError(w, "could not read the course map", http.StatusInternalServerError)
			return
		}
		out := map[string]any{"document": documentJSON(*doc)}
		if m != nil {
			out["map"] = mapFromRecords(m, topics)
		}
		writeJSON(w, out)
	case http.MethodDelete:
		ok, err := store.DeleteCourseDocument(studentID, id)
		if err != nil {
			writeError(w, "could not delete the course document", http.StatusInternalServerError)
			return
		}
		if !ok {
			writeError(w, "course document not found", http.StatusNotFound)
			return
		}
		writeJSON(w, map[string]any{"deleted": true})
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleCourseMapperRetry(w http.ResponseWriter, r *http.Request, studentID, id string) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	store := s.courseMapperStore()
	doc, err := store.GetCourseDocument(studentID, id, true)
	if err != nil {
		writeError(w, "could not read the course document", http.StatusInternalServerError)
		return
	}
	if doc == nil {
		writeError(w, "course document not found", http.StatusNotFound)
		return
	}
	if doc.Status != "failed" {
		writeError(w, "only a failed extraction can be retried; edit the map instead", http.StatusConflict)
		return
	}
	if len(doc.Original) == 0 {
		writeError(w, "the original file was too large to keep on file; upload it again to retry", http.StatusConflict)
		return
	}
	if !acquireCourseMapperSlot() {
		w.Header().Set("Retry-After", "5")
		writeError(w, "course mapping is busy; try again in a moment", http.StatusServiceUnavailable)
		return
	}
	defer releaseCourseMapperSlot()
	extracted, contentType, err := coursemapper.Extract(doc.Original, courseMapperMaxPages())
	if err != nil {
		writeError(w, courseMapperExtractError(err), http.StatusUnprocessableEntity)
		return
	}
	doc.ContentType = contentType
	doc.PageCount = extracted.PageCount
	doc.Status = "extracted"
	doc.Error = ""
	extractedJSON, _ := json.Marshal(extracted)
	doc.ExtractedJSON = string(extractedJSON)
	if err := store.UpdateCourseDocument(*doc); err != nil {
		writeError(w, "could not update the course document", http.StatusInternalServerError)
		return
	}
	topics, mapDiagnostics := s.mapCourseDocument(r.Context(), studentID, extracted)
	extracted.Diagnostics = mapDiagnostics
	if updatedExtractedJSON, err := json.Marshal(extracted); err == nil {
		doc.ExtractedJSON = string(updatedExtractedJSON)
		_ = store.UpdateCourseDocument(*doc)
	}
	if existing, _, err := store.GetCourseMapByDocument(studentID, id); err == nil && existing != nil {
		m := &coursemapper.CourseMap{
			ID:          existing.ID,
			DocumentID:  existing.DocumentID,
			StudentID:   studentID,
			Meta:        extracted.Meta,
			Topics:      topics,
			Status:      "draft",
			Origin:      extracted.Origin,
			EmptyReason: extracted.EmptyReason,
		}
		if m.Meta.DailyMinutes <= 0 {
			m.Meta.DailyMinutes = existing.DailyMinutes
		}
		m.Warnings = extracted.Warnings
		m.Diagnostics = mapDiagnostics
		m.NeedsOCR = extracted.NeedsOCR
		scopeTopicIDs(m)
		rec, trs := mapToRecords(m)
		rec.CreatedAt = existing.CreatedAt
		if err := store.UpdateCourseMap(rec, trs); err != nil {
			writeError(w, "could not update the course map", http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{"document": documentJSON(*doc), "map": mapJSON(m)})
		return
	}
	m := &coursemapper.CourseMap{
		ID:          newUUID(),
		DocumentID:  id,
		StudentID:   studentID,
		Meta:        extracted.Meta,
		Topics:      topics,
		Status:      "draft",
		Origin:      extracted.Origin,
		EmptyReason: extracted.EmptyReason,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
		Warnings:    extracted.Warnings,
		Diagnostics: mapDiagnostics,
		NeedsOCR:    extracted.NeedsOCR,
	}
	scopeTopicIDs(m)
	rec, trs := mapToRecords(m)
	if err := store.CreateCourseMap(rec, trs); err != nil {
		writeError(w, "could not create the course map", http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]any{"document": documentJSON(*doc), "map": mapJSON(m)})
}

func (s *Server) handleCourseMapperMap(w http.ResponseWriter, r *http.Request, studentID, id string) {
	store := s.courseMapperStore()
	switch r.Method {
	case http.MethodGet:
		m, topics, err := store.GetCourseMap(studentID, id)
		if err != nil {
			writeError(w, "could not read the course map", http.StatusInternalServerError)
			return
		}
		if m == nil {
			writeError(w, "course map not found", http.StatusNotFound)
			return
		}
		cmap := mapFromRecords(m, topics)
		if doc, err := store.GetCourseDocument(studentID, m.DocumentID, false); err == nil {
			applyExtraction(&cmap, doc)
		}
		writeJSON(w, cmap)
	case http.MethodPut:
		s.handleCourseMapperUpdate(w, r, studentID, id)
	case http.MethodDelete:
		ok, err := store.DeleteCourseMap(studentID, id)
		if err != nil {
			writeError(w, "could not delete the course map", http.StatusInternalServerError)
			return
		}
		if !ok {
			writeError(w, "course map not found", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleCourseMapperUpdate(w http.ResponseWriter, r *http.Request, studentID, id string) {
	var req struct {
		Meta         *coursemapper.CourseMeta `json:"meta"`
		DailyMinutes int                      `json:"daily_minutes"`
		Topics       []coursemapper.Topic     `json:"topics"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, "invalid request", http.StatusBadRequest)
		return
	}
	store := s.courseMapperStore()
	existing, _, err := store.GetCourseMap(studentID, id)
	if err != nil {
		writeError(w, "could not read the course map", http.StatusInternalServerError)
		return
	}
	if existing == nil {
		writeError(w, "course map not found", http.StatusNotFound)
		return
	}
	meta := coursemapper.CourseMeta{}
	if existing.MetaJSON != "" {
		_ = json.Unmarshal([]byte(existing.MetaJSON), &meta)
	}
	if req.Meta != nil {
		meta = *req.Meta
	}
	if req.DailyMinutes >= 15 && req.DailyMinutes <= 240 {
		meta.DailyMinutes = req.DailyMinutes
	}
	if meta.DailyMinutes <= 0 {
		meta.DailyMinutes = existing.DailyMinutes
	}
	if meta.DailyMinutes <= 0 {
		meta.DailyMinutes = 30
	}
	topics, err := s.normaliseCourseTopics(req.Topics)
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}
	if len(topics) == 0 {
		writeError(w, "the course map needs at least one topic", http.StatusBadRequest)
		return
	}
	existingOrigin, existingEmptyReason := unpackMapOrigin(existing.MetaJSON)
	m := &coursemapper.CourseMap{
		ID:          existing.ID,
		DocumentID:  existing.DocumentID,
		StudentID:   studentID,
		Meta:        meta,
		Topics:      topics,
		Status:      "draft",
		Origin:      existingOrigin,
		EmptyReason: existingEmptyReason,
		CreatedAt:   existing.CreatedAt,
		UpdatedAt:   time.Now().UTC(),
	}
	if len(topics) > 0 && m.Origin == coursemapper.OriginEmpty {
		m.EmptyReason = ""
	}
	if doc, err := store.GetCourseDocument(studentID, existing.DocumentID, false); err == nil {
		applyExtraction(m, doc)
	}
	scopeTopicIDs(m)
	rec, trs := mapToRecords(m)
	rec.CreatedAt = existing.CreatedAt
	rec.ConfirmedAt = nil
	if err := store.UpdateCourseMap(rec, trs); err != nil {
		writeError(w, "could not save the course map", http.StatusInternalServerError)
		return
	}
	writeJSON(w, mapJSON(m))
}

func (s *Server) handleCourseMapperConfirm(w http.ResponseWriter, r *http.Request, studentID, id string) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	store := s.courseMapperStore()
	m, topics, err := store.GetCourseMap(studentID, id)
	if err != nil {
		writeError(w, "could not read the course map", http.StatusInternalServerError)
		return
	}
	if m == nil {
		writeError(w, "course map not found", http.StatusNotFound)
		return
	}
	if len(topics) == 0 {
		writeError(w, "the course map has no topics", http.StatusBadRequest)
		return
	}
	// Confirming the map places the mappings the mapper is confident about.
	// A low-confidence suggestion is not silently confirmed: the storage
	// update below leaves it suggested, so it stays out of the diagnostic and
	// the plan until the learner confirms it explicitly.
	now := time.Now().UTC()
	if err := store.ConfirmCourseMap(studentID, id, now); err != nil {
		writeError(w, "could not confirm the course map", http.StatusInternalServerError)
		return
	}
	updated, updatedTopics, err := store.GetCourseMap(studentID, id)
	if err != nil || updated == nil {
		writeError(w, "could not read the confirmed course map", http.StatusInternalServerError)
		return
	}
	cmap := mapFromRecords(updated, updatedTopics)
	if doc, err := store.GetCourseDocument(studentID, updated.DocumentID, false); err == nil {
		applyExtraction(&cmap, doc)
	}
	writeJSON(w, cmap)
}

// POST /api/course-mapper/maps/{id}/topics/{topicID}/suggestion (R10.6).
// Applies one learner-chosen rescue candidate to an unplaced topic without
// confirming it (Invariant I1 and I2).
func (s *Server) handleCourseMapperAcceptSuggestion(w http.ResponseWriter, r *http.Request, studentID, mapID, topicID string) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ConceptID string `json:"concept_id"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, "invalid request", http.StatusBadRequest)
		return
	}
	conceptID := strings.TrimSpace(req.ConceptID)
	if conceptID == "" {
		writeError(w, "concept_id is required", http.StatusBadRequest)
		return
	}
	dag := s.eng.GetDAG()
	c := dag.Concept(conceptID)
	if c == nil {
		writeError(w, "unknown concept_id", http.StatusBadRequest)
		return
	}
	store := s.courseMapperStore()
	m, topics, err := store.GetCourseMap(studentID, mapID)
	if err != nil {
		writeError(w, "could not read the course map", http.StatusInternalServerError)
		return
	}
	if m == nil {
		writeError(w, "course map not found", http.StatusNotFound)
		return
	}
	foundID := ""
	for _, tp := range topics {
		if tp.ID == topicID || tp.ID == mapID+":"+topicID {
			foundID = tp.ID
			break
		}
	}
	if foundID == "" {
		writeError(w, "topic not found", http.StatusNotFound)
		return
	}
	now := time.Now().UTC()
	patch := storage.CourseTopicRecord{
		ConceptID:         c.ID,
		ConceptLabel:      c.Label,
		KPOrdinals:        "[]",
		Confidence:        string(coursemapper.ConfidenceMedium),
		Rationale:         fmt.Sprintf("Learner accepted suggested concept %q.", c.Label),
		Status:            string(coursemapper.TopicSuggested),
		StudentConfirmed:  false,
		DirectPrereqs:     storage.JSONList(directConceptIDs(c.Prerequisites)),
		TransitivePrereqs: storage.JSONList(transitiveConceptIDs(dag, c.ID)),
	}
	if err := store.AcceptCourseTopicSuggestion(studentID, mapID, foundID, patch, now); err != nil {
		writeError(w, "could not apply the suggestion", http.StatusInternalServerError)
		return
	}
	updated, updatedTopics, err := store.GetCourseMap(studentID, mapID)
	if err != nil || updated == nil {
		writeError(w, "could not read the updated course map", http.StatusInternalServerError)
		return
	}
	cmap := mapFromRecords(updated, updatedTopics)
	if doc, err := store.GetCourseDocument(studentID, updated.DocumentID, false); err == nil {
		applyExtraction(&cmap, doc)
	}
	writeJSON(w, mapJSON(&cmap))
}

// POST /api/course-mapper/maps/{id}/topics (R10.7).
// Appends a manual topic to a map, including an empty draft map.
func (s *Server) handleCourseMapperAddTopic(w http.ResponseWriter, r *http.Request, studentID, mapID string) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req coursemapper.Topic
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, "invalid request", http.StatusBadRequest)
		return
	}
	store := s.courseMapperStore()
	existing, existingTopics, err := store.GetCourseMap(studentID, mapID)
	if err != nil {
		writeError(w, "could not read the course map", http.StatusInternalServerError)
		return
	}
	if existing == nil {
		writeError(w, "course map not found", http.StatusNotFound)
		return
	}
	cmap := mapFromRecords(existing, existingTopics)
	if req.ID == "" {
		req.ID = "manual-" + newUUID()
	}
	combined := append(append([]coursemapper.Topic(nil), cmap.Topics...), req)
	normalised, err := s.normaliseCourseTopics(combined)
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}
	cmap.Topics = normalised
	cmap.Status = "draft"
	cmap.UpdatedAt = time.Now().UTC()
	cmap.ConfirmedAt = nil
	if len(cmap.Topics) > 0 && cmap.Origin == coursemapper.OriginEmpty {
		cmap.EmptyReason = ""
	}
	if doc, err := store.GetCourseDocument(studentID, existing.DocumentID, false); err == nil {
		applyExtraction(&cmap, doc)
	}
	scopeTopicIDs(&cmap)
	rec, trs := mapToRecords(&cmap)
	rec.CreatedAt = existing.CreatedAt
	rec.ConfirmedAt = nil
	if err := store.UpdateCourseMap(rec, trs); err != nil {
		writeError(w, "could not save the course map", http.StatusInternalServerError)
		return
	}
	writeJSONWithStatus(w, mapJSON(&cmap), http.StatusCreated)
}

func (s *Server) handleCourseMapperDiagnostic(w http.ResponseWriter, r *http.Request, studentID, id string) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	store := s.courseMapperStore()
	m, topics, err := store.GetCourseMap(studentID, id)
	if err != nil {
		writeError(w, "could not read the course map", http.StatusInternalServerError)
		return
	}
	if m == nil {
		writeError(w, "course map not found", http.StatusNotFound)
		return
	}
	if m.Status != "confirmed" {
		writeError(w, "confirm the course map before starting the diagnostic", http.StatusConflict)
		return
	}
	// Reuse an active diagnostic reference for this exact map. A repeated
	// start must not create a second live session and a second association.
	if existing, err := store.GetCourseDiagnostic(studentID, id); err == nil && existing != nil && existing.Status == "started" {
		if session := s.loadDiagnosticSession(existing.SessionID); session != nil {
			if s.eng.IsDiagnosticComplete(session) {
				writeJSON(w, map[string]any{
					"session_id": existing.SessionID,
					"map_id":     id,
					"done":       true,
					"progress":   s.eng.DiagnosticProgress(session),
				})
				return
			}
			if payload := s.courseMapperDiagnosticPayload(session, id); payload != nil {
				writeJSON(w, payload)
				return
			}
		}
	}
	conceptIDs := courseConcepts(mapFromRecords(m, topics).Topics, s.eng.GetDAG())
	if len(conceptIDs) == 0 {
		writeError(w, "the course map has no mapped concepts", http.StatusBadRequest)
		return
	}
	conceptIDs = withPrerequisiteConcepts(s.eng.GetDAG(), conceptIDs)
	snapshots, err := s.eng.LearnerSnapshots(studentID)
	if err != nil {
		writeError(w, "could not read the learner's evidence", http.StatusInternalServerError)
		return
	}
	scope := diagnosticScope(conceptIDs, snapshots, time.Now().UTC())
	if len(scope) == 0 {
		scope = conceptIDs
	}
	session, question, err := s.eng.StartGoalDiagnostic(studentID, scope)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	session.ID = newUUID()
	session.StudentID = studentID
	s.mu.Lock()
	s.diagSessions[session.ID] = session
	s.diagCreated[session.ID] = time.Now()
	s.mu.Unlock()
	s.persistDiagnosticSession(session)
	diag := storage.CourseDiagnosticRecord{
		ID:        newUUID(),
		MapID:     id,
		StudentID: studentID,
		SessionID: session.ID,
		Status:    "started",
		CreatedAt: time.Now().UTC(),
	}
	if err := store.SaveCourseDiagnostic(diag); err != nil {
		// The diagnostic is usable even if the reference fails; the learner can
		// still finish it. Do not strand the run.
	}
	prog := s.eng.DiagnosticProgress(session)
	if question == nil {
		writeJSON(w, map[string]any{"session_id": session.ID, "map_id": id, "done": true, "progress": prog})
		return
	}
	payload := s.withAnswerFormat(map[string]any{
		"session_id":   session.ID,
		"map_id":       id,
		"concept_id":   question.ConceptID,
		"concept_name": question.ConceptName,
		"question":     question.Question,
		"grading_type": s.gradingTypeOf(question.ConceptID),
		"progress":     prog,
	}, question.ConceptID)
	if question.Proof != nil {
		payload["proof"] = question.Proof
	}
	writeJSON(w, payload)
}

func (s *Server) courseMapperDiagnosticPayload(session *diagnostic.Session, mapID string) map[string]any {
	if session == nil {
		return nil
	}
	session.Lock()
	prob := session.LastProblem
	cid := session.LastConceptID
	name := session.LastConceptName
	session.Unlock()
	if prob == nil || cid == "" {
		return nil
	}
	s.mu.Lock()
	s.diagCreated[session.ID] = time.Now()
	s.mu.Unlock()
	payload := s.withAnswerFormat(map[string]any{
		"session_id":   session.ID,
		"map_id":       mapID,
		"done":         false,
		"concept_id":   cid,
		"concept_name": name,
		"question":     prob.Question,
		"grading_type": s.gradingTypeOf(cid),
		"progress":     s.eng.DiagnosticProgress(session),
	}, cid)
	if p := engine.PublicProofPayload(prob.Answer); p != nil {
		payload["proof"] = p
	}
	return payload
}

func (s *Server) handleCourseMapperPlan(w http.ResponseWriter, r *http.Request, studentID, id string) {
	store := s.courseMapperStore()
	switch r.Method {
	case http.MethodGet:
		p, items, err := store.GetCoursePlan(studentID, id)
		if err != nil {
			writeError(w, "could not read the study plan", http.StatusInternalServerError)
			return
		}
		if p == nil {
			writeError(w, "no study plan exists for this course map", http.StatusNotFound)
			return
		}
		m, topics, err := store.GetCourseMap(studentID, id)
		if err != nil || m == nil {
			writeError(w, "could not read the course map", http.StatusInternalServerError)
			return
		}
		plan := planFromRecords(p, items)
		writeJSON(w, s.courseMapperPlanWithProgress(studentID, m, topics, &plan, time.Now().UTC(), courseMapperToday(r.URL.Query().Get("today"))))
	case http.MethodPost:
		s.handleCourseMapperBuildPlan(w, r, studentID, id)
	default:
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func courseMapperToday(raw string) string {
	if t, err := time.Parse("2006-01-02", strings.TrimSpace(raw)); err == nil {
		return t.Format("2006-01-02")
	}
	return time.Now().UTC().Format("2006-01-02")
}

func courseMapperIdempotencyKey(raw string) (string, error) {
	key := strings.TrimSpace(raw)
	if key == "" {
		return newUUID(), nil
	}
	if len(key) > 128 {
		return "", fmt.Errorf("idempotency_key is too long")
	}
	for _, r := range key {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' || r == ':' {
			continue
		}
		return "", fmt.Errorf("idempotency_key contains an unsupported character")
	}
	return key, nil
}

func (s *Server) handleCourseMapperBuildPlan(w http.ResponseWriter, r *http.Request, studentID, id string) {
	var req struct {
		DailyMinutes   int    `json:"daily_minutes"`
		ExamDate       string `json:"exam_date"`
		SessionID      string `json:"session_id"`
		Reason         string `json:"reason"`
		IdempotencyKey string `json:"idempotency_key"`
		Today          string `json:"today"`
	}
	if err := decodeJSON(w, r, &req); err != nil && err != io.EOF {
		writeError(w, "invalid request", http.StatusBadRequest)
		return
	}
	store := s.courseMapperStore()
	m, topics, err := store.GetCourseMap(studentID, id)
	if err != nil {
		writeError(w, "could not read the course map", http.StatusInternalServerError)
		return
	}
	if m == nil {
		writeError(w, "course map not found", http.StatusNotFound)
		return
	}
	if m.Status != "confirmed" {
		writeError(w, "confirm the course map before building a plan", http.StatusConflict)
		return
	}
	now := time.Now().UTC()
	today := courseMapperToday(req.Today)
	key, err := courseMapperIdempotencyKey(req.IdempotencyKey)
	if err != nil {
		writeError(w, err.Error(), http.StatusBadRequest)
		return
	}

	meta := coursemapper.CourseMeta{}
	if m.MetaJSON != "" {
		_ = json.Unmarshal([]byte(m.MetaJSON), &meta)
	}
	examDate, err := coursemapper.NormalizeExamDate(strings.TrimSpace(req.ExamDate))
	if err != nil {
		writeError(w, "exam_date must be YYYY-MM-DD or a recognised date", http.StatusBadRequest)
		return
	}
	if examDate == "" {
		examDate, _ = coursemapper.NormalizeExamDate(strings.TrimSpace(meta.ExamDate.Value))
	}
	daily := req.DailyMinutes
	if daily < 15 || daily > 240 {
		daily = m.DailyMinutes
	}
	if daily < 15 {
		daily = 30
	}

	sessionID := strings.TrimSpace(req.SessionID)

	// A retry of the same logical request must return the plan that already
	// exists. This check runs before applying a diagnostic again. A different
	// diagnostic session changes placement and therefore plan inputs, so it is
	// part of the request identity.
	if existing, existingItems, err := store.GetCoursePlanByIdempotencyKey(studentID, id, key); err != nil {
		writeError(w, "could not read the existing study plan", http.StatusInternalServerError)
		return
	} else if existing != nil {
		if !courseMapperPlanRequestMatches(existing, daily, examDate, sessionID) {
			writeError(w, "idempotency key was already used for a different plan request", http.StatusConflict)
			return
		}
		plan := planFromRecords(existing, existingItems)
		if strings.TrimSpace(req.SessionID) != "" {
			s.completeCourseMapperDiagnosticIfReady(store, studentID, id, strings.TrimSpace(req.SessionID), now)
		}
		writeJSON(w, s.courseMapperPlanWithProgress(studentID, m, topics, &plan, now, today))
		return
	}

	diagnosticReport := ""
	diagnosticApplied := false
	if sessionID != "" {
		diag, err := store.GetCourseDiagnosticBySession(studentID, id, sessionID)
		if err != nil {
			writeError(w, "could not read the diagnostic association", http.StatusInternalServerError)
			return
		}
		if diag == nil {
			writeError(w, "diagnostic session is not associated with this course map", http.StatusConflict)
			return
		}
		switch diag.Status {
		case "completed":
			diagnosticReport = diag.ReportJSON
		case "started":
			session := s.loadDiagnosticSession(sessionID)
			if session == nil {
				writeError(w, "diagnostic session is no longer available; restart the check", http.StatusConflict)
				return
			}
			session.Lock()
			owner := session.StudentID
			session.Unlock()
			if owner != "" && owner != studentID {
				writeError(w, "diagnostic session does not belong to this learner", http.StatusForbidden)
				return
			}
			if !s.eng.IsDiagnosticComplete(session) {
				writeError(w, "the diagnostic is not complete yet", http.StatusConflict)
				return
			}
			report := s.eng.DiagnosticReport(session)
			if err := s.eng.ApplyGoalResults(studentID, session); err != nil {
				writeError(w, "could not apply the diagnostic results", http.StatusInternalServerError)
				return
			}
			raw, _ := json.Marshal(report)
			diagnosticReport = string(raw)
			// Mark the reference complete before the plan write. ApplyGoalResults
			// only seeds UNSEEN rows, but a failed plan transaction must not leave
			// a started reference that a retry would apply again. If this write
			// fails, the retry can still apply the idempotent placement pass.
			if err := store.CompleteCourseDiagnostic(studentID, id, sessionID, diagnosticReport, now); err != nil {
				writeError(w, "could not record the diagnostic result", http.StatusInternalServerError)
				return
			}
			_ = s.repo.SetDiagnosticCompleted(studentID)
			s.endDiagnosticSession(sessionID)
			diagnosticApplied = false
		default:
			writeError(w, "diagnostic session is not in a usable state", http.StatusConflict)
			return
		}
	}

	snapshots, err := s.eng.LearnerSnapshots(studentID)
	if err != nil {
		writeError(w, "could not read the learner's progress", http.StatusInternalServerError)
		return
	}
	existingPlan, previousItems, err := store.GetCoursePlan(studentID, id)
	if err != nil {
		writeError(w, "could not read the previous plan", http.StatusInternalServerError)
		return
	}
	prev := make([]coursemapper.PlanItem, 0, len(previousItems))
	for _, it := range previousItems {
		prev = append(prev, planItemFromRecord(it))
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		if existingPlan == nil {
			reason = "initial"
		} else {
			reason = "replan"
		}
	}
	cmap := mapFromRecords(m, topics)
	plan := coursemapper.BuildPlan(coursemapper.PlanInput{
		DAG:          s.eng.GetDAG(),
		Map:          &cmap,
		Snapshots:    snapshots,
		Now:          now,
		Today:        today,
		DailyMinutes: daily,
		ExamDate:     examDate,
		Previous:     prev,
		Reason:       reason,
	})
	plan.ID = newUUID()
	plan.MapID = id
	plan.StudentID = studentID
	plan.Revision = 0
	plan.IdempotencyKey = key
	plan.DailyMinutes = daily
	plan.ExamDate = examDate
	plan.CreatedAt = now
	plan.UpdatedAt = now
	for i := range plan.Items {
		plan.Items[i].ID = newUUID()
		plan.Items[i].PlanID = plan.ID
	}
	summaryJSON, _ := json.Marshal(plan.Summary)
	snapshotJSON, _ := json.Marshal(plan)
	rec := storage.CoursePlanRecord{
		ID:                  plan.ID,
		MapID:               id,
		StudentID:           studentID,
		Revision:            0,
		IdempotencyKey:      key,
		DiagnosticSessionID: sessionID,
		ExamDate:            examDate,
		DailyMinutes:        daily,
		SummaryJSON:         string(summaryJSON),
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	itemRecords := make([]storage.CoursePlanItemRecord, 0, len(plan.Items))
	for _, it := range plan.Items {
		itemRecords = append(itemRecords, planItemToRecord(it))
	}
	revisionRecord := storage.CoursePlanRevisionRecord{
		ID:           newUUID(),
		PlanID:       plan.ID,
		Reason:       reason,
		SnapshotJSON: string(snapshotJSON),
		CreatedAt:    now,
	}
	allocated, err := store.SaveCoursePlan(rec, itemRecords, revisionRecord)
	if err != nil {
		if errors.Is(err, storage.ErrCoursePlanExists) {
			if existing, existingItems, lookupErr := store.GetCoursePlanByIdempotencyKey(studentID, id, key); lookupErr == nil && existing != nil {
				if !courseMapperPlanRequestMatches(existing, daily, examDate, sessionID) {
					writeError(w, "idempotency key was already used for a different plan request", http.StatusConflict)
					return
				}
				stored := planFromRecords(existing, existingItems)
				writeJSON(w, s.courseMapperPlanWithProgress(studentID, m, topics, &stored, now, today))
				return
			}
			writeError(w, "the study plan changed while it was being saved; retry the request", http.StatusConflict)
			return
		}
		writeError(w, "could not save the study plan", http.StatusInternalServerError)
		return
	}
	finishDiagnostic := func() {
		if !diagnosticApplied {
			return
		}
		if err := store.CompleteCourseDiagnostic(studentID, id, sessionID, diagnosticReport, now); err != nil {
			log.Printf("warning: course mapper diagnostic completion for %s: %v", studentID, err)
		} else {
			_ = s.repo.SetDiagnosticCompleted(studentID)
			s.endDiagnosticSession(sessionID)
		}
	}

	// A concurrent identical request may have won the idempotency race. The
	// storage layer returns the winner's revision without an error, so return the
	// stored plan rather than this request's unsaved copy.
	if stored, storedItems, lookupErr := store.GetCoursePlanByIdempotencyKey(studentID, id, key); lookupErr == nil && stored != nil && stored.ID != plan.ID {
		finishDiagnostic()
		storedPlan := planFromRecords(stored, storedItems)
		writeJSON(w, s.courseMapperPlanWithProgress(studentID, m, topics, &storedPlan, now, today))
		return
	}

	plan.Revision = allocated
	finishDiagnostic()
	writeJSON(w, plan)
}

func courseMapperPlanRequestMatches(existing *storage.CoursePlanRecord, daily int, examDate, diagnosticSessionID string) bool {
	if existing == nil {
		return false
	}
	return existing.DailyMinutes == daily && existing.ExamDate == examDate && existing.DiagnosticSessionID == diagnosticSessionID
}

// completeCourseMapperDiagnosticIfReady marks a diagnostic reference complete
// when a retry arrives after the plan was saved but before the reference was
// updated. It never applies results twice.
func (s *Server) completeCourseMapperDiagnosticIfReady(store storage.CourseMapperStore, studentID, mapID, sessionID string, now time.Time) {
	if sessionID == "" {
		return
	}
	diag, err := store.GetCourseDiagnosticBySession(studentID, mapID, sessionID)
	if err != nil || diag == nil || diag.Status != "started" {
		return
	}
	session := s.loadDiagnosticSession(sessionID)
	if session == nil || !s.eng.IsDiagnosticComplete(session) {
		return
	}
	report := s.eng.DiagnosticReport(session)
	raw, _ := json.Marshal(report)
	if err := store.CompleteCourseDiagnostic(studentID, mapID, sessionID, string(raw), now); err == nil {
		_ = s.repo.SetDiagnosticCompleted(studentID)
		s.endDiagnosticSession(sessionID)
	}
}

func (s *Server) courseMapperPlanWithProgress(studentID string, m *storage.CourseMapRecord, topics []storage.CourseTopicRecord, plan *coursemapper.Plan, now time.Time, today string) *coursemapper.Plan {
	snapshots, err := s.eng.LearnerSnapshots(studentID)
	if err != nil {
		return plan
	}
	cmap := mapFromRecords(m, topics)
	return coursemapper.ApplyProgress(plan, coursemapper.PlanInput{
		DAG:       s.eng.GetDAG(),
		Map:       &cmap,
		Snapshots: snapshots,
		Now:       now,
		Today:     today,
	})
}

func (s *Server) handleCourseMapperDashboard(w http.ResponseWriter, r *http.Request, studentID, id string) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Readiness and retention is a separate Plus capability. The map route is
	// already behind course_mapper; this check lets an operator grant the mapper
	// without also granting the evidence dashboard.
	if !s.entitlementForStudent(studentID).Allows(entitlements.CapabilityReadinessRetention) {
		s.recordProductEvent(studentID, productEventPlusCapabilityDenied,
			opaqueEventKey("plus-denied", "readiness_retention:"+time.Now().UTC().Format("2006-01-02")), "", "readiness_retention", 0)
		writeError(w, "capability not available on this plan", http.StatusForbidden)
		return
	}
	store := s.courseMapperStore()
	m, topics, err := store.GetCourseMap(studentID, id)
	if err != nil {
		writeError(w, "could not read the course map", http.StatusInternalServerError)
		return
	}
	if m == nil {
		writeError(w, "course map not found", http.StatusNotFound)
		return
	}
	snapshots, err := s.eng.LearnerSnapshots(studentID)
	if err != nil {
		writeError(w, "could not read the learner's progress", http.StatusInternalServerError)
		return
	}
	cmap := mapFromRecords(m, topics)
	planRec, planItems, err := store.GetCoursePlan(studentID, id)
	if err != nil {
		writeError(w, "could not read the study plan", http.StatusInternalServerError)
		return
	}
	today := courseMapperToday(r.URL.Query().Get("today"))
	var plan *coursemapper.Plan
	if planRec != nil {
		p := planFromRecords(planRec, planItems)
		plan = s.courseMapperPlanWithProgress(studentID, m, topics, &p, time.Now().UTC(), today)
	}
	readiness := coursemapper.ReadinessFor(coursemapper.PlanInput{
		DAG:       s.eng.GetDAG(),
		Map:       &cmap,
		Snapshots: snapshots,
		Now:       time.Now().UTC(),
		Today:     today,
	}, plan)
	scope := courseConcepts(cmap.Topics, s.eng.GetDAG())
	scope = withPrerequisiteConcepts(s.eng.GetDAG(), scope)
	dash := coursemapper.Dashboard{
		Map:        cmap,
		Plan:       plan,
		Readiness:  readiness,
		Unmatched:  unmatchedTopics(cmap.Topics),
		DueReviews: dueReviewCountFor(snapshots, scope, time.Now().UTC()),
	}
	dash.WeakPrerequisites = weakPrerequisites(s.eng.GetDAG(), cmap.Topics, snapshots)
	if diag, derr := store.GetCourseDiagnostic(studentID, id); derr == nil && diag != nil {
		dash.Diagnostic = &coursemapper.DiagnosticSummary{CompletedAt: diag.CompletedAt}
		if strings.TrimSpace(diag.ReportJSON) != "" {
			dash.Diagnostic.Report = json.RawMessage(diag.ReportJSON)
		}
	}
	writeJSON(w, dash)
}

func (s *Server) handleCourseMapperRevisions(w http.ResponseWriter, r *http.Request, studentID, id string) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	store := s.courseMapperStore()
	revisions, err := store.ListCoursePlanRevisionsForMap(studentID, id)
	if err != nil {
		writeError(w, "could not read plan revisions", http.StatusInternalServerError)
		return
	}
	if len(revisions) == 0 {
		writeError(w, "no study plan exists for this course map", http.StatusNotFound)
		return
	}
	out := make([]map[string]any, 0, len(revisions))
	for _, rev := range revisions {
		entry := map[string]any{
			"id":         rev.ID,
			"plan_id":    rev.PlanID,
			"revision":   rev.Revision,
			"reason":     rev.Reason,
			"created_at": rev.CreatedAt,
		}
		if rev.SnapshotJSON != "" {
			entry["snapshot"] = json.RawMessage(rev.SnapshotJSON)
		}
		out = append(out, entry)
	}
	writeJSON(w, map[string]any{"revisions": out})
}

func (s *Server) normaliseCourseTopics(in []coursemapper.Topic) ([]coursemapper.Topic, error) {
	dag := s.eng.GetDAG()
	seen := map[string]bool{}
	out := make([]coursemapper.Topic, 0, len(in))
	for i, t := range in {
		name := strings.TrimSpace(t.Name)
		if name == "" {
			return nil, fmt.Errorf("topic %d has no name", i+1)
		}
		if len(name) > 200 {
			return nil, fmt.Errorf("topic %d is too long", i+1)
		}
		if t.ID == "" {
			t.ID = fmt.Sprintf("t%d", i+1)
		}
		if seen[t.ID] {
			return nil, fmt.Errorf("duplicate topic id %q", t.ID)
		}
		seen[t.ID] = true
		t.OriginalName = strings.TrimSpace(t.OriginalName)
		if t.OriginalName == "" {
			t.OriginalName = name
		}
		t.Name = name
		t.Parent = strings.TrimSpace(t.Parent)
		if t.Level < 0 {
			t.Level = 0
		}
		if t.Level > 3 {
			t.Level = 3
		}
		t.Status = coursemapper.TopicStatus(strings.TrimSpace(string(t.Status)))
		if t.Status == "" {
			t.Status = coursemapper.TopicSuggested
		}
		switch t.Status {
		case coursemapper.TopicSuggested, coursemapper.TopicConfirmed, coursemapper.TopicRejected, coursemapper.TopicUnmatched:
		default:
			return nil, fmt.Errorf("topic %d has an invalid status", i+1)
		}
		if t.ConceptID != "" {
			c := dag.Concept(t.ConceptID)
			if c == nil {
				return nil, fmt.Errorf("topic %d names an unknown concept %q", i+1, t.ConceptID)
			}
			t.ConceptLabel = c.Label
			t.DirectPrerequisites = directConceptIDs(c.Prerequisites)
			t.TransitivePrerequisites = transitiveConceptIDs(dag, c.ID)
			t.KPOrdinals = validKPOrdinals(c, t.KPOrdinals)
			t.Suggested = nil
			if t.Confidence == "" {
				t.Confidence = coursemapper.ConfidenceMedium
			}
			if t.Status == coursemapper.TopicRejected {
				t.StudentConfirmed = false
			} else if t.Status == coursemapper.TopicConfirmed {
				// Only an explicit confirmation from the learner confirms a
				// mapping. Saving an edit is not a confirmation.
				t.StudentConfirmed = true
			} else {
				t.Status = coursemapper.TopicSuggested
				t.StudentConfirmed = false
			}
		} else if t.Status == coursemapper.TopicRejected {
			// A rejected unmatched topic is a learner decision, not a missing
			// mapping. Keep the rejection and its name through every write.
			t.ConceptLabel = ""
			t.DirectPrerequisites = nil
			t.TransitivePrerequisites = nil
			t.KPOrdinals = nil
			t.Confidence = coursemapper.ConfidenceUnmatched
			t.StudentConfirmed = false
		} else {
			t.ConceptLabel = ""
			t.DirectPrerequisites = nil
			t.TransitivePrerequisites = nil
			t.KPOrdinals = nil
			t.Status = coursemapper.TopicUnmatched
			t.Confidence = coursemapper.ConfidenceUnmatched
			t.StudentConfirmed = false
			if len(t.Suggested) > 0 {
				validSug := make([]coursemapper.Candidate, 0, len(t.Suggested))
				for _, cand := range t.Suggested {
					if c := dag.Concept(cand.ConceptID); c != nil {
						cand.ConceptLabel = c.Label
						cand.Domain = c.Domain
						validSug = append(validSug, cand)
					}
					if len(validSug) == 3 {
						break
					}
				}
				t.Suggested = validSug
			}
		}
		out = append(out, t)
	}
	return out, nil
}

func directConceptIDs(ids []string) []string {
	out := append([]string(nil), ids...)
	return out
}

func transitiveConceptIDs(dag *concepts.DAG, id string) []string {
	seen := map[string]bool{}
	var visit func(string)
	visit = func(cid string) {
		for _, p := range dag.PrereqsOf(cid) {
			if seen[p.ID] {
				continue
			}
			seen[p.ID] = true
			visit(p.ID)
		}
	}
	visit(id)
	out := make([]string, 0, len(seen))
	for _, c := range dag.Order() {
		if seen[c.ID] {
			out = append(out, c.ID)
		}
	}
	return out
}

func validKPOrdinals(c *concepts.Concept, in []int) []int {
	seen := map[int]bool{}
	out := make([]int, 0, len(in))
	for _, n := range in {
		if n >= 1 && n <= len(c.KnowledgePoints) && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	return out
}

func courseConcepts(topics []coursemapper.Topic, dag *concepts.DAG) []string {
	seen := map[string]bool{}
	out := make([]string, 0)
	for _, t := range topics {
		// Only a confirmed mapping contributes to the diagnostic and plan. A
		// low-confidence suggestion stays visible but is not counted as
		// covered until the learner confirms it.
		if t.Status != coursemapper.TopicConfirmed || t.ConceptID == "" {
			continue
		}
		if dag.Concept(t.ConceptID) == nil || seen[t.ConceptID] {
			continue
		}
		seen[t.ConceptID] = true
		out = append(out, t.ConceptID)
	}
	return out
}

func diagnosticScope(conceptIDs []string, snapshots map[string]*scheduler.ConceptSnapshot, now time.Time) []string {
	out := make([]string, 0, len(conceptIDs))
	for _, id := range conceptIDs {
		s := snapshots[id]
		if s == nil {
			out = append(out, id)
			continue
		}
		if s.Status != mastery.StatusMastered {
			out = append(out, id)
			continue
		}
		if s.NextReviewDue != nil && !s.NextReviewDue.After(now) {
			out = append(out, id)
		}
	}
	if len(out) < 3 {
		// Preserve coverage when the learner already has evidence for most of
		// the map. Do not re-probe every mastered concept.
		for _, id := range conceptIDs {
			if len(out) >= 3 {
				break
			}
			found := false
			for _, existing := range out {
				if existing == id {
					found = true
					break
				}
			}
			if !found {
				out = append(out, id)
			}
		}
	}
	if len(out) > 60 {
		out = out[:60]
	}
	return out
}

func withPrerequisiteConcepts(dag *concepts.DAG, conceptIDs []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(conceptIDs))
	for _, id := range conceptIDs {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	for _, id := range conceptIDs {
		for _, pid := range transitiveConceptIDs(dag, id) {
			if !seen[pid] {
				seen[pid] = true
				out = append(out, pid)
			}
		}
	}
	return out
}

func dueReviewCountFor(snapshots map[string]*scheduler.ConceptSnapshot, scope []string, now time.Time) int {
	n := 0
	for _, id := range scope {
		s := snapshots[id]
		if s != nil && s.Status == mastery.StatusMastered && s.NextReviewDue != nil && !s.NextReviewDue.After(now) {
			n++
		}
	}
	return n
}

func dueReviewCount(snapshots map[string]*scheduler.ConceptSnapshot, now time.Time) int {
	n := 0
	for _, s := range snapshots {
		if s.Status == mastery.StatusMastered && s.NextReviewDue != nil && !s.NextReviewDue.After(now) {
			n++
		}
	}
	return n
}

func weakPrerequisites(dag *concepts.DAG, topics []coursemapper.Topic, snapshots map[string]*scheduler.ConceptSnapshot) []coursemapper.WeakConcept {
	seen := map[string]bool{}
	var out []coursemapper.WeakConcept
	for _, t := range topics {
		if t.ConceptID == "" || t.Status == coursemapper.TopicRejected {
			continue
		}
		for _, pid := range t.DirectPrerequisites {
			if seen[pid] {
				continue
			}
			s := snapshots[pid]
			if s != nil && s.Status == mastery.StatusMastered {
				continue
			}
			c := dag.Concept(pid)
			label := pid
			status := "not_started"
			if c != nil {
				label = c.Label
			}
			if s != nil {
				status = string(s.Status)
			}
			seen[pid] = true
			out = append(out, coursemapper.WeakConcept{ID: pid, Label: label, Status: status})
		}
	}
	return out
}

func unmatchedTopics(topics []coursemapper.Topic) []coursemapper.Topic {
	out := make([]coursemapper.Topic, 0)
	for _, t := range topics {
		if t.ConceptID == "" && t.Status != coursemapper.TopicRejected {
			out = append(out, t)
		}
	}
	return out
}

func cleanUploadName(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	name = path.Base(name)
	name = strings.TrimSpace(name)
	name = strings.Trim(name, ".")
	if len(name) > 200 {
		name = name[:200]
	}
	if name == "" || name == "/" {
		return ""
	}
	return name
}

func documentJSON(d storage.CourseDocument) map[string]any {
	return map[string]any{
		"id":           d.ID,
		"filename":     d.Filename,
		"content_type": d.ContentType,
		"size_bytes":   d.SizeBytes,
		"sha256":       d.SHA256,
		"page_count":   d.PageCount,
		"status":       d.Status,
		"error":        d.Error,
		"created_at":   d.CreatedAt,
		"updated_at":   d.UpdatedAt,
	}
}

func mapHeaderJSON(
	m storage.CourseMapRecord,
	summary storage.CourseMapTopicSummary,
	snapshots map[string]*scheduler.ConceptSnapshot,
	now time.Time,
) map[string]any {
	var env storedCourseMeta
	if m.MetaJSON != "" {
		_ = json.Unmarshal([]byte(m.MetaJSON), &env)
	}
	mastered := 0
	dueReviews := 0
	for _, cid := range summary.ConceptIDs {
		snap := snapshots[cid]
		if snap != nil && snap.Status == mastery.StatusMastered {
			mastered++
			if snap.NextReviewDue != nil && !snap.NextReviewDue.After(now) {
				dueReviews++
			}
		}
	}
	return map[string]any{
		"id":                m.ID,
		"document_id":       m.DocumentID,
		"status":            m.Status,
		"origin":            env.Origin,
		"empty_reason":      env.EmptyReason,
		"title":             strings.TrimSpace(env.Title.Value),
		"course_code":       strings.TrimSpace(env.CourseCode.Value),
		"institution":       strings.TrimSpace(env.Institution.Value),
		"exam_date":         strings.TrimSpace(env.ExamDate.Value),
		"topic_count":       summary.TopicCount,
		"mapped_count":      summary.MappedCount,
		"unplaced_count":    summary.UnplacedCount,
		"needs_check_count": summary.NeedsCheckCount,
		"concept_count":     len(summary.ConceptIDs),
		"mastered_count":    mastered,
		"due_reviews":       dueReviews,
		"daily_minutes":     m.DailyMinutes,
		"created_at":        m.CreatedAt,
		"updated_at":        m.UpdatedAt,
		"confirmed_at":      m.ConfirmedAt,
	}
}

func scopeTopicIDs(m *coursemapper.CourseMap) {
	for i := range m.Topics {
		if !strings.HasPrefix(m.Topics[i].ID, m.ID+":") {
			m.Topics[i].ID = m.ID + ":" + m.Topics[i].ID
		}
	}
}

type storedCourseMeta struct {
	coursemapper.CourseMeta
	Origin      string `json:"origin,omitempty"`
	EmptyReason string `json:"empty_reason,omitempty"`
}

func unpackMapOrigin(metaJSON string) (string, string) {
	if metaJSON == "" {
		return "", ""
	}
	var env storedCourseMeta
	if err := json.Unmarshal([]byte(metaJSON), &env); err != nil {
		return "", ""
	}
	return env.Origin, env.EmptyReason
}

func mapToRecords(m *coursemapper.CourseMap) (storage.CourseMapRecord, []storage.CourseTopicRecord) {
	scopeTopicIDs(m)
	metaJSON, _ := json.Marshal(storedCourseMeta{
		CourseMeta:  m.Meta,
		Origin:      m.Origin,
		EmptyReason: m.EmptyReason,
	})
	rec := storage.CourseMapRecord{
		ID:           m.ID,
		StudentID:    m.StudentID,
		DocumentID:   m.DocumentID,
		MetaJSON:     string(metaJSON),
		DailyMinutes: m.Meta.DailyMinutes,
		Status:       m.Status,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
		ConfirmedAt:  m.ConfirmedAt,
	}
	topics := make([]storage.CourseTopicRecord, 0, len(m.Topics))
	for i, t := range m.Topics {
		suggestedJSON := "[]"
		if len(t.Suggested) > 0 {
			if raw, err := json.Marshal(t.Suggested); err == nil {
				suggestedJSON = string(raw)
			}
		}
		topics = append(topics, storage.CourseTopicRecord{
			ID:                t.ID,
			MapID:             m.ID,
			Ordinal:           i,
			OriginalName:      t.OriginalName,
			Name:              t.Name,
			SourceLocation:    t.SourceLocation,
			Parent:            t.Parent,
			Level:             t.Level,
			ConceptID:         t.ConceptID,
			ConceptLabel:      t.ConceptLabel,
			KPOrdinals:        storage.JSONList(t.KPOrdinals),
			Confidence:        string(t.Confidence),
			Rationale:         t.Rationale,
			Status:            string(t.Status),
			StudentConfirmed:  t.StudentConfirmed,
			DirectPrereqs:     storage.JSONList(t.DirectPrerequisites),
			TransitivePrereqs: storage.JSONList(t.TransitivePrerequisites),
			Supporting:        storage.JSONList(t.Supporting),
			Mentions:          t.Mentions,
			Evidence:          t.Evidence,
			SuggestedJSON:     suggestedJSON,
			CreatedAt:         m.CreatedAt,
			UpdatedAt:         m.UpdatedAt,
		})
	}
	return rec, topics
}

func mapFromRecords(m *storage.CourseMapRecord, topics []storage.CourseTopicRecord) coursemapper.CourseMap {
	var env storedCourseMeta
	if m.MetaJSON != "" {
		_ = json.Unmarshal([]byte(m.MetaJSON), &env)
	}
	meta := env.CourseMeta
	if meta.DailyMinutes <= 0 {
		meta.DailyMinutes = m.DailyMinutes
	}
	out := coursemapper.CourseMap{
		ID:          m.ID,
		DocumentID:  m.DocumentID,
		StudentID:   m.StudentID,
		Meta:        meta,
		Status:      m.Status,
		Origin:      env.Origin,
		EmptyReason: env.EmptyReason,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
		ConfirmedAt: m.ConfirmedAt,
	}
	out.Topics = make([]coursemapper.Topic, 0, len(topics))
	for _, t := range topics {
		out.Topics = append(out.Topics, coursemapper.Topic{
			ID:                      t.ID,
			OriginalName:            t.OriginalName,
			Name:                    t.Name,
			SourceLocation:          t.SourceLocation,
			Parent:                  t.Parent,
			Level:                   t.Level,
			ConceptID:               t.ConceptID,
			ConceptLabel:            t.ConceptLabel,
			KPOrdinals:              jsonInts(t.KPOrdinals),
			Confidence:              coursemapper.Confidence(t.Confidence),
			Rationale:               t.Rationale,
			Status:                  coursemapper.TopicStatus(t.Status),
			StudentConfirmed:        t.StudentConfirmed,
			DirectPrerequisites:     jsonStrings(t.DirectPrereqs),
			TransitivePrerequisites: jsonStrings(t.TransitivePrereqs),
			Supporting:              jsonStrings(t.Supporting),
			Mentions:                t.Mentions,
			Evidence:                t.Evidence,
			Suggested:               jsonCandidates(t.SuggestedJSON),
		})
	}
	return out
}

func jsonCandidates(raw string) []coursemapper.Candidate {
	if raw == "" || raw == "[]" {
		return nil
	}
	var out []coursemapper.Candidate
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

func mapJSON(m *coursemapper.CourseMap) map[string]any {
	return map[string]any{
		"id":            m.ID,
		"document_id":   m.DocumentID,
		"meta":          m.Meta,
		"topics":        m.Topics,
		"status":        m.Status,
		"origin":        m.Origin,
		"empty_reason":  m.EmptyReason,
		"daily_minutes": m.Meta.DailyMinutes,
		"created_at":    m.CreatedAt,
		"updated_at":    m.UpdatedAt,
		"confirmed_at":  m.ConfirmedAt,
		"warnings":      m.Warnings,
		"diagnostics":   m.Diagnostics,
		"needs_ocr":     m.NeedsOCR,
	}
}

// applyExtraction copies the immutable extraction diagnostics onto the
// response map. The map row does not own them, so they can never be edited
// away by a save.
func applyExtraction(m *coursemapper.CourseMap, doc *storage.CourseDocument) {
	if m == nil || doc == nil || doc.ExtractedJSON == "" {
		return
	}
	var extracted coursemapper.ExtractedDocument
	if err := json.Unmarshal([]byte(doc.ExtractedJSON), &extracted); err != nil {
		return
	}
	m.Warnings = extracted.Warnings
	m.Diagnostics = extracted.Diagnostics
	m.NeedsOCR = extracted.NeedsOCR
	if m.Origin == "" {
		m.Origin = extracted.Origin
	}
	if m.EmptyReason == "" && len(m.Topics) == 0 {
		m.EmptyReason = extracted.EmptyReason
	}
}

func planFromRecords(p *storage.CoursePlanRecord, items []storage.CoursePlanItemRecord) coursemapper.Plan {
	out := coursemapper.Plan{
		ID:             p.ID,
		MapID:          p.MapID,
		StudentID:      p.StudentID,
		Revision:       p.Revision,
		IdempotencyKey: p.IdempotencyKey,
		ExamDate:       p.ExamDate,
		DailyMinutes:   p.DailyMinutes,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
	_ = json.Unmarshal([]byte(p.SummaryJSON), &out.Summary)
	out.Items = make([]coursemapper.PlanItem, 0, len(items))
	for _, it := range items {
		out.Items = append(out.Items, planItemFromRecord(it))
	}
	return out
}

func planItemFromRecord(it storage.CoursePlanItemRecord) coursemapper.PlanItem {
	return coursemapper.PlanItem{
		ID:                 it.ID,
		PlanID:             it.PlanID,
		ConceptID:          it.ConceptID,
		TopicID:            it.TopicID,
		Title:              it.Title,
		Kind:               coursemapper.PlanItemKind(it.Kind),
		PrerequisiteStatus: it.PrerequisiteStatus,
		MasteryStatus:      it.MasteryStatus,
		Minutes:            it.Minutes,
		TargetDate:         it.TargetDate,
		Position:           it.Position,
		Part:               it.Part,
		Parts:              it.Parts,
		UnscheduledReason:  it.UnscheduledReason,
		CompletedAt:        it.CompletedAt,
		Href:               it.Href,
	}
}

func planItemToRecord(it coursemapper.PlanItem) storage.CoursePlanItemRecord {
	return storage.CoursePlanItemRecord{
		ID:                 it.ID,
		PlanID:             it.PlanID,
		ConceptID:          it.ConceptID,
		TopicID:            it.TopicID,
		Title:              it.Title,
		Kind:               string(it.Kind),
		PrerequisiteStatus: it.PrerequisiteStatus,
		MasteryStatus:      it.MasteryStatus,
		Minutes:            it.Minutes,
		TargetDate:         it.TargetDate,
		Position:           it.Position,
		Part:               it.Part,
		Parts:              it.Parts,
		UnscheduledReason:  it.UnscheduledReason,
		CompletedAt:        it.CompletedAt,
		Href:               it.Href,
	}
}

func jsonInts(raw string) []int {
	var out []int
	if raw == "" {
		return nil
	}
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

func jsonStrings(raw string) []string {
	var out []string
	if raw == "" {
		return nil
	}
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}
