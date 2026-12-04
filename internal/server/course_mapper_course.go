package server

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/chuma-beep/mathua/internal/audit"
	"github.com/chuma-beep/mathua/internal/credentials"
	"github.com/chuma-beep/mathua/internal/integrations"
)

const (
	maxCourseLMSImportBody   = 4 << 10
	maxCourseLMSPages        = 3
	maxCourseLMSWorkItems    = 150
	maxCourseLMSNameRunes    = 160
	maxCourseLMSSectionRunes = 100
)

// handleCourseMapperImportCourse pulls a connected Google Classroom or Canvas
// class (syllabus body when supported, plus published coursework titles and
// descriptions) and maps it directly through the standard Course Mapper v3
// pipeline.
func (s *Server) handleCourseMapperImportCourse(w http.ResponseWriter, r *http.Request, studentID string) {
	if r.Method != http.MethodPost {
		writeError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.integrationsEnabled || s.integrations == nil {
		writeError(w, "connected apps are not enabled", http.StatusNotFound)
		return
	}
	if s.integrationsPaused(w, r, studentID) {
		return
	}

	var req struct {
		Provider      string `json:"provider"`
		Account       string `json:"account"`
		CourseID      string `json:"course_id"`
		CourseName    string `json:"course_name"`
		CourseSection string `json:"course_section"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCourseLMSImportBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, "invalid request", http.StatusBadRequest)
		return
	}
	provider := strings.TrimSpace(req.Provider)
	courseID := strings.TrimSpace(req.CourseID)
	if provider == "" || courseID == "" {
		writeError(w, "provider and course_id are required", http.StatusBadRequest)
		return
	}

	accountID, status, message := s.resolveIntegrationAccount(r, studentID, provider, strings.TrimSpace(req.Account))
	if status != 0 {
		writeError(w, message, status)
		return
	}
	binding := credentials.Binding{
		StudentID:         studentID,
		Provider:          provider,
		ExternalAccountID: accountID,
	}

	// Fetch up to maxCourseLMSPages of published coursework.
	var coursework []integrations.Coursework
	pageToken := ""
	for pageNum := 0; pageNum < maxCourseLMSPages; pageNum++ {
		page, err := s.integrations.ListClassroomCoursework(r.Context(), binding, courseID, pageToken)
		if err != nil {
			s.recordCourseLMSAudit(r, studentID, provider, "failed", courseAuditReason(err))
			log.Printf("course import lms: coursework %s: %v", provider, err)
			writeError(w, courseClientMessage(err), courseClientStatus(err))
			return
		}
		for _, item := range page.Coursework {
			if len(coursework) >= maxCourseLMSWorkItems {
				break
			}
			coursework = append(coursework, item)
		}
		if page.NextPageToken == "" || len(coursework) >= maxCourseLMSWorkItems {
			break
		}
		pageToken = page.NextPageToken
	}

	// Fetch optional syllabus body (supported by Canvas; empty on Classroom).
	syllabusBody, syllabusErr := s.integrations.GetCourseSyllabus(r.Context(), binding, courseID)
	if syllabusErr != nil {
		// Keep going if coursework already succeeded; log only the class error.
		log.Printf("course import lms: syllabus %s: %v", provider, syllabusErr)
	}

	courseName := truncateRunes(strings.TrimSpace(req.CourseName), maxCourseLMSNameRunes)
	courseSection := truncateRunes(strings.TrimSpace(req.CourseSection), maxCourseLMSSectionRunes)
	if courseName == "" {
		// Look up the class name from the learner's course list if omitted.
		if listPage, err := s.integrations.ListClassroomCourses(r.Context(), binding, ""); err == nil {
			for _, c := range listPage.Courses {
				if c.ID == courseID {
					courseName = truncateRunes(strings.TrimSpace(c.Name), maxCourseLMSNameRunes)
					if courseSection == "" {
						courseSection = truncateRunes(strings.TrimSpace(c.Section), maxCourseLMSSectionRunes)
					}
					break
				}
			}
		}
	}
	if courseName == "" {
		courseName = "Imported class"
	}

	md := buildLMSCourseMarkdown(courseName, courseSection, syllabusBody, coursework)
	if strings.TrimSpace(syllabusBody) == "" && len(coursework) == 0 {
		writeError(w, "This class has no syllabus or published coursework to map yet.", http.StatusUnprocessableEntity)
		return
	}

	filename := cleanLMSFilename(courseName) + ".md"
	s.recordCourseLMSAudit(r, studentID, provider, "ok", "")
	s.ingestCourseDocumentBytes(w, r, studentID, filename, []byte(md))
}

func buildLMSCourseMarkdown(courseName, section, syllabusBody string, coursework []integrations.Coursework) string {
	var b strings.Builder
	b.WriteString("# ")
	b.WriteString(courseName)
	b.WriteByte('\n')
	if section != "" {
		b.WriteString("Course Code: ")
		b.WriteString(section)
		b.WriteByte('\n')
	}
	b.WriteByte('\n')

	if trimmed := strings.TrimSpace(syllabusBody); trimmed != "" {
		b.WriteString("## Syllabus\n\n")
		b.WriteString(trimmed)
		b.WriteString("\n\n")
	}

	if len(coursework) > 0 {
		b.WriteString("## Coursework and topics\n\n")
		for _, item := range coursework {
			title := strings.TrimSpace(item.Title)
			if title == "" {
				continue
			}
			b.WriteString("- ")
			b.WriteString(title)
			if item.DueDate != "" {
				b.WriteString(" (due ")
				b.WriteString(item.DueDate)
				b.WriteByte(')')
			}
			if desc := strings.TrimSpace(item.Description); desc != "" {
				b.WriteString(": ")
				b.WriteString(desc)
			}
			b.WriteByte('\n')
		}
	}
	return b.String()
}

func cleanLMSFilename(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_':
			b.WriteByte('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "class-syllabus"
	}
	if len(out) > 64 {
		out = out[:64]
	}
	return out
}

func (s *Server) recordCourseLMSAudit(r *http.Request, studentID, provider, outcome, reason string) {
	if s.audit == nil || studentID == "" {
		return
	}
	meta := map[string]string{"provider": provider}
	if reason != "" {
		meta["reason"] = reason
	}
	if err := s.audit.Record(r.Context(), audit.Event{
		StudentID:  studentID,
		Action:     "course_map.import_course",
		TargetType: "integration",
		TargetID:   provider,
		Outcome:    outcome,
		Metadata:   meta,
	}); err != nil {
		log.Printf("audit: course_map.import_course: %v", err)
	}
}
