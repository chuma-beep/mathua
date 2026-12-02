package server

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/audit"
	"github.com/chuma-beep/mathua/internal/auth"
	"github.com/chuma-beep/mathua/internal/blobs"
	"github.com/chuma-beep/mathua/internal/concepts"
	"github.com/chuma-beep/mathua/internal/credentials"
	"github.com/chuma-beep/mathua/internal/documents"
	"github.com/chuma-beep/mathua/internal/engine"
	"github.com/chuma-beep/mathua/internal/extractions"
	"github.com/chuma-beep/mathua/internal/generator"
	"github.com/chuma-beep/mathua/internal/integrations"
	"github.com/chuma-beep/mathua/internal/integrations/oauth"
	"github.com/chuma-beep/mathua/internal/storage"
)

type fakeIntegrationProvider struct {
	tokenURL string
	drive    integrations.DriveAPI
}

func (p *fakeIntegrationProvider) Name() string  { return "fake" }
func (p *fakeIntegrationProvider) Label() string { return "Fake Drive" }

func (p *fakeIntegrationProvider) Drive() integrations.DriveAPI { return p.drive }

func (p *fakeIntegrationProvider) OAuthConfig() oauth.Config {
	return oauth.Config{
		ClientID:    "client-id",
		AuthURL:     "https://auth.example/authorize",
		TokenURL:    p.tokenURL,
		RedirectURL: "https://mathua.example/api/integrations/fake/callback",
		Scopes:      []string{"drive.file"},
		UsePKCE:     true,
		ClientAuth:  oauth.ClientAuthNone,
	}
}

func (p *fakeIntegrationProvider) FetchAccount(_ context.Context, token oauth.Token) (integrations.Account, error) {
	if token.AccessToken != "access-token" {
		return integrations.Account{}, context.Canceled
	}
	return integrations.Account{ID: "drive-account", Email: "learner@example.com", Name: "Learner"}, nil
}

// fakeDriveAPI stands in for Google Drive. It records the token the manager
// obtained, so the test can prove a browse call used the stored grant.
type fakeDriveAPI struct {
	token string
	query integrations.DriveQuery
	err   error
	files []integrations.DriveFile

	downloadBody string
	downloadType string
	downloadID   string
	downloadErr  error
}

func (f *fakeDriveAPI) List(_ context.Context, accessToken string, query integrations.DriveQuery) (integrations.DrivePage, error) {
	f.token = accessToken
	f.query = query
	if f.err != nil {
		return integrations.DrivePage{}, f.err
	}
	return integrations.DrivePage{Files: f.files}, nil
}

func (f *fakeDriveAPI) Download(_ context.Context, accessToken, fileID string) (io.ReadCloser, string, error) {
	f.token = accessToken
	f.downloadID = fileID
	if f.downloadErr != nil {
		return nil, "", f.downloadErr
	}
	contentType := f.downloadType
	if contentType == "" {
		contentType = "application/pdf"
	}
	return io.NopCloser(strings.NewReader(f.downloadBody)), contentType, nil
}

