package blobs

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
)

// fakeS3 is a path-style S3 stand-in: it stores objects in a map and checks the
// signed payload hash on every write, which is the part of Signature V4 that
// actually protects the bytes.
type fakeS3 struct {
	mu      sync.Mutex
	objects map[string]fakeObject
	bucket  string
}

type fakeObject struct {
	body        []byte
	contentType string
	sha         string
}

func newFakeS3(t *testing.T, bucket string) (*fakeS3, *httptest.Server) {
	t.Helper()
	fake := &fakeS3{objects: map[string]fakeObject{}, bucket: bucket}
	server := httptest.NewServer(http.HandlerFunc(fake.handle))
	t.Cleanup(server.Close)
	return fake, server
}

func (f *fakeS3) handle(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=test-access/") {
		http.Error(w, "missing signature", http.StatusForbidden)
		return
	}
	if r.Header.Get("x-amz-date") == "" {
		http.Error(w, "missing date", http.StatusForbidden)
		return
	}
	key := strings.TrimPrefix(r.URL.Path, "/"+f.bucket+"/")
	if key == "" {
		http.Error(w, "no key", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPut:
		if source := r.Header.Get("x-amz-copy-source"); source != "" {
			decoded, err := url.PathUnescape(source)
			if err != nil {
				http.Error(w, "bad copy source", http.StatusBadRequest)
				return
			}
			from := strings.TrimPrefix(decoded, "/"+f.bucket+"/")
			object, ok := f.objects[from]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				io.WriteString(w, "<Error><Code>NoSuchKey</Code></Error>")
				return
			}
			f.objects[key] = object
			io.WriteString(w, "<CopyObjectResult></CopyObjectResult>")
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read", http.StatusBadRequest)
			return
		}
		sum := sha256.Sum256(body)
		want := hex.EncodeToString(sum[:])
		if r.Header.Get("x-amz-content-sha256") != want {
			http.Error(w, "payload hash mismatch", http.StatusBadRequest)
			return
		}
		f.objects[key] = fakeObject{
			body:        body,
			contentType: r.Header.Get("Content-Type"),
			sha:         r.Header.Get("x-amz-meta-sha256"),
		}
		w.WriteHeader(http.StatusOK)
	case http.MethodGet, http.MethodHead:
		object, ok := f.objects[key]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", object.contentType)
		w.Header().Set("x-amz-meta-sha256", object.sha)
		w.Header().Set("Content-Length", itoa(len(object.body)))
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			w.Write(object.body)
		}
	case http.MethodDelete:
		delete(f.objects, key)
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method", http.StatusMethodNotAllowed)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

func newTestS3Store(t *testing.T) Store {
	t.Helper()
	_, server := newFakeS3(t, "mathua-test")
	store, err := NewS3Store(S3Config{
		Endpoint:  server.URL,
		Region:    "eu-central-1",
		Bucket:    "mathua-test",
		AccessKey: "test-access",
		SecretKey: "test-secret",
		PathStyle: true,
		Prefix:    "tenant",
	}, Limits{})
	if err != nil {
		t.Fatalf("NewS3Store: %v", err)
	}
	return store
}

func TestS3StoreIsolationMatrix(t *testing.T) {
	runIsolationMatrix(t, func(t *testing.T) Store { return newTestS3Store(t) })
}

func TestS3StoreUsesAPrefixedTenantPath(t *testing.T) {
	fake, server := newFakeS3(t, "mathua-test")
	store, err := NewS3Store(S3Config{
		Endpoint:  server.URL,
		Region:    "eu-central-1",
		Bucket:    "mathua-test",
		AccessKey: "test-access",
		SecretKey: "test-secret",
		PathStyle: true,
		Prefix:    "tenant",
	}, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	key := Key{TenantID: "student-a", State: StateLibrary, ID: "doc-1"}
	if _, err := store.Put(context.Background(), key, strings.NewReader("body"), "text/plain"); err != nil {
		t.Fatal(err)
	}
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if _, ok := fake.objects["tenant/student-a/library/doc-1"]; !ok {
		keys := make([]string, 0, len(fake.objects))
		for k := range fake.objects {
			keys = append(keys, k)
		}
		t.Fatalf("object not stored at the prefixed tenant path: %v", keys)
	}
}

func TestS3StoreRejectsIncompleteConfig(t *testing.T) {
	base := S3Config{
		Endpoint:  "https://s3.example.test",
		Region:    "eu-central-1",
		Bucket:    "b",
		AccessKey: "a",
		SecretKey: "s",
	}
	cases := map[string]func(*S3Config){
		"no endpoint":  func(c *S3Config) { c.Endpoint = "" },
		"no bucket":    func(c *S3Config) { c.Bucket = "" },
		"no region":    func(c *S3Config) { c.Region = "" },
		"no access":    func(c *S3Config) { c.AccessKey = "" },
		"no secret":    func(c *S3Config) { c.SecretKey = "" },
		"bad scheme":   func(c *S3Config) { c.Endpoint = "ftp://s3.example.test" },
		"bad prefix":   func(c *S3Config) { c.Prefix = "../escape" },
		"empty prefix": func(c *S3Config) { c.Prefix = "a//b" },
	}
	for name, mutate := range cases {
		cfg := base
		mutate(&cfg)
		if _, err := NewS3Store(cfg, Limits{}); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if _, err := NewS3Store(base, Limits{}); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
}

func TestS3StoreReportsAMissingObject(t *testing.T) {
	store := newTestS3Store(t)
	key := Key{TenantID: "student-a", State: StateLibrary, ID: "absent"}
	if _, _, err := store.Open(context.Background(), key); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("open missing = %v", err)
	}
	if err := store.Delete(context.Background(), key); err != nil {
		t.Fatalf("delete missing = %v", err)
	}
}
