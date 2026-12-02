// Package credentials stores OAuth tokens behind an envelope-encryption
// boundary. The store only ever receives ciphertext. Plaintext exists inside
// Seal and Open, and nowhere else.
//
// The design is deliberately small. A production key provider wraps a KMS or
// secret manager; this package never reads key material from the database, the
// environment or the caller's request. The key version is stored beside the
// ciphertext so an old record can still be opened after a rotation, and a
// record is always bound to its learner, provider and external account through
// the additional authenticated data.
package credentials

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

var (
	// ErrNotFound is returned when the learner has no stored credential for
	// that provider and external account.
	ErrNotFound = errors.New("credentials: not found")
	// ErrIsolation is returned when a store hands back a record that is not
	// bound to the learner, provider or account that was asked for. It is a
	// security failure, not a missing row.
	ErrIsolation = errors.New("credentials: record does not belong to this binding")
	// ErrMalformed is returned when a sealed record cannot be a valid
	// envelope: missing version, nonce or ciphertext.
	ErrMalformed = errors.New("credentials: malformed sealed record")
	// ErrKey is returned when a key is missing or is not 32 bytes.
	ErrKey = errors.New("credentials: invalid encryption key")
)

// KeyProvider returns the current key version and the key for a version. A
// production implementation wraps a KMS or secret manager. It must not persist
// key material in the application database.
type KeyProvider interface {
	Current(ctx context.Context) (int, error)
	Key(ctx context.Context, version int) ([]byte, error)
}

// StaticKeyring is for tests and local development. It keeps keys in memory and
// supports rotation by adding a version and moving Current. It is never a
// production key store.
type StaticKeyring struct {
	mu      sync.RWMutex
	current int
	keys    map[int][]byte
}

// NewStaticKeyring validates and copies a key set. Every key must be exactly 32
// bytes, which is AES-256.
func NewStaticKeyring(current int, keys map[int][]byte) (*StaticKeyring, error) {
	if current <= 0 {
		return nil, fmt.Errorf("%w: current version must be positive", ErrKey)
	}
	copied := make(map[int][]byte, len(keys))
	for version, key := range keys {
		if version <= 0 {
			return nil, fmt.Errorf("%w: version must be positive", ErrKey)
		}
		if len(key) != 32 {
			return nil, fmt.Errorf("%w: version %d is %d bytes", ErrKey, version, len(key))
		}
		copied[version] = append([]byte(nil), key...)
	}
	if _, ok := copied[current]; !ok {
		return nil, fmt.Errorf("%w: current version %d has no key", ErrKey, current)
	}
	return &StaticKeyring{current: current, keys: copied}, nil
}

// Current implements KeyProvider.
func (k *StaticKeyring) Current(context.Context) (int, error) {
	k.mu.RLock()
	defer k.mu.RUnlock()
	return k.current, nil
}

// Key implements KeyProvider.
func (k *StaticKeyring) Key(_ context.Context, version int) ([]byte, error) {
	k.mu.RLock()
	defer k.mu.RUnlock()
	key, ok := k.keys[version]
	if !ok {
		return nil, fmt.Errorf("%w: version %d", ErrKey, version)
	}
	return append([]byte(nil), key...), nil
}

// SetCurrent rotates the key used for new records. Existing records keep their
// version and remain readable while their key is still retained.
func (k *StaticKeyring) SetCurrent(version int) error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if _, ok := k.keys[version]; !ok {
		return fmt.Errorf("%w: version %d", ErrKey, version)
	}
	k.current = version
	return nil
}

// Binding is the tenant and provider identity a record is tied to. It becomes
// additional authenticated data, so moving a ciphertext to another learner,
// provider or account makes Open fail rather than returning the wrong token.
type Binding struct {
	StudentID         string
	Provider          string
	ExternalAccountID string
}

