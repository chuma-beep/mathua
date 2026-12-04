package coursemapper

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode"

	"golang.org/x/net/html"
)

const (
	defaultFetchTimeout      = 20 * time.Second
	defaultFetchMaxRedirects = 5
	maxURLLength             = 2048
	fetchUserAgent           = "MathuaCourseMapper/1.0 (+https://mathua.org)"
)

var (
	ErrInvalidURL       = errors.New("invalid document URL")
	ErrBlockedURL       = errors.New("blocked document URL")
	ErrTooManyRedirects = errors.New("too many redirects")
	ErrDocumentTooLarge = errors.New("the linked document is larger than the configured limit")
	ErrSignInRequired   = errors.New("the link requires sign-in")
	ErrFetchFailed      = errors.New("could not fetch the linked document")
)

// FetchedDocument holds the normalized bytes and filename downloaded from a
// public syllabus URL. HTML pages are converted to clean Markdown before
// returning so they flow directly into Extract.
type FetchedDocument struct {
	Data        []byte
	Filename    string
	ContentType string
	FinalURL    string
	WasHTML     bool
}

var (
	googleDocIDRE = regexp.MustCompile(`^[A-Za-z0-9_-]{10,128}$`)
	nonPublicIPs  = mustParsePrefixes(
		"0.0.0.0/8",
		"10.0.0.0/8",
		"100.64.0.0/10",
		"127.0.0.0/8",
		"169.254.0.0/16",
		"172.16.0.0/12",
		"192.0.0.0/24",
		"192.0.2.0/24",
		"192.168.0.0/16",
		"198.18.0.0/15",
		"198.51.100.0/24",
		"203.0.113.0/24",
		"224.0.0.0/4",
		"240.0.0.0/4",
		"::/128",
		"::1/128",
		"64:ff9b::/96",
		"100::/64",
		"2001:db8::/32",
		"fc00::/7",
		"fe80::/10",
		"ff00::/8",
	)
)

func mustParsePrefixes(cidrs ...string) []netip.Prefix {
	out := make([]netip.Prefix, 0, len(cidrs))
	for _, raw := range cidrs {
		out = append(out, netip.MustParsePrefix(raw))
	}
	return out
}

// NormalizeDocumentURL validates a learner-supplied document URL and rewrites
// common public share URLs (Google Docs, Google Drive and GitHub blob links)
// to direct download endpoints. Only HTTPS URLs without credentials are allowed.
func NormalizeDocumentURL(raw string) (*url.URL, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, fmt.Errorf("%w: enter a link", ErrInvalidURL)
	}
	if len(trimmed) > maxURLLength {
		return nil, fmt.Errorf("%w: the link is too long", ErrInvalidURL)
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return nil, fmt.Errorf("%w: enter a valid https:// link", ErrInvalidURL)
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return nil, fmt.Errorf("%w: only https:// links are supported", ErrInvalidURL)
	}
	if u.User != nil {
		return nil, fmt.Errorf("%w: links with embedded credentials are not allowed", ErrInvalidURL)
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if host == "" {
		return nil, fmt.Errorf("%w: missing host", ErrInvalidURL)
	}
	if isBlockedHostname(host) {
		return nil, fmt.Errorf("%w: private or local hosts are not allowed", ErrBlockedURL)
	}
	if port := u.Port(); port != "" && port != "443" && port != "8443" {
		return nil, fmt.Errorf("%w: only standard HTTPS ports are supported", ErrBlockedURL)
	}
	u.Scheme = "https"
	u.Fragment = ""

	return rewriteKnownShareURL(u), nil
}

