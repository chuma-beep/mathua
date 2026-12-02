package blobs

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// S3Config is one S3-compatible endpoint: AWS S3, MinIO, Cloudflare R2 or a
// provider with the same API. Credentials come from the environment or a
// secret manager and never from a request.
type S3Config struct {
	Endpoint  string
	Region    string
	Bucket    string
	AccessKey string
	SecretKey string
	// Prefix is an optional fixed path in front of every key. It lets one
	// bucket host more than one deployment without either seeing the other's
	// objects through a listing.
	Prefix     string
	PathStyle  bool
	HTTPClient *http.Client
	Now        func() time.Time
}

// S3Store speaks the S3 REST API with Signature Version 4. It buffers one
// object in memory because a signed PUT must state its length and digest up
// front; the size guard bounds that buffer.
type S3Store struct {
	cfg   S3Config
	guard Guard
}

// NewS3Store validates a configuration. A missing endpoint, bucket or
// credential is a configuration error, not a degraded mode.
func NewS3Store(cfg S3Config, limits Limits) (*S3Store, error) {
	endpoint := strings.TrimRight(strings.TrimSpace(cfg.Endpoint), "/")
	if endpoint == "" || strings.TrimSpace(cfg.Bucket) == "" {
		return nil, errors.New("blobs: S3 endpoint and bucket are required")
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, errors.New("blobs: S3 endpoint must be an http or https URL")
	}
	if strings.TrimSpace(cfg.Region) == "" || strings.TrimSpace(cfg.AccessKey) == "" || strings.TrimSpace(cfg.SecretKey) == "" {
		return nil, errors.New("blobs: S3 region, access key and secret key are required")
	}
	prefix := strings.Trim(strings.TrimSpace(cfg.Prefix), "/")
	if prefix != "" && !validPrefix(prefix) {
		return nil, errors.New("blobs: S3 prefix may contain letters, digits, dash, underscore and slash only")
	}
	cfg.Endpoint = endpoint
	cfg.Prefix = prefix
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 60 * time.Second}
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &S3Store{cfg: cfg, guard: NewGuard(limits)}, nil
}

// Put uploads one object. The body is read once, bounded by the guard, and its
// digest is both the signed payload hash and the returned SHA256.
func (s *S3Store) Put(ctx context.Context, key Key, body io.Reader, contentType string) (Info, error) {
	if err := s.guard.Check(key, contentType, 0); err != nil {
		return Info{}, err
	}
	if body == nil {
		return Info{}, fmt.Errorf("%w: body is required", ErrInvalidKey)
	}
	var buffer bytes.Buffer
	size, digest, err := s.guard.Copy(&buffer, body)
	if err != nil {
		return Info{}, err
	}
	if size == 0 {
		return Info{}, fmt.Errorf("%w: object is empty", ErrInvalidKey)
	}
	headers := map[string]string{
		"Content-Type":      strings.TrimSpace(contentType),
		"x-amz-meta-sha256": digest,
		"x-amz-meta-size":   strconv.FormatInt(size, 10),
	}
	res, err := s.do(ctx, http.MethodPut, key, buffer.Bytes(), headers)
	if err != nil {
		return Info{}, err
	}
	defer res.Body.Close()
	io.Copy(io.Discard, io.LimitReader(res.Body, 1<<16))
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusNoContent {
		return Info{}, fmt.Errorf("blobs: S3 put status %d", res.StatusCode)
	}
	return Info{
		Key:         key,
		Size:        size,
		ContentType: strings.TrimSpace(contentType),
		SHA256:      digest,
		ModifiedAt:  s.cfg.Now().UTC(),
	}, nil
}

// Open returns the object body. Content type and digest come from the stored
// metadata, so a caller can verify the bytes against the digest it expected.
func (s *S3Store) Open(ctx context.Context, key Key) (io.ReadCloser, Info, error) {
	info, err := s.Stat(ctx, key)
	if err != nil {
		return nil, Info{}, err
	}
	res, err := s.do(ctx, http.MethodGet, key, nil, nil)
	if err != nil {
		return nil, Info{}, err
	}
	if res.StatusCode == http.StatusNotFound {
		res.Body.Close()
		return nil, Info{}, ErrNotFound
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, Info{}, fmt.Errorf("blobs: S3 get status %d", res.StatusCode)
	}
	return res.Body, info, nil
}

