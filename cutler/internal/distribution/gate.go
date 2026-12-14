package distribution

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

type Audience string

const (
	AudiencePublic  Audience = "public"
	LicenseReserved          = "reserved"
	LicensePrivate           = "private"
)

type ManifestEntry struct {
	Source  string
	Target  string
	SHA256  string
	Origin  string
	License string
}

type PublicManifest struct {
	Audience     string
	License      string
	ApprovedBy   string
	SourceCommit string
	IncludeSite  bool
	Entries      []ManifestEntry
}

type Finding struct {
	Path string
	Rule string
}

var (
	sha256Pattern          = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)
	emailPattern           = regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`)
	cpfPattern             = regexp.MustCompile(`\b\d{3}\.\d{3}\.\d{3}-\d{2}\b`)
	privateKeyPattern      = regexp.MustCompile(`-----BEGIN (?:RSA |EC |OPENSSH )?PRIVATE KEY-----|BEGIN PRIVATE KEY`)
	githubTokenPattern     = regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{8,}\b`)
	openAITokenPattern     = regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{8,}\b`)
	awsKeyPattern          = regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`)
	windowsUserPathPattern = regexp.MustCompile(`(?i)[A-Z]:\\Users\\`)
	projectsPathPattern    = regexp.MustCompile(`(?i)[A-Z]:\\Projetos\\`)
)

func ValidatePublicManifest(m PublicManifest) error {
	if m.Audience != string(AudiencePublic) {
		return errors.New("audience must be public")
	}
	if strings.TrimSpace(m.License) == "" || strings.EqualFold(m.License, LicenseReserved) || strings.EqualFold(m.License, LicensePrivate) {
		return errors.New("license must be public and specified")
	}
	if strings.TrimSpace(m.ApprovedBy) == "" {
		return errors.New("approval is required")
	}
	if strings.TrimSpace(m.SourceCommit) == "" {
		return errors.New("source commit is required")
	}
	for i, entry := range m.Entries {
		if strings.TrimSpace(entry.Origin) == "" || strings.TrimSpace(entry.License) == "" {
			return fmt.Errorf("entry %d requires origin and license", i)
		}
		if !sha256Pattern.MatchString(entry.SHA256) {
			return fmt.Errorf("entry %d has invalid SHA-256", i)
		}
		if containsGitOrTraversal(entry.Source) || containsGitOrTraversal(entry.Target) {
			return fmt.Errorf("entry %d contains a forbidden path", i)
		}
		if !m.IncludeSite && strings.HasPrefix(entry.Source, "site/") {
			return fmt.Errorf("entry %d includes site content while IncludeSite is false", i)
		}
	}
	return nil
}

func containsGitOrTraversal(path string) bool {
	clean := strings.ReplaceAll(path, "\\", "/")
	for _, part := range strings.Split(clean, "/") {
		if part == ".git" || part == ".." {
			return true
		}
	}
	return false
}

func ScanContent(path string, content []byte) []Finding {
	text := string(content)
	patterns := []struct {
		name    string
		pattern *regexp.Regexp
	}{
		{"email", emailPattern}, {"cpf", cpfPattern}, {"private-key", privateKeyPattern},
		{"github-token", githubTokenPattern}, {"openai-token", openAITokenPattern}, {"aws-access-key", awsKeyPattern},
		{"local-users-path", windowsUserPathPattern}, {"local-projects-path", projectsPathPattern},
	}
	var findings []Finding
	for _, item := range patterns {
		if item.pattern.MatchString(text) {
			findings = append(findings, Finding{Path: path, Rule: item.name})
		}
	}
	return findings
}

func EvaluatePublicBundle(m PublicManifest, files map[string][]byte) error {
	if err := ValidatePublicManifest(m); err != nil {
		return err
	}
	allowlist := make(map[string]struct{}, len(m.Entries))
	for _, entry := range m.Entries {
		allowlist[entry.Source] = struct{}{}
	}
	for path, content := range files {
		if _, ok := allowlist[path]; !ok {
			return fmt.Errorf("file %q is not in manifest allowlist", path)
		}
		if findings := ScanContent(path, content); len(findings) > 0 {
			return fmt.Errorf("file %q contains blocked content: %s", path, findings[0].Rule)
		}
		entry := findEntry(m.Entries, path)
		digest := sha256.Sum256(content)
		if !strings.EqualFold(hex.EncodeToString(digest[:]), entry.SHA256) {
			return fmt.Errorf("file %q does not match manifest SHA-256", path)
		}
	}
	return nil
}

func findEntry(entries []ManifestEntry, source string) ManifestEntry {
	for _, entry := range entries {
		if entry.Source == source {
			return entry
		}
	}
	return ManifestEntry{}
}
