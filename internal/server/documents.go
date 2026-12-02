package server

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/blobs"
	"github.com/chuma-beep/mathua/internal/credentials"
	"github.com/chuma-beep/mathua/internal/documents"
	"github.com/chuma-beep/mathua/internal/integrations"
)

const maxImportBody = 4 << 10

// A batch is deliberately small: ten files is one class handout set, and a
// larger request should be several requests so one slow file cannot hold the
// whole answer.
const (
	maxBatchFiles = 10
	maxBatchBody  = 16 << 10
)

// documentResponse is the only shape a document leaves the server in. It has no
// student id, no blob key and no bytes.
type documentResponse struct {
	ID                string    `json:"id"`
	Name              string    `json:"name"`
	Provider          string    `json:"provider"`
	ExternalID        string    `json:"external_id"`
	ContentType       string    `json:"content_type"`
	Size              int64     `json:"size"`
	SHA256            string    `json:"sha256"`
	State             string    `json:"state"`
	ExtractionVersion string    `json:"extraction_version,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func presentDocument(document documents.Document) documentResponse {
	return documentResponse{
		ID:                document.ID,
		Name:              document.Name,
		Provider:          document.Provider,
		ExternalID:        document.ExternalID,
		ContentType:       document.ContentType,
		Size:              document.Size,
		SHA256:            document.SHA256,
		State:             document.State,
		ExtractionVersion: document.ExtractionVersion,
		CreatedAt:         document.CreatedAt,
		UpdatedAt:         document.UpdatedAt,
	}
}

// handleIntegrationImport copies one Drive file the learner selected into the
// document library. It downloads through the provider token, so the browser
// never receives the bytes or the token, and the import is idempotent on the
// source bytes.
func (s *Server) handleIntegrationImport(w http.ResponseWriter, r *http.Request, provider string) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.documents == nil {
		writeError(w, "the document library is not enabled", http.StatusNotFound)
		return
	}
	// Importing writes into the library, and the library is a Course Mapper
	// capability. A free learner can connect an account and browse, but the
	// bytes only land on a plan that can use them.
	if !s.courseLibraryAllowed(r) {
		writeError(w, "capability not available on this plan", http.StatusForbidden)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	var req struct {
		Account string `json:"account"`
		FileID  string `json:"file_id"`
		Name    string `json:"name"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxImportBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, "invalid request", http.StatusBadRequest)
		return
	}
	fileID := strings.TrimSpace(req.FileID)
	if !validImportFileID(fileID) {
		s.recordIntegrationAudit(r, studentID, "integration.import", provider, "failed", map[string]string{"reason": "invalid_file_id"})
		writeError(w, "invalid file id", http.StatusBadRequest)
		return
	}
	account, status, message := s.resolveIntegrationAccount(r, studentID, provider, strings.TrimSpace(req.Account))
	if status != 0 {
		s.recordIntegrationAudit(r, studentID, "integration.import", provider, "failed", map[string]string{"reason": "no_account"})
		writeError(w, message, status)
		return
	}
	binding := credentials.Binding{StudentID: studentID, Provider: provider, ExternalAccountID: account}
	document, err := s.importSelectedFile(r, studentID, binding, fileID, req.Name)
	if err != nil {
		s.recordIntegrationAudit(r, studentID, "integration.import", provider, "failed", map[string]string{"reason": importAuditReason(err)})
		status, message := importErrorStatus(err)
		if status >= http.StatusInternalServerError {
			log.Printf("integrations: import %s: %v", provider, err)
		}
		writeError(w, message, status)
		return
	}
	s.recordIntegrationAudit(r, studentID, "integration.import", provider, "ok", metricsOnly("size_bucket", sizeBucket(document.Size)))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(presentDocument(document)); err != nil {
		log.Printf("documents: write response: %v", err)
	}
}

// batchFile is one entry of a multi-file import request.
type batchFile struct {
	FileID string `json:"file_id"`
	Name   string `json:"name"`
}

