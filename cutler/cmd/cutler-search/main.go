package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"cutler.local/cutler/internal/search"
)

type errorResponse struct {
	Status string `json:"status"`
	Error  struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	jsonOutput := hasJSONFlag(args)
	flags := flag.NewFlagSet("cutler-search", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	repo := flags.String("repo", "", "repository root")
	query := flags.String("query", "", "search query")
	group := flags.String("group", "", "allowlisted corpus group")
	limit := flags.Int("limit", 3, "maximum results (1..10)")
	jsonFlag := flags.Bool("json", false, "emit JSON")
	if err := flags.Parse(args); err != nil {
		return emitError(stdout, stderr, jsonOutput, "invalid_arguments", "arguments are invalid")
	}
	jsonOutput = jsonOutput || *jsonFlag
	if flags.NArg() != 0 || strings.TrimSpace(*repo) == "" || strings.TrimSpace(*query) == "" || strings.TrimSpace(*group) == "" {
		return emitError(stdout, stderr, jsonOutput, "invalid_arguments", "-repo, -query, and -group are required")
	}
	response, err := search.Search(*repo, *group, *query, *limit)
	if err != nil {
		var typed *search.Error
		if errors.As(err, &typed) {
			return emitError(stdout, stderr, jsonOutput, typed.Code, typed.Message)
		}
		return emitError(stdout, stderr, jsonOutput, "search_failed", "search failed")
	}
	if jsonOutput {
		if err := json.NewEncoder(stdout).Encode(response); err != nil {
			fmt.Fprintln(stderr, "failed to write response")
			return 1
		}
	} else {
		for _, result := range response.Results {
			fmt.Fprintf(stdout, "%s:%d-%d (%d) %s\n", result.Path, result.StartLine, result.EndLine, result.Score, strings.Join(result.MatchedTerms, ","))
		}
	}
	return 0
}

func emitError(stdout, stderr io.Writer, jsonOutput bool, code, message string) int {
	if jsonOutput {
		response := errorResponse{Status: "error"}
		response.Error.Code, response.Error.Message = code, message
		_ = json.NewEncoder(stdout).Encode(response)
	} else {
		fmt.Fprintf(stderr, "%s: %s\n", code, message)
	}
	return 1
}

func hasJSONFlag(args []string) bool {
	for _, arg := range args {
		if arg == "-json" || arg == "--json" {
			return true
		}
	}
	return false
}
