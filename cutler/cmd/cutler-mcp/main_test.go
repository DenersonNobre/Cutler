package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cutler.local/cutler/internal/search"
)

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	return filepath.Clean(filepath.Join(wd, "..", "..", ".."))
}

func runServer(t *testing.T, repo string, lines ...string) []rpcResponse {
	t.Helper()
	input := strings.Join(lines, "\n") + "\n"
	var stdout, stderr bytes.Buffer
	code := run([]string{"-repo", repo}, strings.NewReader(input), &stdout, &stderr)
	if code != 0 {
		t.Fatalf("server exited with %d, stderr=%s", code, stderr.String())
	}
	var responses []rpcResponse
	for _, line := range strings.Split(strings.TrimSpace(stdout.String()), "\n") {
		if line == "" {
			continue
		}
		var resp rpcResponse
		if err := json.Unmarshal([]byte(line), &resp); err != nil {
			t.Fatalf("invalid json response %q: %v", line, err)
		}
		responses = append(responses, resp)
	}
	return responses
}

func TestInitializeAndToolsList(t *testing.T) {
	root := repoRoot(t)
	resps := runServer(t, root,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"0.1"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
	)
	if len(resps) != 2 {
		t.Fatalf("expected 2 responses (notification must not reply), got %d", len(resps))
	}

	var initResult struct {
		ProtocolVersion string `json:"protocolVersion"`
		ServerInfo      struct {
			Name string `json:"name"`
		} `json:"serverInfo"`
		Capabilities struct {
			Tools map[string]any `json:"tools"`
		} `json:"capabilities"`
	}
	if err := json.Unmarshal(resps[0].Result, &initResult); err != nil {
		t.Fatalf("unmarshal initialize: %v", err)
	}
	if initResult.ProtocolVersion == "" || initResult.ServerInfo.Name != "cutler-mcp" || initResult.Capabilities.Tools == nil {
		t.Fatalf("unexpected initialize result: %+v", initResult)
	}

	var listResult struct {
		Tools []struct {
			Name        string         `json:"name"`
			InputSchema map[string]any `json:"inputSchema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(resps[1].Result, &listResult); err != nil {
		t.Fatalf("unmarshal tools/list: %v", err)
	}
	if len(listResult.Tools) != 1 || listResult.Tools[0].Name != "search" {
		t.Fatalf("unexpected tools/list: %+v", listResult)
	}
}

func TestToolsCallParityWithSearch(t *testing.T) {
	root := repoRoot(t)
	const group = "product_docs"
	const query = "Qual problema o Cutler pretende resolver para agentes de IA?"
	direct, err := search.Search(root, group, query, 3)
	if err != nil {
		t.Fatalf("direct search failed: %v", err)
	}
	directJSON, err := json.Marshal(direct)
	if err != nil {
		t.Fatalf("marshal direct: %v", err)
	}

	resps := runServer(t, root,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"search","arguments":{"group":"product_docs","query":"Qual problema o Cutler pretende resolver para agentes de IA?","limit":3}}}`,
	)
	if len(resps) != 1 || resps[0].Error != nil {
		t.Fatalf("unexpected response: %+v", resps)
	}
	var callResult struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if err := json.Unmarshal(resps[0].Result, &callResult); err != nil {
		t.Fatalf("unmarshal tools/call: %v", err)
	}
	if callResult.IsError || len(callResult.Content) != 1 || callResult.Content[0].Type != "text" {
		t.Fatalf("unexpected callResult: %+v", callResult)
	}
	if strings.TrimSpace(callResult.Content[0].Text) != string(directJSON) {
		t.Fatalf("MCP output mismatch:\ngot:  %s\nwant: %s", callResult.Content[0].Text, string(directJSON))
	}
}

func TestToolsCallGroupNotFound(t *testing.T) {
	root := repoRoot(t)
	resps := runServer(t, root,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"search","arguments":{"group":"nonexistent","query":"cutler"}}}`,
	)
	if len(resps) != 1 || resps[0].Error != nil {
		t.Fatalf("expected domain error in result, got %+v", resps)
	}
	var callResult struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if err := json.Unmarshal(resps[0].Result, &callResult); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !callResult.IsError || len(callResult.Content) != 1 || !strings.Contains(callResult.Content[0].Text, "group_not_found") {
		t.Fatalf("expected isError with group_not_found, got %+v", callResult)
	}
}

func TestToolsCallTraversalBlocked(t *testing.T) {
	tmp := t.TempDir()
	root := filepath.Join(tmp, "repo")
	fixtureDir := filepath.Join(root, "cutler", "docs", "plan", "fixtures")
	if err := os.MkdirAll(fixtureDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	secret := "TOP_SECRET_OUTSIDE_ROOT"
	if err := os.WriteFile(filepath.Join(tmp, "secret.txt"), []byte(secret), 0o644); err != nil {
		t.Fatalf("write secret: %v", err)
	}
	fixture := `{"corpus_groups":{"escape":["../../secret.txt"]}}`
	if err := os.WriteFile(filepath.Join(fixtureDir, "cutler-project-intelligence-v1.json"), []byte(fixture), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	resps := runServer(t, root,
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"search","arguments":{"group":"escape","query":"secret"}}}`,
	)
	if len(resps) != 1 || resps[0].Error != nil {
		t.Fatalf("expected domain error, got %+v", resps)
	}
	var callResult struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if err := json.Unmarshal(resps[0].Result, &callResult); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !callResult.IsError || len(callResult.Content) != 1 {
		t.Fatalf("expected isError, got %+v", callResult)
	}
	if strings.Contains(callResult.Content[0].Text, secret) {
		t.Fatalf("secret leaked in error response")
	}
}

