package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cutler.local/cutler/internal/knowledge"
)

func TestRunFormatsMatchingEvidenceAsJSON(t *testing.T) {
	items := []knowledge.KnowledgeItem{{
		ProjectID: "demo",
		Content:   "The service runs locally",
		Status:    knowledge.Confirmed,
		Evidence:  []knowledge.Evidence{{Path: "README.md", StartLine: 4, EndLine: 4}},
	}}
	itemsPath := writeItems(t, items)
	var stdout, stderr bytes.Buffer
	code := run([]string{"-project", "demo", "-question", "service", "-items", itemsPath, "-json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run() = %d, stderr = %q", code, stderr.String())
	}
	var response struct {
		Status     string   `json:"status"`
		Summary    string   `json:"summary"`
		Confidence string   `json:"confidence"`
		Warnings   []string `json:"warnings"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &response); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	if response.Status != "ok" || response.Confidence != "high" || !strings.Contains(response.Summary, "README.md:4-4") {
		t.Fatalf("unexpected response: %+v", response)
	}
}

func TestRunReturnsGapForNoMatchingItems(t *testing.T) {
	itemsPath := writeItems(t, []knowledge.KnowledgeItem{})
	var stdout, stderr bytes.Buffer
	code := run([]string{"-project", "demo", "-question", "unknown", "-items", itemsPath}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run() = %d, stderr = %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Insufficient evidence") {
		t.Fatalf("expected gap summary, got %q", stdout.String())
	}
}

func TestRunRequiresProjectAndQuestion(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"-project", "demo"}, &stdout, &stderr)
	if code == 0 || !strings.Contains(stderr.String(), "-project and -question are required") {
		t.Fatalf("run() = %d, stderr = %q", code, stderr.String())
	}
}

func writeItems(t *testing.T, items []knowledge.KnowledgeItem) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "items.json")
	data, err := json.Marshal(items)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
