package integrations

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func driveTestAdapter(t *testing.T, handler http.HandlerFunc) *GoogleDrive {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return NewGoogleDriveWithBase(server.URL, server.Client())
}

func TestDriveQueryStringCombinesAndEscapes(t *testing.T) {
	cases := []struct {
		name  string
		query DriveQuery
		want  string
	}{
		{
			name:  "empty",
			query: DriveQuery{},
			want:  "trashed = false",
		},
		{
			name:  "name only",
			query: DriveQuery{NameContains: "  syllabus  "},
			want:  "trashed = false and name contains 'syllabus'",
		},
		{
			name:  "name escapes a quote and a backslash",
			query: DriveQuery{NameContains: `Ada's "course"\outline`},
			want:  `trashed = false and name contains 'Ada\'s "course"\\outline'`,
		},
		{
			name:  "one mime type",
			query: DriveQuery{MimeTypes: []string{"application/pdf"}},
			want:  "trashed = false and (mimeType = 'application/pdf')",
		},
		{
			name:  "several mime types",
			query: DriveQuery{MimeTypes: []string{"application/pdf", "text/plain"}},
			want:  "trashed = false and (mimeType = 'application/pdf' or mimeType = 'text/plain')",
		},
		{
			name:  "folder",
			query: DriveQuery{FolderID: "folder_1-2"},
			want:  "trashed = false and 'folder_1-2' in parents",
		},
		{
			name:  "everything",
			query: DriveQuery{NameContains: "calc", MimeTypes: []string{"application/pdf"}, FolderID: "abc"},
			want:  "trashed = false and name contains 'calc' and (mimeType = 'application/pdf') and 'abc' in parents",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := driveQueryString(tc.query)
			if err != nil {
				t.Fatalf("driveQueryString: %v", err)
			}
			if got != tc.want {
				t.Fatalf("q = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDriveQueryStringRejectsUnsafeParts(t *testing.T) {
	cases := []struct {
		name  string
		query DriveQuery
	}{
		{name: "name too long", query: DriveQuery{NameContains: strings.Repeat("a", 201)}},
		{name: "too many mime types", query: DriveQuery{MimeTypes: []string{
			"a/b", "a/b", "a/b", "a/b", "a/b", "a/b", "a/b", "a/b", "a/b", "a/b",
			"a/b", "a/b", "a/b", "a/b", "a/b", "a/b", "a/b", "a/b", "a/b", "a/b",
			"a/b",
		}}},
		{name: "mime with a quote", query: DriveQuery{MimeTypes: []string{"application/pdf' or name contains 'x"}}},
		{name: "mime with a space", query: DriveQuery{MimeTypes: []string{"application / pdf"}}},
		{name: "folder with a slash", query: DriveQuery{FolderID: "a/b"}},
		{name: "folder with a space", query: DriveQuery{FolderID: "a b"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := driveQueryString(tc.query); !errors.Is(err, ErrDriveQuery) {
				t.Fatalf("err = %v, want ErrDriveQuery", err)
			}
		})
	}
}

func TestDriveListParsesAPageAndSendsBoundedParameters(t *testing.T) {
	var gotQuery url.Values
	adapter := driveTestAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer access-token" {
			t.Errorf("authorization = %q", r.Header.Get("Authorization"))
		}
		if r.URL.Path != "/files" {
			t.Errorf("path = %q", r.URL.Path)
		}
		gotQuery = r.URL.Query()
		_, _ = io.WriteString(w, `{
			"nextPageToken": "next-1",
			"files": [
				{"id":"file-1","name":"Syllabus.pdf","mimeType":"application/pdf","size":"2048","modifiedTime":"2026-11-01T10:00:00.000Z","webViewLink":"https://drive.example/file-1"},
				{"id":"bad id","name":"Broken.pdf","mimeType":"application/pdf"},
				{"id":"folder-1","name":"Archive","mimeType":"application/vnd.google-apps.folder","size":"","modifiedTime":"not-a-time"}
			]
		}`)
	})

	page, err := adapter.List(context.Background(), "access-token", DriveQuery{
		NameContains: "syllabus",
		MimeTypes:    []string{"application/pdf"},
		PageToken:    "previous",
		PageSize:     500,
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if page.NextPageToken != "next-1" {
		t.Fatalf("next page token = %q", page.NextPageToken)
	}
	if len(page.Files) != 2 {
		t.Fatalf("parsed %d files, want 2 (the invalid id is dropped): %+v", len(page.Files), page.Files)
	}
	first := page.Files[0]
	if first.ID != "file-1" || first.Name != "Syllabus.pdf" || first.MimeType != "application/pdf" || first.Size != 2048 {
		t.Fatalf("first file = %+v", first)
	}
	if !first.ModifiedTime.Equal(time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("modified time = %s", first.ModifiedTime)
	}
	folder := page.Files[1]
	if folder.ID != "folder-1" || folder.Size != 0 || !folder.ModifiedTime.IsZero() {
		t.Fatalf("folder = %+v", folder)
	}

	want := map[string]string{
		"q":                         "trashed = false and name contains 'syllabus' and (mimeType = 'application/pdf')",
		"pageSize":                  "100",
		"fields":                    driveFields,
		"orderBy":                   "modifiedTime desc",
		"spaces":                    "drive",
		"includeItemsFromAllDrives": "false",
		"supportsAllDrives":         "false",
		"pageToken":                 "previous",
	}
	for key, value := range want {
		if got := gotQuery.Get(key); got != value {
			t.Errorf("%s = %q, want %q", key, got, value)
		}
	}
}

func TestDriveListDefaultsThePageSize(t *testing.T) {
	var pageSize string
	adapter := driveTestAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		pageSize = r.URL.Query().Get("pageSize")
		_, _ = io.WriteString(w, `{"files":[]}`)
	})
	if _, err := adapter.List(context.Background(), "access-token", DriveQuery{}); err != nil {
		t.Fatalf("List: %v", err)
	}
	if pageSize != "50" {
		t.Fatalf("pageSize = %q, want 50", pageSize)
	}
}

func TestDriveListMapsStatusAndBadResponses(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		body    string
		wantErr error
		wantMsg string
	}{
		{name: "missing", status: http.StatusNotFound, wantErr: ErrDriveNotFound},
		{name: "forbidden", status: http.StatusForbidden, wantErr: ErrDriveForbidden},
		{name: "unauthorized", status: http.StatusUnauthorized, wantErr: ErrDriveForbidden},
		{name: "server error", status: http.StatusInternalServerError, wantMsg: "drive status 500"},
		{name: "malformed json", status: http.StatusOK, body: `{"files":`, wantMsg: "decode"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			adapter := driveTestAdapter(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				if tc.body != "" {
					_, _ = io.WriteString(w, tc.body)
				}
			})
			_, err := adapter.List(context.Background(), "access-token", DriveQuery{})
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantMsg) {
				t.Fatalf("err = %v, want one containing %q", err, tc.wantMsg)
			}
		})
	}
}

