package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	googleDriveAPIBase   = "https://www.googleapis.com/drive/v3"
	googleDocxExportMime = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	// maxDriveListPage keeps one response small: a browse view paginates, it
	// does not try to show a whole drive at once.
	maxDriveListPage = 100
	// maxDriveDownload is the largest single file Mathua will pull into
	// quarantine. 64 MiB matches Course Mapper and covers digital textbooks
	// while staying safely below edge request limits.
	maxDriveDownload = 64 << 20
	maxDriveBody     = 1 << 20
	driveFields      = "nextPageToken,files(id,name,mimeType,size,modifiedTime,webViewLink)"
)

var errDriveExportRequired = errors.New("integrations: google doc export required")

var (
	// ErrDriveNotFound means the file is gone, or the grant does not cover it.
	// With drive.file the second case is common: a file the learner never
	// picked is invisible even though it exists in their drive.
	ErrDriveNotFound = errors.New("integrations: drive file not found")
	// ErrDriveForbidden means the grant is not sufficient. The caller should
	// ask the learner to reconnect rather than retry.
	ErrDriveForbidden = errors.New("integrations: drive access denied")
	// ErrDriveTooLarge means the file is beyond the download limit.
	ErrDriveTooLarge = errors.New("integrations: drive file is too large")
	// ErrDriveQuery means the browse request cannot become a Drive query.
	ErrDriveQuery = errors.New("integrations: invalid drive query")
)

// DriveFile is one Drive object as the browse view sees it. It carries no
// content and no permission detail.
type DriveFile struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	MimeType     string    `json:"mime_type"`
	Size         int64     `json:"size,omitempty"`
	ModifiedTime time.Time `json:"modified_time,omitempty"`
	WebViewLink  string    `json:"web_view_link,omitempty"`
}

// DriveQuery is the structured form of a browse request. Callers never build a
// Drive `q` string themselves: the adapter escapes and combines the parts, so a
// name cannot smuggle in an operator.
type DriveQuery struct {
	NameContains string
	MimeTypes    []string
	FolderID     string
	PageToken    string
	PageSize     int
}

// DrivePage is one page of browse results.
type DrivePage struct {
	Files         []DriveFile `json:"files"`
	NextPageToken string      `json:"next_page_token,omitempty"`
}

// DriveAPI is the read-only Drive surface. It is an interface so the server can
// be exercised with a fake and so a second provider can implement it later.
type DriveAPI interface {
	List(ctx context.Context, accessToken string, query DriveQuery) (DrivePage, error)
	// Download returns the body and its declared content type. The caller owns
	// closing the reader. Size is bounded by the adapter, not by the caller.
	Download(ctx context.Context, accessToken string, fileID string) (io.ReadCloser, string, error)
}

// GoogleDrive implements DriveAPI against the public Drive v3 REST API.
type GoogleDrive struct {
	base   string
	client *http.Client
}

// NewGoogleDrive builds the Drive adapter. The endpoint is a field rather than
// a parameter on each call so a token response can never redirect a request.
func NewGoogleDrive(client *http.Client) *GoogleDrive {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	return &GoogleDrive{base: googleDriveAPIBase, client: client}
}

// NewGoogleDriveWithBase is for tests. Production code uses NewGoogleDrive.
func NewGoogleDriveWithBase(base string, client *http.Client) *GoogleDrive {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	return &GoogleDrive{base: strings.TrimRight(base, "/"), client: client}
}

