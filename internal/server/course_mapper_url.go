package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/chuma-beep/mathua/internal/coursemapper"
)

const maxCourseURLRequestBody = 4 << 10

// handleCourseMapperFromURL downloads a public syllabus or course outline from
// a learner-supplied HTTPS link and runs it through the same extraction and
// mapping pipeline as a direct file upload.
func (s *Server) handleCourseMapperFromURL(w http.ResponseWriter, r *http.Request, studentID string) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		URL string `json:"url"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCourseURLRequestBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, "invalid request", http.StatusBadRequest)
		return
	}
	rawURL := strings.TrimSpace(req.URL)
	if rawURL == "" {
		writeError(w, "enter a public https:// link", http.StatusBadRequest)
		return
	}

	maxBytes := courseMapperMaxBytes()
	fetcher := s.courseMapperURLFetch
	if fetcher == nil {
		fetcher = coursemapper.FetchDocumentURL
	}
	fetched, err := fetcher(r.Context(), rawURL, maxBytes)
	if err != nil {
		status, msg := courseMapperFetchError(err, maxBytes)
		writeError(w, msg, status)
		return
	}
	if len(fetched.Data) == 0 {
		writeError(w, "the linked document is empty", http.StatusUnprocessableEntity)
		return
	}
	if int64(len(fetched.Data)) > maxBytes {
		writeError(w, fmt.Sprintf("the linked document is larger than %d bytes", maxBytes), http.StatusRequestEntityTooLarge)
		return
	}
	filename := cleanUploadName(fetched.Filename)
	if filename == "" {
		filename = "linked-syllabus.md"
	}
	s.ingestCourseDocumentBytes(w, r, studentID, filename, fetched.Data)
}

func courseMapperFetchError(err error, maxBytes int64) (int, string) {
	switch {
	case errors.Is(err, coursemapper.ErrInvalidURL):
		return http.StatusBadRequest, "Enter a valid https:// link to a public PDF, DOCX, Markdown or syllabus webpage."
	case errors.Is(err, coursemapper.ErrBlockedURL):
		return http.StatusBadRequest, "That link points to a private or blocked address. Use a public https:// link."
	case errors.Is(err, coursemapper.ErrSignInRequired):
		return http.StatusUnprocessableEntity, "That link requires sign-in. Make the document publicly readable or download it and upload the file."
	case errors.Is(err, coursemapper.ErrDocumentTooLarge):
		return http.StatusRequestEntityTooLarge, fmt.Sprintf("The linked document is larger than %d bytes.", maxBytes)
	case errors.Is(err, coursemapper.ErrTooManyRedirects):
		return http.StatusUnprocessableEntity, "The link redirected too many times. Use a direct link to the document."
	default:
		return http.StatusUnprocessableEntity, "Could not fetch the linked document. Check that the link is public and reachable, or download it and upload the file."
	}
}
