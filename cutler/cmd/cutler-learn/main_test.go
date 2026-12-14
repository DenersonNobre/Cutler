package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixedNow() time.Time {
	return time.Date(2026, 12, 13, 21, 0, 0, 0, time.UTC)
}

func TestRunRejectsMissingFlags(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := run([]string{"-json"}, &out, &errBuf, fixedNow)
	if code == 0 {
		t.Fatalf("expected non-zero exit code")
	}
	var resp errorResponse
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal error JSON: %v", err)
	}
	if resp.Status != "error" || resp.Error.Code != "invalid_arguments" {
		t.Fatalf("unexpected error response: %+v", resp)
	}
}

func TestRunCreatesFileAndPreservesHistory(t *testing.T) {
	target := filepath.Join(t.TempDir(), "nested", "LEARNINGS.md")
	var out, errBuf bytes.Buffer

	if code := run([]string{
		"-file", target,
		"-scope", "project",
		"-title", "First rule",
		"-lesson", "Always test Red before Green.",
		"-json",
	}, &out, &errBuf, fixedNow); code != 0 {
		t.Fatalf("first run failed: %s", errBuf.String())
	}

	out.Reset()
	if code := run([]string{
		"-file", target,
		"-scope", "global",
		"-title", "Second rule",
		"-lesson", "Keep commits atomic.",
		"-origin", "qa",
	}, &out, &errBuf, fixedNow); code != 0 {
		t.Fatalf("second run failed: %s", errBuf.String())
	}

	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read target: %v", err)
	}
	text := string(data)
	if !strings.Contains(text, "## 2026-12-13 — First rule") || !strings.Contains(text, "## 2026-12-13 — Second rule") {
		t.Fatalf("expected both entries preserved, got:\n%s", text)
	}
}