func newIntegrationTestServer(t *testing.T, extra ...Option) (*http.ServeMux, storage.Repository, *fakeDriveAPI, *Server) {
	t.Helper()
	d, err := concepts.Build([]concepts.Concept{{
		ID: "a", Label: "A", Domain: "d", GradingType: "numeric",
		Prerequisites:    []string{},
		MasteryThreshold: concepts.MasteryThreshold{Streak: 3, AvgTimeSeconds: 60},
	}})
	if err != nil {
		t.Fatal(err)
	}
	store, err := storage.NewSQLiteStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	reg := generator.NewRegistry()
	reg.Register("a", &testGen{})
	ring, err := credentials.NewStaticKeyring(1, map[int][]byte{1: []byte("0123456789abcdef0123456789abcdef")})
	if err != nil {
		t.Fatal(err)
	}
	vault, err := credentials.NewVault(ring, store.Credentials())
	if err != nil {
		t.Fatal(err)
	}
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("token form: %v", err)
			return
		}
		if r.FormValue("code") != "good-code" {
			t.Errorf("code = %q", r.FormValue("code"))
		}
		if r.FormValue("code_verifier") == "" {
			t.Error("PKCE verifier missing")
		}
		if r.FormValue("redirect_uri") != "https://mathua.example/api/integrations/fake/callback" {
			t.Errorf("redirect_uri = %q", r.FormValue("redirect_uri"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"access-token","refresh_token":"refresh-token","token_type":"Bearer","expires_in":3600,"scope":"drive.file"}`))
	}))
	t.Cleanup(tokenServer.Close)
	drive := &fakeDriveAPI{}
	manager, err := integrations.NewManager([]integrations.Provider{&fakeIntegrationProvider{tokenURL: tokenServer.URL, drive: drive}}, store.OAuthStates(), vault)
	if err != nil {
		t.Fatal(err)
	}
	blobStore, err := blobs.NewLocalStore(t.TempDir(), blobs.Limits{MaxSize: 1 << 20})
	if err != nil {
		t.Fatal(err)
	}
	documentService, err := documents.NewService(blobStore, store.Documents(), documents.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	extractionService, err := extractions.NewService(documentService, store.Extractions())
	if err != nil {
		t.Fatal(err)
	}
	auditRecorder, err := audit.NewRecorder(store.AuditEvents())
	if err != nil {
		t.Fatal(err)
	}
	s := New(engine.New(store, d, reg, nil, nil), store, auth.New(store), WithIntegrations(manager, true), WithAudit(auditRecorder), WithDocuments(documentService), WithExtractions(extractionService), WithJobQueue(store.Jobs(), true))
	for _, option := range extra {
		option(s)
	}
	mux := http.NewServeMux()
	s.Register(mux)
	return mux, store, drive, s
}

func integrationGuest(t *testing.T, mux *http.ServeMux, repo storage.Repository) (string, string) {
	t.Helper()
	rec := postGuest(t, mux, `{}`, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("guest: %d %s", rec.Code, rec.Body.String())
	}
	var res struct {
		Token     string `json:"token"`
		StudentID string `json:"student_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	if res.Token == "" || res.StudentID == "" {
		t.Fatalf("guest token or id is empty: %+v", res)
	}
	if sqliteStore, ok := repo.(*storage.SQLiteStore); ok {
		grantPlus(t, sqliteStore, res.StudentID)
	}
	return res.Token, res.StudentID
}

