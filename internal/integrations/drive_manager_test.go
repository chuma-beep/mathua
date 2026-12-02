package integrations

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/credentials"
)

// fakeDrive records the token the manager hands it, so a test can prove the
// refresh happened before the Drive call rather than beside it.
type fakeDrive struct {
	token      string
	page       DrivePage
	listErr    error
	body       string
	content    string
	downloadID string
}

func (f *fakeDrive) List(_ context.Context, accessToken string, _ DriveQuery) (DrivePage, error) {
	f.token = accessToken
	if f.listErr != nil {
		return DrivePage{}, f.listErr
	}
	return f.page, nil
}

func (f *fakeDrive) Download(_ context.Context, accessToken, fileID string) (io.ReadCloser, string, error) {
	f.token = accessToken
	f.downloadID = fileID
	if f.listErr != nil {
		return nil, "", f.listErr
	}
	content := f.content
	if content == "" {
		content = "application/pdf"
	}
	return io.NopCloser(strings.NewReader(f.body)), content, nil
}

// driveProvider is testProvider plus a Drive surface, which is exactly what a
// real provider adds when it implements DriveProvider.
type driveProvider struct {
	*testProvider
	drive DriveAPI
}

func (p *driveProvider) Drive() DriveAPI { return p.drive }

func newDriveManager(t *testing.T, drive DriveAPI, tokenURL string) (*Manager, *credentials.Vault) {
	t.Helper()
	manager, vault, _, _ := newTestManager(t, &driveProvider{testProvider: refreshProvider(tokenURL), drive: drive}, tokenURL)
	return manager, vault
}

func TestListDriveFilesRefreshesAnExpiredGrantFirst(t *testing.T) {
	var calls int64
	server := refreshServer(t, "", &calls)
	defer server.Close()
	drive := &fakeDrive{page: DrivePage{Files: []DriveFile{{ID: "file-1", Name: "Syllabus.pdf"}}}}
	manager, vault := newDriveManager(t, drive, server.URL)
	binding := seedTokens(t, vault, time.Now().UTC().Add(-time.Hour))

	page, err := manager.ListDriveFiles(context.Background(), binding, DriveQuery{NameContains: "syllabus"})
	if err != nil {
		t.Fatalf("ListDriveFiles: %v", err)
	}
	if got := atomic.LoadInt64(&calls); got != 1 {
		t.Fatalf("refresh calls = %d, want 1", got)
	}
	if drive.token != "refreshed-access-token" {
		t.Fatalf("drive saw token %q, want the refreshed one", drive.token)
	}
	if len(page.Files) != 1 || page.Files[0].ID != "file-1" {
		t.Fatalf("page = %+v", page)
	}
}

func TestListDriveFilesUsesAFreshGrantWithoutRefreshing(t *testing.T) {
	var calls int64
	server := refreshServer(t, "", &calls)
	defer server.Close()
	drive := &fakeDrive{}
	manager, vault := newDriveManager(t, drive, server.URL)
	binding := seedTokens(t, vault, time.Now().UTC().Add(time.Hour))

	if _, err := manager.ListDriveFiles(context.Background(), binding, DriveQuery{}); err != nil {
		t.Fatalf("ListDriveFiles: %v", err)
	}
	if got := atomic.LoadInt64(&calls); got != 0 {
		t.Fatalf("refresh calls = %d, want 0", got)
	}
	if drive.token != "stored-access-token" {
		t.Fatalf("drive saw token %q, want the stored one", drive.token)
	}
}

func TestListDriveFilesPropagatesDriveErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("no token exchange should happen for a fresh grant")
	}))
	defer server.Close()
	drive := &fakeDrive{listErr: ErrDriveForbidden}
	manager, vault := newDriveManager(t, drive, server.URL)
	binding := seedTokens(t, vault, time.Now().UTC().Add(time.Hour))

	if _, err := manager.ListDriveFiles(context.Background(), binding, DriveQuery{}); !errors.Is(err, ErrDriveForbidden) {
		t.Fatalf("err = %v, want ErrDriveForbidden", err)
	}
}

func TestDownloadDriveFileReturnsTheBodyAndType(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("no token exchange should happen for a fresh grant")
	}))
	defer server.Close()
	drive := &fakeDrive{body: "%PDF-1.7", content: "application/pdf"}
	manager, vault := newDriveManager(t, drive, server.URL)
	binding := seedTokens(t, vault, time.Now().UTC().Add(time.Hour))

	body, contentType, err := manager.DownloadDriveFile(context.Background(), binding, "file-1")
	if err != nil {
		t.Fatalf("DownloadDriveFile: %v", err)
	}
	defer body.Close()
	got, err := io.ReadAll(body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(got) != "%PDF-1.7" || contentType != "application/pdf" || drive.downloadID != "file-1" {
		t.Fatalf("body %q type %q id %q", got, contentType, drive.downloadID)
	}
}

func TestDriveCallsFailClosedWithoutAFileSurface(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer server.Close()
	binding := credentials.Binding{StudentID: "student-a", Provider: "google", ExternalAccountID: "external-account-1"}

	// A provider that is not a DriveProvider has no file surface at all.
	plain, _, _, _ := newTestManager(t, refreshProvider(server.URL), server.URL)
	if _, err := plain.ListDriveFiles(context.Background(), binding, DriveQuery{}); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("plain provider list: err = %v, want ErrProviderNotFound", err)
	}
	if _, _, err := plain.DownloadDriveFile(context.Background(), binding, "file-1"); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("plain provider download: err = %v, want ErrProviderNotFound", err)
	}

	// An unknown provider is refused before the token is read.
	drive := &fakeDrive{}
	manager, _ := newDriveManager(t, drive, server.URL)
	unknown := credentials.Binding{StudentID: "student-a", Provider: "onedrive", ExternalAccountID: "x"}
	if _, err := manager.ListDriveFiles(context.Background(), unknown, DriveQuery{}); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("unknown provider: err = %v, want ErrProviderNotFound", err)
	}
	if drive.token != "" {
		t.Fatal("the drive was called for an unknown provider")
	}

	// A provider that reports a nil drive is also refused.
	nilDrive, _, _, _ := newTestManager(t, &driveProvider{testProvider: refreshProvider(server.URL)}, server.URL)
	if _, err := nilDrive.ListDriveFiles(context.Background(), binding, DriveQuery{}); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("nil drive: err = %v, want ErrProviderNotFound", err)
	}
}
