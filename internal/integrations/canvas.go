package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/integrations/oauth"
)

const (
	// canvasAPIPath is appended to the institution base URL. Canvas is
	// self-hosted per institution, so the host is configuration and only the
	// path below it is fixed.
	canvasAPIPath = "/api/v1"
	// canvasAuthPath and canvasTokenPath are the OAuth2 endpoints Canvas
	// exposes under the institution host.
	canvasAuthPath  = "/login/oauth2/auth"
	canvasTokenPath = "/login/oauth2/token"

	maxCanvasBody      = 1 << 20
	maxCanvasPage      = 100
	maxCanvasTitleLen  = 300
	maxCanvasDescChars = 400
)

var (
	// ErrCanvasQuery is an unusable course id, page token or configuration.
	ErrCanvasQuery = ErrCourseQuery
	// ErrCanvasNotFound means the class is not visible to this grant.
	ErrCanvasNotFound = ErrCourseNotFound
	// ErrCanvasForbidden means the grant is missing, expired or was revoked.
	ErrCanvasForbidden = ErrCourseForbidden
)

// CanvasConfig is the server-owned registration for one Canvas institution.
// The base URL is required because Canvas is not a single hosted service: each
// school runs its own instance.
type CanvasConfig struct {
	BaseURL      string
	ClientID     string
	ClientSecret string
	RedirectURL  string
	// Scopes is accepted for symmetry but Canvas OAuth2 does not use a scope
	// list, so the authorization request omits the parameter.
	Scopes     []string
	HTTPClient *http.Client
}

// canvasProvider implements Provider and CourseProvider for Canvas LMS.
type canvasProvider struct {
	config  oauth.Config
	courses *canvasCourses
}

