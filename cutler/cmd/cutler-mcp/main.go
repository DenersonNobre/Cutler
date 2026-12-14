package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"cutler.local/cutler/internal/search"
)

const protocolVersion = "2024-11-05"

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcOut struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcErr         `json:"error,omitempty"`
}

type rpcErr struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type searchArgs struct {
	Group string `json:"group"`
	Query string `json:"query"`
	Limit *int   `json:"limit,omitempty"`
}

type errorPayload struct {
	Status string `json:"status"`
	Error  struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("cutler-mcp", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	repo := flags.String("repo", "", "repository root")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 || strings.TrimSpace(*repo) == "" {
		fmt.Fprintln(stderr, "invalid_arguments: -repo is required")
		return 1
	}

	scanner := bufio.NewScanner(stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	enc := json.NewEncoder(stdout)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			_ = enc.Encode(rpcOut{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcErr{Code: -32700, Message: "parse error"}})
			continue
		}
		if !validRequestID(req.ID) {
			_ = enc.Encode(rpcOut{JSONRPC: "2.0", ID: json.RawMessage("null"), Error: &rpcErr{Code: -32600, Message: "invalid request"}})
			continue
		}
		if req.JSONRPC != "2.0" || strings.TrimSpace(req.Method) == "" {
			id := req.ID
			if len(id) == 0 {
				id = json.RawMessage("null")
			}
			_ = enc.Encode(rpcOut{JSONRPC: "2.0", ID: id, Error: &rpcErr{Code: -32600, Message: "invalid request"}})
			continue
		}
		if len(req.ID) == 0 {
			continue
		}
		resp := handleRequest(*repo, req)
		if err := enc.Encode(resp); err != nil {
			fmt.Fprintln(stderr, "failed to write response")
			return 1
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(stderr, "failed to read input")
		return 1
	}
	return 0
}

func validRequestID(raw json.RawMessage) bool {
	if len(raw) == 0 {
		return true
	}
	if string(raw) == "null" {
		return false
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return true
	}
	var n json.Number
	return raw[0] != '"' && json.Unmarshal(raw, &n) == nil
}

func handleRequest(repo string, req rpcRequest) rpcOut {
	switch req.Method {
	case "initialize":
		return rpcOut{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": protocolVersion,
				"serverInfo":      map[string]any{"name": "cutler-mcp", "version": "0.1.0"},
				"capabilities":    map[string]any{"tools": map[string]any{}},
			},
		}
	case "tools/list":
		return rpcOut{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"tools": []map[string]any{{
					"name":        "search",
					"description": "Search allowlisted Cutler corpus groups",
					"inputSchema": map[string]any{
						"type":     "object",
						"required": []string{"group", "query"},
						"properties": map[string]any{
							"group": map[string]any{"type": "string"},
							"query": map[string]any{"type": "string"},
							"limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 10},
						},
					},
				}},
			},
		}
	case "tools/call":
		return handleToolCall(repo, req)
	default:
		return rpcOut{JSONRPC: "2.0", ID: req.ID, Error: &rpcErr{Code: -32601, Message: "method not found"}}
	}
}

func handleToolCall(repo string, req rpcRequest) rpcOut {
	var params toolCallParams
	if err := json.Unmarshal(req.Params, &params); err != nil || params.Name != "search" {
		return rpcOut{JSONRPC: "2.0", ID: req.ID, Error: &rpcErr{Code: -32602, Message: "invalid params"}}
	}
	var args searchArgs
	if err := json.Unmarshal(params.Arguments, &args); err != nil {
		return rpcOut{JSONRPC: "2.0", ID: req.ID, Error: &rpcErr{Code: -32602, Message: "invalid params"}}
	}
	if strings.TrimSpace(args.Group) == "" || strings.TrimSpace(args.Query) == "" {
		return rpcOut{JSONRPC: "2.0", ID: req.ID, Error: &rpcErr{Code: -32602, Message: "invalid params"}}
	}
	limit := 3
	if args.Limit != nil {
		limit = *args.Limit
	}
	res, err := search.Search(repo, args.Group, args.Query, limit)
	if err != nil {
		code, msg := "search_failed", "search failed"
		var typed *search.Error
		if errors.As(err, &typed) {
			code, msg = typed.Code, typed.Message
		}
		payload := errorPayload{Status: "error"}
		payload.Error.Code, payload.Error.Message = code, msg
		b, _ := json.Marshal(payload)
		return rpcOut{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"content": []map[string]any{{"type": "text", "text": string(b)}},
				"isError": true,
			},
		}
	}
	b, _ := json.Marshal(res)
	return rpcOut{
		JSONRPC: "2.0",
		ID:      req.ID,
		Result: map[string]any{
			"content": []map[string]any{{"type": "text", "text": string(b)}},
			"isError": false,
		},
	}
}
