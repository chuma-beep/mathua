package integrations

import (
	"context"
	"errors"
)

// Course-surface errors are provider-neutral, so the server maps one set for
// Classroom and Canvas. Provider-specific names below are aliases.
var (
	// ErrCourseQuery is an unusable id, page token or argument.
	ErrCourseQuery = errors.New("integrations: course query is not valid")
	// ErrCourseNotFound means the course item is not visible to this grant.
	ErrCourseNotFound = errors.New("integrations: course item not found")
	// ErrCourseForbidden means the grant is missing, expired or was revoked.
	ErrCourseForbidden = errors.New("integrations: course access denied")
)

// The course surface is deliberately provider-neutral. Google Classroom and
// Canvas describe a class differently, but a learner sees the same two things:
// the classes they belong to, and the titles inside one class. Keeping the
// types here means the server route, the settings panel and the tests do not
// grow a second vocabulary for every provider added later.
//
// Nothing in this file carries a roster, a submission or a grade. A class
// title with a due date is the whole payload.

// Course is one class the learner belongs to.
type Course struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Section       string `json:"section,omitempty"`
	Room          string `json:"room,omitempty"`
	State         string `json:"state,omitempty"`
	AlternateLink string `json:"alternate_link,omitempty"`
}

// Coursework is one published assignment or material title. The description is
// truncated by the adapter, and no submission or grade is read.
type Coursework struct {
	ID            string `json:"id"`
	CourseID      string `json:"course_id"`
	Title         string `json:"title"`
	Description   string `json:"description,omitempty"`
	WorkType      string `json:"work_type,omitempty"`
	State         string `json:"state,omitempty"`
	DueDate       string `json:"due_date,omitempty"`
	AlternateLink string `json:"alternate_link,omitempty"`
}

// CoursePage is one page of classes and the token for the next page.
type CoursePage struct {
	Courses       []Course `json:"courses"`
	NextPageToken string   `json:"next_page_token"`
}

// CourseworkPage is one page of coursework and the token for the next page.
type CourseworkPage struct {
	Coursework    []Coursework `json:"coursework"`
	NextPageToken string       `json:"next_page_token"`
}

// CourseAPI is the read-only course surface. It is deliberately not a file
// surface: reading attachments would need a file scope the course providers do
// not request.
type CourseAPI interface {
	ListCourses(ctx context.Context, accessToken, pageToken string) (CoursePage, error)
	ListCoursework(ctx context.Context, accessToken, courseID, pageToken string) (CourseworkPage, error)
}

// CourseSyllabusAPI is an optional extension for LMS providers (such as Canvas)
// that expose a course syllabus body alongside published coursework.
type CourseSyllabusAPI interface {
	GetCourseSyllabus(ctx context.Context, accessToken, courseID string) (string, error)
}
