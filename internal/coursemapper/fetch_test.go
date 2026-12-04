package coursemapper

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"
)

func TestNormalizeDocumentURLRejectsUnsafeAndInvalid(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		wantErr error
	}{
		{"empty", "", ErrInvalidURL},
		{"http scheme", "http://example.edu/syllabus.pdf", ErrInvalidURL},
		{"file scheme", "file:///etc/passwd", ErrInvalidURL},
		{"userinfo", "https://user:pass@example.edu/syllabus.pdf", ErrInvalidURL},
		{"localhost", "https://localhost/syllabus.pdf", ErrBlockedURL},
		{"sub localhost", "https://api.localhost/syllabus.pdf", ErrBlockedURL},
		{"dot local", "https://printer.local/syllabus.pdf", ErrBlockedURL},
		{"dot internal", "https://metadata.google.internal/computeMetadata/v1/", ErrBlockedURL},
		{"ipv4 loopback", "https://127.0.0.1/syllabus.pdf", ErrBlockedURL},
		{"ipv4 metadata", "https://169.254.169.254/latest/meta-data/", ErrBlockedURL},
		{"ipv4 rfc1918", "https://10.0.0.5/syllabus.pdf", ErrBlockedURL},
		{"ipv4 cgnat", "https://100.64.1.2/syllabus.pdf", ErrBlockedURL},
		{"ipv6 loopback", "https://[::1]/syllabus.pdf", ErrBlockedURL},
		{"ipv4 mapped ipv6", "https://[::ffff:127.0.0.1]/syllabus.pdf", ErrBlockedURL},
		{"blocked port", "https://example.edu:6379/syllabus.pdf", ErrBlockedURL},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u, err := NormalizeDocumentURL(tc.raw)
			if err == nil {
				t.Fatalf("expected error for %q, got %v", tc.raw, u)
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected %v for %q, got %v", tc.wantErr, tc.raw, err)
			}
		})
	}
}

func TestNormalizeDocumentURLRewritesShareLinks(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "google docs edit",
			raw:  "https://docs.google.com/document/d/1AbCdEfGhIjKlMnOpQrStUvWxYz012345/edit?usp=sharing#heading=h.1",
			want: "https://docs.google.com/document/d/1AbCdEfGhIjKlMnOpQrStUvWxYz012345/export?format=docx",
		},
		{
			name: "google docs already export",
			raw:  "https://docs.google.com/document/d/1AbCdEfGhIjKlMnOpQrStUvWxYz012345/export?format=pdf",
			want: "https://docs.google.com/document/d/1AbCdEfGhIjKlMnOpQrStUvWxYz012345/export?format=pdf",
		},
		{
			name: "google drive view",
			raw:  "https://drive.google.com/file/d/1AbCdEfGhIjKlMnOpQrStUvWxYz012345/view?usp=sharing",
			want: "https://drive.google.com/uc?export=download&id=1AbCdEfGhIjKlMnOpQrStUvWxYz012345",
		},
		{
			name: "github blob",
			raw:  "https://github.com/math-dept/calc101/blob/main/docs/syllabus.md",
			want: "https://raw.githubusercontent.com/math-dept/calc101/main/docs/syllabus.md",
		},
		{
			name: "direct university pdf",
			raw:  "https://nou.edu.ng/coursewarecontent/MTH%20281.pdf#page=2",
			want: "https://nou.edu.ng/coursewarecontent/MTH%20281.pdf",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NormalizeDocumentURL(tc.raw)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.String() != tc.want {
				t.Fatalf("got %q, want %q", got.String(), tc.want)
			}
		})
	}
}

func TestIsPublicIP(t *testing.T) {
	blocked := []string{
		"0.0.0.0",
		"127.0.0.1",
		"10.1.2.3",
		"172.16.0.1",
		"192.168.1.1",
		"100.64.0.1",
		"169.254.169.254",
		"198.18.0.1",
		"224.0.0.1",
		"255.255.255.255",
		"::1",
		"::",
		"fc00::1",
		"fe80::1",
		"::ffff:127.0.0.1",
		"::ffff:169.254.169.254",
		"64:ff9b::10.0.0.1",
	}
	for _, raw := range blocked {
		ip := netip.MustParseAddr(raw)
		if isPublicIP(ip) {
			t.Errorf("expected %s to be blocked", raw)
		}
	}
	allowed := []string{
		"1.1.1.1",
		"8.8.8.8",
		"129.67.242.154",
		"2606:4700:4700::1111",
	}
	for _, raw := range allowed {
		ip := netip.MustParseAddr(raw)
		if !isPublicIP(ip) {
			t.Errorf("expected %s to be allowed", raw)
		}
	}
}

