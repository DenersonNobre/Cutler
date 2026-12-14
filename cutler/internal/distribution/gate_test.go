package distribution

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

func TestValidatePublicManifest(t *testing.T) {
	safe := []byte("safe")
	digest := sha256.Sum256(safe)
	valid := PublicManifest{
		Audience: "public", License: "MIT", ApprovedBy: "maintainer",
		SourceCommit: strings.Repeat("a", 40),
		Entries:      []ManifestEntry{{Source: "cutler/README.md", Target: "README.md", SHA256: hex.EncodeToString(digest[:]), Origin: "repository", License: "MIT"}},
	}
	if err := ValidatePublicManifest(valid); err != nil {
		t.Fatalf("valid manifest rejected: %v", err)
	}
	tests := []struct {
		name   string
		mutate func(*PublicManifest)
	}{
		{"audience", func(m *PublicManifest) { m.Audience = "private" }},
		{"empty license", func(m *PublicManifest) { m.License = "" }},
		{"reserved license", func(m *PublicManifest) { m.License = "reserved" }},
		{"private license", func(m *PublicManifest) { m.License = "private" }},
		{"approval", func(m *PublicManifest) { m.ApprovedBy = "" }},
		{"commit", func(m *PublicManifest) { m.SourceCommit = "" }},
		{"origin", func(m *PublicManifest) { m.Entries[0].Origin = "" }},
		{"entry license", func(m *PublicManifest) { m.Entries[0].License = "" }},
		{"sha", func(m *PublicManifest) { m.Entries[0].SHA256 = "bad" }},
		{"git", func(m *PublicManifest) { m.Entries[0].Source = "cutler/.git/config" }},
		{"traversal", func(m *PublicManifest) { m.Entries[0].Target = "../README.md" }},
		{"site excluded", func(m *PublicManifest) { m.Entries[0].Source = "site/index.html" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := valid
			m.Entries = append([]ManifestEntry(nil), valid.Entries...)
			tt.mutate(&m)
			if err := ValidatePublicManifest(m); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
	valid.IncludeSite = true
	valid.Entries[0].Source = "site/index.html"
	if err := ValidatePublicManifest(valid); err != nil {
		t.Fatalf("site entry rejected when enabled: %v", err)
	}
}

func TestScanContent(t *testing.T) {
	content := []byte("mail a@example.com cpf 123.456.789-00 key BEGIN PRIVATE KEY ghp_abcdefghijk sk-abcdefgh AKIA1234567890ABCDEF C:\\Users\\alice A:\\Projetos\\repo")
	findings := ScanContent("README.md", content)
	if len(findings) < 7 {
		t.Fatalf("expected synthetic PII, secret and local path findings, got %#v", findings)
	}
}

func TestEvaluatePublicBundle(t *testing.T) {
	safe := []byte("safe")
	digest := sha256.Sum256(safe)
	m := PublicManifest{Audience: "public", License: "MIT", ApprovedBy: "maintainer", SourceCommit: strings.Repeat("a", 40), Entries: []ManifestEntry{{Source: "README.md", Target: "README.md", SHA256: hex.EncodeToString(digest[:]), Origin: "repository", License: "MIT"}}}
	if err := EvaluatePublicBundle(m, map[string][]byte{"README.md": safe}); err != nil {
		t.Fatalf("safe bundle rejected: %v", err)
	}
	if err := EvaluatePublicBundle(m, map[string][]byte{"extra.txt": []byte("safe")}); err == nil {
		t.Fatal("unlisted file accepted")
	}
	if err := EvaluatePublicBundle(m, map[string][]byte{"README.md": []byte("contact a@example.com")}); err == nil {
		t.Fatal("finding accepted")
	}
}
