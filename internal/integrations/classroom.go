package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/integrations/oauth"
)

const (
	classroomAPIBase = "https://classroom.googleapis.com/v1"
	// ClassroomCoursesRead is the read-only course scope. It cannot create,
	// archive or modify a course.
	ClassroomCoursesRead = "https://www.googleapis.com/auth/classroom.courses.readonly"
	// ClassroomCourseworkRead reads the signed-in learner's own coursework. It
	// is not the teacher variant and cannot read another learner's work.
	ClassroomCourseworkRead = "https://www.googleapis.com/auth/classroom.coursework.me.readonly"
	maxClassroomBody        = 1 << 20
	maxClassroomPage        = 100
	maxCourseworkChars      = 400
)

var (
	// ErrClassroomQuery is an unusable id, paging token or argument. It is the
	// provider-neutral course error, so one server mapping covers both course
	// providers.
	ErrClassroomQuery = ErrCourseQuery
	// ErrClassroomNotFound means the course or coursework is not visible to
	// this grant.
	ErrClassroomNotFound = ErrCourseNotFound
	// ErrClassroomForbidden means the grant is missing, expired or was revoked.
	ErrClassroomForbidden = ErrCourseForbidden
)

var (
	classroomIDPattern    = regexp.MustCompile(`^[A-Za-z0-9_-]{1,200}$`)
	classroomTokenPattern = regexp.MustCompile(`^[A-Za-z0-9_.=-]{1,1000}$`)
)

// ClassroomConfig is the server-owned registration for Google Classroom. It is
// separate from the Google Drive client so a deployment can enable one without
// the other, and so each consent screen asks for the narrowest scope.
type ClassroomConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
	HTTPClient   *http.Client
}

// The Classroom types are aliases of the provider-neutral course types, so an
// existing caller keeps its names while the server route, the settings panel and
// the Canvas provider share one shape.
type (
	// ClassroomCourse is one class the learner belongs to. It carries no
	// roster and no grades.
	ClassroomCourse = Course
	// ClassroomCoursework is one published assignment or material title. The
	// description is truncated, and no submission or grade is read.
	ClassroomCoursework = Coursework
	// ClassroomCoursePage is one page of classes and the token for the next.
	ClassroomCoursePage = CoursePage
	// ClassroomCourseworkPage is one page of coursework and the token for the
	// next page.
	ClassroomCourseworkPage = CourseworkPage
	// ClassroomAPI is the read-only course surface. It is deliberately not a
	// file surface: Classroom materials point at Drive files, and downloading
	// those would need a Drive scope this provider does not request.
	ClassroomAPI = CourseAPI
)

// classroomProvider implements Provider and CourseProvider.
type classroomProvider struct {
	config    oauth.Config
	client    *http.Client
	classroom ClassroomAPI
}

