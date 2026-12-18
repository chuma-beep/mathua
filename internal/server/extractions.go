package server

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/extract"
	"github.com/chuma-beep/mathua/internal/extractions"
	"github.com/chuma-beep/mathua/internal/metering"
)

// extractionPageResponse is one citable page. Number is the PDF page and is 0
// when the format does not paginate; ordinal always orders the pages inside a
// version.
type extractionPageResponse struct {
	Number  int    `json:"number"`
	Ordinal int    `json:"ordinal"`
	Heading string `json:"heading,omitempty"`
	Text    string `json:"text"`
	SHA256  string `json:"sha256"`
}

// extractionResponse carries the version metadata and its pages. It has no
// student id, no blob key and no document bytes.
type extractionResponse struct {
	ID          string                   `json:"id"`
	DocumentID  string                   `json:"document_id"`
	Version     int                      `json:"version"`
	Algorithm   string                   `json:"algorithm"`
	ContentType string                   `json:"content_type"`
	PageCount   int                      `json:"page_count"`
	SHA256      string                   `json:"sha256"`
	CreatedAt   time.Time                `json:"created_at"`
	Pages       []extractionPageResponse `json:"pages"`
}

func presentExtraction(result *extractions.Result) extractionResponse {
	out := extractionResponse{
		ID:          result.Extraction.ID,
		DocumentID:  result.Extraction.DocumentID,
		Version:     result.Extraction.Version,
		Algorithm:   result.Extraction.Algorithm,
		ContentType: result.Extraction.ContentType,
		PageCount:   result.Extraction.PageCount,
		SHA256:      result.Extraction.SHA256,
		CreatedAt:   result.Extraction.CreatedAt,
		Pages:       make([]extractionPageResponse, 0, len(result.Pages)),
	}
	for _, page := range result.Pages {
		out.Pages = append(out.Pages, extractionPageResponse{
			Number:  page.Number,
			Ordinal: page.Ordinal,
			Heading: page.Heading,
			Text:    page.Text,
			SHA256:  page.SHA256,
		})
	}
	return out
}

// handleDocumentExtract reads one library document and records a version. It is
// a POST because it creates a row, and a repeat call is a no-op only while the
// bytes and the algorithm are unchanged.
func (s *Server) handleDocumentExtract(w http.ResponseWriter, r *http.Request, studentID, documentID string) {
	if s.extractions == nil {
		writeError(w, "extraction is not enabled", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.reserveQuota(w, r, metering.MetricCourseExtractions) {
		return
	}
	result, err := s.extractions.Extract(r.Context(), studentID, documentID, extract.Limits{})
	if err != nil {
		s.recordIntegrationAudit(r, studentID, "document.extract", "document", "failed", map[string]string{"reason": extractionAuditReason(err)})
		status, message := extractionErrorStatus(err)
		if status >= http.StatusInternalServerError {
			log.Printf("documents: extract: %v", err)
		}
		writeError(w, message, status)
		return
	}
	s.recordIntegrationAudit(r, studentID, "document.extract", "document", "ok", metricsOnly("version", strconv.Itoa(result.Extraction.Version)))
	writeJSONWithStatus(w, presentExtraction(result), http.StatusCreated)
}

// handleDocumentExtraction returns the newest recorded version, or the version
// named by ?version=. A version is immutable once written, so an answer stays
// true after a later extraction runs.
func (s *Server) handleDocumentExtraction(w http.ResponseWriter, r *http.Request, studentID, documentID string) {
	if s.extractions == nil {
		writeError(w, "extraction is not enabled", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var (
		result *extractions.Result
		err    error
	)
	if raw := strings.TrimSpace(r.URL.Query().Get("version")); raw != "" {
		version, convErr := strconv.Atoi(raw)
		if convErr != nil || version <= 0 {
			writeError(w, "invalid version", http.StatusBadRequest)
			return
		}
		result, err = s.extractions.Version(r.Context(), studentID, documentID, version)
	} else {
		result, err = s.extractions.Latest(r.Context(), studentID, documentID)
	}
	if err != nil {
		if errors.Is(err, extractions.ErrNotFound) {
			writeError(w, "this document has no extraction yet", http.StatusNotFound)
			return
		}
		log.Printf("documents: read extraction: %v", err)
		writeError(w, "could not read the extraction", http.StatusInternalServerError)
		return
	}
	writeJSON(w, presentExtraction(result))
}

func extractionErrorStatus(err error) (int, string) {
	switch {
	case errors.Is(err, extractions.ErrNotFound):
		return http.StatusNotFound, "that document is not in your library"
	case errors.Is(err, extract.ErrUnsupported):
		return http.StatusUnsupportedMediaType, "that file type cannot be extracted"
	case errors.Is(err, extract.ErrNeedsOCR):
		return http.StatusUnprocessableEntity, "that file has no selectable text; it needs OCR first"
	case errors.Is(err, extract.ErrEncrypted):
		return http.StatusUnprocessableEntity, "that file is encrypted or password protected"
	case errors.Is(err, extract.ErrTooLarge), errors.Is(err, extractions.ErrTooLarge):
		return http.StatusRequestEntityTooLarge, "that document is too large to extract"
	case errors.Is(err, extract.ErrTooManyPages), errors.Is(err, extract.ErrEmpty):
		return http.StatusUnprocessableEntity, "that document cannot be extracted"
	default:
		return http.StatusInternalServerError, "the document could not be extracted"
	}
}

func extractionAuditReason(err error) string {
	switch {
	case errors.Is(err, extractions.ErrNotFound):
		return "not_found"
	case errors.Is(err, extract.ErrUnsupported):
		return "unsupported_type"
	case errors.Is(err, extract.ErrNeedsOCR):
		return "needs_ocr"
	case errors.Is(err, extract.ErrEncrypted):
		return "encrypted"
	case errors.Is(err, extract.ErrTooLarge), errors.Is(err, extractions.ErrTooLarge), errors.Is(err, extract.ErrTooManyPages):
		return "too_large"
	case errors.Is(err, extract.ErrEmpty):
		return "empty"
	default:
		return "extract_failed"
	}
}
