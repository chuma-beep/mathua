package credentials

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// NewEnvKeyring parses versioned AES-256 keys from an environment secret for
// stateless deployments (such as Fly.io without a mounted disk volume).
//
// Format: comma-separated "<version>:<encoded-key>" entries (e.g.
// "1:<base64-32-bytes>,2:<base64-32-bytes>"), or a single bare encoded key
// which is bound to the current version. Keys may be 32-byte standard/URL/raw
// base64 or 64-character hex.
func NewEnvKeyring(raw string, current int) (*FileKeyring, error) {
	if current < 1 {
		return nil, fmt.Errorf("%w: current version must be positive", ErrKey)
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("%w: MATHUA_CREDENTIAL_KEYS is empty", ErrKey)
	}

	keys := make(map[int][]byte)
	parts := strings.Split(raw, ",")
	for _, part := range parts {
		entry := strings.TrimSpace(part)
		if entry == "" {
			continue
		}
		var (
			version int
			encoded string
			err     error
		)
		if idx := strings.IndexByte(entry, ':'); idx >= 0 {
			verStr := strings.TrimSpace(entry[:idx])
			verStr = strings.TrimPrefix(strings.ToLower(verStr), "v")
			version, err = strconv.Atoi(verStr)
			if err != nil || version < 1 {
				return nil, fmt.Errorf("%w: invalid key version %q", ErrKey, entry[:idx])
			}
			encoded = strings.TrimSpace(entry[idx+1:])
		} else {
			if len(parts) > 1 {
				return nil, fmt.Errorf("%w: multi-key entries must use <version>:<key> syntax", ErrKey)
			}
			version = current
			encoded = entry
		}
		if _, dup := keys[version]; dup {
			return nil, fmt.Errorf("%w: duplicate key version %d", ErrKey, version)
		}
		key, err := decodeAES256Key(encoded)
		if err != nil {
			return nil, fmt.Errorf("%w: version %d: %w", ErrKey, version, err)
		}
		keys[version] = key
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("%w: no keys found in MATHUA_CREDENTIAL_KEYS", ErrKey)
	}
	if _, ok := keys[current]; !ok {
		versions := make([]int, 0, len(keys))
		for v := range keys {
			versions = append(versions, v)
		}
		sort.Ints(versions)
		return nil, fmt.Errorf("%w: current version %d is not loaded (have %v)", ErrKey, current, versions)
	}
	return &FileKeyring{keys: keys, current: current}, nil
}

func decodeAES256Key(encoded string) ([]byte, error) {
	if encoded == "" {
		return nil, fmt.Errorf("empty key value")
	}
	if len(encoded) == 64 {
		if b, err := hex.DecodeString(encoded); err == nil && len(b) == 32 {
			return b, nil
		}
	}
	for _, enc := range []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	} {
		if b, err := enc.DecodeString(encoded); err == nil && len(b) == 32 {
			return b, nil
		}
	}
	return nil, fmt.Errorf("key must decode to exactly 32 bytes (base64 or 64-char hex)")
}
