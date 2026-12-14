package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	"cutler.local/cutler/internal/distribution"
)

func TestCheckPublicManifest(t *testing.T) {
	safe := []byte("public package content")
	digest := sha256.Sum256(safe)
	manifest := distribution.PublicManifest{
		Audience: "public", License: "MIT", ApprovedBy: "maintainer",
		SourceCommit: strings.Repeat("a", 40),
		Entries:      []distribution.ManifestEntry{{Source: "README.md", Target: "README.md", SHA256: hex.EncodeToString(digest[:]), Origin: "repository", License: "MIT"}},
	}

	t.Run("valid public bundle", func(t *testing.T) {
		if err := CheckPublicManifest(manifest, map[string][]byte{"README.md": safe}); err != nil {
			t.Fatalf("valid bundle rejected: %v", err)
		}
	})

	tests := []struct {
		name    string
		content []byte
		license string
	}{
		{name: "PII", content: []byte("contact person@example.com"), license: "MIT"},
		{name: "secret", content: []byte("-----BEGIN PRIVATE KEY-----"), license: "MIT"},
		{name: "reserved license", content: safe, license: distribution.LicenseReserved},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			current := manifest
			current.License = tt.license
			err := CheckPublicManifest(current, map[string][]byte{"README.md": tt.content})
			var gateErr *PublicGateError
			if !errors.As(err, &gateErr) {
				t.Fatalf("error = %T %v; want typed PublicGateError", err, err)
			}
		})
	}
}
