package source

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type fakeSourceReader struct {
	files     map[string]SourceSnapshot
	readCalls int
}

func (f *fakeSourceReader) Read(_ context.Context, projectID, relativePath string) (SourceSnapshot, error) {
	f.readCalls++
	key := projectID + ":" + relativePath
	snap, ok := f.files[key]
	if !ok {
		return SourceSnapshot{}, ErrInaccessible
	}
	return snap, nil
}

func TestRegisterAuthorizedSourceSuccess(t *testing.T) {
	ctx := context.Background()
	observedAt := time.Date(2026, 12, 13, 17, 0, 0, 0, time.UTC)
	reader := &fakeSourceReader{
		files: map[string]SourceSnapshot{
			"proj-a:docs/README.md": {
				Version:    "v1-sha256",
				ObservedAt: observedAt,
			},
		},
	}
	catalog := NewMemoryCatalog()
	svc := NewService(reader, catalog)

	got, err := svc.Register(ctx, "proj-a", "docs/README.md")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got.ProjectID != "proj-a" {
		t.Fatalf("expected ProjectID proj-a, got %q", got.ProjectID)
	}
	if got.ID == "" {
		t.Fatal("expected non-empty ID")
	}
	if got.RelativePath != "docs/README.md" {
		t.Fatalf("expected RelativePath docs/README.md, got %q", got.RelativePath)
	}
	if got.Version != "v1-sha256" {
		t.Fatalf("expected Version v1-sha256, got %q", got.Version)
	}
	if !got.ObservedAt.Equal(observedAt) {
		t.Fatalf("expected ObservedAt %v, got %v", observedAt, got.ObservedAt)
	}
	if !got.Authorized {
		t.Fatal("expected Authorized=true")
	}
}