func rewriteKnownShareURL(u *url.URL) *url.URL {
	host := strings.ToLower(u.Hostname())
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")

	// Google Docs: https://docs.google.com/document/d/<id>/edit -> export?format=docx
	if host == "docs.google.com" && len(parts) >= 3 && parts[0] == "document" && parts[1] == "d" && googleDocIDRE.MatchString(parts[2]) {
		if len(parts) < 4 || parts[3] != "export" {
			return &url.URL{
				Scheme:   "https",
				Host:     "docs.google.com",
				Path:     "/document/d/" + parts[2] + "/export",
				RawQuery: "format=docx",
			}
		}
	}

	// Google Drive: https://drive.google.com/file/d/<id>/view -> uc?export=download&id=<id>
	if host == "drive.google.com" && len(parts) >= 3 && parts[0] == "file" && parts[1] == "d" && googleDocIDRE.MatchString(parts[2]) {
		q := url.Values{}
		q.Set("export", "download")
		q.Set("id", parts[2])
		return &url.URL{
			Scheme:   "https",
			Host:     "drive.google.com",
			Path:     "/uc",
			RawQuery: q.Encode(),
		}
	}

	// GitHub blob: https://github.com/<owner>/<repo>/blob/<ref>/<path...> -> raw.githubusercontent.com
	if host == "github.com" && len(parts) >= 5 && parts[2] == "blob" && parts[0] != "" && parts[1] != "" && parts[3] != "" {
		rawPath := "/" + parts[0] + "/" + parts[1] + "/" + strings.Join(parts[3:], "/")
		return &url.URL{
			Scheme: "https",
			Host:   "raw.githubusercontent.com",
			Path:   rawPath,
		}
	}

	return u
}

func isBlockedHostname(host string) bool {
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") ||
		strings.HasSuffix(host, ".home.arpa") {
		return true
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		return !isPublicIP(ip)
	}
	return false
}

func isPublicIP(addr netip.Addr) bool {
	if !addr.IsValid() {
		return false
	}
	addr = addr.Unmap()
	if !addr.IsGlobalUnicast() || addr.IsPrivate() {
		return false
	}
	for _, prefix := range nonPublicIPs {
		if prefix.Contains(addr) {
			return false
		}
	}
	return true
}

func newSafeFetchClient(timeout time.Duration, maxRedirects int) *http.Client {
	dialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 15 * time.Second,
	}
	transport := &http.Transport{
		Proxy:                 nil,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, fmt.Errorf("%w: invalid target address", ErrBlockedURL)
			}
			if port != "443" && port != "8443" {
				return nil, fmt.Errorf("%w: blocked target port", ErrBlockedURL)
			}
			cleanHost := strings.ToLower(strings.TrimSuffix(host, "."))
			if isBlockedHostname(cleanHost) {
				return nil, fmt.Errorf("%w: private or local hosts are not allowed", ErrBlockedURL)
			}
			var ips []netip.Addr
			if ip, err := netip.ParseAddr(cleanHost); err == nil {
				ips = []netip.Addr{ip}
			} else {
				resolved, err := net.DefaultResolver.LookupNetIP(ctx, "ip", cleanHost)
				if err != nil || len(resolved) == 0 {
					return nil, fmt.Errorf("%w: could not resolve host", ErrFetchFailed)
				}
				ips = resolved
			}
			for _, ip := range ips {
				if !isPublicIP(ip) {
					return nil, fmt.Errorf("%w: private or internal addresses are not allowed", ErrBlockedURL)
				}
			}
			var lastErr error
			for _, ip := range ips {
				conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.Unmap().String(), port))
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			return nil, fmt.Errorf("%w: %v", ErrFetchFailed, lastErr)
		},
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return ErrTooManyRedirects
			}
			if !strings.EqualFold(req.URL.Scheme, "https") {
				return fmt.Errorf("%w: redirect left HTTPS", ErrBlockedURL)
			}
			if req.URL.User != nil {
				return fmt.Errorf("%w: redirect included credentials", ErrBlockedURL)
			}
			host := strings.ToLower(strings.TrimSuffix(req.URL.Hostname(), "."))
			if isBlockedHostname(host) {
				return fmt.Errorf("%w: redirect targeted a private host", ErrBlockedURL)
			}
			if port := req.URL.Port(); port != "" && port != "443" && port != "8443" {
				return fmt.Errorf("%w: redirect targeted a blocked port", ErrBlockedURL)
			}
			req.Header.Del("Authorization")
			req.Header.Del("Cookie")
			return nil
		},
	}
}

// FetchDocumentURL downloads a public syllabus or course document over HTTPS
// with SSRF protections, size limits and HTML-to-Markdown conversion for web
// syllabus pages.
func FetchDocumentURL(ctx context.Context, rawURL string, maxBytes int64) (*FetchedDocument, error) {
	u, err := NormalizeDocumentURL(rawURL)
	if err != nil {
		return nil, err
	}
	client := newSafeFetchClient(defaultFetchTimeout, defaultFetchMaxRedirects)
	return fetchDocumentWithClient(ctx, client, u, maxBytes)
}

