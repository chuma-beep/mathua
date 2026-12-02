package integrations

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/chuma-beep/mathua/internal/integrations/oauth"
)

const (
	microsoftAuthURL  = "https://login.microsoftonline.com/common/oauth2/v2.0/authorize"
	microsoftTokenURL = "https://login.microsoftonline.com/common/oauth2/v2.0/token"
	graphAPIBase      = "https://graph.microsoft.com/v1.0"
	// OneDriveFilesRead is the delegated read scope. It is not Files.Read.All:
	// Mathua lists what the signed-in learner can already see and nothing else.
	OneDriveFilesRead = "Files.Read"
	maxGraphBody      = 1 << 20
	// graphFolderType mirrors the Drive folder marker so the browse view has one
	// vocabulary for "this row opens a folder".
	graphFolderType = "application/vnd.google-apps.folder"
)

// OneDriveConfig is the server-owned registration for the Microsoft Graph
// integration. Credentials come from the environment, never from a request.
type OneDriveConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
	HTTPClient   *http.Client
}

// OneDriveProvider implements Provider and DriveProvider over Microsoft Graph.
// The token belongs to the learner's own OneDrive; there is no tenant-wide
// application permission.
type OneDriveProvider struct {
	config oauth.Config
	client *http.Client
	drive  DriveAPI
}