// handleIntegrationImportBatch imports up to maxBatchFiles selected files in one
// request. Each file keeps the single-import behaviour: its own digest, its own
// idempotency, and its own audit event. A failure on one file never discards the
// files that already succeeded, so the response reports both lists.
func (s *Server) handleIntegrationImportBatch(w http.ResponseWriter, r *http.Request, provider string) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.documents == nil {
		writeError(w, "the document library is not enabled", http.StatusNotFound)
		return
	}
	// Importing writes into the library, and the library is a Course Mapper
	// capability. A free learner can connect an account and browse, but the
	// bytes only land on a plan that can use them.
	if !s.courseLibraryAllowed(r) {
		writeError(w, "capability not available on this plan", http.StatusForbidden)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	var req struct {
		Account string      `json:"account"`
		Files   []batchFile `json:"files"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBatchBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, "invalid request", http.StatusBadRequest)
		return
	}
	if len(req.Files) == 0 {
		writeError(w, "choose at least one file", http.StatusBadRequest)
		return
	}
	if len(req.Files) > maxBatchFiles {
		writeError(w, "too many files in one request", http.StatusBadRequest)
		return
	}
	account, status, message := s.resolveIntegrationAccount(r, studentID, provider, strings.TrimSpace(req.Account))
	if status != 0 {
		s.recordIntegrationAudit(r, studentID, "integration.import", provider, "failed", map[string]string{"reason": "no_account"})
		writeError(w, message, status)
		return
	}
	binding := credentials.Binding{StudentID: studentID, Provider: provider, ExternalAccountID: account}
	imported := make([]documentResponse, 0, len(req.Files))
	failed := make([]map[string]string, 0)
	seen := make(map[string]bool, len(req.Files))
	for _, file := range req.Files {
		fileID := strings.TrimSpace(file.FileID)
		if !validImportFileID(fileID) {
			s.recordIntegrationAudit(r, studentID, "integration.import", provider, "failed", map[string]string{"reason": "invalid_file_id"})
			failed = append(failed, map[string]string{"file_id": fileID, "error": "invalid file id"})
			continue
		}
		if seen[fileID] {
			// The same file twice in one request is one import, not two.
			continue
		}
		seen[fileID] = true
		document, err := s.importSelectedFile(r, studentID, binding, fileID, file.Name)
		if err != nil {
			s.recordIntegrationAudit(r, studentID, "integration.import", provider, "failed", map[string]string{"reason": importAuditReason(err)})
			status, message := importErrorStatus(err)
			if status >= http.StatusInternalServerError {
				log.Printf("integrations: import %s: %v", provider, err)
			}
			failed = append(failed, map[string]string{"file_id": fileID, "error": message})
			continue
		}
		s.recordIntegrationAudit(r, studentID, "integration.import", provider, "ok", metricsOnly("size_bucket", sizeBucket(document.Size)))
		imported = append(imported, presentDocument(document))
	}
	writeJSON(w, map[string]any{
		"imported": imported,
		"failed":   failed,
	})
}

// importSelectedFile downloads one provider file and imports it for the owning
// learner. It is shared by the single and batch routes so both apply the same
// digest, idempotency and guard rules.
func (s *Server) importSelectedFile(r *http.Request, studentID string, binding credentials.Binding, fileID, name string) (documents.Document, error) {
	body, _, err := s.integrations.DownloadDriveFile(r.Context(), binding, fileID)
	if err != nil {
		return documents.Document{}, err
	}
	defer body.Close()
	return s.documents.Import(r.Context(), documents.ImportRequest{
		StudentID: studentID,
		Source: documents.Source{
			Provider:   binding.Provider,
			ExternalID: fileID,
			Name:       importName(name, fileID),
		},
		Body: body,
	})
}

// handleDocumentsList returns the caller's library. It is owner-scoped by the
// service, not by the query.
func (s *Server) handleDocumentsList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	if s.documents == nil {
		writeError(w, "the document library is not enabled", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	stored, err := s.documents.List(r.Context(), studentID, 100)
	if err != nil {
		log.Printf("documents: list: %v", err)
		writeError(w, "could not read your library", http.StatusInternalServerError)
		return
	}
	out := make([]documentResponse, 0, len(stored))
	for _, document := range stored {
		out = append(out, presentDocument(document))
	}
	writeJSON(w, map[string]any{"documents": out})
}

// handleDocumentRoute serves the routes under one imported document: deletion,
// extraction and reading a recorded extraction version.
func (s *Server) handleDocumentRoute(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Pragma", "no-cache")
	if s.documents == nil {
		writeError(w, "the document library is not enabled", http.StatusNotFound)
		return
	}
	// Importing writes into the library, and the library is a Course Mapper
	// capability. A free learner can connect an account and browse, but the
	// bytes only land on a plan that can use them.
	if !s.courseLibraryAllowed(r) {
		writeError(w, "capability not available on this plan", http.StatusForbidden)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/documents"), "/")
	parts := strings.Split(rest, "/")
	if rest == "" || parts[0] == "" || len(parts) > 2 {
		writeError(w, "not found", http.StatusNotFound)
		return
	}
	id := parts[0]
	if len(parts) == 2 && parts[1] != "" {
		switch parts[1] {
		case "extract":
			s.handleDocumentExtract(w, r, studentID, id)
		case "extraction":
			s.handleDocumentExtraction(w, r, studentID, id)
		case "extraction-job":
			s.handleDocumentExtractionJob(w, r, studentID, id)
		default:
			writeError(w, "not found", http.StatusNotFound)
		}
		return
	}
	if r.Method != http.MethodDelete {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if err := s.documents.Delete(r.Context(), studentID, id); err != nil {
		if errors.Is(err, documents.ErrNotFound) {
			writeError(w, "not found", http.StatusNotFound)
			return
		}
		log.Printf("documents: delete: %v", err)
		writeError(w, "could not delete the document", http.StatusInternalServerError)
		return
	}
	s.recordIntegrationAudit(r, studentID, "document.delete", "document", "ok", nil)
	w.WriteHeader(http.StatusNoContent)
}

func validImportFileID(id string) bool {
	if id == "" || len(id) > 200 {
		return false
	}
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}

// importName keeps a display name only. It strips path separators and control
// characters, so a provider cannot smuggle a path into a database column or a
// rendered page.
func importName(raw, fallback string) string {
	name := strings.TrimSpace(raw)
	name = strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r < 0x20 || r == 0x7f {
			return '-'
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" {
		name = fallback + ".bin"
	}
	if len(name) > 300 {
		name = name[:300]
	}
	return name
}

func importErrorStatus(err error) (int, string) {
	switch {
	case errors.Is(err, integrations.ErrReconnectRequired), errors.Is(err, integrations.ErrDriveForbidden):
		return http.StatusConflict, "reconnect the account to continue"
	case errors.Is(err, integrations.ErrDriveNotFound):
		return http.StatusNotFound, "that file is no longer visible"
	case errors.Is(err, integrations.ErrDriveTooLarge), errors.Is(err, blobs.ErrTooLarge):
		return http.StatusRequestEntityTooLarge, "that file is larger than Mathua accepts"
	case errors.Is(err, documents.ErrLegacyWord):
		return http.StatusUnsupportedMediaType, "Word 97-2003 files are not supported; save the file as .docx and import it again"
	case errors.Is(err, documents.ErrInvalid):
		return http.StatusBadRequest, "that file cannot be imported"
	case errors.Is(err, integrations.ErrDriveQuery), errors.Is(err, integrations.ErrProviderNotFound):
		return http.StatusBadRequest, "that file cannot be imported"
	default:
		return http.StatusBadGateway, "the file could not be read from the provider"
	}
}

func importAuditReason(err error) string {
	switch {
	case errors.Is(err, integrations.ErrReconnectRequired):
		return "reconnect_required"
	case errors.Is(err, integrations.ErrDriveForbidden):
		return "forbidden"
	case errors.Is(err, integrations.ErrDriveNotFound):
		return "not_found"
	case errors.Is(err, blobs.ErrTooLarge), errors.Is(err, integrations.ErrDriveTooLarge):
		return "too_large"
	case errors.Is(err, documents.ErrLegacyWord):
		return "legacy_word"
	case errors.Is(err, documents.ErrInvalid):
		return "invalid_document"
	default:
		return "provider_failed"
	}
}

// metricsOnly wraps one metadata pair so a call site reads the same as the
// other record helpers.
func metricsOnly(key, value string) map[string]string {
	return map[string]string{key: value}
}

// sizeBucket keeps an audit event from carrying an exact document size, which
// is content-derived rather than operational.
func sizeBucket(size int64) string {
	switch {
	case size <= 0:
		return "empty"
	case size < 1<<20:
		return "under_1mb"
	case size < 10<<20:
		return "under_10mb"
	default:
		return "over_10mb"
	}
}
