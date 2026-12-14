package evaluation

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestEvaluateVersionedFixtureCoversEveryQuestion(t *testing.T) {
	report, err := Evaluate(repositoryRoot(t))
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if len(report.Questions) != 11 {
		t.Fatalf("question count = %d; want 11", len(report.Questions))
	}
	if report.Questions[6].ID != "CUTLER-Q07" || report.Questions[6].CorpusGroup != "repository_policy" {
		t.Fatalf("Q07 = %+v; want repository policy question", report.Questions[6])
	}
	for _, question := range report.Questions {
		if len(question.Results) > 3 {
			t.Errorf("%s returned %d results; want at most 3", question.ID, len(question.Results))
		}
		if len(question.ExpectedSourcePaths) == 0 || len(question.RetrievedSourcePaths) == 0 {
			t.Errorf("%s must report expected and retrieved paths", question.ID)
		}
	}
}

func TestEvaluateRejectsMalformedQuestionWithoutPartialReport(t *testing.T) {
	root := makeEvaluationRepo(t, `{"schema_version":1,"corpus_groups":{"docs":["docs/a.md"]},"questions":[{"id":"Q1","question":"Cutler evidência","corpus_group":"docs","expected_sources":["docs/a.md"]},{"id":"Q2","question":"   ","corpus_group":"docs","expected_sources":["docs/a.md"]}]}`)

	report, err := Evaluate(root)
	if err == nil || errorCode(err) != "question_invalid" {
		t.Fatalf("Evaluate() error = %v; want question_invalid", err)
	}
	if !reflect.DeepEqual(report, Report{}) {
		t.Fatalf("partial report returned on error: %+v", report)
	}
}

func TestEvaluateRejectsDuplicateQuestionIDs(t *testing.T) {
	root := makeEvaluationRepo(t, `{"schema_version":1,"corpus_groups":{"docs":["docs/a.md"]},"questions":[{"id":"Q1","question":"Cutler evidência","corpus_group":"docs","expected_sources":["docs/a.md"]},{"id":"Q1","question":"Cutler projeto","corpus_group":"docs","expected_sources":["docs/a.md"]}]}`)
	if _, err := Evaluate(root); err == nil || errorCode(err) != "duplicate_question_id" {
		t.Fatalf("Evaluate() error = %v; want duplicate_question_id", err)
	}
}

func TestEvaluateRejectsMalformedFixture(t *testing.T) {
	root := makeEvaluationRepo(t, "not-json")
	if _, err := Evaluate(root); err == nil || errorCode(err) != "fixture_invalid" {
		t.Fatalf("Evaluate() error = %v; want fixture_invalid", err)
	}
}

func TestEvaluateReturnsNoPartialReportWhenSearchFails(t *testing.T) {
	root := makeEvaluationRepo(t, `{"schema_version":1,"corpus_groups":{"docs":["docs/a.md"]},"questions":[{"id":"Q1","question":"Cutler evidência","corpus_group":"docs","expected_sources":["docs/a.md"]},{"id":"Q2","question":"qual de","corpus_group":"docs","expected_sources":["docs/a.md"]}]}`)

	report, err := Evaluate(root)
	if err == nil || errorCode(err) != "search_failed" {
		t.Fatalf("Evaluate() error = %v; want search_failed", err)
	}
	if !reflect.DeepEqual(report, Report{}) {
		t.Fatalf("partial report returned on error: %+v", report)
	}
}

func TestEvaluateRejectsDriveQualifiedOrTraversingSources(t *testing.T) {
	cases := []struct {
		name   string
		source string
	}{
		{name: "drive_relative", source: "C:outside.md"},
		{name: "normalized_drive_relative", source: "./C:outside.md"},
		{name: "drive_absolute_slashes", source: "C:/outside.md"},
		{name: "parent_traversal", source: "../outside.md"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			root := makeEvaluationRepo(t, fixtureWithSource(t, testCase.source))

			report, err := Evaluate(root)
			if err == nil || errorCode(err) != "expected_source_invalid" {
				t.Fatalf("Evaluate() error = %v; want expected_source_invalid", err)
			}
			if !reflect.DeepEqual(report, Report{}) {
				t.Fatalf("invalid fixture returned a report: %+v", report)
			}
			encoded, err := json.Marshal(report)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(encoded), root) {
				t.Fatal("invalid fixture error report contains an absolute path")
			}
		})
	}
}

func TestEvaluateJSONIsStableAndContainsNoAbsolutePaths(t *testing.T) {
	report, err := Evaluate(repositoryRoot(t))
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	first, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	second, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatal("JSON output changed between identical marshals")
	}
	if strings.Contains(string(first), repositoryRoot(t)) || strings.Contains(string(first), `A:\`) {
		t.Fatal("JSON output contains an absolute path")
	}
	if strings.Contains(string(first), `"score"`) || strings.Contains(string(first), `"confidence"`) {
		t.Fatal("report must not imply lexical score is confidence")
	}
}

func makeEvaluationRepo(t *testing.T, fixture string) string {
	t.Helper()
	root := t.TempDir()
	writeEvaluationFile(t, root, "docs/a.md", "# Cutler\n\nCutler apresenta evidência rastreável do projeto.\n")
	writeEvaluationFile(t, root, "cutler/docs/plan/fixtures/cutler-project-intelligence-v1.json", fixture)
	return root
}

func writeEvaluationFile(t *testing.T, root, relative, content string) {
	t.Helper()
	filePath := filepath.Join(root, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(filePath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filePath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func fixtureWithSource(t *testing.T, source string) string {
	t.Helper()
	fixture := map[string]any{
		"schema_version": 1,
		"corpus_groups":  map[string][]string{"docs": {source}},
		"questions": []map[string]any{{
			"id": "Q1", "question": "Cutler evidência", "corpus_group": "docs", "expected_sources": []string{source},
		}},
	}
	encoded, err := json.Marshal(fixture)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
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

func errorCode(err error) string {
	var typed *Error
	if errors.As(err, &typed) {
		return typed.Code
	}
	return ""
}
