package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestBuildReleasePackageContainsOnlyApprovedPathsAndIsDeterministic(t *testing.T) {
	repo := t.TempDir()
	manifestPath, commit := writePackageFixture(t, repo, approvedEntriesForTest())
	output := t.TempDir()

	first, err := buildReleasePackage(repo, manifestPath, output, approvedVersion, commit)
	if err != nil {
		t.Fatalf("first build: %v", err)
	}

	archiveEntries := readArchiveNames(t, first.archivePath)
	wantEntries := destinationPaths(approvedEntriesForTest())
	if !reflect.DeepEqual(archiveEntries, wantEntries) {
		t.Fatalf("archive entries = %v; want %v", archiveEntries, wantEntries)
	}

	second, err := buildReleasePackage(repo, manifestPath, output, approvedVersion, commit)
	if err != nil {
		t.Fatalf("second build: %v", err)
	}
	if first.archiveSHA256 != second.archiveSHA256 {
		t.Fatalf("archive hashes differ: %s != %s", first.archiveSHA256, second.archiveSHA256)
	}

	provenanceBytes, err := os.ReadFile(first.provenancePath)
	if err != nil {
		t.Fatalf("read provenance: %v", err)
	}
	var provenance releaseProvenance
	if err := json.Unmarshal(provenanceBytes, &provenance); err != nil {
		t.Fatalf("parse provenance: %v", err)
	}
	if provenance.SourceCommit != commit || provenance.Version != approvedVersion {
		t.Fatalf("provenance identity = %q/%q", provenance.SourceCommit, provenance.Version)
	}
	if provenance.ArchiveSHA256 != first.archiveSHA256 || len(provenance.Files) != len(wantEntries) {
		t.Fatalf("provenance is incomplete: %+v", provenance)
	}
}

func TestBuildReleasePackageAcceptsManifestRelativeToAbsoluteRepositoryRoot(t *testing.T) {
	repo := t.TempDir()
	_, commit := writePackageFixture(t, repo, approvedEntriesForTest())
	artifact, err := buildReleasePackage(repo, manifestRelativePath, t.TempDir(), approvedVersion, commit)
	if err != nil {
		t.Fatalf("build package with workflow-style paths: %v", err)
	}
	if _, err := os.Stat(artifact.archivePath); err != nil {
		t.Fatalf("archive missing: %v", err)
	}
}

func TestBuildReleasePackageRejectsPathTraversalAndLeavesNoArchive(t *testing.T) {
	repo := t.TempDir()
	entries := approvedEntriesForTest()
	entries[0].Destination = "../outside.txt"
	manifestPath, commit := writePackageFixture(t, repo, entries)
	output := filepath.Join(t.TempDir(), "out")

	if _, err := buildReleasePackage(repo, manifestPath, output, approvedVersion, commit); err == nil {
		t.Fatal("expected traversal path to be rejected")
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("output directory exists after rejected manifest: %v", err)
	}
}

func TestBuildReleasePackageRejectsSourceHashMismatch(t *testing.T) {
	repo := t.TempDir()
	entries := approvedEntriesForTest()
	manifestPath, _ := writePackageFixture(t, repo, entries)

	var manifest publicationManifest
	manifestBytes, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		t.Fatal(err)
	}
	manifest.Files[0].SHA256 = strings.Repeat("0", 64)
	updated, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, updated, 0o600); err != nil {
		t.Fatal(err)
	}
	runGit(t, repo, "add", "--", manifestRelativePath)
	runGit(t, repo, "commit", "-q", "-m", "invalid file hash")
	commit := gitOutput(t, repo, "rev-parse", "HEAD")

	if _, err := buildReleasePackage(repo, manifestPath, t.TempDir(), approvedVersion, commit); err == nil {
		t.Fatal("expected source hash mismatch to be rejected")
	}
}