// NewOneDriveProvider validates the registration and fixes the endpoints.
func NewOneDriveProvider(cfg OneDriveConfig) (*OneDriveProvider, error) {
	clientID := strings.TrimSpace(cfg.ClientID)
	clientSecret := strings.TrimSpace(cfg.ClientSecret)
	redirectURL := strings.TrimSpace(cfg.RedirectURL)
	if clientID == "" || clientSecret == "" || redirectURL == "" {
		return nil, errors.New("integrations: onedrive client id, secret and redirect are required")
	}
	scopes := append([]string(nil), cfg.Scopes...)
	if len(scopes) == 0 {
		scopes = []string{OneDriveFilesRead, "User.Read", "openid", "email", "profile", "offline_access"}
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &OneDriveProvider{
		config: oauth.Config{
			Provider:     "onedrive",
			ClientID:     clientID,
			ClientSecret: clientSecret,
			AuthURL:      microsoftAuthURL,
			TokenURL:     microsoftTokenURL,
			RedirectURL:  redirectURL,
			Scopes:       scopes,
			UsePKCE:      true,
			ClientAuth:   oauth.ClientAuthPost,
			// offline_access already asks for a refresh token. Nothing here
			// forces a consent prompt on every reconnect.
			HTTPClient: client,
		},
		client: client,
		drive:  newGraphDriveWithBase(graphAPIBase, client),
	}, nil
}

// Name implements Provider.
func (o *OneDriveProvider) Name() string { return "onedrive" }

// Label implements Provider.
func (o *OneDriveProvider) Label() string { return "Microsoft OneDrive" }

// OAuthConfig implements Provider and returns copies so a caller cannot mutate
// the registration.
func (o *OneDriveProvider) OAuthConfig() oauth.Config {
	cfg := o.config
	cfg.Scopes = append([]string(nil), o.config.Scopes...)
	return cfg
}

// Drive implements DriveProvider.
func (o *OneDriveProvider) Drive() DriveAPI { return o.drive }

// FetchAccount asks Graph which account the token belongs to.
func (o *OneDriveProvider) FetchAccount(ctx context.Context, token oauth.Token) (Account, error) {
	if strings.TrimSpace(token.AccessToken) == "" {
		return Account{}, errors.New("integrations: onedrive access token is empty")
	}
	graph, ok := o.drive.(*graphDrive)
	if !ok {
		return Account{}, errors.New("integrations: onedrive drive surface is unavailable")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, graph.base+"/me?$select=id,displayName,mail,userPrincipalName", nil)
	if err != nil {
		return Account{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	req.Header.Set("Accept", "application/json")
	res, err := graph.client.Do(req)
	if err != nil {
		return Account{}, fmt.Errorf("integrations: onedrive account: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return Account{}, fmt.Errorf("integrations: onedrive account status %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxGraphBody+1))
	if err != nil {
		return Account{}, fmt.Errorf("integrations: onedrive account read: %w", err)
	}
	if len(body) > maxGraphBody {
		return Account{}, errors.New("integrations: onedrive account response is too large")
	}
	var info struct {
		ID                string `json:"id"`
		DisplayName       string `json:"displayName"`
		Mail              string `json:"mail"`
		UserPrincipalName string `json:"userPrincipalName"`
	}
	if err := json.Unmarshal(body, &info); err != nil {
		return Account{}, fmt.Errorf("integrations: onedrive account decode: %w", err)
	}
	if strings.TrimSpace(info.ID) == "" {
		return Account{}, errors.New("integrations: onedrive account has no id")
	}
	email := info.Mail
	if email == "" {
		email = info.UserPrincipalName
	}
	return Account{ID: info.ID, Email: email, Name: info.DisplayName}, nil
}

// graphDrive reads one learner's OneDrive through Microsoft Graph. Item ids are
// translated at this boundary: a Graph id may contain characters the rest of
// Mathua rejects in a path, so the browser only ever sees the base64url form.
type graphDrive struct {
	base   string
	client *http.Client
}

func newGraphDriveWithBase(base string, client *http.Client) *graphDrive {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &graphDrive{base: strings.TrimRight(base, "/"), client: client}
}

type graphItem struct {
	ID                   string    `json:"id"`
	Name                 string    `json:"name"`
	Size                 int64     `json:"size"`
	LastModifiedDateTime time.Time `json:"lastModifiedDateTime"`
	WebURL               string    `json:"webUrl"`
	File                 *struct {
		MimeType string `json:"mimeType"`
	} `json:"file"`
	Folder *struct {
		ChildCount int `json:"childCount"`
	} `json:"folder"`
}

// List implements DriveAPI. A name search asks Graph for a search, everything
// else lists the children of a folder or the drive root. Paging follows the
// nextLink Graph returns, after checking that the link still points at Graph.
func (g *graphDrive) List(ctx context.Context, accessToken string, query DriveQuery) (DrivePage, error) {
	if strings.TrimSpace(accessToken) == "" {
		return DrivePage{}, ErrDriveForbidden
	}
	pageSize := query.PageSize
	if pageSize <= 0 {
		pageSize = 50
	}
	if pageSize > maxDriveListPage {
		pageSize = maxDriveListPage
	}

	var u *url.URL
	switch {
	case strings.TrimSpace(query.PageToken) != "":
		next, err := g.safeNextLink(query.PageToken)
		if err != nil {
			return DrivePage{}, err
		}
		u = next
	case strings.TrimSpace(query.NameContains) != "":
		term := strings.TrimSpace(query.NameContains)
		if len(term) > 200 {
			return DrivePage{}, ErrDriveQuery
		}
		u = g.pathURL("/me/drive/root/search(q='" + strings.ReplaceAll(term, "'", "''") + "')")
	default:
		if query.FolderID != "" {
			id, err := decodeGraphID(query.FolderID)
			if err != nil {
				return DrivePage{}, ErrDriveQuery
			}
			u = g.pathURL("/me/drive/items/" + id + "/children")
		} else {
			u = g.pathURL("/me/drive/root/children")
		}
	}
	q := u.Query()
	q.Set("$top", fmt.Sprintf("%d", pageSize))
	q.Set("$select", "id,name,size,lastModifiedDateTime,webUrl,file,folder")
	u.RawQuery = q.Encode()

	body, err := g.get(ctx, accessToken, u.String())
	if err != nil {
		return DrivePage{}, err
	}
	var raw struct {
		Value    []graphItem `json:"value"`
		NextLink string      `json:"@odata.nextLink"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return DrivePage{}, fmt.Errorf("integrations: onedrive list decode: %w", err)
	}
	page := DrivePage{Files: make([]DriveFile, 0, len(raw.Value))}
	for _, item := range raw.Value {
		if strings.TrimSpace(item.ID) == "" || strings.TrimSpace(item.Name) == "" {
			continue
		}
		mimeType := graphFolderType
		if item.File != nil && strings.TrimSpace(item.File.MimeType) != "" {
			mimeType = item.File.MimeType
		}
		if !wantMime(query.MimeTypes, mimeType) {
			continue
		}
		page.Files = append(page.Files, DriveFile{
			ID:           encodeGraphID(item.ID),
			Name:         item.Name,
			MimeType:     mimeType,
			Size:         item.Size,
			ModifiedTime: item.LastModifiedDateTime,
			WebViewLink:  item.WebURL,
		})
	}
	page.NextPageToken = raw.NextLink
	return page, nil
}

// Download implements DriveAPI. The id is decoded back to a Graph id first, so
// a caller cannot address an item by a raw Graph path.
func (g *graphDrive) Download(ctx context.Context, accessToken, fileID string) (io.ReadCloser, string, error) {
	if strings.TrimSpace(accessToken) == "" {
		return nil, "", ErrDriveForbidden
	}
	id, err := decodeGraphID(fileID)
	if err != nil {
		return nil, "", ErrDriveQuery
	}
	target := g.pathURL("/me/drive/items/" + id + "/content").String()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, "", fmt.Errorf("integrations: onedrive download: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "*/*")
	res, err := g.client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("integrations: onedrive download: %w", err)
	}
	if err := graphStatus(res, "download"); err != nil {
		res.Body.Close()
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
	body := struct {
		io.Reader
		io.Closer
	}{io.LimitReader(res.Body, maxDriveDownload+1), res.Body}
	return body, contentType, nil
}

// safeNextLink accepts only an https Graph URL under /v1.0/me/drive. A token
// that points anywhere else would turn a page request into an arbitrary fetch.
func (g *graphDrive) safeNextLink(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host != "graph.microsoft.com" || u.User != nil ||
		!strings.HasPrefix(u.Path, "/v1.0/me/drive") {
		return nil, ErrDriveQuery
	}
	for _, segment := range strings.Split(u.Path, "/") {
		if segment == ".." {
			return nil, ErrDriveQuery
		}
	}
	return u, nil
}

// pathURL joins the configured base with a Graph path. The base is fixed at
// construction (or replaced by a test server), so a caller never supplies it.
func (g *graphDrive) pathURL(path string) *url.URL {
	u, err := url.Parse(g.base + path)
	if err != nil {
		return &url.URL{Path: path}
	}
	return u
}

func (g *graphDrive) get(ctx context.Context, accessToken, target string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, fmt.Errorf("integrations: onedrive request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	res, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("integrations: onedrive request: %w", err)
	}
	defer res.Body.Close()
	if err := graphStatus(res, "list"); err != nil {
		return nil, err
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxGraphBody+1))
	if err != nil {
		return nil, fmt.Errorf("integrations: onedrive read: %w", err)
	}
	if len(body) > maxGraphBody {
		return nil, errors.New("integrations: onedrive response is too large")
	}
	return body, nil
}

func graphStatus(res *http.Response, action string) error {
	switch {
	case res.StatusCode == http.StatusOK:
		return nil
	case res.StatusCode == http.StatusNotFound:
		return ErrDriveNotFound
	case res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden:
		return ErrDriveForbidden
	case res.StatusCode == http.StatusBadRequest:
		return ErrDriveQuery
	default:
		return fmt.Errorf("integrations: onedrive %s status %d", action, res.StatusCode)
	}
}

// encodeGraphID makes a Graph item id safe for a URL path segment and for the
// browse response. decodeGraphID reverses it and rejects anything else.
func encodeGraphID(raw string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeGraphID(encoded string) (string, error) {
	if encoded == "" || len(encoded) > 400 {
		return "", ErrDriveQuery
	}
	raw, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil || len(raw) == 0 || len(raw) > 300 {
		return "", ErrDriveQuery
	}
	id := string(raw)
	// The id becomes one path segment. A decoded slash, query marker or dot-dot
	// would let a caller choose a different Graph path, so only a conservative
	// id alphabet is accepted.
	if strings.Contains(id, "..") {
		return "", ErrDriveQuery
	}
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case r == '!' || r == '-' || r == '_' || r == '=' || r == '+' || r == '.':
		default:
			return "", ErrDriveQuery
		}
	}
	return id, nil
}

func wantMime(allowed []string, mimeType string) bool {
	if len(allowed) == 0 {
		return true
	}
	for _, candidate := range allowed {
		if strings.EqualFold(strings.TrimSpace(candidate), mimeType) {
			return true
		}
	}
	return false
}