func TestDriveListRejectsAnOversizedResponse(t *testing.T) {
	adapter := driveTestAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"files":[],"padding":"`)
		_, _ = io.WriteString(w, strings.Repeat("a", maxDriveBody+1))
		_, _ = io.WriteString(w, `"}`)
	})
	if _, err := adapter.List(context.Background(), "access-token", DriveQuery{}); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("err = %v, want an oversized response error", err)
	}
}

func TestDriveListRejectsAnEmptyToken(t *testing.T) {
	adapter := driveTestAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("request must not be sent without a token")
	})
	if _, err := adapter.List(context.Background(), "  ", DriveQuery{}); err == nil {
		t.Fatal("expected an empty-token error")
	}
}

func TestDriveDownloadStreamsBytesAndContentType(t *testing.T) {
	adapter := driveTestAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/files/file-1" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if r.URL.Query().Get("alt") != "media" {
			t.Errorf("alt = %q", r.URL.Query().Get("alt"))
		}
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = io.WriteString(w, "%PDF-1.7")
	})
	body, contentType, err := adapter.Download(context.Background(), "access-token", "file-1")
	if err != nil {
		t.Fatalf("Download: %v", err)
	}
	defer body.Close()
	if contentType != "application/pdf" {
		t.Fatalf("content type = %q", contentType)
	}
	got, err := io.ReadAll(body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(got) != "%PDF-1.7" {
		t.Fatalf("body = %q", got)
	}
}

