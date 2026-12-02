package integrations

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/chuma-beep/mathua/internal/integrations/oauth"
)

func oneDriveTestProvider(t *testing.T, handler http.Handler) *OneDriveProvider {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	provider, err := NewOneDriveProvider(OneDriveConfig{
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		RedirectURL:  "https://mathua.example/api/integrations/onedrive/callback",
		HTTPClient:   &http.Client{Transport: rewriteTransport{target: target}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return provider
}

func TestOneDriveProviderConfigIsNarrow(t *testing.T) {
	provider, err := NewOneDriveProvider(OneDriveConfig{
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		RedirectURL:  "https://mathua.example/api/integrations/onedrive/callback",
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg := provider.OAuthConfig()
	if cfg.Provider != "onedrive" || cfg.AuthURL != microsoftAuthURL || cfg.TokenURL != microsoftTokenURL {
		t.Fatalf("unexpected OAuth endpoints: %+v", cfg)
	}
	if !cfg.UsePKCE || cfg.ClientAuth != oauth.ClientAuthPost {
		t.Fatalf("onedrive must use PKCE and client_secret_post: %+v", cfg)
	}
	var read, all bool
	for _, scope := range cfg.Scopes {
		switch scope {
		case OneDriveFilesRead:
			read = true
		case "Files.Read.All", "Files.ReadWrite.All", "Sites.Read.All":
			all = true
		}
	}
	if !read {
		t.Fatalf("onedrive is missing Files.Read: %v", cfg.Scopes)
	}
	if all {
		t.Fatalf("onedrive requested a whole-tenant scope: %v", cfg.Scopes)
	}
	cfg.Scopes[0] = "mutated"
	if provider.OAuthConfig().Scopes[0] == "mutated" {
		t.Fatal("OAuthConfig exposed the provider's scope slice")
	}
	if provider.Name() != "onedrive" || provider.Label() != "Microsoft OneDrive" {
		t.Fatalf("unexpected provider identity: %s / %s", provider.Name(), provider.Label())
	}
	if _, err := NewOneDriveProvider(OneDriveConfig{ClientID: "id"}); err == nil {
		t.Fatal("expected an error for an incomplete registration")
	}
}

func TestOneDriveFetchesAccount(t *testing.T) {
	provider := oneDriveTestProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1.0/me" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer access-token" {
			t.Errorf("unexpected authorization header %q", r.Header.Get("Authorization"))
		}
		_, _ = w.Write([]byte(`{"id":"user-1","displayName":"Ada Lovelace","userPrincipalName":"ada@example.com"}`))
	}))
	account, err := provider.FetchAccount(context.Background(), oauth.Token{AccessToken: "access-token"})
	if err != nil {
		t.Fatal(err)
	}
	if account.ID != "user-1" || account.Email != "ada@example.com" || account.Name != "Ada Lovelace" {
		t.Fatalf("unexpected account: %+v", account)
	}
}

func TestOneDriveListsChildrenWithSafeIDs(t *testing.T) {
	graphID := "01ABCDEF!234"
	provider := oneDriveTestProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1.0/me/drive/root/children" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		if got := r.URL.Query().Get("$top"); got != "50" {
			t.Errorf("$top = %q, want 50", got)
		}
		if !strings.Contains(r.URL.Query().Get("$select"), "lastModifiedDateTime") {
			t.Errorf("$select = %q", r.URL.Query().Get("$select"))
		}
		_, _ = w.Write([]byte(`{"value":[
			{"id":"folder-1","name":"Courses","folder":{"childCount":2}},
			{"id":"` + graphID + `","name":"syllabus.pdf","size":2048,"file":{"mimeType":"application/pdf"},"lastModifiedDateTime":"2026-11-30T10:00:00Z","webUrl":"https://example.test/f"}
		],"@odata.nextLink":"https://graph.microsoft.com/v1.0/me/drive/root/children?$skiptoken=abc"}`))
	}))
	page, err := provider.Drive().List(context.Background(), "access-token", DriveQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Files) != 2 {
		t.Fatalf("files = %+v", page.Files)
	}
	if page.Files[0].MimeType != graphFolderType || page.Files[0].Name != "Courses" {
		t.Fatalf("folder row = %+v", page.Files[0])
	}
	if page.Files[1].MimeType != "application/pdf" || page.Files[1].Size != 2048 {
		t.Fatalf("file row = %+v", page.Files[1])
	}
	decoded, err := decodeGraphID(page.Files[1].ID)
	if err != nil || decoded != graphID {
		t.Fatalf("item id did not round trip: %q %v", decoded, err)
	}
	if strings.ContainsAny(page.Files[1].ID, "!") {
		t.Fatalf("raw Graph id reached the caller: %q", page.Files[1].ID)
	}
	if page.NextPageToken == "" {
		t.Fatal("next link was dropped")
	}
}

