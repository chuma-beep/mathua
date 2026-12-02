package credentials

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
)

// FileKeyring loads AES-256 keys from a directory of versioned files. It is a
// file-backed secret manager for a single host: mount the directory from the
// platform's secret manager or KMS export, keep it outside the database and
// outside the web root, and give it mode 0700 with key files mode 0600.
//
// It is deliberately not a KMS client. A deployment that can call a KMS should
// implement KeyProvider with that client and keep the same versioned contract.
// The vault's envelope format does not depend on where the data key came from.
type FileKeyring struct {
	keys    map[int][]byte
	current int
}

var keyFileName = regexp.MustCompile(`^v([1-9][0-9]{0,8})\.key$`)

// NewFileKeyring reads every v<version>.key file in dir and makes current the
// active version. Old versions stay loaded so existing records still open.
func NewFileKeyring(dir string, current int) (*FileKeyring, error) {
	if current < 1 {
		return nil, fmt.Errorf("%w: current version must be positive", ErrKey)
	}
	dir = filepath.Clean(dir)
	if dir == "." || dir == "" {
		return nil, fmt.Errorf("%w: key directory is required", ErrKey)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, fmt.Errorf("%w: read key directory: %v", ErrKey, err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return nil, fmt.Errorf("%w: key directory must be a real directory", ErrKey)
	}
	if info.Mode().Perm()&0o022 != 0 {
		return nil, fmt.Errorf("%w: key directory must not be group or world writable", ErrKey)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("%w: list key directory: %v", ErrKey, err)
	}
	keys := make(map[int][]byte)
	for _, entry := range entries {
		match := keyFileName.FindStringSubmatch(entry.Name())
		if match == nil {
			continue
		}
		version, err := strconv.Atoi(match[1])
		if err != nil {
			continue
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("%w: key file %s must not be a symlink", ErrKey, entry.Name())
		}
		fileInfo, err := entry.Info()
		if err != nil {
			return nil, fmt.Errorf("%w: stat key file %s: %v", ErrKey, entry.Name(), err)
		}
		if !fileInfo.Mode().IsRegular() {
			return nil, fmt.Errorf("%w: key file %s must be a regular file", ErrKey, entry.Name())
		}
		if fileInfo.Mode().Perm()&0o077 != 0 {
			return nil, fmt.Errorf("%w: key file %s must not be readable by group or others", ErrKey, entry.Name())
		}
		key, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("%w: read key file %s: %v", ErrKey, entry.Name(), err)
		}
		if len(key) != 32 {
			return nil, fmt.Errorf("%w: key file %s must hold exactly 32 bytes", ErrKey, entry.Name())
		}
		keys[version] = append([]byte(nil), key...)
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("%w: no v<version>.key file in %s", ErrKey, dir)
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

// Current returns the active key version.
func (f *FileKeyring) Current(context.Context) (int, error) {
	return f.current, nil
}

// Key returns a copy of the key for version. The caller cannot mutate the
// keyring's retained key by changing the returned slice.
func (f *FileKeyring) Key(_ context.Context, version int) ([]byte, error) {
	key, ok := f.keys[version]
	if !ok {
		return nil, fmt.Errorf("%w: version %d is not loaded", ErrKey, version)
	}
	return append([]byte(nil), key...), nil
}