func fetchDocumentWithClient(ctx context.Context, client *http.Client, target *url.URL, maxBytes int64) (*FetchedDocument, error) {
	if maxBytes <= 0 || maxBytes > MaxDocumentBytes {
		maxBytes = MaxDocumentBytes
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidURL, err)
	}
	req.Header.Set("User-Agent", fetchUserAgent)
	req.Header.Set("Accept", "application/pdf, application/vnd.openxmlformats-officedocument.wordprocessingml.document, text/markdown, text/plain, text/html;q=0.9, */*;q=0.5")

	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, ErrBlockedURL) || errors.Is(err, ErrTooManyRedirects) || errors.Is(err, ErrInvalidURL) {
			return nil, err
		}
		return nil, fmt.Errorf("%w: could not connect to the link", ErrFetchFailed)
	}
	defer resp.Body.Close()

	finalURL := resp.Request.URL
	if finalURL != nil && isSignInHost(finalURL.Hostname()) {
		return nil, ErrSignInRequired
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, ErrSignInRequired
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%w: the link returned HTTP %d", ErrFetchFailed, resp.StatusCode)
	}
	if resp.ContentLength > maxBytes {
		return nil, ErrDocumentTooLarge
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("%w: could not read the response body", ErrFetchFailed)
	}
	if int64(len(raw)) > maxBytes {
		return nil, ErrDocumentTooLarge
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("%w: the link returned an empty document", ErrFetchFailed)
	}

	ct := resp.Header.Get("Content-Type")
	mediaType, _, _ := mime.ParseMediaType(ct)
	mediaType = strings.ToLower(strings.TrimSpace(mediaType))

	if looksLikeHTML(mediaType, raw) {
		title, md := HTMLToMarkdown(raw)
		if isSignInHTML(finalURL, title, md) {
			return nil, ErrSignInRequired
		}
		if len(bytes.TrimSpace(md)) == 0 {
			return nil, fmt.Errorf("%w: the webpage had no readable syllabus text", ErrFetchFailed)
		}
		return &FetchedDocument{
			Data:        md,
			Filename:    deriveFetchedFilename(finalURL, resp.Header.Get("Content-Disposition"), title, "text/markdown", true),
			ContentType: "text/markdown",
			FinalURL:    urlString(finalURL, target),
			WasHTML:     true,
		}, nil
	}

	return &FetchedDocument{
		Data:        raw,
		Filename:    deriveFetchedFilename(finalURL, resp.Header.Get("Content-Disposition"), "", mediaType, false),
		ContentType: mediaType,
		FinalURL:    urlString(finalURL, target),
		WasHTML:     false,
	}, nil
}

func urlString(finalURL, fallback *url.URL) string {
	if finalURL != nil {
		return finalURL.String()
	}
	if fallback != nil {
		return fallback.String()
	}
	return ""
}

func isSignInHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	return h == "accounts.google.com" || h == "login.microsoftonline.com" || h == "login.live.com"
}

func isSignInHTML(finalURL *url.URL, title string, md []byte) bool {
	if finalURL != nil && isSignInHost(finalURL.Hostname()) {
		return true
	}
	lowerTitle := strings.ToLower(strings.TrimSpace(title))
	if strings.Contains(lowerTitle, "sign in") || strings.Contains(lowerTitle, "access denied") ||
		strings.Contains(lowerTitle, "request access") || strings.Contains(lowerTitle, "you need access") {
		if len(md) < 2500 {
			return true
		}
	}
	if finalURL != nil {
		h := strings.ToLower(finalURL.Hostname())
		if strings.HasSuffix(h, ".google.com") && len(md) < 1200 {
			lowerBody := strings.ToLower(string(md))
			if strings.Contains(lowerBody, "sign in") || strings.Contains(lowerBody, "request access") {
				return true
			}
		}
	}
	return false
}