// NewCanvasProvider validates the registration and derives the endpoints from
// the institution base URL. A base URL with a path, query or fragment is
// rejected: the API path is appended by this package.
func NewCanvasProvider(cfg CanvasConfig) (*canvasProvider, error) {
	base, err := canvasBase(cfg.BaseURL)
	if err != nil {
		return nil, err
	}
	clientID := strings.TrimSpace(cfg.ClientID)
	clientSecret := strings.TrimSpace(cfg.ClientSecret)
	redirectURL := strings.TrimSpace(cfg.RedirectURL)
	if clientID == "" || clientSecret == "" || redirectURL == "" {
		return nil, errors.New("integrations: canvas client id, secret and redirect are required")
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	return &canvasProvider{
		config: oauth.Config{
			Provider:     "canvas",
			ClientID:     clientID,
			ClientSecret: clientSecret,
			AuthURL:      base + canvasAuthPath,
			TokenURL:     base + canvasTokenPath,
			RedirectURL:  redirectURL,
			// Canvas keeps the grant alive with its own refresh token, so the
			// authorization request asks for offline access the way Canvas
			// documents it.
			ExtraAuthParams: map[string]string{"access_type": "offline"},
			UsePKCE:         true,
			ClientAuth:      oauth.ClientAuthPost,
			HTTPClient:      client,
		},
		courses: newCanvasCourses(base+canvasAPIPath, client),
	}, nil
}

// Name implements Provider.
func (p *canvasProvider) Name() string { return "canvas" }

// Label implements Provider.
func (p *canvasProvider) Label() string { return "Canvas LMS" }

// OAuthConfig implements Provider. Callers receive copies so a caller cannot
// mutate the registration.
func (p *canvasProvider) OAuthConfig() oauth.Config {
	cfg := p.config
	cfg.Scopes = append([]string(nil), p.config.Scopes...)
	if p.config.ExtraAuthParams != nil {
		cfg.ExtraAuthParams = make(map[string]string, len(p.config.ExtraAuthParams))
		for key, value := range p.config.ExtraAuthParams {
			cfg.ExtraAuthParams[key] = value
		}
	}
	return cfg
}

// Courses implements CourseProvider.
func (p *canvasProvider) Courses() CourseAPI { return p.courses }

// FetchAccount asks Canvas who the token belongs to. Canvas has no OpenID
// userinfo endpoint, so the identity comes from the API's own user record.
func (p *canvasProvider) FetchAccount(ctx context.Context, token oauth.Token) (Account, error) {
	if strings.TrimSpace(token.AccessToken) == "" {
		return Account{}, errors.New("integrations: canvas access token is empty")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.courses.base+"/users/self", nil)
	if err != nil {
		return Account{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	req.Header.Set("Accept", "application/json")
	res, err := p.courses.client.Do(req)
	if err != nil {
		return Account{}, fmt.Errorf("integrations: canvas account: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Account{}, fmt.Errorf("integrations: canvas account status %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxCanvasBody+1))
	if err != nil {
		return Account{}, fmt.Errorf("integrations: canvas account read: %w", err)
	}
	if len(body) > maxCanvasBody {
		return Account{}, errors.New("integrations: canvas account response is too large")
	}
	var raw struct {
		ID      json.Number `json:"id"`
		Name    string      `json:"name"`
		LoginID string      `json:"login_id"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return Account{}, fmt.Errorf("integrations: canvas account decode: %w", err)
	}
	id := strings.TrimSpace(raw.ID.String())
	if id == "" {
		return Account{}, errors.New("integrations: canvas account has no id")
	}
	return Account{ID: id, Email: raw.LoginID, Name: raw.Name}, nil
}

// canvasCourses reads one learner's classes through the Canvas REST API.
type canvasCourses struct {
	base   string
	client *http.Client
}

func newCanvasCourses(base string, client *http.Client) *canvasCourses {
	return &canvasCourses{base: strings.TrimRight(base, "/"), client: client}
}

// ListCourses returns active enrolments. The page token is a Canvas page
// number, because Canvas paginates with a Link header rather than an opaque
// token.
func (c *canvasCourses) ListCourses(ctx context.Context, accessToken, pageToken string) (CoursePage, error) {
	page, err := canvasPage(pageToken)
	if err != nil {
		return CoursePage{}, err
	}
	target := c.base + "/courses?enrollment_state=active&enrollment_type=student&per_page=" +
		strconv.Itoa(maxCanvasPage) + "&page=" + strconv.Itoa(page)
	body, next, err := c.get(ctx, accessToken, target)
	if err != nil {
		return CoursePage{}, err
	}
	var raw []struct {
		ID            json.Number `json:"id"`
		Name          string      `json:"name"`
		CourseCode    string      `json:"course_code"`
		WorkflowState string      `json:"workflow_state"`
		HTMLURL       string      `json:"html_url"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return CoursePage{}, fmt.Errorf("%w: canvas courses decode: %v", ErrCourseQuery, err)
	}
	out := CoursePage{NextPageToken: next}
	for _, course := range raw {
		id := strings.TrimSpace(course.ID.String())
		name := strings.TrimSpace(course.Name)
		if !validCanvasID(id) || name == "" {
			continue
		}
		out.Courses = append(out.Courses, Course{
			ID:            id,
			Name:          name,
			Section:       strings.TrimSpace(course.CourseCode),
			State:         strings.TrimSpace(course.WorkflowState),
			AlternateLink: safeCanvasLink(course.HTMLURL),
		})
	}
	return out, nil
}

// ListCoursework returns published assignment titles for one class. A
// description is stripped of markup before it is truncated, so a caller never
// renders institution HTML.
func (c *canvasCourses) ListCoursework(ctx context.Context, accessToken, courseID, pageToken string) (CourseworkPage, error) {
	if !validCanvasID(courseID) {
		return CourseworkPage{}, fmt.Errorf("%w: course id", ErrCourseQuery)
	}
	page, err := canvasPage(pageToken)
	if err != nil {
		return CourseworkPage{}, err
	}
	target := c.base + "/courses/" + url.PathEscape(courseID) + "/assignments?per_page=" +
		strconv.Itoa(maxCanvasPage) + "&page=" + strconv.Itoa(page)
	body, next, err := c.get(ctx, accessToken, target)
	if err != nil {
		return CourseworkPage{}, err
	}
	var raw []struct {
		ID          json.Number `json:"id"`
		CourseID    json.Number `json:"course_id"`
		Name        string      `json:"name"`
		Description string      `json:"description"`
		DueAt       string      `json:"due_at"`
		HTMLURL     string      `json:"html_url"`
		Published   bool        `json:"published"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return CourseworkPage{}, fmt.Errorf("%w: canvas assignments decode: %v", ErrCourseQuery, err)
	}
	out := CourseworkPage{NextPageToken: next}
	for _, work := range raw {
		id := strings.TrimSpace(work.ID.String())
		title := strings.TrimSpace(work.Name)
		if !validCanvasID(id) || title == "" {
			continue
		}
		courseRef := strings.TrimSpace(work.CourseID.String())
		if courseRef == "" {
			courseRef = courseID
		}
		state := "unpublished"
		if work.Published {
			state = "published"
		}
		out.Coursework = append(out.Coursework, Coursework{
			ID:            id,
			CourseID:      courseRef,
			Title:         truncateChars(title, maxCanvasTitleLen),
			Description:   truncateChars(stripMarkup(work.Description), maxCanvasDescChars),
			WorkType:      "ASSIGNMENT",
			State:         state,
			DueDate:       canvasDueDate(work.DueAt),
			AlternateLink: safeCanvasLink(work.HTMLURL),
		})
	}
	return out, nil
}

const maxCanvasSyllabusRunes = 64 << 10

// GetCourseSyllabus reads a single Canvas course with include[]=syllabus_body
// and converts the institution HTML syllabus into clean Markdown lines.
func (c *canvasCourses) GetCourseSyllabus(ctx context.Context, accessToken, courseID string) (string, error) {
	if !validCanvasID(courseID) {
		return "", fmt.Errorf("%w: course id", ErrCourseQuery)
	}
	target := c.base + "/courses/" + url.PathEscape(courseID) + "?include[]=syllabus_body"
	body, _, err := c.get(ctx, accessToken, target)
	if err != nil {
		return "", err
	}
	var raw struct {
		SyllabusBody string `json:"syllabus_body"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return "", fmt.Errorf("%w: canvas syllabus decode: %v", ErrCourseQuery, err)
	}
	return truncateChars(htmlSyllabusToMarkdown(raw.SyllabusBody), maxCanvasSyllabusRunes), nil
}

// htmlSyllabusToMarkdown turns Canvas syllabus HTML into structured lines
// suitable for Course Mapper without passing raw HTML onward.
func htmlSyllabusToMarkdown(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	var out strings.Builder
	inTag := false
	var tagBuf strings.Builder
	skipDepth := 0
	for _, r := range raw {
		if r == '<' {
			inTag = true
			tagBuf.Reset()
			continue
		}
		if r == '>' && inTag {
			inTag = false
			tag := strings.ToLower(strings.TrimSpace(tagBuf.String()))
			name := tag
			if sp := strings.IndexAny(name, " \t\r\n/"); sp > 0 {
				name = name[:sp]
			}
			isClose := strings.HasPrefix(tag, "/")
			if isClose {
				closeName := strings.TrimPrefix(tag, "/")
				if sp := strings.IndexAny(closeName, " \t\r\n/"); sp > 0 {
					closeName = closeName[:sp]
				}
				if (closeName == "script" || closeName == "style") && skipDepth > 0 {
					skipDepth--
					continue
				}
				switch closeName {
				case "h1", "h2", "h3", "h4", "h5", "h6", "p", "div", "li", "tr", "section", "article":
					out.WriteByte('\n')
				case "td", "th":
					out.WriteString(" | ")
				}
				continue
			}
			if name == "script" || name == "style" {
				skipDepth++
				continue
			}
			if skipDepth > 0 {
				continue
			}
			switch name {
			case "br":
				out.WriteByte('\n')
			case "h1", "h2", "h3", "h4":
				out.WriteString("\n## ")
			case "li":
				out.WriteString("\n- ")
			}
			continue
		}
		if inTag {
			tagBuf.WriteRune(r)
			continue
		}
		if skipDepth > 0 {
			continue
		}
		out.WriteRune(r)
	}
	decoded := html.UnescapeString(out.String())
	lines := strings.Split(decoded, "\n")
	cleaned := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.Join(strings.Fields(line), " ")
		line = strings.Trim(line, "| ")
		if line == "" || line == "##" || line == "-" {
			continue
		}
		cleaned = append(cleaned, line)
	}
	return strings.Join(cleaned, "\n")
}

// get performs one authenticated read and returns the body plus the next page
// number when Canvas advertised one.
func (c *canvasCourses) get(ctx context.Context, accessToken, target string) ([]byte, string, error) {
	if strings.TrimSpace(accessToken) == "" {
		return nil, "", fmt.Errorf("%w: access token", ErrCourseQuery)
	}
	parsed, err := url.Parse(target)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrCourseQuery, err)
	}
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return nil, "", fmt.Errorf("%w: scheme", ErrCourseQuery)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrCourseQuery, err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	res, err := c.client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("integrations: canvas read: %w", err)
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return nil, "", ErrCourseNotFound
	case http.StatusUnauthorized, http.StatusForbidden:
		return nil, "", ErrCourseForbidden
	case http.StatusBadRequest:
		return nil, "", ErrCourseQuery
	default:
		return nil, "", fmt.Errorf("integrations: canvas status %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxCanvasBody+1))
	if err != nil {
		return nil, "", fmt.Errorf("integrations: canvas read: %w", err)
	}
	if len(body) > maxCanvasBody {
		return nil, "", fmt.Errorf("%w: canvas response is too large", ErrCourseQuery)
	}
	return body, canvasNextPage(res.Header.Get("Link")), nil
}

// canvasBase validates and normalises an institution base URL. A trailing
// slash is removed; a path, query or fragment is refused because the API path
// is appended by this package.
func canvasBase(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("integrations: canvas base URL is required")
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("integrations: canvas base URL: %w", err)
	}
	if parsed.Scheme != "https" && parsed.Scheme != "http" {
		return "", errors.New("integrations: canvas base URL must use http or https")
	}
	if parsed.Host == "" || parsed.User != nil {
		return "", errors.New("integrations: canvas base URL must name only a host")
	}
	if parsed.Path != "" && parsed.Path != "/" {
		return "", errors.New("integrations: canvas base URL must not include a path")
	}
	if parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", errors.New("integrations: canvas base URL must not include a query or fragment")
	}
	return parsed.Scheme + "://" + parsed.Host, nil
}

