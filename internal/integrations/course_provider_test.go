package integrations

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/chuma-beep/mathua/internal/credentials"
	"github.com/chuma-beep/mathua/internal/integrations/oauth"
)

// courseStub is one provider's read-only course surface. It records which
// course it was asked about so a test can prove the manager routes by provider
// rather than by a Classroom-specific path.
type courseStub struct {
	name          string
	label         string
	courses       CourseAPI
	token         string
	lastCourseID  string
	lastPageToken string
	listCalls     int
	worklistCalls int
}

func (s *courseStub) Name() string  { return s.name }
func (s *courseStub) Label() string { return s.label }

func (s *courseStub) OAuthConfig() oauth.Config {
	return oauth.Config{
		ClientID:     "client-id",
		ClientSecret: "client-secret",
		AuthURL:      "https://auth.example/authorize",
		TokenURL:     "https://auth.example/token",
		RedirectURL:  "https://mathua.example/api/integrations/" + s.name + "/callback",
		UsePKCE:      true,
		ClientAuth:   oauth.ClientAuthPost,
	}
}

func (s *courseStub) FetchAccount(context.Context, oauth.Token) (Account, error) {
	return Account{ID: "account-1"}, nil
}

func (s *courseStub) Courses() CourseAPI { return s.courses }

type fakeCourseAPI struct {
	list       CoursePage
	coursework CourseworkPage
	err        error
}

func (f *fakeCourseAPI) ListCourses(context.Context, string, string) (CoursePage, error) {
	if f.err != nil {
		return CoursePage{}, f.err
	}
	return f.list, nil
}

func (f *fakeCourseAPI) ListCoursework(context.Context, string, string, string) (CourseworkPage, error) {
	if f.err != nil {
		return CourseworkPage{}, f.err
	}
	return f.coursework, nil
}

func courseTestManager(t *testing.T, providers ...Provider) (*Manager, *credentials.Vault) {
	t.Helper()
	ring, err := credentials.NewStaticKeyring(1, map[int][]byte{1: bytes.Repeat([]byte{0x51}, 32)})
	if err != nil {
		t.Fatal(err)
	}
	vault, err := credentials.NewVault(ring, credentials.NewMemoryStore())
	if err != nil {
		t.Fatal(err)
	}
	manager, err := NewManager(providers, &testStateStore{}, vault)
	if err != nil {
		t.Fatal(err)
	}
	return manager, vault
}

// seedCourseGrant stores a fresh access token with no expiry, so a test about
// routing never depends on the refresh path.
func seedCourseGrant(t *testing.T, vault *credentials.Vault, provider string) credentials.Binding {
	t.Helper()
	binding := credentials.Binding{StudentID: "s1", Provider: provider, ExternalAccountID: "account-1"}
	if err := vault.Put(context.Background(), binding, credentials.Tokens{AccessToken: "access-token"}, nil, time.Time{}); err != nil {
		t.Fatal(err)
	}
	return binding
}

func TestManagerRoutesTheCourseSurfaceByProviderName(t *testing.T) {
	canvas := &courseStub{
		name:  "canvas",
		label: "Canvas LMS",
		courses: &fakeCourseAPI{
			list: CoursePage{Courses: []Course{{ID: "101", Name: "Linear Algebra"}}, NextPageToken: "2"},
			coursework: CourseworkPage{
				Coursework: []Coursework{{ID: "9001", CourseID: "101", Title: "Problem set 1"}},
			},
		},
	}
	manager, vault := courseTestManager(t, canvas)
	binding := seedCourseGrant(t, vault, "canvas")

	list, err := manager.ListClassroomCourses(context.Background(), binding, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Courses) != 1 || list.Courses[0].Name != "Linear Algebra" || list.NextPageToken != "2" {
		t.Fatalf("courses = %+v", list)
	}
	work, err := manager.ListClassroomCoursework(context.Background(), binding, "101", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(work.Coursework) != 1 || work.Coursework[0].Title != "Problem set 1" {
		t.Fatalf("coursework = %+v", work)
	}
}

func TestManagerReportsAProviderWithoutCourses(t *testing.T) {
	plain := &testProvider{
		cfg: oauth.Config{
			ClientID: "client-id", ClientSecret: "client-secret",
			AuthURL: "https://auth.example/authorize", TokenURL: "https://auth.example/token",
			RedirectURL: "https://mathua.example/cb", ClientAuth: oauth.ClientAuthPost,
		},
	}
	manager, vault := courseTestManager(t, plain)
	binding := seedCourseGrant(t, vault, "google")
	if _, err := manager.ListClassroomCourses(context.Background(), binding, ""); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("file-only provider: %v", err)
	}
	if _, err := manager.ListClassroomCoursework(context.Background(), binding, "101", ""); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("file-only provider: %v", err)
	}
	unknown := credentials.Binding{StudentID: "s1", Provider: "missing", ExternalAccountID: "account-1"}
	if _, err := manager.ListClassroomCourses(context.Background(), unknown, ""); !errors.Is(err, ErrProviderNotFound) {
		t.Fatalf("unknown provider: %v", err)
	}
}

func TestProviderCatalogNamesTheSurfaceKind(t *testing.T) {
	file := &driveProvider{testProvider: &testProvider{
		cfg: oauth.Config{
			ClientID: "client-id", ClientSecret: "client-secret",
			AuthURL: "https://auth.example/authorize", TokenURL: "https://auth.example/token",
			RedirectURL: "https://mathua.example/cb", ClientAuth: oauth.ClientAuthPost,
		},
	}}
	courses := &courseStub{
		name: "canvas", label: "Canvas LMS",
		courses: &fakeCourseAPI{},
	}
	manager, _ := courseTestManager(t, file, courses)
	kinds := map[string]string{}
	for _, info := range manager.Providers() {
		kinds[info.Name] = info.Kind
	}
	if kinds["google"] != "files" {
		t.Fatalf("file provider kind = %q", kinds["google"])
	}
	if kinds["canvas"] != "courses" {
		t.Fatalf("course provider kind = %q", kinds["canvas"])
	}
}