func looksLikeHTML(mediaType string, data []byte) bool {
	// Never treat PDF or DOCX/ZIP signatures as HTML.
	if bytes.HasPrefix(data, []byte("%PDF-")) || bytes.HasPrefix(data, []byte("PK\x03\x04")) {
		return false
	}
	if mediaType == "text/html" || mediaType == "application/xhtml+xml" {
		return true
	}
	head := strings.ToLower(strings.TrimSpace(string(bytes.TrimPrefix(data[:minInt(len(data), 512)], []byte{0xEF, 0xBB, 0xBF}))))
	return strings.HasPrefix(head, "<!doctype html") ||
		strings.HasPrefix(head, "<html") ||
		strings.HasPrefix(head, "<head") ||
		strings.HasPrefix(head, "<body")
}

// HTMLToMarkdown extracts readable syllabus headings, lists, paragraphs and
// table rows from an HTML page while stripping navigation, scripts and styles.
func HTMLToMarkdown(raw []byte) (string, []byte) {
	root, err := html.Parse(bytes.NewReader(raw))
	if err != nil {
		return "", nil
	}
	title := extractHTMLTitle(root)
	contentRoot := findPrimaryHTMLRoot(root)

	var buf strings.Builder
	renderHTMLNode(&buf, contentRoot, 0)
	body := normalizeMarkdownWhitespace(buf.String())
	if title != "" && body != "" && !strings.HasPrefix(body, "# ") {
		lowerBody := strings.ToLower(body[:minInt(len(body), 200)])
		if !strings.Contains(lowerBody, strings.ToLower(title)) {
			body = "# " + title + "\n\n" + body
		}
	}
	return title, []byte(body)
}

func extractHTMLTitle(n *html.Node) string {
	var title string
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if title != "" {
			return
		}
		if node.Type == html.ElementNode && strings.EqualFold(node.Data, "title") {
			title = collapseInlineSpaces(collectNodeText(node))
			return
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return title
}

func findPrimaryHTMLRoot(root *html.Node) *html.Node {
	var mainNode, articleNode, bodyNode *html.Node
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.ElementNode {
			switch strings.ToLower(node.Data) {
			case "main":
				if mainNode == nil {
					mainNode = node
				}
			case "article":
				if articleNode == nil {
					articleNode = node
				}
			case "body":
				if bodyNode == nil {
					bodyNode = node
				}
			}
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(root)
	if mainNode != nil && len(collectVisibleText(mainNode)) >= 120 {
		return mainNode
	}
	if articleNode != nil && len(collectVisibleText(articleNode)) >= 120 {
		return articleNode
	}
	if bodyNode != nil {
		return bodyNode
	}
	return root
}

func shouldSkipHTMLTag(tag string) bool {
	switch tag {
	case "script", "style", "noscript", "template", "svg", "iframe", "nav", "footer", "aside", "form", "button", "select", "head":
		return true
	default:
		return false
	}
}

func collectNodeText(node *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
			b.WriteByte(' ')
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(node)
	return b.String()
}

func collectVisibleText(node *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && shouldSkipHTMLTag(strings.ToLower(n.Data)) {
			return
		}
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
			b.WriteByte(' ')
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(node)
	return collapseInlineSpaces(b.String())
}

func renderHTMLNode(buf *strings.Builder, node *html.Node, listDepth int) {
	if node == nil {
		return
	}
	if node.Type == html.TextNode {
		text := collapseInlineSpaces(node.Data)
		if text != "" {
			buf.WriteString(text)
			buf.WriteByte(' ')
		}
		return
	}
	if node.Type != html.ElementNode {
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			renderHTMLNode(buf, c, listDepth)
		}
		return
	}

	tag := strings.ToLower(node.Data)
	if shouldSkipHTMLTag(tag) {
		return
	}

	switch tag {
	case "h1", "h2", "h3", "h4", "h5", "h6":
		level := int(tag[1] - '0')
		text := collectVisibleText(node)
		if text != "" {
			buf.WriteString("\n\n")
			buf.WriteString(strings.Repeat("#", level))
			buf.WriteByte(' ')
			buf.WriteString(text)
			buf.WriteString("\n\n")
		}
		return
	case "br":
		buf.WriteByte('\n')
		return
	case "ul", "ol":
		buf.WriteByte('\n')
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			renderHTMLNode(buf, c, listDepth+1)
		}
		buf.WriteByte('\n')
		return
	case "li":
		indent := ""
		if listDepth > 1 {
			indent = strings.Repeat("  ", minInt(listDepth-1, 4))
		}
		// Render direct inline content and nested lists cleanly.
		var itemBuf strings.Builder
		var nested []*html.Node
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode {
				ct := strings.ToLower(c.Data)
				if ct == "ul" || ct == "ol" {
					nested = append(nested, c)
					continue
				}
			}
			renderHTMLNode(&itemBuf, c, listDepth)
		}
		line := collapseInlineSpaces(itemBuf.String())
		if line != "" {
			buf.WriteByte('\n')
			buf.WriteString(indent)
			buf.WriteString("- ")
			buf.WriteString(line)
		}
		for _, sub := range nested {
			renderHTMLNode(buf, sub, listDepth)
		}
		return
	case "tr":
		var cells []string
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			if c.Type == html.ElementNode {
				ct := strings.ToLower(c.Data)
				if ct == "td" || ct == "th" {
					cell := collectVisibleText(c)
					if cell != "" {
						cells = append(cells, cell)
					}
				}
			}
		}
		if len(cells) > 0 {
			buf.WriteByte('\n')
			buf.WriteString(strings.Join(cells, " | "))
			buf.WriteByte('\n')
		}
		return
	case "p", "div", "section", "article", "blockquote", "dt", "dd", "pre", "table":
		buf.WriteString("\n\n")
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			renderHTMLNode(buf, c, listDepth)
		}
		buf.WriteString("\n\n")
		return
	default:
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			renderHTMLNode(buf, c, listDepth)
		}
	}
}