// canvasPage validates a page token. Canvas pages are 1-based integers.
func canvasPage(token string) (int, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return 1, nil
	}
	page, err := strconv.Atoi(token)
	if err != nil || page < 1 || page > 10000 {
		return 0, fmt.Errorf("%w: page token", ErrCourseQuery)
	}
	return page, nil
}

// validCanvasID accepts only a positive Canvas numeric id.
func validCanvasID(id string) bool {
	if id == "" || len(id) > 20 {
		return false
	}
	for _, r := range id {
		if r < '0' || r > '9' {
			return false
		}
	}
	return strings.TrimLeft(id, "0") != ""
}

// canvasNextPage reads the rel="next" page number from a Link header. Canvas
// sends absolute URLs, so the number is parsed out rather than trusted as a URL.
func canvasNextPage(link string) string {
	for _, part := range strings.Split(link, ",") {
		part = strings.TrimSpace(part)
		if !strings.Contains(part, `rel="next"`) {
			continue
		}
		start := strings.Index(part, "<")
		end := strings.Index(part, ">")
		if start < 0 || end <= start {
			continue
		}
		parsed, err := url.Parse(part[start+1 : end])
		if err != nil {
			continue
		}
		page := parsed.Query().Get("page")
		if page == "" {
			continue
		}
		if n, err := strconv.Atoi(page); err == nil && n > 0 {
			return strconv.Itoa(n)
		}
	}
	return ""
}

// canvasDueDate reduces an ISO timestamp to a date, so a list row does not
// carry a timezone the learner has to read.
func canvasDueDate(raw string) string {
	raw = strings.TrimSpace(raw)
	if len(raw) < 10 {
		return ""
	}
	stamp, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return ""
	}
	return stamp.UTC().Format("2006-01-02")
}

// safeCanvasLink keeps only an http(s) link the institution produced.
func safeCanvasLink(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	parsed, err := url.Parse(raw)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return ""
	}
	return raw
}

// stripMarkup removes HTML tags and collapses whitespace so a Canvas
// description is plain text before it is truncated.
func stripMarkup(raw string) string {
	var out strings.Builder
	depth := 0
	for _, r := range raw {
		switch {
		case r == '<':
			depth++
		case r == '>':
			if depth > 0 {
				depth--
			}
		case depth == 0:
			out.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(out.String()), " ")
}