func integrationRequest(t *testing.T, mux *http.ServeMux, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestIntegrationsOAuthFlowIsServerSideAndOwnerScoped(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	// Capture the server log for the whole flow. The gate requires that no
	// token, authorization code or state value reaches a log line.
	var logBuf bytes.Buffer
	previousLog := log.Writer()
	log.SetOutput(&logBuf)
	t.Cleanup(func() { log.SetOutput(previousLog) })

	mux, store, _, _ := newIntegrationTestServer(t)
	alice, aliceID := integrationGuest(t, mux, store)
	bob, _ := integrationGuest(t, mux, store)

	list := integrationRequest(t, mux, http.MethodGet, "/api/integrations", alice, "")
	if list.Code != http.StatusOK {
		t.Fatalf("list: %d %s", list.Code, list.Body.String())
	}
	var catalog struct {
		Enabled   bool `json:"enabled"`
		Providers []struct {
			Name string `json:"name"`
		} `json:"providers"`
		Connections []integrations.Connection `json:"connections"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &catalog); err != nil {
		t.Fatal(err)
	}
	if !catalog.Enabled || len(catalog.Providers) != 1 || catalog.Providers[0].Name != "fake" {
		t.Fatalf("unexpected catalog: %+v", catalog)
	}
	if len(catalog.Connections) != 0 {
		t.Fatalf("new learner already has connections: %+v", catalog.Connections)
	}

	start := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/start", alice, `{"return_to":"/settings/integrations"}`)
	if start.Code != http.StatusOK {
		t.Fatalf("start: %d %s", start.Code, start.Body.String())
	}
	var started struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(start.Body.Bytes(), &started); err != nil {
		t.Fatal(err)
	}
	authorize, err := url.Parse(started.URL)
	if err != nil {
		t.Fatal(err)
	}
	state := authorize.Query().Get("state")
	if state == "" || authorize.Query().Get("code_challenge") == "" {
		t.Fatalf("authorization URL lacks state or PKCE: %s", started.URL)
	}
	if strings.Contains(start.Body.String(), "access-token") || strings.Contains(start.Body.String(), "refresh-token") {
		t.Fatal("start response leaked a token")
	}

	callback := integrationRequest(t, mux, http.MethodGet, "/api/integrations/fake/callback?state="+url.QueryEscape(state)+"&code=good-code", "", "")
	if callback.Code != http.StatusFound {
		t.Fatalf("callback: %d %s", callback.Code, callback.Body.String())
	}
	if got := callback.Header().Get("Location"); got != "/settings/integrations?connected=fake" {
		t.Fatalf("callback location = %q", got)
	}

	list = integrationRequest(t, mux, http.MethodGet, "/api/integrations", alice, "")
	if err := json.Unmarshal(list.Body.Bytes(), &catalog); err != nil {
		t.Fatal(err)
	}
	if len(catalog.Connections) != 1 || catalog.Connections[0].ExternalAccountID != "drive-account" {
		t.Fatalf("connection not stored: %+v", catalog.Connections)
	}

	bobList := integrationRequest(t, mux, http.MethodGet, "/api/integrations", bob, "")
	if err := json.Unmarshal(bobList.Body.Bytes(), &catalog); err != nil {
		t.Fatal(err)
	}
	if len(catalog.Connections) != 0 {
		t.Fatalf("cross-user connection visible: %+v", catalog.Connections)
	}

	replay := integrationRequest(t, mux, http.MethodGet, "/api/integrations/fake/callback?state="+url.QueryEscape(state)+"&code=good-code", "", "")
	if replay.Code != http.StatusFound || !strings.Contains(replay.Header().Get("Location"), "connection_failed") {
		t.Fatalf("replayed callback = %d %q", replay.Code, replay.Header().Get("Location"))
	}

	disconnect := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/disconnect", alice, `{"external_account_id":"drive-account"}`)
	if disconnect.Code != http.StatusNoContent {
		t.Fatalf("disconnect: %d %s", disconnect.Code, disconnect.Body.String())
	}
	list = integrationRequest(t, mux, http.MethodGet, "/api/integrations", alice, "")
	if err := json.Unmarshal(list.Body.Bytes(), &catalog); err != nil {
		t.Fatal(err)
	}
	if len(catalog.Connections) != 0 {
		t.Fatalf("connection survived disconnect: %+v", catalog.Connections)
	}

	sqliteStore, ok := store.(*storage.SQLiteStore)
	if !ok {
		t.Fatalf("store is %T, want *storage.SQLiteStore", store)
	}
	auditRecorder, err := audit.NewRecorder(sqliteStore.AuditEvents())
	if err != nil {
		t.Fatal(err)
	}
	events, err := auditRecorder.List(context.Background(), aliceID, 20)
	if err != nil {
		t.Fatalf("list audit: %v", err)
	}
	want := []string{"integration.disconnect", "integration.connect", "integration.start"}
	if len(events) != len(want) {
		t.Fatalf("audit events = %d, want %d: %+v", len(events), len(want), events)
	}
	for i, action := range want {
		if events[i].Action != action || events[i].Outcome != "ok" {
			t.Fatalf("audit event %d = %s/%s, want %s/ok", i, events[i].Action, events[i].Outcome, action)
		}
	}
	for _, event := range events {
		raw, _ := json.Marshal(event)
		for _, secret := range []string{"access-token", "refresh-token", "good-code"} {
			if strings.Contains(string(raw), secret) {
				t.Fatalf("audit event leaked %q: %s", secret, raw)
			}
		}
	}

	logged := logBuf.String()
	if !strings.Contains(logged, "integrations: complete fake") {
		t.Fatalf("expected the replay failure to be logged, got %q", logged)
	}
	for _, secret := range []string{"access-token", "refresh-token", "good-code", "code_verifier", state} {
		if strings.Contains(logged, secret) {
			t.Fatalf("server log leaked %q: %s", secret, logged)
		}
	}
}

func TestIntegrationsRejectUnsafeReturnAndUnauthenticatedStart(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	mux, repo, _, _ := newIntegrationTestServer(t)
	alice, _ := integrationGuest(t, mux, repo)

	unauth := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/start", "", `{}`)
	if unauth.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated start = %d", unauth.Code)
	}
	unsafe := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/start", alice, `{"return_to":"//evil.example"}`)
	if unsafe.Code != http.StatusBadRequest {
		t.Fatalf("unsafe return = %d %s", unsafe.Code, unsafe.Body.String())
	}
}

func TestIntegrationsAreDarkWhenDisabled(t *testing.T) {
	s := testServer(t)
	mux := http.NewServeMux()
	s.Register(mux)
	rec := integrationRequest(t, mux, http.MethodGet, "/api/integrations", "", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("disabled integrations = %d", rec.Code)
	}
}

func TestIntegrationConnectionMetadataHasNoToken(t *testing.T) {
	binding := credentials.Binding{StudentID: "s1", Provider: "fake", ExternalAccountID: "a1"}
	ring, err := credentials.NewStaticKeyring(1, map[int][]byte{1: []byte("0123456789abcdef0123456789abcdef")})
	if err != nil {
		t.Fatal(err)
	}
	vault, err := credentials.NewVault(ring, credentials.NewMemoryStore())
	if err != nil {
		t.Fatal(err)
	}
	if err := vault.Put(context.Background(), binding, credentials.Tokens{AccessToken: "secret-access", RefreshToken: "secret-refresh"}, []string{"drive.file"}, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	manager, err := integrations.NewManager([]integrations.Provider{&fakeIntegrationProvider{tokenURL: "https://token.example"}}, &memoryOAuthStates{}, vault)
	if err != nil {
		t.Fatal(err)
	}
	connections, err := manager.List(context.Background(), "s1")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(connections)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"secret-access", "secret-refresh"} {
		if strings.Contains(string(raw), secret) {
			t.Fatalf("connection metadata leaked %s: %s", secret, raw)
		}
	}
}

// TestIntegrationBrowseListsDriveFilesWithoutTokenOrTenantLeak walks the whole
// path a settings screen uses: connect, then browse. It proves the browse route
// is owner-scoped, uses the stored grant, forwards the structured query and
// never returns a token.
func TestIntegrationBrowseListsDriveFilesWithoutTokenOrTenantLeak(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	mux, store, drive, _ := newIntegrationTestServer(t)
	alice, aliceID := integrationGuest(t, mux, store)
	bob, _ := integrationGuest(t, mux, store)
	drive.files = []integrations.DriveFile{{
		ID:           "file-1",
		Name:         "Syllabus.pdf",
		MimeType:     "application/pdf",
		Size:         2048,
		ModifiedTime: time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC),
	}}

	// A learner with no connection is refused, not shown an empty drive.
	before := integrationRequest(t, mux, http.MethodGet, "/api/integrations/fake/files", alice, "")
	if before.Code != http.StatusConflict {
		t.Fatalf("browse before connect = %d %s", before.Code, before.Body.String())
	}
	if drive.token != "" {
		t.Fatal("drive was called before an account was connected")
	}

	start := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/start", alice, `{"return_to":"/settings/integrations"}`)
	if start.Code != http.StatusOK {
		t.Fatalf("start: %d %s", start.Code, start.Body.String())
	}
	var started struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(start.Body.Bytes(), &started); err != nil {
		t.Fatal(err)
	}
	state := mustParseQuery(t, started.URL).Get("state")
	callback := integrationRequest(t, mux, http.MethodGet, "/api/integrations/fake/callback?state="+url.QueryEscape(state)+"&code=good-code", "", "")
	if callback.Code != http.StatusFound {
		t.Fatalf("callback: %d %s", callback.Code, callback.Body.String())
	}

	browse := integrationRequest(t, mux, http.MethodGet,
		"/api/integrations/fake/files?name=syllabus&mime=application/pdf&page_size=25", alice, "")
	if browse.Code != http.StatusOK {
		t.Fatalf("browse: %d %s", browse.Code, browse.Body.String())
	}
	var page struct {
		Files []integrations.DriveFile `json:"files"`
		Next  string                   `json:"next_page_token"`
	}
	if err := json.Unmarshal(browse.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Files) != 1 || page.Files[0].Name != "Syllabus.pdf" || page.Files[0].ID != "file-1" {
		t.Fatalf("files = %+v", page.Files)
	}
	if drive.token != "access-token" {
		t.Fatalf("drive used token %q, want the stored grant", drive.token)
	}
	if drive.query.NameContains != "syllabus" || drive.query.PageSize != 25 ||
		len(drive.query.MimeTypes) != 1 || drive.query.MimeTypes[0] != "application/pdf" {
		t.Fatalf("drive query = %+v", drive.query)
	}
	for _, secret := range []string{"access-token", "refresh-token", "good-code"} {
		if strings.Contains(browse.Body.String(), secret) {
			t.Fatalf("browse response leaked %q: %s", secret, browse.Body.String())
		}
	}

	// Another learner cannot browse Alice's grant.
	bobDrive := integrationRequest(t, mux, http.MethodGet, "/api/integrations/fake/files", bob, "")
	if bobDrive.Code != http.StatusConflict {
		t.Fatalf("bob browse = %d %s", bobDrive.Code, bobDrive.Body.String())
	}

	// A revoked grant asks for a reconnect and records a failed browse event.
	drive.err = integrations.ErrDriveForbidden
	forbidden := integrationRequest(t, mux, http.MethodGet, "/api/integrations/fake/files", alice, "")
	if forbidden.Code != http.StatusConflict || !strings.Contains(forbidden.Body.String(), "reconnect") {
		t.Fatalf("forbidden browse = %d %s", forbidden.Code, forbidden.Body.String())
	}
	sqliteStore, ok := store.(*storage.SQLiteStore)
	if !ok {
		t.Fatalf("store is %T, want *storage.SQLiteStore", store)
	}
	recorder, err := audit.NewRecorder(sqliteStore.AuditEvents())
	if err != nil {
		t.Fatal(err)
	}
	events, err := recorder.List(context.Background(), aliceID, 20)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, event := range events {
		if event.Action == "integration.browse" && event.Outcome == "failed" && event.Metadata["reason"] == "forbidden" {
			found = true
		}
	}
	if !found {
		t.Fatalf("no failed browse event recorded: %+v", events)
	}
}

func mustParseQuery(t *testing.T, raw string) url.Values {
	t.Helper()
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("parse URL: %v", err)
	}
	return parsed.Query()
}

type memoryOAuthStates struct{}

func (memoryOAuthStates) Create(context.Context, oauth.Pending) error { return nil }
func (memoryOAuthStates) Consume(context.Context, string) (*oauth.Pending, error) {
	return nil, oauth.ErrStateNotFound
}
func (memoryOAuthStates) DeleteExpired(context.Context, time.Time) (int64, error) { return 0, nil }

func connectFakeDrive(t *testing.T, mux *http.ServeMux, token string) {
	t.Helper()
	start := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/start", token, `{"return_to":"/settings/integrations"}`)
	if start.Code != http.StatusOK {
		t.Fatalf("start: %d %s", start.Code, start.Body.String())
	}
	var started struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(start.Body.Bytes(), &started); err != nil {
		t.Fatal(err)
	}
	authorize, err := url.Parse(started.URL)
	if err != nil {
		t.Fatal(err)
	}
	state := authorize.Query().Get("state")
	callback := integrationRequest(t, mux, http.MethodGet, "/api/integrations/fake/callback?state="+url.QueryEscape(state)+"&code=good-code", "", "")
	if callback.Code != http.StatusFound {
		t.Fatalf("callback: %d %s", callback.Code, callback.Body.String())
	}
}

func TestIntegrationImportNamesLegacyWordDocuments(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	mux, repo, drive, _ := newIntegrationTestServer(t)
	alice, _ := integrationGuest(t, mux, repo)
	connectFakeDrive(t, mux, alice)
	drive.downloadBody = "binary word bytes"

	rec := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/import",
		alice, `{"file_id":"drive-file-1","name":"syllabus.doc"}`)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("legacy word = %d %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "save the file as .docx") {
		t.Fatalf("message = %s", rec.Body.String())
	}

	list := integrationRequest(t, mux, http.MethodGet, "/api/documents", alice, "")
	var library struct {
		Documents []documentResponse `json:"documents"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &library); err != nil {
		t.Fatal(err)
	}
	if len(library.Documents) != 0 {
		t.Fatalf("legacy word left a document: %+v", library.Documents)
	}
}

// buildWordDOCX builds a small Word document with two Heading 1 sections. A
// Word file has no separate OAuth identity: it arrives through Drive or
// OneDrive, so this is the end-to-end proof that a .docx import reaches the
// same citable sections as any other format.
func buildWordDOCX(t *testing.T) string {
	t.Helper()
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	part, err := writer.Create("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(part, `<?xml version="1.0" encoding="UTF-8"?>`+
		`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`+
		`<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>Week 1</w:t></w:r></w:p>`+
		`<w:p><w:r><w:t>Limits and continuity.</w:t></w:r></w:p>`+
		`<w:p><w:pPr><w:pStyle w:val="Heading1"/></w:pPr><w:r><w:t>Week 2</w:t></w:r></w:p>`+
		`<w:p><w:r><w:t>Derivatives.</w:t></w:r></w:p>`+
		`</w:body></w:document>`)
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestIntegrationImportsAWordDocumentAndReadsItsSections(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	mux, repo, drive, _ := newIntegrationTestServer(t)
	alice, _ := integrationGuest(t, mux, repo)
	connectFakeDrive(t, mux, alice)
	drive.downloadBody = buildWordDOCX(t)
	drive.downloadType = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"

	rec := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/import",
		alice, `{"file_id":"drive-file-1","name":"syllabus.docx"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("import = %d %s", rec.Code, rec.Body.String())
	}
	var imported documentResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &imported); err != nil {
		t.Fatal(err)
	}
	if imported.ContentType != "application/vnd.openxmlformats-officedocument.wordprocessingml.document" {
		t.Fatalf("content type = %q", imported.ContentType)
	}

	extract := integrationRequest(t, mux, http.MethodPost, "/api/documents/"+imported.ID+"/extract", alice, "")
	if extract.Code != http.StatusCreated {
		t.Fatalf("extract = %d %s", extract.Code, extract.Body.String())
	}
	var extraction extractionResponse
	if err := json.Unmarshal(extract.Body.Bytes(), &extraction); err != nil {
		t.Fatal(err)
	}
	if extraction.Version != 1 || extraction.PageCount != 2 || len(extraction.Pages) != 2 {
		t.Fatalf("extraction = %+v", extraction)
	}
	if extraction.Pages[0].Heading != "Week 1" || extraction.Pages[1].Heading != "Week 2" {
		t.Fatalf("headings = %q, %q", extraction.Pages[0].Heading, extraction.Pages[1].Heading)
	}
	if !strings.Contains(extraction.Pages[1].Text, "Derivatives") {
		t.Fatalf("page text = %q", extraction.Pages[1].Text)
	}
	for _, secret := range []string{"access-token", "refresh-token", "good-code"} {
		if strings.Contains(extract.Body.String(), secret) {
			t.Fatalf("extraction response leaked %q", secret)
		}
	}
}

func TestIntegrationImportBatchKeepsPartialSuccess(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	mux, repo, drive, _ := newIntegrationTestServer(t)
	alice, _ := integrationGuest(t, mux, repo)
	connectFakeDrive(t, mux, alice)
	drive.downloadBody = "%PDF-1.7 imported outline"

	body := `{"files":[
		{"file_id":"drive-file-1","name":"syllabus.pdf"},
		{"file_id":"drive-file-1","name":"syllabus.pdf"},
		{"file_id":"drive-file-2","name":"notes.html"},
		{"file_id":"bad id!","name":"broken.pdf"}
	]}`
	batch := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/import-batch", alice, body)
	if batch.Code != http.StatusOK {
		t.Fatalf("batch = %d %s", batch.Code, batch.Body.String())
	}
	var result struct {
		Imported []documentResponse  `json:"imported"`
		Failed   []map[string]string `json:"failed"`
	}
	if err := json.Unmarshal(batch.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Imported) != 1 || result.Imported[0].Name != "syllabus.pdf" {
		t.Fatalf("imported = %+v", result.Imported)
	}
	if len(result.Failed) != 2 {
		t.Fatalf("failed = %+v", result.Failed)
	}
	for _, secret := range []string{"access-token", "refresh-token", "good-code"} {
		if strings.Contains(batch.Body.String(), secret) {
			t.Fatalf("batch response leaked %q", secret)
		}
	}

	list := integrationRequest(t, mux, http.MethodGet, "/api/documents", alice, "")
	var library struct {
		Documents []documentResponse `json:"documents"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &library); err != nil {
		t.Fatal(err)
	}
	if len(library.Documents) != 1 {
		t.Fatalf("library = %+v", library.Documents)
	}

	empty := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/import-batch", alice, `{"files":[]}`)
	if empty.Code != http.StatusBadRequest {
		t.Fatalf("empty batch = %d", empty.Code)
	}
	tooMany := make([]string, maxBatchFiles+1)
	for i := range tooMany {
		tooMany[i] = `{"file_id":"drive-file-` + strconv.Itoa(i) + `","name":"part.pdf"}`
	}
	over := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/import-batch", alice,
		`{"files":[`+strings.Join(tooMany, ",")+`]}`)
	if over.Code != http.StatusBadRequest {
		t.Fatalf("oversized batch = %d", over.Code)
	}
}