func TestUnknownMethodAndMalformedJSON(t *testing.T) {
	root := repoRoot(t)
	resps := runServer(t, root,
		`{"jsonrpc":"2.0","id":1,"method":"unknown/method"}`,
		`{not-valid-json`,
	)
	if len(resps) != 2 {
		t.Fatalf("expected 2 responses, got %d", len(resps))
	}
	if resps[0].Error == nil || resps[0].Error.Code != -32601 {
		t.Fatalf("expected -32601, got %+v", resps[0].Error)
	}
	if resps[1].Error == nil || resps[1].Error.Code != -32700 {
		t.Fatalf("expected -32700, got %+v", resps[1].Error)
	}
}

func TestInvalidRequestAndNotificationWithID(t *testing.T) {
	root := repoRoot(t)
	resps := runServer(t, root,
		`{"jsonrpc":"1.0","id":1,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":2}`,
		`{"jsonrpc":"2.0","id":3,"method":"notifications/initialized"}`,
	)
	if len(resps) != 3 {
		t.Fatalf("expected 3 responses, got %d", len(resps))
	}
	if resps[0].Error == nil || resps[0].Error.Code != -32600 || string(resps[0].ID) != "1" {
		t.Fatalf("expected -32600 with id 1, got %+v", resps[0])
	}
	if resps[1].Error == nil || resps[1].Error.Code != -32600 || string(resps[1].ID) != "2" {
		t.Fatalf("expected -32600 with id 2, got %+v", resps[1])
	}
	if resps[2].Error == nil || resps[2].Error.Code != -32601 || string(resps[2].ID) != "3" {
		t.Fatalf("expected -32601 with id 3, got %+v", resps[2])
	}
}

func TestNonScalarRequestIDsRejected(t *testing.T) {
	root := repoRoot(t)
	resps := runServer(t, root,
		`{"jsonrpc":"2.0","id":[],"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":{},"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":true,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":null,"method":"tools/list"}`,
	)
	if len(resps) != 4 {
		t.Fatalf("expected 4 responses, got %d", len(resps))
	}
	for i, resp := range resps {
		if resp.Error == nil || resp.Error.Code != -32600 || string(resp.ID) != "null" {
			t.Fatalf("resp[%d]: expected -32600 with id null, got %+v", i, resp)
		}
	}
}