func (b Binding) aad() []byte {
	// Length-prefix every field. A simple separator would let ("ab", "c")
	// collide with ("a", "bc"), and the binding is the isolation boundary.
	parts := []string{b.StudentID, b.Provider, b.ExternalAccountID}
	out := make([]byte, 0, 64)
	for _, part := range parts {
		out = append(out, []byte(fmt.Sprintf("%d:", len(part)))...)
		out = append(out, part...)
	}
	return out
}

// Sealed is the only form of a token that may be persisted, logged or sent to
// an adapter. Nonce and Ciphertext are copied on the way in and out.
type Sealed struct {
	Version    int
	Nonce      []byte
	Ciphertext []byte
}

// Tokens is the plaintext pair. It must never be stored, logged or returned to
// the browser.
type Tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token,omitempty"`
}

// Envelope seals and opens token pairs with AES-256-GCM.
type Envelope struct {
	keys KeyProvider
	rand func([]byte) (int, error)
}

// NewEnvelope requires a key provider. The random source is crypto/rand.
func NewEnvelope(keys KeyProvider) (*Envelope, error) {
	if keys == nil {
		return nil, fmt.Errorf("%w: nil key provider", ErrKey)
	}
	return &Envelope{keys: keys, rand: rand.Read}, nil
}

// Seal encrypts tokens for one binding. The returned record contains no
// plaintext. Every call uses a fresh nonce, including a re-seal of the same
// token during rotation.
func (e *Envelope) Seal(ctx context.Context, binding Binding, tokens Tokens) (Sealed, error) {
	if binding.StudentID == "" || binding.Provider == "" {
		return Sealed{}, fmt.Errorf("%w: binding is incomplete", ErrMalformed)
	}
	if tokens.AccessToken == "" {
		return Sealed{}, fmt.Errorf("%w: access token is empty", ErrMalformed)
	}
	plaintext, err := json.Marshal(tokens)
	if err != nil {
		return Sealed{}, fmt.Errorf("credentials: encode tokens: %w", err)
	}
	version, err := e.keys.Current(ctx)
	if err != nil {
		return Sealed{}, fmt.Errorf("credentials: current key version: %w", err)
	}
	key, err := e.keys.Key(ctx, version)
	if err != nil {
		return Sealed{}, err
	}
	aead, err := newGCM(key)
	if err != nil {
		return Sealed{}, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := e.rand(nonce); err != nil {
		return Sealed{}, fmt.Errorf("credentials: nonce: %w", err)
	}
	ciphertext := aead.Seal(nil, nonce, plaintext, binding.aad())
	return Sealed{
		Version:    version,
		Nonce:      append([]byte(nil), nonce...),
		Ciphertext: append([]byte(nil), ciphertext...),
	}, nil
}

// Open decrypts a sealed record for the same binding. A wrong binding returns
// ErrIsolation without exposing the underlying authentication failure.
func (e *Envelope) Open(ctx context.Context, binding Binding, sealed Sealed) (Tokens, error) {
	if sealed.Version <= 0 || len(sealed.Nonce) == 0 || len(sealed.Ciphertext) == 0 {
		return Tokens{}, ErrMalformed
	}
	key, err := e.keys.Key(ctx, sealed.Version)
	if err != nil {
		return Tokens{}, err
	}
	aead, err := newGCM(key)
	if err != nil {
		return Tokens{}, err
	}
	if len(sealed.Nonce) != aead.NonceSize() {
		return Tokens{}, ErrMalformed
	}
	plaintext, err := aead.Open(nil, sealed.Nonce, sealed.Ciphertext, binding.aad())
	if err != nil {
		return Tokens{}, ErrIsolation
	}
	var tokens Tokens
	if err := json.Unmarshal(plaintext, &tokens); err != nil {
		return Tokens{}, fmt.Errorf("%w: token payload", ErrMalformed)
	}
	if tokens.AccessToken == "" {
		return Tokens{}, fmt.Errorf("%w: token payload", ErrMalformed)
	}
	return tokens, nil
}

func newGCM(key []byte) (cipher.AEAD, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("%w: %d bytes", ErrKey, len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("credentials: cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("credentials: gcm: %w", err)
	}
	return aead, nil
}

// Record is the at-rest shape. It contains no plaintext fields. Scopes and
// expiry are not secrets and are stored beside the envelope so the caller can
// decide whether a refresh is due without decrypting.
type Record struct {
	ID                string
	StudentID         string
	Provider          string
	ExternalAccountID string
	Sealed            Sealed
	Scopes            []string
	ExpiresAt         time.Time
	UpdatedAt         time.Time
}

// Store is the persistence boundary. Implementations must key rows by learner
// and binding and must not add plaintext columns. Vault re-checks the binding
// after Get, so a confused store cannot cross tenants.
type Store interface {
	Put(ctx context.Context, record Record) error
	Get(ctx context.Context, studentID, provider, externalAccountID string) (*Record, error)
	List(ctx context.Context, studentID string) ([]*Record, error)
	Delete(ctx context.Context, studentID, provider, externalAccountID string) error
}

// Connection is the non-secret metadata the settings surface may show. It
// deliberately has no access token, refresh token or sealed envelope.
type Connection struct {
	Provider          string
	ExternalAccountID string
	Scopes            []string
	ExpiresAt         time.Time
	UpdatedAt         time.Time
}

// Vault binds the envelope to one store and one binding per operation.
type Vault struct {
	envelope *Envelope
	store    Store
	now      func() time.Time
}

// NewVault requires both boundaries. A nil store is a programming error, not a
// degraded mode.
func NewVault(keys KeyProvider, store Store) (*Vault, error) {
	if store == nil {
		return nil, errors.New("credentials: nil store")
	}
	envelope, err := NewEnvelope(keys)
	if err != nil {
		return nil, err
	}
	return &Vault{envelope: envelope, store: store, now: time.Now}, nil
}

// Put seals and stores tokens. The caller supplies the learner from the
// authenticated request, never from a request body.
func (v *Vault) Put(ctx context.Context, binding Binding, tokens Tokens, scopes []string, expiresAt time.Time) error {
	if binding.ExternalAccountID == "" {
		return fmt.Errorf("%w: external account is empty", ErrMalformed)
	}
	sealed, err := v.envelope.Seal(ctx, binding, tokens)
	if err != nil {
		return err
	}
	id := newID()
	if id == "" {
		return errors.New("credentials: could not generate record id")
	}
	record := Record{
		ID:                id,
		StudentID:         binding.StudentID,
		Provider:          binding.Provider,
		ExternalAccountID: binding.ExternalAccountID,
		Sealed:            sealed,
		Scopes:            append([]string(nil), scopes...),
		ExpiresAt:         expiresAt,
		UpdatedAt:         v.now().UTC(),
	}
	if err := v.store.Put(ctx, record); err != nil {
		return fmt.Errorf("credentials: store: %w", err)
	}
	return nil
}

// Get reads and decrypts one binding. A record whose owner fields do not match
// the requested binding is rejected even if the store returned it.
func (v *Vault) Get(ctx context.Context, binding Binding) (Tokens, Record, error) {
	record, err := v.store.Get(ctx, binding.StudentID, binding.Provider, binding.ExternalAccountID)
	if err != nil {
		return Tokens{}, Record{}, err
	}
	if record == nil {
		return Tokens{}, Record{}, ErrNotFound
	}
	if record.StudentID != binding.StudentID || record.Provider != binding.Provider || record.ExternalAccountID != binding.ExternalAccountID {
		return Tokens{}, Record{}, ErrIsolation
	}
	tokens, err := v.envelope.Open(ctx, binding, record.Sealed)
	if err != nil {
		return Tokens{}, Record{}, err
	}
	return tokens, *record, nil
}

// Rotate re-encrypts one record under the current key version. It keeps the
// scopes and expiry, and is safe to retry: a second call sees the new version.
func (v *Vault) Rotate(ctx context.Context, binding Binding) error {
	tokens, record, err := v.Get(ctx, binding)
	if err != nil {
		return err
	}
	current, err := v.envelope.keys.Current(ctx)
	if err != nil {
		return err
	}
	if record.Sealed.Version == current {
		return nil
	}
	sealed, err := v.envelope.Seal(ctx, binding, tokens)
	if err != nil {
		return err
	}
	record.Sealed = sealed
	record.UpdatedAt = v.now().UTC()
	if err := v.store.Put(ctx, record); err != nil {
		return fmt.Errorf("credentials: rotate: %w", err)
	}
	return nil
}

// List returns connection metadata for one learner. It never decrypts a
// token and never returns a sealed envelope. A store that returns another
// learner's row is treated as an isolation failure.
func (v *Vault) List(ctx context.Context, studentID string) ([]Connection, error) {
	if studentID == "" {
		return nil, fmt.Errorf("%w: student is empty", ErrMalformed)
	}
	records, err := v.store.List(ctx, studentID)
	if err != nil {
		return nil, err
	}
	out := make([]Connection, 0, len(records))
	for _, record := range records {
		if record == nil {
			continue
		}
		if record.StudentID != studentID {
			return nil, ErrIsolation
		}
		out = append(out, Connection{
			Provider:          record.Provider,
			ExternalAccountID: record.ExternalAccountID,
			Scopes:            append([]string(nil), record.Scopes...),
			ExpiresAt:         record.ExpiresAt,
			UpdatedAt:         record.UpdatedAt,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Provider != out[j].Provider {
			return out[i].Provider < out[j].Provider
		}
		return out[i].ExternalAccountID < out[j].ExternalAccountID
	})
	return out, nil
}

// Delete removes the stored credential for one binding.
func (v *Vault) Delete(ctx context.Context, binding Binding) error {
	if err := v.store.Delete(ctx, binding.StudentID, binding.Provider, binding.ExternalAccountID); err != nil {
		return fmt.Errorf("credentials: delete: %w", err)
	}
	return nil
}

func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// A credential id is not worth silently reusing. The caller will see a
		// failed Put rather than a collision.
		return ""
	}
	return hex.EncodeToString(b[:])
}

// MemoryStore is a test double. It stores only Record values, so a test can
// inspect the exact bytes that would reach a database and prove they contain no
// plaintext.
type MemoryStore struct {
	mu      sync.RWMutex
	records map[string]Record
}

// NewMemoryStore returns an empty in-memory store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{records: make(map[string]Record)}
}