func TestIntegrationImportStoresADocumentWithoutTokens(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	mux, store, drive, _ := newIntegrationTestServer(t)
	alice, aliceID := integrationGuest(t, mux, store)
	bob, _ := integrationGuest(t, mux, store)

	before := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/import", alice, `{"file_id":"drive-file-1","name":"syllabus.pdf"}`)
	if before.Code != http.StatusConflict {
		t.Fatalf("import before connect = %d %s", before.Code, before.Body.String())
	}
	connectFakeDrive(t, mux, alice)

	drive.downloadBody = "%PDF-1.7 imported outline"
	imported := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/import", alice, `{"file_id":"drive-file-1","name":"syllabus.pdf"}`)
	if imported.Code != http.StatusCreated {
		t.Fatalf("import = %d %s", imported.Code, imported.Body.String())
	}
	var document documentResponse
	if err := json.Unmarshal(imported.Body.Bytes(), &document); err != nil {
		t.Fatal(err)
	}
	if document.ID == "" || document.State != documents.StateLibrary || document.ContentType != "application/pdf" {
		t.Fatalf("unexpected document: %+v", document)
	}
	if len(document.SHA256) != 64 || document.Size == 0 {
		t.Fatalf("digest or size missing: %+v", document)
	}
	if drive.downloadID != "drive-file-1" {
		t.Fatalf("download id = %q", drive.downloadID)
	}
	for _, secret := range []string{"access-token", "refresh-token", "good-code"} {
		if strings.Contains(imported.Body.String(), secret) {
			t.Fatalf("import response leaked %q", secret)
		}
	}

	repeat := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/import", alice, `{"file_id":"drive-file-1","name":"syllabus.pdf"}`)
	if repeat.Code != http.StatusCreated {
		t.Fatalf("repeat import = %d %s", repeat.Code, repeat.Body.String())
	}
	var again documentResponse
	if err := json.Unmarshal(repeat.Body.Bytes(), &again); err != nil {
		t.Fatal(err)
	}
	if again.ID != document.ID {
		t.Fatalf("repeat import created a second document: %s vs %s", again.ID, document.ID)
	}

	list := integrationRequest(t, mux, http.MethodGet, "/api/documents", alice, "")
	if list.Code != http.StatusOK {
		t.Fatalf("list = %d %s", list.Code, list.Body.String())
	}
	var library struct {
		Documents []documentResponse `json:"documents"`
	}
	if err := json.Unmarshal(list.Body.Bytes(), &library); err != nil {
		t.Fatal(err)
	}
	if len(library.Documents) != 1 || library.Documents[0].ID != document.ID {
		t.Fatalf("library = %+v", library.Documents)
	}
	other := integrationRequest(t, mux, http.MethodGet, "/api/documents", bob, "")
	if err := json.Unmarshal(other.Body.Bytes(), &library); err != nil {
		t.Fatal(err)
	}
	if len(library.Documents) != 0 {
		t.Fatalf("cross-user library = %+v", library.Documents)
	}

	foreignDelete := integrationRequest(t, mux, http.MethodDelete, "/api/documents/"+document.ID, bob, "")
	if foreignDelete.Code != http.StatusNotFound {
		t.Fatalf("cross-user delete = %d", foreignDelete.Code)
	}
	del := integrationRequest(t, mux, http.MethodDelete, "/api/documents/"+document.ID, alice, "")
	if del.Code != http.StatusNoContent {
		t.Fatalf("delete = %d %s", del.Code, del.Body.String())
	}

	sqliteStore, ok := store.(*storage.SQLiteStore)
	if !ok {
		t.Fatalf("store is %T", store)
	}
	recorder, err := audit.NewRecorder(sqliteStore.AuditEvents())
	if err != nil {
		t.Fatal(err)
	}
	events, err := recorder.List(context.Background(), aliceID, 20)
	if err != nil {
		t.Fatal(err)
	}
	var sawImport bool
	for _, event := range events {
		if event.Action == "integration.import" && event.Outcome == "ok" {
			sawImport = true
		}
		raw, _ := json.Marshal(event)
		if strings.Contains(string(raw), "syllabus.pdf") || strings.Contains(string(raw), "drive-file-1") {
			t.Fatalf("audit event carried a document name or source id: %s", raw)
		}
	}
	if !sawImport {
		t.Fatalf("no successful import audit event: %+v", events)
	}
}