func TestBuildReleasePackageRejectsSymlinkSource(t *testing.T) {
	repo := t.TempDir()
	entries := approvedEntriesForTest()
	manifestPath, commit := writePackageFixture(t, repo, entries)
	linkSource := filepath.Join(repo, filepath.FromSlash(entries[0].Source))
	if err := os.Remove(linkSource); err != nil {
		t.Fatal(err)
	}
	external := filepath.Join(t.TempDir(), "external.txt")
	if err := os.WriteFile(external, []byte("external"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(external, linkSource); err != nil {
		t.Skipf("symlink creation is unavailable: %v", err)
	}

	if _, err := buildReleasePackage(repo, manifestPath, t.TempDir(), approvedVersion, commit); err == nil {
		t.Fatal("expected symlink source to be rejected")
	}
}

func TestBuildReleasePackageRejectsDirtyWorkingTree(t *testing.T) {
	repo := t.TempDir()
	manifestPath, commit := writePackageFixture(t, repo, approvedEntriesForTest())
	untracked := filepath.Join(repo, "untracked.txt")
	if err := os.WriteFile(untracked, []byte("untracked"), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := buildReleasePackage(repo, manifestPath, t.TempDir(), approvedVersion, commit); err == nil || !strings.Contains(err.Error(), "source Git tree must be clean") {
		t.Fatalf("dirty tree error = %v; want clean-tree rejection", err)
	}
}

func TestBuildReleasePackageRejectsCommitDifferentFromHead(t *testing.T) {
	repo := t.TempDir()
	manifestPath, _ := writePackageFixture(t, repo, approvedEntriesForTest())
	differentCommit := strings.Repeat("f", 40)

	if _, err := buildReleasePackage(repo, manifestPath, t.TempDir(), approvedVersion, differentCommit); err == nil || !strings.Contains(err.Error(), "does not match the checked-out repository HEAD") {
		t.Fatalf("commit mismatch error = %v; want HEAD mismatch rejection", err)
	}
}

func TestReadGitBlobUsesCommittedBytesAfterWorkingTreeSymlinkSwap(t *testing.T) {
	repo := t.TempDir()
	source := "content.txt"
	committed := []byte("committed bytes")
	if err := os.WriteFile(filepath.Join(repo, source), committed, 0o600); err != nil {
		t.Fatal(err)
	}
	initializeGitRepository(t, repo)
	commit := gitOutput(t, repo, "rev-parse", "HEAD")
	if err := os.Remove(filepath.Join(repo, source)); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(t.TempDir(), "external.txt"), filepath.Join(repo, source)); err != nil {
		t.Skipf("symlink creation is unavailable: %v", err)
	}
	actual, err := readGitBlob(repo, commit, source)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(actual, committed) {
		t.Fatalf("blob = %q; want committed bytes %q", actual, committed)
	}
}

func TestReadGitBlobRejectsGitSymlinkMode(t *testing.T) {
	repo := t.TempDir()
	runGit(t, repo, "init", "-q")
	runGit(t, repo, "config", "user.name", "Cutler package test")
	runGit(t, repo, "config", "user.email", "cutler-package-test@example.invalid")
	command := exec.Command("git", "-C", repo, "hash-object", "-w", "--stdin")
	command.Stdin = strings.NewReader("target.txt")
	blob, err := command.Output()
	if err != nil {
		t.Fatalf("write symlink blob: %v", err)
	}
	runGit(t, repo, "update-index", "--add", "--cacheinfo", "120000,"+strings.TrimSpace(string(blob))+",link.txt")
	runGit(t, repo, "commit", "-q", "-m", "symlink")
	commit := gitOutput(t, repo, "rev-parse", "HEAD")
	if _, err := readGitBlob(repo, commit, "link.txt"); err == nil || !strings.Contains(err.Error(), "regular blob") {
		t.Fatalf("symlink mode error = %v; want regular blob rejection", err)
	}
}

func initializeGitRepository(t *testing.T, repo string) {
	t.Helper()
	runGit(t, repo, "init", "-q")
	runGit(t, repo, "config", "user.name", "Cutler package test")
	runGit(t, repo, "config", "user.email", "cutler-package-test@example.invalid")
	runGit(t, repo, "add", "--", ".")
	runGit(t, repo, "commit", "-q", "-m", "fixture")
}

func gitOutput(t *testing.T, repo string, args ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", repo}, args...)...)
	output, err := command.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return strings.TrimSpace(string(output))
}

func runGit(t *testing.T, repo string, args ...string) {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", repo}, args...)...)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, output)
	}
}

func writePackageFixture(t *testing.T, repo string, entries []manifestFile) (string, string) {
	t.Helper()
	files := make([]manifestFile, 0, len(entries))
	for _, entry := range entries {
		path := filepath.Join(repo, filepath.FromSlash(entry.Source))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		content := []byte("fixture:" + entry.Source)
		if err := os.WriteFile(path, content, 0o600); err != nil {
			t.Fatal(err)
		}
		entry.SHA256 = sha256Hex(content)
		files = append(files, entry)
	}
	manifest := publicationManifest{
		SchemaVersion: 1,
		Status:        "approved",
		Version:       approvedVersion,
		Release:       "private-github-release",
		Audience:      "current-repository-collaborators",
		Rights:        "all-rights-reserved",
		ApprovedBy:    "PO",
		ApprovedOn:    "2026-12-13",
		Files:         files,
	}
	data, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(repo, filepath.FromSlash(manifestRelativePath))
	if err := os.MkdirAll(filepath.Dir(manifestPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	initializeGitRepository(t, repo)
	return manifestPath, gitOutput(t, repo, "rev-parse", "HEAD")
}

func readArchiveNames(t *testing.T, archivePath string) []string {
	t.Helper()
	archive, err := zip.OpenReader(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	names := make([]string, 0, len(archive.File))
	for _, file := range archive.File {
		names = append(names, file.Name)
		reader, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.Copy(io.Discard, reader); err != nil {
			t.Fatal(err)
		}
		if err := reader.Close(); err != nil {
			t.Fatal(err)
		}
	}
	sort.Strings(names)
	return names
}

func destinationPaths(entries []manifestFile) []string {
	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		paths = append(paths, entry.Destination)
	}
	sort.Strings(paths)
	return paths
}

func approvedEntriesForTest() []manifestFile {
	entries := make([]manifestFile, 0, len(approvedBundlePaths))
	for _, path := range approvedBundlePaths {
		entries = append(entries, manifestFile{Source: path.Source, Destination: path.Destination})
	}
	return entries
}
