package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type errorResponse struct {
	Status string `json:"status"`
	Error  struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type okResponse struct {
	Status string `json:"status"`
	File   string `json:"file"`
	Scope  string `json:"scope"`
	Title  string `json:"title"`
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, time.Now)) }

func run(args []string, stdout, stderr io.Writer, now func() time.Time) int {
	jsonFlag := hasJSONFlag(args)
	flags := flag.NewFlagSet("cutler-learn", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	file := flags.String("file", "", "target markdown file")
	scope := flags.String("scope", "", "learning scope (e.g. project or global)")
	title := flags.String("title", "", "short title")
	lesson := flags.String("lesson", "", "learning content")
	origin := flags.String("origin", "agent", "origin of the learning")
	jsonOut := flags.Bool("json", false, "emit JSON")

	if err := flags.Parse(args); err != nil || flags.NArg() != 0 {
		return emitError(stdout, stderr, jsonFlag, "invalid_arguments", "arguments are invalid")
	}
	useJSON := jsonFlag || *jsonOut
	if strings.TrimSpace(*file) == "" || strings.TrimSpace(*scope) == "" || strings.TrimSpace(*title) == "" || strings.TrimSpace(*lesson) == "" {
		return emitError(stdout, stderr, useJSON, "invalid_arguments", "-file, -scope, -title, and -lesson are required")
	}
	orig := strings.TrimSpace(*origin)
	if orig == "" {
		orig = "agent"
	}

	entry := fmt.Sprintf("\n## %s — %s\n- **Scope:** %s\n- **Origin:** %s\n- **Lesson:** %s\n",
		now().UTC().Format("2006-01-02"),
		strings.TrimSpace(*title),
		strings.TrimSpace(*scope),
		orig,
		strings.TrimSpace(*lesson),
	)

	if err := appendEntry(*file, entry); err != nil {
		return emitError(stdout, stderr, useJSON, "write_failed", err.Error())
	}

	if useJSON {
		_ = json.NewEncoder(stdout).Encode(okResponse{
			Status: "ok",
			File:   *file,
			Scope:  strings.TrimSpace(*scope),
			Title:  strings.TrimSpace(*title),
		})
		return 0
	}
	fmt.Fprintf(stdout, "recorded learning %q in %s\n", strings.TrimSpace(*title), *file)
	return 0
}

func appendEntry(path, entry string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(entry)
	return err
}

func hasJSONFlag(args []string) bool {
	for _, a := range args {
		if a == "-json" || a == "--json" {
			return true
		}
	}
	return false
}

func emitError(stdout, stderr io.Writer, asJSON bool, code, msg string) int {
	if asJSON {
		var resp errorResponse
		resp.Status = "error"
		resp.Error.Code = code
		resp.Error.Message = msg
		_ = json.NewEncoder(stdout).Encode(resp)
		return 1
	}
	fmt.Fprintf(stderr, "%s: %s\n", code, msg)
	return 1
}