func TestRegisterOutOfScopeReturnsTypedErrorAndDoesNotPersist(t *testing.T) {
	ctx := context.Background()
	reader := &fakeSourceReader{files: map[string]SourceSnapshot{}}
	catalog := NewMemoryCatalog()
	svc := NewService(reader, catalog)

	cases := []string{
		"../secrets.txt",
		"/etc/passwd",
		`..\private\key.pem`,
		"docs/../../outside.md",
	}

	for _, relPath := range cases {
		_, err := svc.Register(ctx, "proj-a", relPath)
		if !errors.Is(err, ErrOutOfScope) {
			t.Fatalf("path %q: expected ErrOutOfScope, got %v", relPath, err)
		}
		var srcErr *Error
		if !errors.As(err, &srcErr) || srcErr.Code != "out_of_scope" {
			t.Fatalf("path %q: expected *Error with code out_of_scope, got %v", relPath, err)
		}
	}

	list, err := svc.ListAuthorized(ctx, "proj-a")
	if err != nil {
		t.Fatalf("ListAuthorized failed: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("expected 0 persisted sources, got %d", len(list))
	}
}

func TestRegisterInaccessibleReturnsTypedErrorAndDoesNotPersist(t *testing.T) {
	ctx := context.Background()
	reader := &fakeSourceReader{files: map[string]SourceSnapshot{}}
	catalog := NewMemoryCatalog()
	svc := NewService(reader, catalog)

	_, err := svc.Register(ctx, "proj-a", "docs/missing.md")
	if !errors.Is(err, ErrInaccessible) {
		t.Fatalf("expected ErrInaccessible, got %v", err)
	}
	var srcErr *Error
	if !errors.As(err, &srcErr) || srcErr.Code != "inaccessible" {
		t.Fatalf("expected *Error with code inaccessible, got %v", err)
	}

	list, err := svc.ListAuthorized(ctx, "proj-a")
	if err != nil {
		t.Fatalf("ListAuthorized failed: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("expected 0 persisted sources, got %d", len(list))
	}
}

func TestListAuthorizedIsolatesProjectsAndFiltersUnauthorized(t *testing.T) {
	ctx := context.Background()
	observedAt := time.Date(2026, 12, 13, 17, 0, 0, 0, time.UTC)
	reader := &fakeSourceReader{
		files: map[string]SourceSnapshot{
			"proj-a:docs/a.md": {Version: "va", ObservedAt: observedAt},
			"proj-b:docs/b.md": {Version: "vb", ObservedAt: observedAt},
		},
	}
	catalog := NewMemoryCatalog()
	svc := NewService(reader, catalog)

	if _, err := svc.Register(ctx, "proj-a", "docs/a.md"); err != nil {
		t.Fatalf("register proj-a failed: %v", err)
	}
	if _, err := svc.Register(ctx, "proj-b", "docs/b.md"); err != nil {
		t.Fatalf("register proj-b failed: %v", err)
	}
	if err := catalog.Save(ctx, Source{
		ProjectID:    "proj-a",
		ID:           "unauth-1",
		RelativePath: "docs/unauth.md",
		Version:      "vu",
		ObservedAt:   observedAt,
		Authorized:   false,
	}); err != nil {
		t.Fatalf("save unauthorized failed: %v", err)
	}

	listA, err := svc.ListAuthorized(ctx, "proj-a")
	if err != nil {
		t.Fatalf("ListAuthorized proj-a failed: %v", err)
	}
	if len(listA) != 1 || listA[0].RelativePath != "docs/a.md" {
		t.Fatalf("expected only proj-a authorized source, got %+v", listA)
	}

	listB, err := svc.ListAuthorized(ctx, "proj-b")
	if err != nil {
		t.Fatalf("ListAuthorized proj-b failed: %v", err)
	}
	if len(listB) != 1 || listB[0].RelativePath != "docs/b.md" {
		t.Fatalf("expected only proj-b authorized source, got %+v", listB)
	}
}

func TestListAuthorizedDoesNotMutateOrRecalculateVersion(t *testing.T) {
	ctx := context.Background()
	observedAt := time.Date(2026, 12, 13, 17, 0, 0, 0, time.UTC)
	reader := &fakeSourceReader{
		files: map[string]SourceSnapshot{
			"proj-a:docs/a.md": {Version: "v1", ObservedAt: observedAt},
		},
	}
	catalog := NewMemoryCatalog()
	svc := NewService(reader, catalog)

	if _, err := svc.Register(ctx, "proj-a", "docs/a.md"); err != nil {
		t.Fatalf("register failed: %v", err)
	}
	callsAfterRegister := reader.readCalls

	// Mutate reader snapshot to prove ListAuthorized does not re-read or recalculate version.
	reader.files["proj-a:docs/a.md"] = SourceSnapshot{
		Version:    "v2-mutated",
		ObservedAt: observedAt.Add(time.Hour),
	}

	list, err := svc.ListAuthorized(ctx, "proj-a")
	if err != nil {
		t.Fatalf("ListAuthorized failed: %v", err)
	}
	if reader.readCalls != callsAfterRegister {
		t.Fatalf("expected no reader calls during ListAuthorized, got %d -> %d", callsAfterRegister, reader.readCalls)
	}
	if len(list) != 1 || list[0].Version != "v1" {
		t.Fatalf("expected stored version v1 unchanged, got %+v", list)
	}
}

func TestLocalSourceReaderBlocksSymlinkEscape(t *testing.T) {
	ctx := context.Background()
	outsideDir := t.TempDir()
	outsideFile := filepath.Join(outsideDir, "secret.txt")
	if err := os.WriteFile(outsideFile, []byte("top-secret"), 0o600); err != nil {
		t.Fatalf("write outside file: %v", err)
	}

	projectRoot := t.TempDir()
	inScopeFile := filepath.Join(projectRoot, "README.md")
	if err := os.WriteFile(inScopeFile, []byte("hello"), 0o600); err != nil {
		t.Fatalf("write in-scope file: %v", err)
	}

	escapeLink := filepath.Join(projectRoot, "escape.txt")
	if err := os.Symlink(outsideFile, escapeLink); err != nil {
		t.Skipf("symlink creation not permitted in this environment: %v", err)
	}

	reader := NewLocalSourceReader(map[string]string{
		"proj-a": projectRoot,
	})

	snap, err := reader.Read(ctx, "proj-a", "README.md")
	if err != nil {
		t.Fatalf("expected in-scope read to succeed, got %v", err)
	}
	if snap.Version == "" || snap.ObservedAt.IsZero() {
		t.Fatalf("expected non-empty Version and ObservedAt, got %+v", snap)
	}

	_, err = reader.Read(ctx, "proj-a", "escape.txt")
	if !errors.Is(err, ErrOutOfScope) {
		t.Fatalf("expected ErrOutOfScope for symlink escape, got %v", err)
	}

	_, err = reader.Read(ctx, "proj-a", "missing.txt")
	if !errors.Is(err, ErrInaccessible) {
		t.Fatalf("expected ErrInaccessible for missing file, got %v", err)
	}
}