func TestOneDriveSearchEscapesTheTerm(t *testing.T) {
	provider := oneDriveTestProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		want := "/v1.0/me/drive/root/search(q='week''s notes')"
		if r.URL.Path != want {
			t.Errorf("path = %q, want %q", r.URL.Path, want)
		}
		if got := r.URL.Query().Get("$top"); got != "100" {
			t.Errorf("$top = %q, want the clamped 100", got)
		}
		_, _ = w.Write([]byte(`{"value":[]}`))
	}))
	page, err := provider.Drive().List(context.Background(), "access-token", DriveQuery{NameContains: "week's notes", PageSize: 500})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Files) != 0 || page.NextPageToken != "" {
		t.Fatalf("unexpected page: %+v", page)
	}
}

func TestOneDriveFiltersMimeAndFolderLookup(t *testing.T) {
	provider := oneDriveTestProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1.0/me/drive/items/folder-1/children" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"value":[
			{"id":"a","name":"notes.txt","file":{"mimeType":"text/plain"}},
			{"id":"b","name":"syllabus.pdf","file":{"mimeType":"application/pdf"}}
		]}`))
	}))
	page, err := provider.Drive().List(context.Background(), "access-token", DriveQuery{
		FolderID:  encodeGraphID("folder-1"),
		MimeTypes: []string{"application/pdf"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Files) != 1 || page.Files[0].Name != "syllabus.pdf" {
		t.Fatalf("mime filter = %+v", page.Files)
	}
}

func TestOneDriveDownloadDecodesTheID(t *testing.T) {
	graphID := "01ABCDEF!234"
	provider := oneDriveTestProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1.0/me/drive/items/"+graphID+"/content" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte("%PDF-1.4"))
	}))
	body, contentType, err := provider.Drive().Download(context.Background(), "access-token", encodeGraphID(graphID))
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	data, err := io.ReadAll(body)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "%PDF-1.4" || contentType != "application/pdf" {
		t.Fatalf("download = %q (%s)", data, contentType)
	}
}

func TestOneDriveRejectsUnsafeTokensAndIDs(t *testing.T) {
	provider := oneDriveTestProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("no request should be made, got %s", r.URL.Path)
	}))
	drive := provider.Drive()

	if _, _, err := drive.Download(context.Background(), "", encodeGraphID("x")); !errors.Is(err, ErrDriveForbidden) {
		t.Fatalf("empty token download = %v", err)
	}
	if _, _, err := drive.Download(context.Background(), "access-token", "not base64 !!"); !errors.Is(err, ErrDriveQuery) {
		t.Fatalf("bad id download = %v", err)
	}
	if _, err := drive.List(context.Background(), "access-token", DriveQuery{
		PageToken: "https://evil.example/v1.0/me/drive/root/children",
	}); !errors.Is(err, ErrDriveQuery) {
		t.Fatalf("foreign next link = %v", err)
	}
	if _, err := drive.List(context.Background(), "access-token", DriveQuery{
		PageToken: "https://graph.microsoft.com/v1.0/other",
	}); !errors.Is(err, ErrDriveQuery) {
		t.Fatalf("wrong Graph path = %v", err)
	}
	if _, err := drive.List(context.Background(), "access-token", DriveQuery{FolderID: "%%%"}); !errors.Is(err, ErrDriveQuery) {
		t.Fatalf("bad folder id = %v", err)
	}
}

func TestOneDriveMapsStatuses(t *testing.T) {
	cases := []struct {
		status int
		want   error
	}{
		{http.StatusNotFound, ErrDriveNotFound},
		{http.StatusUnauthorized, ErrDriveForbidden},
		{http.StatusForbidden, ErrDriveForbidden},
		{http.StatusBadRequest, ErrDriveQuery},
	}
	for _, tc := range cases {
		provider := oneDriveTestProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
		}))
		if _, err := provider.Drive().List(context.Background(), "access-token", DriveQuery{}); !errors.Is(err, tc.want) {
			t.Errorf("status %d mapped to %v, want %v", tc.status, err, tc.want)
		}
	}
}
