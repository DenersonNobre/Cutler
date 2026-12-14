package distribution

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestImportedPacksAreValidAndClean(t *testing.T) {
	for _, packName := range []string{"topics", "skills"} {
		packDir := filepath.Join("..", "..", "packs", packName)
		manifestBytes, err := os.ReadFile(filepath.Join(packDir, "pack.json"))
		if err != nil {
			t.Fatalf("read %s/pack.json: %v", packName, err)
		}
		var pack PackManifest
		if err := json.Unmarshal(manifestBytes, &pack); err != nil {
			t.Fatalf("unmarshal %s/pack.json: %v", packName, err)
		}
		if err := ValidatePackManifest(pack); err != nil {
			t.Fatalf("ValidatePackManifest(%s) failed: %v", packName, err)
		}

		var findingsCount int
		err = filepath.WalkDir(packDir, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil || d.IsDir() || filepath.Ext(path) != ".md" {
				return walkErr
			}
			content, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			rel, _ := filepath.Rel(filepath.Join("..", ".."), path)
			for _, f := range ScanContent(filepath.ToSlash(rel), content) {
				findingsCount++
				t.Logf("finding in %s: %+v", rel, f)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", packName, err)
		}
		if findingsCount > 0 {
			t.Fatalf("%s pack has %d ScanContent findings (see log)", packName, findingsCount)
		}
	}
}