// Stat is a HEAD request. A provider that omits the metadata still yields a
// usable size and content type.
func (s *S3Store) Stat(ctx context.Context, key Key) (Info, error) {
	res, err := s.do(ctx, http.MethodHead, key, nil, nil)
	if err != nil {
		return Info{}, err
	}
	defer res.Body.Close()
	io.Copy(io.Discard, io.LimitReader(res.Body, 1<<16))
	if res.StatusCode == http.StatusNotFound {
		return Info{}, ErrNotFound
	}
	if res.StatusCode != http.StatusOK {
		return Info{}, fmt.Errorf("blobs: S3 head status %d", res.StatusCode)
	}
	size, _ := strconv.ParseInt(res.Header.Get("Content-Length"), 10, 64)
	modified, err := http.ParseTime(res.Header.Get("Last-Modified"))
	if err != nil {
		modified = s.cfg.Now().UTC()
	}
	return Info{
		Key:         key,
		Size:        size,
		ContentType: res.Header.Get("Content-Type"),
		SHA256:      res.Header.Get("x-amz-meta-sha256"),
		ModifiedAt:  modified.UTC(),
	}, nil
}

// Delete removes the object. S3 answers 204 for a delete, including a delete
// of a key that does not exist, so the call is idempotent by protocol.
func (s *S3Store) Delete(ctx context.Context, key Key) error {
	res, err := s.do(ctx, http.MethodDelete, key, nil, nil)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	io.Copy(io.Discard, io.LimitReader(res.Body, 1<<16))
	if res.StatusCode != http.StatusNoContent && res.StatusCode != http.StatusOK && res.StatusCode != http.StatusNotFound {
		return fmt.Errorf("blobs: S3 delete status %d", res.StatusCode)
	}
	return nil
}

// Move copies server-side and then deletes the source. A copy is atomic on the
// provider and does not pull the bytes through this process. S3 sometimes
// reports a copy failure inside a 200 response, so the body is inspected.
func (s *S3Store) Move(ctx context.Context, from, to Key) error {
	if from.TenantID != to.TenantID {
		return fmt.Errorf("%w: move crosses tenants", ErrInvalidKey)
	}
	if err := from.Validate(); err != nil {
		return err
	}
	if err := to.Validate(); err != nil {
		return err
	}
	source := "/" + s.cfg.Bucket + "/" + s.objectKey(from)
	res, err := s.do(ctx, http.MethodPut, to, nil, map[string]string{
		"x-amz-copy-source": url.PathEscape(source),
	})
	if err != nil {
		return err
	}
	body, readErr := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	res.Body.Close()
	if readErr != nil {
		return fmt.Errorf("blobs: S3 copy read: %w", readErr)
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("blobs: S3 copy status %d", res.StatusCode)
	}
	if bytes.Contains(body, []byte("<Error>")) {
		return errors.New("blobs: S3 copy reported an error in its response")
	}
	return s.Delete(ctx, from)
}

func (s *S3Store) objectKey(key Key) string {
	if s.cfg.Prefix == "" {
		return key.String()
	}
	return s.cfg.Prefix + "/" + key.String()
}

