package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"cutler.local/cutler/internal/evaluation"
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
	flags := flag.NewFlagSet("cutler-eval", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	repo := flags.String("repo", "", "monorepo root")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 || strings.TrimSpace(*repo) == "" {
		return emitError(stdout, stderr, "invalid_arguments", "-repo is required and no positional arguments are accepted")
	}
	report, err := evaluation.Evaluate(*repo)
	if err != nil {
		code, message := errorDetails(err)
		return emitError(stdout, stderr, code, message)
	}
	encoder := json.NewEncoder(stdout)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(report); err != nil {
		fmt.Fprintln(stderr, "failed to write evaluation report")
		return 1
	}
	return 0
}

func errorDetails(err error) (string, string) {
	var typed *evaluation.Error
	if errors.As(err, &typed) {
		return typed.Code, typed.Message
	}
	return "evaluation_failed", "evaluation failed"
}

func emitError(stdout, stderr io.Writer, code, message string) int {
	response := errorResponse{Status: "error"}
	response.Error.Code, response.Error.Message = code, message
	if err := json.NewEncoder(stdout).Encode(response); err != nil {
		fmt.Fprintln(stderr, "failed to write error response")
	}
	return 1
}