func memoryKey(studentID, provider, externalAccountID string) string {
	return studentID + "\x00" + provider + "\x00" + externalAccountID
}

// Put implements Store.
func (m *MemoryStore) Put(_ context.Context, record Record) error {
	if record.StudentID == "" || record.Provider == "" || record.ExternalAccountID == "" {
		return fmt.Errorf("%w: record binding is incomplete", ErrMalformed)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.records[memoryKey(record.StudentID, record.Provider, record.ExternalAccountID)] = cloneRecord(record)
	return nil
}

// Get implements Store.
func (m *MemoryStore) Get(_ context.Context, studentID, provider, externalAccountID string) (*Record, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	record, ok := m.records[memoryKey(studentID, provider, externalAccountID)]
	if !ok {
		return nil, ErrNotFound
	}
	copied := cloneRecord(record)
	return &copied, nil
}

// List implements Store.
func (m *MemoryStore) List(_ context.Context, studentID string) ([]*Record, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*Record, 0)
	for _, record := range m.records {
		if record.StudentID != studentID {
			continue
		}
		copied := cloneRecord(record)
		out = append(out, &copied)
	}
	return out, nil
}

// Delete implements Store.
func (m *MemoryStore) Delete(_ context.Context, studentID, provider, externalAccountID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.records, memoryKey(studentID, provider, externalAccountID))
	return nil
}

func cloneRecord(record Record) Record {
	record.Sealed.Nonce = append([]byte(nil), record.Sealed.Nonce...)
	record.Sealed.Ciphertext = append([]byte(nil), record.Sealed.Ciphertext...)
	record.Scopes = append([]string(nil), record.Scopes...)
	return record
}