// List returns one page of files the grant can see.
func (g *GoogleDrive) List(ctx context.Context, accessToken string, query DriveQuery) (DrivePage, error) {
	if strings.TrimSpace(accessToken) == "" {
		return DrivePage{}, errors.New("integrations: drive access token is empty")
	}
	q, err := driveQueryString(query)
	if err != nil {
		return DrivePage{}, err
	}
	size := query.PageSize
	if size <= 0 {
		size = 50
	}
	if size > maxDriveListPage {
		size = maxDriveListPage
	}
	params := url.Values{}
	params.Set("q", q)
	params.Set("pageSize", strconv.Itoa(size))
	params.Set("fields", driveFields)
	params.Set("orderBy", "modifiedTime desc")
	params.Set("spaces", "drive")
	params.Set("includeItemsFromAllDrives", "false")
	params.Set("supportsAllDrives", "false")
	if query.PageToken != "" {
		if len(query.PageToken) > 1024 {
			return DrivePage{}, fmt.Errorf("%w: page token is too long", ErrDriveQuery)
		}
		params.Set("pageToken", query.PageToken)
	}

	res, err := g.do(ctx, http.MethodGet, "/files?"+params.Encode(), accessToken, nil)
	if err != nil {
		return DrivePage{}, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxDriveBody+1))
	if err != nil {
		return DrivePage{}, fmt.Errorf("integrations: drive list: %w", err)
	}
	if len(body) > maxDriveBody {
		return DrivePage{}, errors.New("integrations: drive list response is too large")
	}
	var raw struct {
		NextPageToken string `json:"nextPageToken"`
		Files         []struct {
			ID           string `json:"id"`
			Name         string `json:"name"`
			MimeType     string `json:"mimeType"`
			Size         string `json:"size"`
			ModifiedTime string `json:"modifiedTime"`
			WebViewLink  string `json:"webViewLink"`
		} `json:"files"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return DrivePage{}, fmt.Errorf("integrations: drive list decode: %w", err)
	}
	page := DrivePage{Files: make([]DriveFile, 0, len(raw.Files)), NextPageToken: raw.NextPageToken}
	for _, file := range raw.Files {
		if !validDriveID(file.ID) {
			continue
		}
		entry := DriveFile{
			ID:          file.ID,
			Name:        file.Name,
			MimeType:    file.MimeType,
			WebViewLink: file.WebViewLink,
		}
		// Drive sends size as a string because a 64-bit value does not always
		// survive JSON. A folder has no size, so a failure is not an error.
		if file.Size != "" {
			if value, err := strconv.ParseInt(file.Size, 10, 64); err == nil && value >= 0 {
				entry.Size = value
			}
		}
		if file.ModifiedTime != "" {
			if when, err := time.Parse(time.RFC3339, file.ModifiedTime); err == nil {
				entry.ModifiedTime = when.UTC()
			}
		}
		page.Files = append(page.Files, entry)
	}
	return page, nil
}

// Download streams one file's bytes. The declared length is checked before the
// body is read and the reader is capped again, so a lying Content-Length cannot
// exceed the limit either. Native Google Docs cannot be fetched with alt=media
// and automatically fall back to DOCX export.
func (g *GoogleDrive) Download(ctx context.Context, accessToken string, fileID string) (io.ReadCloser, string, error) {
	if strings.TrimSpace(accessToken) == "" {
		return nil, "", errors.New("integrations: drive access token is empty")
	}
	if !validDriveID(fileID) {
		return nil, "", fmt.Errorf("%w: invalid file id", ErrDriveQuery)
	}
	res, err := g.do(ctx, http.MethodGet, "/files/"+url.PathEscape(fileID)+"?alt=media", accessToken, nil)
	if errors.Is(err, errDriveExportRequired) {
		exportPath := "/files/" + url.PathEscape(fileID) + "/export?mimeType=" + url.QueryEscape(googleDocxExportMime)
		res, err = g.do(ctx, http.MethodGet, exportPath, accessToken, nil)
	}
	if err != nil {
		return nil, "", err
	}
	if res.ContentLength > maxDriveDownload {
		res.Body.Close()
		return nil, "", ErrDriveTooLarge
	}
	contentType := res.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return struct {
		io.Reader
		io.Closer
	}{Reader: io.LimitReader(res.Body, maxDriveDownload+1), Closer: res.Body}, contentType, nil
}

func (g *GoogleDrive) do(ctx context.Context, method, path, accessToken string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, g.base+path, body)
	if err != nil {
		return nil, fmt.Errorf("integrations: drive request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	res, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("integrations: drive request: %w", err)
	}
	switch res.StatusCode {
	case http.StatusOK:
		return res, nil
	case http.StatusNotFound:
		res.Body.Close()
		return nil, ErrDriveNotFound
	case http.StatusForbidden:
		errBody, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		res.Body.Close()
		if strings.Contains(string(errBody), "fileNotDownloadable") {
			return nil, errDriveExportRequired
		}
		return nil, ErrDriveForbidden
	case http.StatusUnauthorized:
		res.Body.Close()
		return nil, ErrDriveForbidden
	default:
		res.Body.Close()
		return nil, fmt.Errorf("integrations: drive status %d", res.StatusCode)
	}
}

// driveQueryString combines a structured query into Drive's `q` grammar. Every
// literal is escaped, so a file name cannot close a quote and add an operator.
func driveQueryString(query DriveQuery) (string, error) {
	parts := []string{"trashed = false"}
	if name := strings.TrimSpace(query.NameContains); name != "" {
		if len(name) > 200 {
			return "", fmt.Errorf("%w: name filter is too long", ErrDriveQuery)
		}
		parts = append(parts, "name contains '"+escapeDriveLiteral(name)+"'")
	}
	if len(query.MimeTypes) > 0 {
		if len(query.MimeTypes) > 20 {
			return "", fmt.Errorf("%w: too many mime types", ErrDriveQuery)
		}
		clauses := make([]string, 0, len(query.MimeTypes))
		for _, mime := range query.MimeTypes {
			if !validMimeType(mime) {
				return "", fmt.Errorf("%w: invalid mime type", ErrDriveQuery)
			}
			clauses = append(clauses, "mimeType = '"+escapeDriveLiteral(mime)+"'")
		}
		parts = append(parts, "("+strings.Join(clauses, " or ")+")")
	}
	if folder := strings.TrimSpace(query.FolderID); folder != "" {
		if !validDriveID(folder) {
			return "", fmt.Errorf("%w: invalid folder id", ErrDriveQuery)
		}
		parts = append(parts, "'"+folder+"' in parents")
	}
	return strings.Join(parts, " and "), nil
}

func escapeDriveLiteral(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	return strings.ReplaceAll(value, `'`, `\'`)
}

// validDriveID accepts the character set Drive uses for ids. Anything else
// would have to be escaped into a path or a query, so it is refused instead.
func validDriveID(id string) bool {
	if id == "" || len(id) > 200 {
		return false
	}
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '-' || r == '_':
		default:
			return false
		}
	}
	return true
}

// validMimeType keeps a mime type to letters, digits and the punctuation real
// types use, so it cannot carry a quote or an operator into the query.
func validMimeType(mime string) bool {
	if mime == "" || len(mime) > 128 {
		return false
	}
	for _, r := range mime {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '/' || r == '.' || r == '+' || r == '-' || r == '_':
		default:
			return false
		}
	}
	return true
}
