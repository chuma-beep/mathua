// Package blobs is the boundary between Mathua and the bytes of a learner's
// document. It exists so the bytes never live inside a database row and so one
// interface, not three code paths, carries the tenant rule.
//
// A key is a tenant, a state and an opaque id. The tenant is always the first
// path segment, so an adapter cannot serve one learner's object to another
// without the caller naming that learner's key. The state starts as quarantine
// and only becomes library after the extraction and malware checks that belong
// to the ingestion pipeline; a quarantined object is never listed as a library
// document.
package blobs

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
)

const (
	// StateQuarantine holds uploaded bytes that no learner surface may read as
	// a document yet. Extraction, type checks and any scanning happen here.
	StateQuarantine = "quarantine"
	// StateLibrary holds bytes that passed quarantine and may be served back
	// to their owner.
	StateLibrary = "library"

	// DefaultMaxSize is the largest single object this package accepts. A
	// course outline is far below it; the cap exists so a mistaken upload
	// cannot fill a disk or a bucket in one request.
	DefaultMaxSize = 64 << 20
)

var (
	// ErrNotFound means the tenant has no object under that key.
	ErrNotFound = errors.New("blobs: not found")
	// ErrInvalidKey means the key is not a tenant, a known state and a safe id.
	ErrInvalidKey = errors.New("blobs: invalid key")
	// ErrTooLarge means the reader produced more than the configured limit.
	ErrTooLarge = errors.New("blobs: object is too large")
)

// idPattern is deliberately narrow. A tenant id is a student id and an object
// id is server-generated, so neither needs a separator, a dot or a space. The
// narrowness is what makes a key safe as a path segment and as a cache key.
var idPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// Key names one object. It is built by the server, never parsed from a request
// body, and TenantID is the authenticated learner.
type Key struct {
	TenantID string
	State    string
	ID       string
}

// Validate reports whether the key can be stored. Adapters call it before any
// filesystem or HTTP work, so a bad key fails the same way everywhere.
func (k Key) Validate() error {
	if !idPattern.MatchString(k.TenantID) {
		return fmt.Errorf("%w: tenant id", ErrInvalidKey)
	}
	if k.State != StateQuarantine && k.State != StateLibrary {
		return fmt.Errorf("%w: state %q", ErrInvalidKey, k.State)
	}
	if !idPattern.MatchString(k.ID) {
		return fmt.Errorf("%w: object id", ErrInvalidKey)
	}
	return nil
}

// String is the adapter-independent form of a key: three path segments, tenant
// first. An adapter only ever sees this form after Validate.
func (k Key) String() string {
	return k.TenantID + "/" + k.State + "/" + k.ID
}

// Tenant reports whether the key belongs to a learner. It is the check a
// caller makes before it treats an object as that learner's document.
func (k Key) Tenant(id string) bool {
	return k.TenantID == id
}

// Info is what an adapter can report without reading the body. SHA256 is the
// hex digest of the stored bytes, so a caller can compare an extracted source
// hash with the bytes it actually read.
type Info struct {
	Key         Key
	Size        int64
	ContentType string
	SHA256      string
	ModifiedAt  time.Time
}

// Store is the persistence boundary. Every method takes the full key, which
// includes the tenant, so an implementation has no ambient "current learner".
type Store interface {
	Put(ctx context.Context, key Key, body io.Reader, contentType string) (Info, error)
	Open(ctx context.Context, key Key) (io.ReadCloser, Info, error)
	Stat(ctx context.Context, key Key) (Info, error)
	Delete(ctx context.Context, key Key) error
	// Move copies an object to a new key and deletes the source. It is how a
	// quarantined upload becomes a library document. A failed delete after a
	// successful copy returns an error and leaves both copies; the caller may
	// retry, and Put is idempotent per key.
	Move(ctx context.Context, from, to Key) error
}

// Limits are the size and type guards every adapter applies before it writes.
type Limits struct {
	MaxSize      int64
	ContentTypes []string
	Now          func() time.Time
}

// Guard validates a request and wraps the body so a write cannot exceed the
// limit. A read that hits the limit is reported as ErrTooLarge rather than
// being silently truncated.
type Guard struct {
	limits Limits
}

// NewGuard fills defaults for an empty Limits.
func NewGuard(limits Limits) Guard {
	if limits.MaxSize <= 0 {
		limits.MaxSize = DefaultMaxSize
	}
	if limits.Now == nil {
		limits.Now = time.Now
	}
	return Guard{limits: limits}
}

// MaxSize is the limit this guard enforces.
func (g Guard) MaxSize() int64 { return g.limits.MaxSize }

// Check rejects an empty or unlisted content type when a list is configured.
func (g Guard) Check(key Key, contentType string, size int64) error {
	if err := key.Validate(); err != nil {
		return err
	}
	if size < 0 || size > g.limits.MaxSize {
		return fmt.Errorf("%w: declared size %d", ErrTooLarge, size)
	}
	if len(g.limits.ContentTypes) == 0 {
		return nil
	}
	normalised := strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	if normalised == "" {
		return fmt.Errorf("%w: content type is required", ErrInvalidKey)
	}
	for _, allowed := range g.limits.ContentTypes {
		if normalised == strings.ToLower(allowed) {
			return nil
		}
	}
	return fmt.Errorf("%w: content type %q", ErrInvalidKey, normalised)
}

// Copy hashes and copies a body while enforcing the limit, so a caller can
// store bytes and learn their digest in one pass.
func (g Guard) Copy(dst io.Writer, src io.Reader) (int64, string, error) {
	hash := sha256.New()
	limited := &io.LimitedReader{R: src, N: g.limits.MaxSize + 1}
	written, err := io.Copy(io.MultiWriter(dst, hash), limited)
	if err != nil {
		return written, "", err
	}
	if written > g.limits.MaxSize {
		return written, "", fmt.Errorf("%w: limit %d bytes", ErrTooLarge, g.limits.MaxSize)
	}
	return written, hex.EncodeToString(hash.Sum(nil)), nil
}

// Now is the guard's clock, so tests can pin modification times.
func (g Guard) Now() time.Time { return g.limits.Now() }
