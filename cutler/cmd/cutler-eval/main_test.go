package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRunEmitsStableReportForEveryVersionedQuestion(t *testing.T) {
	root := repositoryRoot(t)
	first, firstCode := runForTest(root)
	second, secondCode := runForTest(root)
	if firstCode != 0 || secondCode != 0 {
		t.Fatalf("run codes = %d/%d", firstCode, secondCode)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("identical evaluations produced different JSON")
	}
	var report struct {
		Questions []struct {
			ID string `json:"id"`
		} `json:"questions"`
	}
	if err := json.Unmarshal(first, &report); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if len(report.Questions) != 11 || report.Questions[6].ID != "CUTLER-Q07" {
		t.Fatalf("question IDs = %+v; want all eleven including Q07", report.Questions)
	}
	if strings.Contains(string(first), root) || strings.Contains(string(first), `A:\`) {
		t.Fatal("report contains an absolute path")
	}
}

func TestRunReturnsSearchErrorWithoutPartialReport(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "docs/a.md", "# Cutler\n\nCutler evidence.\n")
	fixture := `{"schema_version":1,"corpus_groups":{"docs":["docs/a.md"]},"questions":[{"id":"Q1","question":"Cutler evidence","corpus_group":"docs","expected_sources":["docs/a.md"]},{"id":"Q2","question":"qual de","corpus_group":"docs","expected_sources":["docs/a.md"]}]}`
	writeFile(t, root, "cutler/docs/plan/fixtures/cutler-project-intelligence-v1.json", fixture)
	var stdout, stderr bytes.Buffer
	code := run([]string{"-repo", root}, &stdout, &stderr)
	if code == 0 || !strings.Contains(stdout.String(), `"code":"search_failed"`) {
		t.Fatalf("code/stdout = %d/%q", code, stdout.String())
	}
	if strings.Contains(stdout.String(), `"questions"`) || strings.Contains(stdout.String(), `"Q1"`) {
		t.Fatalf("partial evaluation emitted on failure: %q", stdout.String())
	}
}

func TestRunRejectsMissingRepo(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run(nil, &stdout, &stderr)
	if code == 0 || !strings.Contains(stdout.String(), `"code":"invalid_arguments"`) {
		t.Fatalf("code/stdout = %d/%q", code, stdout.String())
	}
}

func runForTest(root string) ([]byte, int) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"-repo", root}, &stdout, &stderr)
	return stdout.Bytes(), code
}

func writeFile(t *testing.T, root, relative, content string) {
	t.Helper()
	file := filepath.Join(root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	_, source, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller could not locate test source")
	}
	for current := filepath.Dir(source); ; current = filepath.Dir(current) {
		fixture := filepath.Join(current, filepath.FromSlash("cutler/docs/plan/fixtures/cutler-project-intelligence-v1.json"))
		if _, err := os.Stat(fixture); err == nil {
			return current
		}
		parent := filepath.Dir(current)
		if parent == current {
			t.Fatal("repository root with fixture not found")
		}
	}
}