// NewClassroomProvider validates the registration and fixes the endpoints.
func NewClassroomProvider(cfg ClassroomConfig) (*classroomProvider, error) {
	clientID := strings.TrimSpace(cfg.ClientID)
	clientSecret := strings.TrimSpace(cfg.ClientSecret)
	redirectURL := strings.TrimSpace(cfg.RedirectURL)
	if clientID == "" || clientSecret == "" || redirectURL == "" {
		return nil, errors.New("integrations: classroom client id, secret and redirect are required")
	}
	scopes := append([]string(nil), cfg.Scopes...)
	if len(scopes) == 0 {
		scopes = []string{ClassroomCoursesRead, ClassroomCourseworkRead, "openid", "email", "profile"}
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &classroomProvider{
		config: oauth.Config{
			Provider:     "classroom",
			ClientID:     clientID,
			ClientSecret: clientSecret,
			AuthURL:      googleAuthURL,
			TokenURL:     googleTokenURL,
			RedirectURL:  redirectURL,
			Scopes:       scopes,
			UsePKCE:      true,
			ClientAuth:   oauth.ClientAuthPost,
			ExtraAuthParams: map[string]string{
				"access_type": "offline",
				"prompt":      "consent",
			},
			HTTPClient: client,
		},
		client:    client,
		classroom: newGoogleClassroomWithBase(classroomAPIBase, client),
	}, nil
}

// Name implements Provider.
func (c *classroomProvider) Name() string { return "classroom" }

// Label implements Provider.
func (c *classroomProvider) Label() string { return "Google Classroom" }

// OAuthConfig implements Provider and returns copies so a caller cannot mutate
// the registration.
func (c *classroomProvider) OAuthConfig() oauth.Config {
	cfg := c.config
	cfg.Scopes = append([]string(nil), c.config.Scopes...)
	if c.config.ExtraAuthParams != nil {
		cfg.ExtraAuthParams = make(map[string]string, len(c.config.ExtraAuthParams))
		for key, value := range c.config.ExtraAuthParams {
			cfg.ExtraAuthParams[key] = value
		}
	}
	return cfg
}

// Courses implements CourseProvider.
func (c *classroomProvider) Courses() CourseAPI { return c.classroom }

// Classroom is kept as the Classroom-named accessor for existing callers.
func (c *classroomProvider) Classroom() ClassroomAPI { return c.classroom }

// FetchAccount asks Google which account the token belongs to. The URL is fixed
// in this package, so a token response cannot choose where the request goes.
func (c *classroomProvider) FetchAccount(ctx context.Context, token oauth.Token) (Account, error) {
	if strings.TrimSpace(token.AccessToken) == "" {
		return Account{}, errors.New("integrations: classroom access token is empty")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, googleUserInfoURL, nil)
	if err != nil {
		return Account{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	req.Header.Set("Accept", "application/json")
	res, err := c.client.Do(req)
	if err != nil {
		return Account{}, fmt.Errorf("integrations: classroom account: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Account{}, fmt.Errorf("integrations: classroom account status %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxGoogleAccountBody+1))
	if err != nil {
		return Account{}, fmt.Errorf("integrations: classroom account read: %w", err)
	}
	if len(body) > maxGoogleAccountBody {
		return Account{}, errors.New("integrations: classroom account response is too large")
	}
	var info struct {
		ID    string `json:"id"`
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if err := json.Unmarshal(body, &info); err != nil {
		return Account{}, fmt.Errorf("integrations: classroom account decode: %w", err)
	}
	if strings.TrimSpace(info.ID) == "" {
		return Account{}, errors.New("integrations: classroom account has no id")
	}
	return Account{ID: info.ID, Email: info.Email, Name: info.Name}, nil
}

// googleClassroom reads one learner's classes through the Classroom API.
type googleClassroom struct {
	base   string
	client *http.Client
}

func newGoogleClassroomWithBase(base string, client *http.Client) *googleClassroom {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &googleClassroom{base: strings.TrimRight(base, "/"), client: client}
}

// ListCourses implements ClassroomAPI. Only active courses are returned, and a
// page token is validated before it is used.
func (g *googleClassroom) ListCourses(ctx context.Context, accessToken, pageToken string) (ClassroomCoursePage, error) {
	if strings.TrimSpace(accessToken) == "" {
		return ClassroomCoursePage{}, ErrClassroomForbidden
	}
	query := url.Values{}
	query.Set("pageSize", fmt.Sprintf("%d", maxClassroomPage))
	query.Set("courseStates", "ACTIVE")
	query.Set("fields", "nextPageToken,courses(id,name,section,room,courseState,alternateLink)")
	if pageToken != "" {
		if !classroomTokenPattern.MatchString(pageToken) {
			return ClassroomCoursePage{}, ErrClassroomQuery
		}
		query.Set("pageToken", pageToken)
	}
	body, err := g.get(ctx, accessToken, g.base+"/courses?"+query.Encode())
	if err != nil {
		return ClassroomCoursePage{}, err
	}
	var raw struct {
		Courses []struct {
			ID            string `json:"id"`
			Name          string `json:"name"`
			Section       string `json:"section"`
			Room          string `json:"room"`
			CourseState   string `json:"courseState"`
			AlternateLink string `json:"alternateLink"`
		} `json:"courses"`
		NextPageToken string `json:"nextPageToken"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return ClassroomCoursePage{}, fmt.Errorf("integrations: classroom list decode: %w", err)
	}
	page := ClassroomCoursePage{Courses: make([]ClassroomCourse, 0, len(raw.Courses))}
	for _, course := range raw.Courses {
		if !classroomIDPattern.MatchString(course.ID) || strings.TrimSpace(course.Name) == "" {
			continue
		}
		page.Courses = append(page.Courses, ClassroomCourse{
			ID:            course.ID,
			Name:          course.Name,
			Section:       course.Section,
			Room:          course.Room,
			State:         course.CourseState,
			AlternateLink: course.AlternateLink,
		})
	}
	if classroomTokenPattern.MatchString(raw.NextPageToken) {
		page.NextPageToken = raw.NextPageToken
	}
	return page, nil
}

// ListCoursework implements ClassroomAPI. Published work only, and only the
// learner's own view: no submissions, grades or teacher-only fields.
func (g *googleClassroom) ListCoursework(ctx context.Context, accessToken, courseID, pageToken string) (ClassroomCourseworkPage, error) {
	if strings.TrimSpace(accessToken) == "" {
		return ClassroomCourseworkPage{}, ErrClassroomForbidden
	}
	if !classroomIDPattern.MatchString(courseID) {
		return ClassroomCourseworkPage{}, ErrClassroomQuery
	}
	query := url.Values{}
	query.Set("pageSize", fmt.Sprintf("%d", maxClassroomPage))
	query.Set("courseWorkStates", "PUBLISHED")
	query.Set("orderBy", "dueDate desc")
	query.Set("fields", "nextPageToken,courseWork(id,title,description,workType,state,alternateLink,dueDate)")
	if pageToken != "" {
		if !classroomTokenPattern.MatchString(pageToken) {
			return ClassroomCourseworkPage{}, ErrClassroomQuery
		}
		query.Set("pageToken", pageToken)
	}
	body, err := g.get(ctx, accessToken, g.base+"/courses/"+courseID+"/coursework?"+query.Encode())
	if err != nil {
		return ClassroomCourseworkPage{}, err
	}
	var raw struct {
		CourseWork []struct {
			ID            string `json:"id"`
			Title         string `json:"title"`
			Description   string `json:"description"`
			WorkType      string `json:"workType"`
			State         string `json:"state"`
			AlternateLink string `json:"alternateLink"`
			DueDate       *struct {
				Year  int `json:"year"`
				Month int `json:"month"`
				Day   int `json:"day"`
			} `json:"dueDate"`
		} `json:"courseWork"`
		NextPageToken string `json:"nextPageToken"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return ClassroomCourseworkPage{}, fmt.Errorf("integrations: classroom coursework decode: %w", err)
	}
	page := ClassroomCourseworkPage{Coursework: make([]ClassroomCoursework, 0, len(raw.CourseWork))}
	for _, work := range raw.CourseWork {
		if !classroomIDPattern.MatchString(work.ID) || strings.TrimSpace(work.Title) == "" {
			continue
		}
		page.Coursework = append(page.Coursework, ClassroomCoursework{
			ID:            work.ID,
			CourseID:      courseID,
			Title:         work.Title,
			Description:   truncateChars(work.Description, maxCourseworkChars),
			WorkType:      work.WorkType,
			State:         work.State,
			DueDate:       classroomDueDate(work.DueDate),
			AlternateLink: work.AlternateLink,
		})
	}
	if classroomTokenPattern.MatchString(raw.NextPageToken) {
		page.NextPageToken = raw.NextPageToken
	}
	return page, nil
}

func (g *googleClassroom) get(ctx context.Context, accessToken, target string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, fmt.Errorf("integrations: classroom request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	res, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("integrations: classroom request: %w", err)
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusOK:
	case res.StatusCode == http.StatusNotFound:
		return nil, ErrClassroomNotFound
	case res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden:
		return nil, ErrClassroomForbidden
	case res.StatusCode == http.StatusBadRequest:
		return nil, ErrClassroomQuery
	default:
		return nil, fmt.Errorf("integrations: classroom status %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxClassroomBody+1))
	if err != nil {
		return nil, fmt.Errorf("integrations: classroom read: %w", err)
	}
	if len(body) > maxClassroomBody {
		return nil, errors.New("integrations: classroom response is too large")
	}
	return body, nil
}

// classroomDueDate renders Google's date-only due date as YYYY-MM-DD. The API
// documents it in the course's time zone, so no clock is invented here.
func classroomDueDate(due *struct {
	Year  int `json:"year"`
	Month int `json:"month"`
	Day   int `json:"day"`
}) string {
	if due == nil || due.Year < 2000 || due.Month < 1 || due.Month > 12 || due.Day < 1 || due.Day > 31 {
		return ""
	}
	return fmt.Sprintf("%04d-%02d-%02d", due.Year, due.Month, due.Day)
}

// truncateChars bounds a description without splitting a multi-byte rune.
func truncateChars(value string, limit int) string {
	value = strings.TrimSpace(value)
	if limit <= 0 || len(value) <= limit {
		return value
	}
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit]) + "…"
}
