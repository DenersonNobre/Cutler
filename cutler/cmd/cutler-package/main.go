package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	approvedVersion       = "v0.1.0-rc.1"
	manifestRelativePath  = "cutler/docs/distribution/publication-manifest-v1.json"
	archiveNamePrefix     = "cutler-preview-"
	manifestAssetFilename = "publication-manifest-v1.json"
)

var (
	semverPattern = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`)
	commitPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)
	shaPattern    = regexp.MustCompile(`^[0-9a-f]{64}$`)

	approvedBundlePaths = []manifestFile{
		{Source: "cutler/go.mod", Destination: "cutler/go.mod"},
		{Source: "cutler/cmd/cutler-search/main.go", Destination: "cutler/cmd/cutler-search/main.go"},
		{Source: "cutler/cmd/cutler-search/main_test.go", Destination: "cutler/cmd/cutler-search/main_test.go"},
		{Source: "cutler/internal/search/search.go", Destination: "cutler/internal/search/search.go"},
		{Source: "cutler/internal/search/search_test.go", Destination: "cutler/internal/search/search_test.go"},
		{Source: "cutler/docs/architecture/DESIGN.md", Destination: "cutler/docs/architecture/DESIGN.md"},
		{Source: "cutler/docs/architecture/SPEC.md", Destination: "cutler/docs/architecture/SPEC.md"},
		{Source: "cutler/docs/distribution/README-preview.md", Destination: "cutler/README.md"},
		{Source: "cutler/docs/distribution/fixtures/product-intelligence-v1.json", Destination: "cutler/docs/plan/fixtures/cutler-project-intelligence-v1.json"},
	}
)

type manifestFile struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
	SHA256      string `json:"sha256"`
}

type publicationManifest struct {
	SchemaVersion int            `json:"schema_version"`
	Status        string         `json:"status"`
	Version       string         `json:"version"`
	Release       string         `json:"release"`
	Audience      string         `json:"audience"`
	Rights        string         `json:"rights"`
	ApprovedBy    string         `json:"approved_by"`
	ApprovedOn    string         `json:"approved_on"`
	Files         []manifestFile `json:"files"`
}

type releaseArtifact struct {
	archivePath    string
	provenancePath string
	manifestPath   string
	checksumPath   string
	archiveSHA256  string
}

type provenanceFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type releaseProvenance struct {
	SchemaVersion  int              `json:"schema_version"`
	Version        string           `json:"version"`
	SourceCommit   string           `json:"source_commit"`
	ManifestSHA256 string           `json:"manifest_sha256"`
	Archive        string           `json:"archive"`
	ArchiveSHA256  string           `json:"archive_sha256"`
	Files          []provenanceFile `json:"files"`
}

func main() {
	repo := flag.String("repo", ".", "repository root")
	manifest := flag.String("manifest", manifestRelativePath, "approved publication manifest")
	output := flag.String("output-dir", "", "directory for release assets")
	version := flag.String("version", "", "approved release version")
	commit := flag.String("commit", "", "source commit SHA")
	flag.Parse()

	if *output == "" || *version == "" || *commit == "" || flag.NArg() != 0 {
		fail("-output-dir, -version, and -commit are required")
	}
	if err := validateGitSource(*repo, *commit); err != nil {
		fail(err.Error())
	}

	artifact, err := buildReleasePackage(*repo, *manifest, *output, *version, *commit)
	if err != nil {
		fail(err.Error())
	}

	fmt.Printf("archive=%s\nsha256=%s\nmanifest=%s\nprovenance=%s\nchecksum=%s\n",
		artifact.archivePath,
		artifact.archiveSHA256,
		artifact.manifestPath,
		artifact.provenancePath,
		artifact.checksumPath,
	)
}

func validateGitSource(repoRoot, sourceCommit string) error {
	command := exec.Command("git", "-C", repoRoot, "rev-parse", "HEAD")
	command.Env = append(os.Environ(), "GIT_NO_REPLACE_OBJECTS=1")
	output, err := command.Output()
	if err != nil {
		return fmt.Errorf("read source Git commit: %w", err)
	}
	if strings.TrimSpace(string(output)) != sourceCommit {
		return errors.New("source commit does not match the checked-out repository HEAD")
	}

	command = exec.Command("git", "-C", repoRoot, "status", "--porcelain=v1", "--untracked-files=all")
	command.Env = append(os.Environ(), "GIT_NO_REPLACE_OBJECTS=1")
	output, err = command.Output()
	if err != nil {
		return fmt.Errorf("check source Git tree: %w", err)
	}
	if len(output) != 0 {
		return errors.New("source Git tree must be clean before packaging")
	}
	return nil
}

func buildReleasePackage(repoRoot, manifestPath, outputDir, version, sourceCommit string) (releaseArtifact, error) {
	if err := validateGitSource(repoRoot, sourceCommit); err != nil {
		return releaseArtifact{}, err
	}
	manifestAbsolute := manifestPath
	if !filepath.IsAbs(manifestAbsolute) {
		manifestAbsolute = filepath.Join(repoRoot, filepath.FromSlash(manifestAbsolute))
	}
	manifestRelative, err := filepath.Rel(repoRoot, manifestAbsolute)
	if err != nil {
		return releaseArtifact{}, errors.New("manifest path escapes repository root")
	}
	manifestRelative = filepath.ToSlash(manifestRelative)
	if manifestRelative != manifestRelativePath {
		return releaseArtifact{}, errors.New("manifest path differs from the approved repository path")
	}
	manifestBytes, err := readGitBlob(repoRoot, sourceCommit, manifestRelative)
	if err != nil {
		return releaseArtifact{}, fmt.Errorf("read publication manifest: %w", err)
	}
	manifest, err := decodeManifest(manifestBytes)
	if err != nil {
		return releaseArtifact{}, err
	}
	if err := validateManifest(manifest, version, sourceCommit); err != nil {
		return releaseArtifact{}, err
	}
	manifestDigest := sha256Hex(manifestBytes)

	files, err := readApprovedFiles(repoRoot, sourceCommit, manifest.Files)
	if err != nil {
		return releaseArtifact{}, err
	}

	archivePath := filepath.Join(outputDir, archiveNamePrefix+version+".zip")
	archiveDigest, err := writeArchive(archivePath, files)
	if err != nil {
		return releaseArtifact{}, err
	}

	manifestAssetPath := filepath.Join(outputDir, manifestAssetFilename)
	if err := writeFileAtomic(manifestAssetPath, manifestBytes, 0o644); err != nil {
		return releaseArtifact{}, err
	}

	provenance := releaseProvenance{
		SchemaVersion:  1,
		Version:        version,
		SourceCommit:   sourceCommit,
		ManifestSHA256: manifestDigest,
		Archive:        filepath.Base(archivePath),
		ArchiveSHA256:  archiveDigest,
		Files:          provenanceEntries(files),
	}
	provenanceBytes, err := json.MarshalIndent(provenance, "", "  ")
	if err != nil {
		return releaseArtifact{}, fmt.Errorf("encode provenance: %w", err)
	}
	provenanceBytes = append(provenanceBytes, '\n')
	provenancePath := filepath.Join(outputDir, "provenance.json")
	if err := writeFileAtomic(provenancePath, provenanceBytes, 0o644); err != nil {
		return releaseArtifact{}, err
	}

	checksumPath := archivePath + ".sha256"
	checksum := []byte(archiveDigest + "  " + filepath.Base(archivePath) + "\n")
	if err := writeFileAtomic(checksumPath, checksum, 0o644); err != nil {
		return releaseArtifact{}, err
	}

	return releaseArtifact{
		archivePath:    archivePath,
		provenancePath: provenancePath,
		manifestPath:   manifestAssetPath,
		checksumPath:   checksumPath,
		archiveSHA256:  archiveDigest,
	}, nil
}

func decodeManifest(manifestBytes []byte) (publicationManifest, error) {
	decoder := json.NewDecoder(bytes.NewReader(manifestBytes))
	decoder.DisallowUnknownFields()
	var manifest publicationManifest
	if err := decoder.Decode(&manifest); err != nil {
		return publicationManifest{}, fmt.Errorf("decode publication manifest: %w", err)
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return publicationManifest{}, errors.New("publication manifest has trailing data")
	}
	return manifest, nil
}

func validateManifest(manifest publicationManifest, version, sourceCommit string) error {
	if manifest.SchemaVersion != 1 || manifest.Status != "approved" {
		return errors.New("publication manifest is not approved schema version 1")
	}
	if !semverPattern.MatchString(version) || version != approvedVersion || manifest.Version != version {
		return errors.New("release version does not match the approved SemVer version")
	}
	if !commitPattern.MatchString(sourceCommit) {
		return errors.New("source commit must be a full lowercase Git SHA-1")
	}
	if manifest.Release != "private-github-release" || manifest.Audience != "current-repository-collaborators" {
		return errors.New("manifest release destination or audience differs from PO approval")
	}
	if manifest.Rights != "all-rights-reserved" || manifest.ApprovedBy != "PO" || manifest.ApprovedOn != "2026-12-13" {
		return errors.New("manifest rights or PO approval metadata is missing")
	}
	if len(manifest.Files) != len(approvedBundlePaths) {
		return errors.New("manifest file list differs from the approved allowlist")
	}

	actual := make(map[string]manifestFile, len(manifest.Files))
	for _, file := range manifest.Files {
		if err := validateArchivePath(file.Source); err != nil {
			return fmt.Errorf("invalid source path %q: %w", file.Source, err)
		}
		if err := validateArchivePath(file.Destination); err != nil {
			return fmt.Errorf("invalid destination path %q: %w", file.Destination, err)
		}
		key := file.Source + "\x00" + file.Destination
		if _, exists := actual[key]; exists {
			return fmt.Errorf("duplicate manifest path %q", file.Destination)
		}
		if !shaPattern.MatchString(file.SHA256) {
			return fmt.Errorf("file %q has invalid SHA-256", file.Source)
		}
		actual[key] = file
	}

	for _, approved := range approvedBundlePaths {
		key := approved.Source + "\x00" + approved.Destination
		if _, exists := actual[key]; !exists {
			return fmt.Errorf("manifest omits approved path %q", approved.Destination)
		}
	}
	return nil
}

func validateArchivePath(value string) error {
	if value == "" || strings.Contains(value, `\`) || strings.HasPrefix(value, "/") || path.Clean(value) != value {
		return errors.New("path must be a clean relative slash path")
	}
	if strings.Contains(value, ":") {
		return errors.New("drive-qualified paths are not allowed")
	}
	for _, segment := range strings.Split(value, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return errors.New("empty and traversal path segments are not allowed")
		}
	}
	return nil
}

func readApprovedFiles(repoRoot, sourceCommit string, entries []manifestFile) ([]archiveFile, error) {
	files := make([]archiveFile, 0, len(entries))
	for _, entry := range entries {
		content, err := readGitBlob(repoRoot, sourceCommit, entry.Source)
		if err != nil {
			return nil, fmt.Errorf("read source %q from Git: %w", entry.Source, err)
		}
		if sha256Hex(content) != entry.SHA256 {
			return nil, fmt.Errorf("source hash mismatch for %q", entry.Source)
		}
		files = append(files, archiveFile{path: entry.Destination, content: content, sha256: entry.SHA256})
	}
	sort.Slice(files, func(left, right int) bool {
		return files[left].path < files[right].path
	})
	return files, nil
}

type archiveFile struct {
	path    string
	content []byte
	sha256  string
}

func readGitBlob(repoRoot, commit, relativePath string) ([]byte, error) {
	if !commitPattern.MatchString(commit) {
		return nil, errors.New("commit must be a full lowercase Git SHA-1")
	}
	if err := validateArchivePath(relativePath); err != nil {
		return nil, fmt.Errorf("invalid Git path: %w", err)
	}
	command := exec.Command("git", "-C", repoRoot, "ls-tree", "-z", commit, "--", relativePath)
	command.Env = append(os.Environ(), "GIT_NO_REPLACE_OBJECTS=1")
	listing, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("list Git source path: %w", err)
	}
	records := bytes.Split(bytes.TrimSuffix(listing, []byte{0}), []byte{0})
	if len(records) != 1 || len(records[0]) == 0 {
		return nil, errors.New("Git source path is missing or ambiguous")
	}
	metadata, listedPath, ok := bytes.Cut(records[0], []byte{'\t'})
	if !ok || string(listedPath) != relativePath {
		return nil, errors.New("Git source path listing is malformed")
	}
	fields := strings.Fields(string(metadata))
	if len(fields) != 3 || (fields[0] != "100644" && fields[0] != "100755") || fields[1] != "blob" || !commitPattern.MatchString(fields[2]) {
		return nil, errors.New("Git source must be a regular blob with mode 100644 or 100755")
	}
	command = exec.Command("git", "-C", repoRoot, "cat-file", "blob", fields[2])
	command.Env = append(os.Environ(), "GIT_NO_REPLACE_OBJECTS=1")
	content, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("read Git blob: %w", err)
	}
	return content, nil
}

func writeArchive(archivePath string, files []archiveFile) (string, error) {
	if err := os.MkdirAll(filepath.Dir(archivePath), 0o755); err != nil {
		return "", fmt.Errorf("create artifact directory: %w", err)
	}
	temporary, err := os.CreateTemp(filepath.Dir(archivePath), ".cutler-release-*.zip")
	if err != nil {
		return "", fmt.Errorf("create temporary archive: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)

	writer := zip.NewWriter(temporary)
	for _, file := range files {
		header := &zip.FileHeader{Name: file.path, Method: zip.Store}
		header.SetModTime(time.Date(1980, time.January, 1, 0, 0, 0, 0, time.UTC))
		header.SetMode(0o644)
		entry, err := writer.CreateHeader(header)
		if err != nil {
			_ = writer.Close()
			_ = temporary.Close()
			return "", fmt.Errorf("create archive entry %q: %w", file.path, err)
		}
		if _, err := entry.Write(file.content); err != nil {
			_ = writer.Close()
			_ = temporary.Close()
			return "", fmt.Errorf("write archive entry %q: %w", file.path, err)
		}
	}
	if err := writer.Close(); err != nil {
		_ = temporary.Close()
		return "", fmt.Errorf("finalize archive: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return "", fmt.Errorf("close archive: %w", err)
	}
	if err := os.Rename(temporaryPath, archivePath); err != nil {
		return "", fmt.Errorf("publish archive in artifact directory: %w", err)
	}
	archiveBytes, err := os.ReadFile(archivePath)
	if err != nil {
		return "", fmt.Errorf("read finished archive: %w", err)
	}
	return sha256Hex(archiveBytes), nil
}

func writeFileAtomic(path string, content []byte, mode os.FileMode) error {
	temporary, err := os.CreateTemp(filepath.Dir(path), ".cutler-release-sidecar-*")
	if err != nil {
		return fmt.Errorf("create sidecar temporary file: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if _, err := temporary.Write(content); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("write sidecar: %w", err)
	}
	if err := temporary.Chmod(mode); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("set sidecar permissions: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close sidecar: %w", err)
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("publish sidecar: %w", err)
	}
	return nil
}

func provenanceEntries(files []archiveFile) []provenanceFile {
	result := make([]provenanceFile, 0, len(files))
	for _, file := range files {
		result = append(result, provenanceFile{Path: file.path, SHA256: file.sha256})
	}
	return result
}

func sha256Hex(content []byte) string {
	digest := sha256.Sum256(content)
	return hex.EncodeToString(digest[:])
}

func fail(message string) {
	fmt.Fprintln(os.Stderr, message)
	os.Exit(1)
}