func TestDriveDownloadDefaultsTheContentType(t *testing.T) {
	adapter := driveTestAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header()["Content-Type"] = nil
		_, _ = io.WriteString(w, "bytes")
	})
	body, contentType, err := adapter.Download(context.Background(), "access-token", "file-1")
	if err != nil {
		t.Fatalf("Download: %v", err)
	}
	body.Close()
	if contentType != "application/octet-stream" {
		t.Fatalf("content type = %q", contentType)
	}
}

func TestDriveDownloadRejectsADeclaredOversizeFile(t *testing.T) {
	adapter := driveTestAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "999999999")
		w.WriteHeader(http.StatusOK)
	})
	if _, _, err := adapter.Download(context.Background(), "access-token", "file-1"); !errors.Is(err, ErrDriveTooLarge) {
		t.Fatalf("err = %v, want ErrDriveTooLarge", err)
	}
}

func TestDriveDownloadRefusesAnUnsafeIDBeforeAnyRequest(t *testing.T) {
	adapter := driveTestAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("request must not be sent for an invalid file id")
	})
	for _, id := range []string{"", "a/b", "a b", "../etc/passwd", strings.Repeat("a", 201)} {
		if _, _, err := adapter.Download(context.Background(), "access-token", id); !errors.Is(err, ErrDriveQuery) {
			t.Errorf("id %q: err = %v, want ErrDriveQuery", id, err)
		}
	}
}

func TestDriveDownloadMapsAMissingFile(t *testing.T) {
	adapter := driveTestAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	if _, _, err := adapter.Download(context.Background(), "access-token", "file-1"); !errors.Is(err, ErrDriveNotFound) {
		t.Fatalf("err = %v, want ErrDriveNotFound", err)
	}
}

func TestValidDriveIDAndMimeType(t *testing.T) {
	for _, id := range []string{"a", "A1-_", strings.Repeat("a", 200)} {
		if !validDriveID(id) {
			t.Errorf("validDriveID(%q) = false", id)
		}
	}
	for _, id := range []string{"", "a b", "a/b", "a.b", "é", strings.Repeat("a", 201)} {
		if validDriveID(id) {
			t.Errorf("validDriveID(%q) = true", id)
		}
	}
	for _, mime := range []string{"application/pdf", "text/plain", "application/vnd.google-apps.document"} {
		if !validMimeType(mime) {
			t.Errorf("validMimeType(%q) = false", mime)
		}
	}
	for _, mime := range []string{"", "a b", "a'b", "a;b", strings.Repeat("a", 129)} {
		if validMimeType(mime) {
			t.Errorf("validMimeType(%q) = true", mime)
		}
	}
}

func TestDriveFileJSONHasNoTokenField(t *testing.T) {
	raw, err := json.Marshal(DriveFile{ID: "file-1", Name: "Syllabus.pdf"})
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"access_token", "refresh_token", "token"} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("drive file JSON contains %q: %s", forbidden, raw)
		}
	}
}

func TestDriveDownloadFallsBackToDocxExportForGoogleDocs(t *testing.T) {
	var paths []string
	adapter := driveTestAdapter(t, func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path+"?"+r.URL.RawQuery)
		if strings.HasSuffix(r.URL.Path, "/export") {
			w.Header().Set("Content-Type", googleDocxExportMime)
			_, _ = w.Write([]byte("PK\x03\x04fake-docx-bytes"))
			return
		}
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":{"errors":[{"reason":"fileNotDownloadable"}]}}`))
	})
	body, ct, err := adapter.Download(context.Background(), "access-token", "gdoc-123")
	if err != nil {
		t.Fatalf("Download Google Doc failed: %v", err)
	}
	defer body.Close()
	data, _ := io.ReadAll(body)
	if ct != googleDocxExportMime {
		t.Fatalf("content type = %q, want %q", ct, googleDocxExportMime)
	}
	if string(data) != "PK\x03\x04fake-docx-bytes" {
		t.Fatalf("unexpected exported bytes %q", string(data))
	}
	if len(paths) != 2 || !strings.Contains(paths[1], "/files/gdoc-123/export") {
		t.Fatalf("unexpected request sequence: %v", paths)
	}
}