func TestHTMLToMarkdownExtractsSyllabusAndStripsChrome(t *testing.T) {
	page := `<!doctype html>
<html>
<head>
  <title>MATH 201: Multivariable Calculus</title>
  <style>body { color: black; }</style>
  <script>console.log("ignore me");</script>
</head>
<body>
  <nav><a href="/">Home</a><a href="/admissions">Admissions</a></nav>
  <main>
    <h1>MATH 201: Multivariable Calculus</h1>
    <h2>Course Outline</h2>
    <ul>
      <li>Week 1: Partial derivatives and gradient vectors</li>
      <li>Week 2: Chain rule in several variables</li>
      <li>Week 3: Double and triple integrals</li>
      <li>Week 4: Lagrange multipliers</li>
    </ul>
    <table>
      <tr><th>Week</th><th>Topic</th></tr>
      <tr><td>Week 5</td><td>Line integrals and Green's theorem</td></tr>
    </table>
  </main>
  <footer>Copyright University 2026</footer>
</body>
</html>`

	title, md := HTMLToMarkdown([]byte(page))
	if title != "MATH 201: Multivariable Calculus" {
		t.Fatalf("unexpected title %q", title)
	}
	text := string(md)
	if strings.Contains(text, "ignore me") || strings.Contains(text, "Admissions") || strings.Contains(text, "Copyright University") {
		t.Fatalf("expected script, nav and footer to be stripped, got:\n%s", text)
	}
	for _, want := range []string{"# MATH 201: Multivariable Calculus", "- Week 1: Partial derivatives", "Week 5 | Line integrals and Green's theorem"} {
		if !strings.Contains(text, want) {
			t.Fatalf("expected %q in markdown, got:\n%s", want, text)
		}
	}

	doc, ct, err := Extract(md, 50)
	if err != nil {
		t.Fatalf("Extract failed on converted HTML: %v", err)
	}
	if ct != "text/markdown" {
		t.Fatalf("expected text/markdown, got %q", ct)
	}
	if len(doc.Topics) == 0 {
		t.Fatalf("expected extracted topics from converted HTML syllabus")
	}
}

func TestFetchDocumentWithClientHandlesHTMLSignInAndLimits(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/syllabus.html":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<html><head><title>Linear Algebra Syllabus</title></head><body><main><h1>Linear Algebra</h1><ul><li>Matrices and Gaussian elimination</li><li>Eigenvalues and eigenvectors</li><li>Orthogonality and projections</li></ul></main></body></html>`))
		case "/notes.md":
			w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
			w.Header().Set("Content-Disposition", `attachment; filename="calc-outline.md"`)
			_, _ = w.Write([]byte("# Calculus I\n- Limits and continuity\n- Derivatives\n- Definite integrals\n"))
		case "/private":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte("Forbidden"))
		case "/signin":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(`<html><head><title>Sign in - Google Accounts</title></head><body><p>Sign in to continue to Google Docs</p></body></html>`))
		case "/huge":
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte(strings.Repeat("a", 2048)))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	base, _ := url.Parse(srv.URL)

	t.Run("html page converts to markdown", func(t *testing.T) {
		u := base.ResolveReference(&url.URL{Path: "/syllabus.html"})
		fetched, err := fetchDocumentWithClient(context.Background(), srv.Client(), u, 1<<20)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !fetched.WasHTML || fetched.ContentType != "text/markdown" {
			t.Fatalf("expected HTML conversion to text/markdown, got %+v", fetched)
		}
		if fetched.Filename != "Linear Algebra Syllabus.md" {
			t.Fatalf("unexpected filename %q", fetched.Filename)
		}
		if !strings.Contains(string(fetched.Data), "Eigenvalues and eigenvectors") {
			t.Fatalf("missing syllabus topic in converted output: %s", string(fetched.Data))
		}
	})

	t.Run("content disposition filename preserved", func(t *testing.T) {
		u := base.ResolveReference(&url.URL{Path: "/notes.md"})
		fetched, err := fetchDocumentWithClient(context.Background(), srv.Client(), u, 1<<20)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if fetched.Filename != "calc-outline.md" {
			t.Fatalf("got filename %q, want calc-outline.md", fetched.Filename)
		}
	})

	t.Run("403 returns ErrSignInRequired", func(t *testing.T) {
		u := base.ResolveReference(&url.URL{Path: "/private"})
		_, err := fetchDocumentWithClient(context.Background(), srv.Client(), u, 1<<20)
		if !errors.Is(err, ErrSignInRequired) {
			t.Fatalf("expected ErrSignInRequired, got %v", err)
		}
	})

	t.Run("sign in HTML page returns ErrSignInRequired", func(t *testing.T) {
		u := base.ResolveReference(&url.URL{Path: "/signin"})
		_, err := fetchDocumentWithClient(context.Background(), srv.Client(), u, 1<<20)
		if !errors.Is(err, ErrSignInRequired) {
			t.Fatalf("expected ErrSignInRequired, got %v", err)
		}
	})

	t.Run("size limit enforced", func(t *testing.T) {
		u := base.ResolveReference(&url.URL{Path: "/huge"})
		_, err := fetchDocumentWithClient(context.Background(), srv.Client(), u, 512)
		if !errors.Is(err, ErrDocumentTooLarge) {
			t.Fatalf("expected ErrDocumentTooLarge, got %v", err)
		}
	})
}

func TestFetchDocumentURLBlocksLoopbackEndToEnd(t *testing.T) {
	_, err := FetchDocumentURL(context.Background(), "https://127.0.0.1/syllabus.pdf", 1<<20)
	if !errors.Is(err, ErrBlockedURL) {
		t.Fatalf("expected ErrBlockedURL, got %v", err)
	}
}