func collapseInlineSpaces(s string) string {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return unicode.IsSpace(r)
	})
	return strings.Join(fields, " ")
}

func normalizeMarkdownWhitespace(s string) string {
	rawLines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	var out []string
	blankRun := 0
	for _, line := range rawLines {
		trimmed := strings.TrimRight(line, " \t")
		if strings.TrimSpace(trimmed) == "" {
			if len(out) == 0 || blankRun >= 1 {
				continue
			}
			blankRun++
			out = append(out, "")
			continue
		}
		blankRun = 0
		out = append(out, trimmed)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

func deriveFetchedFilename(finalURL *url.URL, contentDisposition, htmlTitle, mediaType string, wasHTML bool) string {
	if contentDisposition != "" {
		if _, params, err := mime.ParseMediaType(contentDisposition); err == nil {
			if name := sanitizeFilename(params["filename"]); name != "" {
				return ensureExtension(name, mediaType, wasHTML)
			}
		}
	}
	if wasHTML && htmlTitle != "" {
		if name := sanitizeFilename(htmlTitle); name != "" {
			return ensureExtension(name, "text/markdown", true)
		}
	}
	if finalURL != nil {
		base := path.Base(finalURL.Path)
		if unescaped, err := url.PathUnescape(base); err == nil {
			base = unescaped
		}
		if base != "" && base != "/" && base != "." && base != "export" && base != "uc" {
			if name := sanitizeFilename(base); name != "" {
				return ensureExtension(name, mediaType, wasHTML)
			}
		}
		if host := sanitizeFilename(finalURL.Hostname()); host != "" {
			return ensureExtension(host+"-syllabus", mediaType, wasHTML)
		}
	}
	return ensureExtension("course-syllabus", mediaType, wasHTML)
}

func sanitizeFilename(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range raw {
		switch {
		case r == '/' || r == '\\' || r == ':' || r == '*' || r == '?' || r == '"' || r == '<' || r == '>' || r == '|':
			b.WriteByte(' ')
		case unicode.IsControl(r):
			continue
		default:
			b.WriteRune(r)
		}
	}
	clean := collapseInlineSpaces(b.String())
	if len(clean) > 100 {
		clean = strings.TrimSpace(clean[:100])
	}
	return clean
}

func ensureExtension(name, mediaType string, wasHTML bool) string {
	lower := strings.ToLower(name)
	for _, ext := range []string{".pdf", ".docx", ".md", ".txt"} {
		if strings.HasSuffix(lower, ext) {
			return name
		}
	}
	switch {
	case wasHTML || mediaType == "text/markdown":
		return name + ".md"
	case mediaType == "application/pdf":
		return name + ".pdf"
	case mediaType == "application/vnd.openxmlformats-officedocument.wordprocessingml.document":
		return name + ".docx"
	case mediaType == "text/plain":
		return name + ".txt"
	default:
		return name
	}
}