// do signs and sends one request. The payload hash is always the real digest
// of the body, so a provider that checks it will reject a truncated upload.
func (s *S3Store) do(ctx context.Context, method string, key Key, body []byte, extra map[string]string) (*http.Response, error) {
	if err := key.Validate(); err != nil {
		return nil, err
	}
	endpoint, err := url.Parse(s.cfg.Endpoint)
	if err != nil {
		return nil, fmt.Errorf("blobs: S3 endpoint: %w", err)
	}
	objectPath := "/" + s.objectKey(key)
	host := endpoint.Host
	path := endpoint.Path + objectPath
	if !s.cfg.PathStyle {
		host = s.cfg.Bucket + "." + endpoint.Host
		path = endpoint.Path + objectPath
	} else {
		path = endpoint.Path + "/" + s.cfg.Bucket + objectPath
	}
	target := &url.URL{Scheme: endpoint.Scheme, Host: host, Path: path}

	payloadHash := hex.EncodeToString(sha256Sum(body))
	now := s.cfg.Now().UTC()
	amzDate := now.Format("20060102T150405Z")
	dateStamp := now.Format("20060102")

	headers := map[string]string{
		"host":                 host,
		"x-amz-content-sha256": payloadHash,
		"x-amz-date":           amzDate,
	}
	for name, value := range extra {
		headers[strings.ToLower(name)] = value
	}

	names := make([]string, 0, len(headers))
	for name := range headers {
		names = append(names, name)
	}
	sort.Strings(names)
	var canonicalHeaders strings.Builder
	for _, name := range names {
		canonicalHeaders.WriteString(name)
		canonicalHeaders.WriteString(":")
		canonicalHeaders.WriteString(strings.TrimSpace(headers[name]))
		canonicalHeaders.WriteString("\n")
	}
	signedHeaders := strings.Join(names, ";")
	canonicalRequest := strings.Join([]string{
		method,
		escapePath(path),
		"",
		canonicalHeaders.String(),
		signedHeaders,
		payloadHash,
	}, "\n")
	scope := dateStamp + "/" + s.cfg.Region + "/s3/aws4_request"
	stringToSign := strings.Join([]string{
		"AWS4-HMAC-SHA256",
		amzDate,
		scope,
		hex.EncodeToString(sha256Sum([]byte(canonicalRequest))),
	}, "\n")
	signature := hex.EncodeToString(hmacSHA256(s.signingKey(dateStamp), []byte(stringToSign)))

	req, err := http.NewRequestWithContext(ctx, method, target.String(), bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("blobs: S3 request: %w", err)
	}
	if len(body) > 0 || method == http.MethodPut {
		req.ContentLength = int64(len(body))
	}
	req.Header.Set("x-amz-content-sha256", payloadHash)
	req.Header.Set("x-amz-date", amzDate)
	for name, value := range extra {
		req.Header.Set(name, value)
	}
	req.Header.Set("Authorization", fmt.Sprintf(
		"AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		s.cfg.AccessKey, scope, signedHeaders, signature))
	res, err := s.cfg.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("blobs: S3 request failed: %w", err)
	}
	return res, nil
}

func (s *S3Store) signingKey(dateStamp string) []byte {
	key := hmacSHA256([]byte("AWS4"+s.cfg.SecretKey), []byte(dateStamp))
	key = hmacSHA256(key, []byte(s.cfg.Region))
	key = hmacSHA256(key, []byte("s3"))
	return hmacSHA256(key, []byte("aws4_request"))
}

func hmacSHA256(key, data []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(data)
	return mac.Sum(nil)
}

func sha256Sum(b []byte) []byte {
	sum := sha256.Sum256(b)
	return sum[:]
}

// escapePath percent-encodes every path segment with the AWS unreserved set.
// A slash stays a separator; everything else outside A-Za-z0-9-._~ is escaped.
func escapePath(path string) string {
	segments := strings.Split(path, "/")
	for i, segment := range segments {
		segments[i] = escapeSegment(segment)
	}
	return strings.Join(segments, "/")
}

func escapeSegment(segment string) string {
	var out strings.Builder
	for _, b := range []byte(segment) {
		switch {
		case b >= 'A' && b <= 'Z', b >= 'a' && b <= 'z', b >= '0' && b <= '9',
			b == '-', b == '_', b == '.', b == '~':
			out.WriteByte(b)
		default:
			fmt.Fprintf(&out, "%%%02X", b)
		}
	}
	return out.String()
}

func validPrefix(prefix string) bool {
	if prefix == "" || strings.HasPrefix(prefix, "/") || strings.HasSuffix(prefix, "/") || strings.Contains(prefix, "//") {
		return false
	}
	for _, part := range strings.Split(prefix, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
		for _, r := range part {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.') {
				return false
			}
		}
	}
	return true
}
