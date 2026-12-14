package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"cutler.local/cutler/internal/knowledge"
	"cutler.local/cutler/internal/query"
)

type responseEnvelope struct {
	Status     string   `json:"status"`
	Summary    string   `json:"summary"`
	Confidence string   `json:"confidence"`
	Warnings   []string `json:"warnings"`
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("cutler-query", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	projectID := flags.String("project", "", "project identifier")
	question := flags.String("question", "", "question to answer")
	itemsPath := flags.String("items", "", "optional JSON file containing knowledge items")
	jsonOutput := flags.Bool("json", false, "emit JSON")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 {
		return emitError(stdout, stderr, *jsonOutput, "invalid_arguments", "arguments are invalid")
	}
	if strings.TrimSpace(*projectID) == "" || strings.TrimSpace(*question) == "" {
		return emitError(stdout, stderr, *jsonOutput, "invalid_arguments", "-project and -question are required")
	}
	items, err := loadItems(*itemsPath)
	if err != nil {
		return emitError(stdout, stderr, *jsonOutput, "invalid_items", err.Error())
	}
	result := query.FormatResponse(query.AnswerQuery(*projectID, items, *question))
	status := "ok"
	if result.Confidence == query.ConfidenceLow {
		status = "gap"
	}
	if *jsonOutput {
		if err := json.NewEncoder(stdout).Encode(responseEnvelope{status, result.Summary, string(result.Confidence), result.Warnings}); err != nil {
			fmt.Fprintln(stderr, "failed to write response")
			return 1
		}
		return 0
	}
	fmt.Fprintln(stdout, result.Summary)
	fmt.Fprintf(stdout, "Confidence: %s\n", result.Confidence)
	for _, warning := range result.Warnings {
		fmt.Fprintf(stdout, "Warning: %s\n", warning)
	}
	return 0
}

func loadItems(path string) ([]knowledge.KnowledgeItem, error) {
	if strings.TrimSpace(path) == "" {
		return []knowledge.KnowledgeItem{}, nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("could not open items file")
	}
	defer file.Close()
	var items []knowledge.KnowledgeItem
	if err := json.NewDecoder(file).Decode(&items); err != nil {
		return nil, fmt.Errorf("items file must contain a JSON array")
	}
	return items, nil
}

func emitError(stdout, stderr io.Writer, jsonOutput bool, code, message string) int {
	if jsonOutput {
		response := struct {
			Status string `json:"status"`
			Error  struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}{Status: "error"}
		response.Error.Code, response.Error.Message = code, message
		_ = json.NewEncoder(stdout).Encode(response)
	} else {
		fmt.Fprintf(stderr, "%s: %s\n", code, message)
	}
	return 1
}
