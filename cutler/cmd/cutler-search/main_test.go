package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFixtureForCLI(t *testing.T, root, relative, content string) {
	t.Helper()
	source := filepath.Join(root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(source), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	fixture := filepath.Join(root, filepath.FromSlash("cutler/docs/plan/fixtures/cutler-project-intelligence-v1.json"))
	if err := os.MkdirAll(filepath.Dir(fixture), 0o700); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(map[string]any{"corpus_groups": map[string][]string{"docs": {relative}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fixture, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestRunEmitsStableJSONForNoResults(t *testing.T) {
	root := t.TempDir()
	writeFixtureForCLI(t, root, "docs/a.md", "conteúdo\n")
	var stdout, stderr bytes.Buffer

	code := run([]string{"-repo", root, "-query", "ausente", "-group", "docs", "-json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run() code = %d, stderr=%q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), `"status":"no_results"`) || !strings.Contains(stdout.String(), `"results":[]`) {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunReturnsTypedJSONError(t *testing.T) {
	root := t.TempDir()
	writeFixtureForCLI(t, root, "docs/a.md", "conteúdo\n")
	var stdout, stderr bytes.Buffer
	code := run([]string{"-repo", root, "-query", "x", "-group", "missing", "-json"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("run() returned success for unknown group")
	}
	if !strings.Contains(stdout.String(), `"status":"error"`) || !strings.Contains(stdout.String(), `"code":"group_not_found"`) {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunRejectsMissingRequiredArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"-json"}, &stdout, &stderr)
	if code == 0 || !strings.Contains(stdout.String(), `"code":"invalid_arguments"`) {
		t.Fatalf("code/stdout = %d/%q", code, stdout.String())
	}
}
