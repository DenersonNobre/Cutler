package distribution

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestOracleBasePackIsValidAndClean(t *testing.T) {
	baseDir := filepath.Join("..", "..", "packs", "base")
	manifestBytes, err := os.ReadFile(filepath.Join(baseDir, "pack.json"))
	if err != nil {
		t.Fatalf("read pack.json: %v", err)
	}

	var pack PackManifest
	if err := json.Unmarshal(manifestBytes, &pack); err != nil {
		t.Fatalf("unmarshal pack.json: %v", err)
	}
	if err := ValidatePackManifest(pack); err != nil {
		t.Fatalf("ValidatePackManifest failed: %v", err)
	}

	for _, name := range []string{"architecture-guidelines.md", "global-learnings.md"} {
		content, err := os.ReadFile(filepath.Join(baseDir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if findings := ScanContent(filepath.ToSlash(filepath.Join("packs", "base", name)), content); len(findings) != 0 {
			t.Fatalf("ScanContent(%s) returned findings: %+v", name, findings)
		}
	}
}
