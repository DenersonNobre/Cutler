package source

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path"
	"strings"
	"time"
)

// Error represents a typed domain error for source registration and lookup.
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

var (
	// ErrOutOfScope indicates a source path outside the permitted project scope.
	ErrOutOfScope = &Error{
		Code:    "out_of_scope",
		Message: "source path is outside the permitted project scope",
	}

	// ErrInaccessible indicates a source that cannot be read or does not exist.
	ErrInaccessible = &Error{
		Code:    "inaccessible",
		Message: "source is inaccessible",
	}
)

// Source represents an authorized or tracked knowledge source for a project.
type Source struct {
	ProjectID    string
	ID           string
	RelativePath string
	Version      string
	ObservedAt   time.Time
	Authorized   bool
}

// SourceSnapshot holds the observed version and timestamp of a source.
type SourceSnapshot struct {
	Version    string
	ObservedAt time.Time
}

// SourceReader reads source metadata without mutating catalog state.
type SourceReader interface {
	Read(ctx context.Context, projectID, relativePath string) (SourceSnapshot, error)
}

// SourceCatalog persists and queries project sources.
type SourceCatalog interface {
	Save(ctx context.Context, src Source) error
	ListAuthorized(ctx context.Context, projectID string) ([]Source, error)
}

// Service coordinates source validation, reading, and catalog persistence.
type Service struct {
	reader  SourceReader
	catalog SourceCatalog
}

// NewService creates a new source Service.
func NewService(reader SourceReader, catalog SourceCatalog) *Service {
	return &Service{
		reader:  reader,
		catalog: catalog,
	}
}

// Register validates scope, reads source metadata, and persists it as authorized.
func (s *Service) Register(ctx context.Context, projectID, relativePath string) (Source, error) {
	normalized, ok := normalizeRelativePath(relativePath)
	if !ok {
		return Source{}, ErrOutOfScope
	}

	snap, err := s.reader.Read(ctx, projectID, normalized)
	if err != nil {
		return Source{}, err
	}

	src := Source{
		ProjectID:    projectID,
		ID:           buildSourceID(projectID, normalized),
		RelativePath: normalized,
		Version:      snap.Version,
		ObservedAt:   snap.ObservedAt,
		Authorized:   true,
	}

	if err := s.catalog.Save(ctx, src); err != nil {
		return Source{}, err
	}
	return src, nil
}

// ListAuthorized returns all authorized sources for the given project without mutating state.
func (s *Service) ListAuthorized(ctx context.Context, projectID string) ([]Source, error) {
	return s.catalog.ListAuthorized(ctx, projectID)
}

func normalizeRelativePath(raw string) (string, bool) {
	if raw == "" {
		return "", false
	}
	slashed := strings.ReplaceAll(raw, `\`, "/")
	if strings.HasPrefix(slashed, "/") {
		return "", false
	}
	cleaned := path.Clean(slashed)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", false
	}
	return cleaned, true
}

func buildSourceID(projectID, relativePath string) string {
	sum := sha256.Sum256([]byte(projectID + ":" + relativePath))
	return hex.EncodeToString(sum[:8])
}
