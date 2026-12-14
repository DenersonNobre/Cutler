package source

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"time"
)

// LocalSourceReader reads project files from local roots while blocking symlink escapes.
type LocalSourceReader struct {
	roots map[string]string
	now   func() time.Time
}

// NewLocalSourceReader creates a LocalSourceReader mapping projectID to its root directory.
func NewLocalSourceReader(roots map[string]string) *LocalSourceReader {
	copied := make(map[string]string, len(roots))
	for k, v := range roots {
		copied[k] = v
	}
	return &LocalSourceReader{
		roots: copied,
		now:   func() time.Time { return time.Now().UTC() },
	}
}

// Read validates scope (including symlinks) and returns the SHA-256 version and observation time.
func (r *LocalSourceReader) Read(_ context.Context, projectID, relativePath string) (SourceSnapshot, error) {
	rootDir, ok := r.roots[projectID]
	if !ok || rootDir == "" {
		return SourceSnapshot{}, ErrInaccessible
	}

	normalized, valid := normalizeRelativePath(relativePath)
	if !valid {
		return SourceSnapshot{}, ErrOutOfScope
	}

	root, err := os.OpenRoot(rootDir)
	if err != nil {
		return SourceSnapshot{}, ErrInaccessible
	}
	defer root.Close()

	f, err := root.Open(filepath.FromSlash(normalized))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return SourceSnapshot{}, ErrInaccessible
		}
		return SourceSnapshot{}, ErrOutOfScope
	}
	defer f.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, f); err != nil {
		return SourceSnapshot{}, ErrInaccessible
	}

	return SourceSnapshot{
		Version:    hex.EncodeToString(hasher.Sum(nil)),
		ObservedAt: r.now(),
	}, nil
}
