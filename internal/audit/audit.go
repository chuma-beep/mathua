// Package audit records security-relevant actions without recording content.
// An event names who acted, what they tried to do and whether it succeeded. It
// must never contain a token, an OAuth code, a state value or a document body.
package audit

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Event is one append-only audit record. TargetID is an opaque identifier,
// never an email address, a filename or a token.
type Event struct {
	ID         string
	StudentID  string
	Action     string
	TargetType string
	TargetID   string
	Outcome    string
	Metadata   map[string]string
	CreatedAt  time.Time
}

// Store is the append-only persistence boundary. It deliberately has no
// update or delete method: an audit trail that can be edited is not a trail.
type Store interface {
	Append(ctx context.Context, event Event) error
	List(ctx context.Context, studentID string, limit int) ([]Event, error)
}

// Recorder validates and timestamps events before they reach the store.
type Recorder struct {
	store Store
	now   func() time.Time
	newID func() (string, error)
}

// NewRecorder requires a store. The random source is crypto/rand.
func NewRecorder(store Store) (*Recorder, error) {
	if store == nil {
		return nil, errors.New("audit: nil store")
	}
	return &Recorder{store: store, now: time.Now, newID: randomID}, nil
}

const (
	maxActionLen = 80
	maxTargetLen = 160
	maxMetaKeys  = 8
	maxMetaKey   = 64
	maxMetaValue = 256
)

// Record validates and appends one event. A rejected event is not stored.
// Callers should log a record failure but must not fail the learner action that
// produced it: an audit outage must not make a disconnect impossible.
func (r *Recorder) Record(ctx context.Context, event Event) error {
	if strings.TrimSpace(event.StudentID) == "" {
		return errors.New("audit: student is required")
	}
	event.Action = strings.TrimSpace(event.Action)
	if event.Action == "" || len(event.Action) > maxActionLen {
		return errors.New("audit: invalid action")
	}
	event.TargetType = strings.TrimSpace(event.TargetType)
	event.TargetID = strings.TrimSpace(event.TargetID)
	if len(event.TargetType) > maxTargetLen || len(event.TargetID) > maxTargetLen {
		return errors.New("audit: target is too long")
	}
	event.Outcome = strings.TrimSpace(event.Outcome)
	if event.Outcome != "ok" && event.Outcome != "failed" && event.Outcome != "denied" {
		return errors.New("audit: invalid outcome")
	}
	metadata, err := sanitiseMetadata(event.Metadata)
	if err != nil {
		return err
	}
	event.Metadata = metadata
	event.CreatedAt = r.now().UTC()
	id, err := r.newID()
	if err != nil || id == "" {
		return errors.New("audit: could not generate event id")
	}
	event.ID = id
	if err := r.store.Append(ctx, event); err != nil {
		return fmt.Errorf("audit: append: %w", err)
	}
	return nil
}

// List returns one learner's recent events. The limit is clamped so an API
// caller cannot ask for the whole table.
func (r *Recorder) List(ctx context.Context, studentID string, limit int) ([]Event, error) {
	if strings.TrimSpace(studentID) == "" {
		return nil, errors.New("audit: student is required")
	}
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	return r.store.List(ctx, studentID, limit)
}

var sensitiveMetadata = []string{"token", "secret", "password", "code", "state", "authorization", "cookie"}

func sanitiseMetadata(in map[string]string) (map[string]string, error) {
	if len(in) == 0 {
		return map[string]string{}, nil
	}
	if len(in) > maxMetaKeys {
		return nil, errors.New("audit: too many metadata keys")
	}
	out := make(map[string]string, len(in))
	for key, value := range in {
		key = strings.TrimSpace(key)
		if key == "" || len(key) > maxMetaKey {
			return nil, errors.New("audit: invalid metadata key")
		}
		lower := strings.ToLower(key)
		for _, forbidden := range sensitiveMetadata {
			if strings.Contains(lower, forbidden) {
				return nil, fmt.Errorf("audit: metadata key %q is sensitive", key)
			}
		}
		if len(value) > maxMetaValue {
			return nil, fmt.Errorf("audit: metadata value %q is too long", key)
		}
		if strings.ContainsAny(value, "\r\n\x00") {
			return nil, fmt.Errorf("audit: metadata value %q contains a control character", key)
		}
		out[key] = value
	}
	return out, nil
}

func randomID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}
