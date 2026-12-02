package server

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/chuma-beep/mathua/internal/credentials"
	"github.com/chuma-beep/mathua/internal/integrations"
)

// handleIntegrationCourses lists the active classes a Google Classroom grant
// can see. It is a browse call: metadata only, no roster, no grade and no
// token.
func (s *Server) handleIntegrationCourses(w http.ResponseWriter, r *http.Request, provider string) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	query := r.URL.Query()
	accountID, status, message := s.resolveIntegrationAccount(r, studentID, provider, query.Get("account"))
	if status != 0 {
		writeError(w, message, status)
		return
	}
	binding := credentials.Binding{StudentID: studentID, Provider: provider, ExternalAccountID: accountID}
	page, err := s.integrations.ListClassroomCourses(r.Context(), binding, query.Get("page_token"))
	if err != nil {
		s.recordIntegrationAudit(r, studentID, "integration.browse", provider, "failed",
			map[string]string{"reason": courseAuditReason(err)})
		log.Printf("integrations: courses %s: %v", provider, err)
		writeError(w, courseClientMessage(err), courseClientStatus(err))
		return
	}
	writeJSON(w, map[string]any{
		"courses":         page.Courses,
		"next_page_token": page.NextPageToken,
	})
}

// handleIntegrationCoursework lists published titles in one class. The class id
// is the only argument, and the learner sees their own view of the work.
func (s *Server) handleIntegrationCoursework(w http.ResponseWriter, r *http.Request, provider string) {
	if r.Method != http.MethodGet {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	studentID, _ := r.Context().Value(authStudentKey{}).(string)
	if studentID == "" {
		writeError(w, "authentication required", http.StatusUnauthorized)
		return
	}
	query := r.URL.Query()
	courseID := strings.TrimSpace(query.Get("course"))
	if courseID == "" {
		writeError(w, "choose a class first", http.StatusBadRequest)
		return
	}
	accountID, status, message := s.resolveIntegrationAccount(r, studentID, provider, query.Get("account"))
	if status != 0 {
		writeError(w, message, status)
		return
	}
	binding := credentials.Binding{StudentID: studentID, Provider: provider, ExternalAccountID: accountID}
	page, err := s.integrations.ListClassroomCoursework(r.Context(), binding, courseID, query.Get("page_token"))
	if err != nil {
		s.recordIntegrationAudit(r, studentID, "integration.browse", provider, "failed",
			map[string]string{"reason": courseAuditReason(err)})
		log.Printf("integrations: coursework %s: %v", provider, err)
		writeError(w, courseClientMessage(err), courseClientStatus(err))
		return
	}
	writeJSON(w, map[string]any{
		"coursework":      page.Coursework,
		"next_page_token": page.NextPageToken,
	})
}

func courseClientStatus(err error) int {
	switch {
	case errors.Is(err, integrations.ErrClassroomQuery):
		return http.StatusBadRequest
	case errors.Is(err, integrations.ErrClassroomNotFound):
		return http.StatusNotFound
	case errors.Is(err, integrations.ErrClassroomForbidden), errors.Is(err, integrations.ErrReconnectRequired):
		return http.StatusConflict
	case errors.Is(err, integrations.ErrProviderNotFound):
		return http.StatusNotFound
	default:
		return http.StatusBadGateway
	}
}

func courseClientMessage(err error) string {
	switch {
	case errors.Is(err, integrations.ErrClassroomQuery):
		return "invalid class request"
	case errors.Is(err, integrations.ErrClassroomNotFound):
		return "that class is not available"
	case errors.Is(err, integrations.ErrClassroomForbidden), errors.Is(err, integrations.ErrReconnectRequired):
		return "reconnect the account to continue"
	case errors.Is(err, integrations.ErrProviderNotFound):
		return "this provider has no classes"
	default:
		return "the classes could not be read"
	}
}

func courseAuditReason(err error) string {
	switch {
	case errors.Is(err, integrations.ErrClassroomQuery):
		return "invalid_query"
	case errors.Is(err, integrations.ErrClassroomNotFound):
		return "not_found"
	case errors.Is(err, integrations.ErrClassroomForbidden):
		return "forbidden"
	case errors.Is(err, integrations.ErrReconnectRequired):
		return "reconnect_required"
	case errors.Is(err, integrations.ErrProviderNotFound):
		return "no_course_surface"
	default:
		return "provider_failed"
	}
}