func TestDocumentExtractionIsVersionedAndOwnerScoped(t *testing.T) {
	t.Setenv("FRONTEND_URL", "")
	mux, store, drive, _ := newIntegrationTestServer(t)
	alice, aliceID := integrationGuest(t, mux, store)
	bob, _ := integrationGuest(t, mux, store)
	connectFakeDrive(t, mux, alice)

	drive.downloadBody = "# Syllabus\n\nRead chapter one.\n\n## Week 1\n\nLimits and continuity.\n"
	imported := integrationRequest(t, mux, http.MethodPost, "/api/integrations/fake/import", alice, `{"file_id":"drive-file-1","name":"syllabus.md"}`)
	if imported.Code != http.StatusCreated {
		t.Fatalf("import = %d %s", imported.Code, imported.Body.String())
	}
	var document documentResponse
	if err := json.Unmarshal(imported.Body.Bytes(), &document); err != nil {
		t.Fatal(err)
	}
	if document.ContentType != "text/markdown" || document.ExtractionVersion != "" {
		t.Fatalf("unexpected document: %+v", document)
	}

	before := integrationRequest(t, mux, http.MethodGet, "/api/documents/"+document.ID+"/extraction", alice, "")
	if before.Code != http.StatusNotFound {
		t.Fatalf("extraction before any run = %d %s", before.Code, before.Body.String())
	}

	extracted := integrationRequest(t, mux, http.MethodPost, "/api/documents/"+document.ID+"/extract", alice, "")
	if extracted.Code != http.StatusCreated {
		t.Fatalf("extract = %d %s", extracted.Code, extracted.Body.String())
	}
	var result extractionResponse
	if err := json.Unmarshal(extracted.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Version != 1 || result.PageCount != 2 || len(result.Pages) != 2 {
		t.Fatalf("unexpected extraction: %+v", result)
	}
	if result.Algorithm == "" || len(result.SHA256) != 64 {
		t.Fatalf("extraction lacks an algorithm or digest: %+v", result)
	}
	if result.Pages[1].Heading != "Week 1" || result.Pages[1].Ordinal != 2 {
		t.Fatalf("unexpected page: %+v", result.Pages[1])
	}
	if result.Pages[0].Number != 0 {
		t.Fatalf("markdown page number = %d, want 0", result.Pages[0].Number)
	}
	for _, secret := range []string{"access-token", "refresh-token", "good-code"} {
		if strings.Contains(extracted.Body.String(), secret) {
			t.Fatalf("extraction response leaked %q", secret)
		}
	}

	latest := integrationRequest(t, mux, http.MethodGet, "/api/documents/"+document.ID+"/extraction", alice, "")
	if latest.Code != http.StatusOK {
		t.Fatalf("latest extraction = %d %s", latest.Code, latest.Body.String())
	}
	var latestResult extractionResponse
	if err := json.Unmarshal(latest.Body.Bytes(), &latestResult); err != nil {
		t.Fatal(err)
	}
	if latestResult.ID != result.ID || latestResult.Version != 1 {
		t.Fatalf("latest = %+v, want the version 1 run", latestResult)
	}

	one := integrationRequest(t, mux, http.MethodGet, "/api/documents/"+document.ID+"/extraction?version=1", alice, "")
	if one.Code != http.StatusOK {
		t.Fatalf("version 1 = %d %s", one.Code, one.Body.String())
	}
	missingVersion := integrationRequest(t, mux, http.MethodGet, "/api/documents/"+document.ID+"/extraction?version=2", alice, "")
	if missingVersion.Code != http.StatusNotFound {
		t.Fatalf("version 2 = %d, want 404", missingVersion.Code)
	}
	badVersion := integrationRequest(t, mux, http.MethodGet, "/api/documents/"+document.ID+"/extraction?version=abc", alice, "")
	if badVersion.Code != http.StatusBadRequest {
		t.Fatalf("bad version = %d, want 400", badVersion.Code)
	}

	repeat := integrationRequest(t, mux, http.MethodPost, "/api/documents/"+document.ID+"/extract", alice, "")
	if repeat.Code != http.StatusCreated {
		t.Fatalf("repeat extract = %d %s", repeat.Code, repeat.Body.String())
	}
	var repeated extractionResponse
	if err := json.Unmarshal(repeat.Body.Bytes(), &repeated); err != nil {
		t.Fatal(err)
	}
	if repeated.ID != result.ID || repeated.Version != 1 {
		t.Fatalf("repeat extraction added a version: %+v", repeated)
	}

	foreign := integrationRequest(t, mux, http.MethodPost, "/api/documents/"+document.ID+"/extract", bob, "")
	if foreign.Code != http.StatusNotFound {
		t.Fatalf("foreign extract = %d %s", foreign.Code, foreign.Body.String())
	}
	foreignRead := integrationRequest(t, mux, http.MethodGet, "/api/documents/"+document.ID+"/extraction", bob, "")
	if foreignRead.Code != http.StatusNotFound {
		t.Fatalf("foreign read = %d %s", foreignRead.Code, foreignRead.Body.String())
	}

	sqliteStore, ok := store.(*storage.SQLiteStore)
	if !ok {
		t.Fatalf("store is %T, want *storage.SQLiteStore", store)
	}
	recorder, err := audit.NewRecorder(sqliteStore.AuditEvents())
	if err != nil {
		t.Fatal(err)
	}
	events, err := recorder.List(context.Background(), aliceID, 50)
	if err != nil {
		t.Fatal(err)
	}
	var extractedEvents int
	for _, event := range events {
		if event.Action == "document.extract" {
			extractedEvents++
			if event.Outcome != "ok" {
				t.Fatalf("extract event outcome = %s", event.Outcome)
			}
		}
		raw, _ := json.Marshal(event)
		for _, secret := range []string{"access-token", "refresh-token", "good-code", "Limits and continuity"} {
			if strings.Contains(string(raw), secret) {
				t.Fatalf("audit event leaked %q: %s", secret, raw)
			}
		}
	}
	if extractedEvents != 2 {
		t.Fatalf("audit recorded %d extract events, want 2", extractedEvents)
	}
}
