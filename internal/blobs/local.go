package blobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// LocalStore keeps objects in a directory tree on one host. It is the
// development adapter and a valid single-host production adapter when the root
// is a mounted volume. The layout is <root>/<tenant>/<state>/<id>, created with
// 0700 directories and 0600 files, and every key is validated before it becomes
// a path.
type LocalStore struct {
	root  string
	guard Guard
}

// NewLocalStore prepares a root directory. It refuses a symlinked root and a
// group or world writable root, because either would let another local account
// replace a learner's bytes.
func NewLocalStore(root string, limits Limits) (*LocalStore, error) {
	root = filepath.Clean(strings.TrimSpace(root))
	if root == "" || root == "." || root == string(filepath.Separator) {
		return nil, errors.New("blobs: local root must be a named directory")
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, fmt.Errorf("blobs: create local root: %w", err)
	}
	info, err := os.Lstat(root)
	if err != nil {
		return nil, fmt.Errorf("blobs: inspect local root: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return nil, errors.New("blobs: local root must be a real directory")
	}
	if info.Mode().Perm()&0o022 != 0 {
		return nil, errors.New("blobs: local root must not be group or world writable")
	}
	return &LocalStore{root: root, guard: NewGuard(limits)}, nil
}

// Put writes one object atomically: the bytes go to a temporary file in the
// destination directory and are renamed into place, so a reader never sees a
// partial upload.
func (s *LocalStore) Put(ctx context.Context, key Key, body io.Reader, contentType string) (Info, error) {
	if err := s.guard.Check(key, contentType, 0); err != nil {
		return Info{}, err
	}
	if body == nil {
		return Info{}, fmt.Errorf("%w: body is required", ErrInvalidKey)
	}
	dir, err := s.keyDir(key)
	if err != nil {
		return Info{}, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return Info{}, fmt.Errorf("blobs: create key directory: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".upload-*")
	if err != nil {
		return Info{}, fmt.Errorf("blobs: create temporary object: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() {
		tmp.Close()
		os.Remove(tmpName)
	}
	if err := tmp.Chmod(0o600); err != nil {
		cleanup()
		return Info{}, fmt.Errorf("blobs: chmod temporary object: %w", err)
	}
	written, digest, err := s.guard.Copy(tmp, body)
	if err != nil {
		cleanup()
		return Info{}, err
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return Info{}, fmt.Errorf("blobs: sync object: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return Info{}, fmt.Errorf("blobs: close object: %w", err)
	}
	if ctx.Err() != nil {
		os.Remove(tmpName)
		return Info{}, ctx.Err()
	}
	if err := os.Rename(tmpName, s.objectPath(key)); err != nil {
		os.Remove(tmpName)
		return Info{}, fmt.Errorf("blobs: publish object: %w", err)
	}
	info := Info{
		Key:         key,
		Size:        written,
		ContentType: strings.TrimSpace(contentType),
		SHA256:      digest,
		ModifiedAt:  s.guard.Now().UTC(),
	}
	if err := s.writeMeta(key, info); err != nil {
		return Info{}, err
	}
	return info, nil
}

// Open returns the bytes and their metadata. A key that names another tenant's
// object is simply not found, because the path is built from the key itself.
func (s *LocalStore) Open(ctx context.Context, key Key) (io.ReadCloser, Info, error) {
	info, err := s.Stat(ctx, key)
	if err != nil {
		return nil, Info{}, err
	}
	path := s.objectPath(key)
	if resolved, err := filepath.EvalSymlinks(path); err == nil && !within(s.root, resolved) {
		return nil, Info{}, ErrNotFound
	}
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, Info{}, ErrNotFound
		}
		return nil, Info{}, fmt.Errorf("blobs: open object: %w", err)
	}
	return file, info, nil
}

// Stat reads the sidecar metadata. A missing object is ErrNotFound; missing
// metadata for a present object is repaired from the file itself rather than
// failing, because the bytes are what the learner needs.
func (s *LocalStore) Stat(ctx context.Context, key Key) (Info, error) {
	if err := key.Validate(); err != nil {
		return Info{}, err
	}
	path := s.objectPath(key)
	fileInfo, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Info{}, ErrNotFound
		}
		return Info{}, fmt.Errorf("blobs: stat object: %w", err)
	}
	if !fileInfo.Mode().IsRegular() {
		return Info{}, ErrNotFound
	}
	info, err := s.readMeta(key)
	if err != nil {
		contentType := http.DetectContentType(nil)
		return Info{
			Key:         key,
			Size:        fileInfo.Size(),
			ContentType: contentType,
			ModifiedAt:  fileInfo.ModTime().UTC(),
		}, nil
	}
	return info, nil
}

// Delete removes the object and its metadata. Deleting an absent object is not
// an error, so a retried disconnect or cleanup is idempotent.
func (s *LocalStore) Delete(ctx context.Context, key Key) error {
	if err := key.Validate(); err != nil {
		return err
	}
	if err := os.Remove(s.objectPath(key)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("blobs: delete object: %w", err)
	}
	if err := os.Remove(s.metaPath(key)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("blobs: delete metadata: %w", err)
	}
	return nil
}

// Move copies then deletes. The copy goes through the same guarded write, so a
// move cannot smuggle in bytes that Put would have rejected.
func (s *LocalStore) Move(ctx context.Context, from, to Key) error {
	if from.TenantID != to.TenantID {
		return fmt.Errorf("%w: move crosses tenants", ErrInvalidKey)
	}
	if err := from.Validate(); err != nil {
		return err
	}
	if err := to.Validate(); err != nil {
		return err
	}
	reader, info, err := s.Open(ctx, from)
	if err != nil {
		return err
	}
	defer reader.Close()
	if _, err := s.Put(ctx, to, reader, info.ContentType); err != nil {
		return err
	}
	return s.Delete(ctx, from)
}

func (s *LocalStore) objectPath(key Key) string {
	return filepath.Join(s.root, key.TenantID, key.State, key.ID)
}

func (s *LocalStore) metaPath(key Key) string {
	return filepath.Join(s.root, key.TenantID, key.State, key.ID+".meta")
}

func (s *LocalStore) keyDir(key Key) (string, error) {
	if err := key.Validate(); err != nil {
		return "", err
	}
	return filepath.Join(s.root, key.TenantID, key.State), nil
}

func (s *LocalStore) writeMeta(key Key, info Info) error {
	encoded, err := json.Marshal(info)
	if err != nil {
		return fmt.Errorf("blobs: encode metadata: %w", err)
	}
	dir, err := s.keyDir(key)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".meta-*")
	if err != nil {
		return fmt.Errorf("blobs: create metadata: %w", err)
	}
	name := tmp.Name()
	if _, err := tmp.Write(encoded); err != nil {
		tmp.Close()
		os.Remove(name)
		return fmt.Errorf("blobs: write metadata: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return fmt.Errorf("blobs: close metadata: %w", err)
	}
	if err := os.Rename(name, s.metaPath(key)); err != nil {
		os.Remove(name)
		return fmt.Errorf("blobs: publish metadata: %w", err)
	}
	return nil
}

func (s *LocalStore) readMeta(key Key) (Info, error) {
	raw, err := os.ReadFile(s.metaPath(key))
	if err != nil {
		return Info{}, err
	}
	var info Info
	if err := json.Unmarshal(raw, &info); err != nil {
		return Info{}, fmt.Errorf("blobs: decode metadata: %w", err)
	}
	info.Key = key
	if info.ModifiedAt.IsZero() {
		info.ModifiedAt = time.Now().UTC()
	}
	return info, nil
}

func within(root, path string) bool {
	root = filepath.Clean(root)
	path = filepath.Clean(path)
	if path == root {
		return true
	}
	return strings.HasPrefix(path, root+string(filepath.Separator))
}

func isSizeError(err error) bool {
	return errors.Is(err, ErrTooLarge)
}
