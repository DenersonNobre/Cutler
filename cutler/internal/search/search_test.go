package search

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

const (
	fixtureRelativePath = "cutler/docs/plan/fixtures/cutler-project-intelligence-v1.json"
	maxSourceBytes      = 1 << 20
)

func TestSearchRanksLinesAndReturnsContext(t *testing.T) {
	root := newSearchRepo(t, map[string]string{
		"docs/a.md": "antes\nCutler projeto local\nmeio\nresposta com evidência\nfim\n",
		"docs/b.md": "CUTLER e projeto\n",
	})

	response, err := Search(root, "product_docs", "cutler projeto", 3)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if response.Status != "ok" || len(response.Results) != 2 {
		t.Fatalf("status/results = %q/%d; want ok/2", response.Status, len(response.Results))
	}
	if response.Results[0].Path != "docs/a.md" || response.Results[0].StartLine != 1 || response.Results[0].EndLine != 5 {
		t.Fatalf("first result = %+v", response.Results[0])
	}
	if !reflect.DeepEqual(response.Results[0].MatchedTerms, []string{"cutler", "projeto"}) {
		t.Fatalf("matched terms = %#v", response.Results[0].MatchedTerms)
	}
	if response.Results[1].Path != "docs/b.md" {
		t.Fatalf("tie order = %#v", response.Results)
	}
}

func TestSearchPrioritizesDiscriminativeTermsOverPortugueseStopWords(t *testing.T) {
	root := newSearchRepo(t, map[string]string{
		"docs/a-general.md": "Cutler do projeto registra decisões.\n",
		"docs/b-general.md": "Cutler organiza o estado do trabalho.\n",
		"docs/z-license.md": "Cutler registra a licença pendente.\n",
	})

	response, err := Search(root, "product_docs", "Qual licença do Cutler?", 1)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(response.Results) != 1 || response.Results[0].Path != "docs/z-license.md" {
		t.Fatalf("top result = %#v; want docs/z-license.md", response.Results)
	}
}

func TestSearchKeepsPolicyBulletsInOneSectionResult(t *testing.T) {
	root := newSearchRepo(t, map[string]string{
		"README.md": "# Repository\n\n## Branches and releases\n- develop is the integration branch\n- temporary branches receive review\n- main contains official versions\n- urgent fixes start from the latest release\n- private push is a checkpoint, not public publication\n\n## Next section\nOther policy.\n",
	})

	response, err := Search(root, "product_docs", "branches releases main", 1)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(response.Results) != 1 {
		t.Fatalf("result count = %d; want 1", len(response.Results))
	}
	result := response.Results[0]
	if !strings.Contains(result.Text, "private push is a checkpoint, not public publication") {
		t.Fatalf("result text omits later policy bullet: %q", result.Text)
	}
	if result.StartLine != 3 || result.EndLine != 8 {
		t.Fatalf("result lines = %d-%d; want 3-8", result.StartLine, result.EndLine)
	}
}

func TestSearchReturnsFixtureExpectedSourceFilesInTopThree(t *testing.T) {
	root := repositoryRoot(t)
	fixture := readSearchFixture(t, root)
	for _, question := range fixture.Questions {
		assertFixtureQuestionSources(t, root, question)
	}
}

type searchFixture struct {
	Questions []searchFixtureQuestion `json:"questions"`
}

type searchFixtureQuestion struct {
	ID              string   `json:"id"`
	Question        string   `json:"question"`
	CorpusGroup     string   `json:"corpus_group"`
	ExpectedSources []string `json:"expected_sources"`
}

func readSearchFixture(t *testing.T, root string) searchFixture {
	t.Helper()
	fixturePath := filepath.Join(root, filepath.FromSlash(fixtureRelativePath))
	fixtureBytes, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var fixture searchFixture
	if err := json.Unmarshal(fixtureBytes, &fixture); err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	return fixture
}

func assertFixtureQuestionSources(t *testing.T, root string, question searchFixtureQuestion) {
	t.Helper()
	t.Run(question.ID, func(t *testing.T) {
		response, err := Search(root, question.CorpusGroup, question.Question, 3)
		if err != nil {
			t.Fatalf("Search() error = %v", err)
		}
		assertExpectedSources(t, question.ExpectedSources, resultPaths(response.Results), response.Results)
	})
}

func resultPaths(results []Result) map[string]struct{} {
	paths := make(map[string]struct{}, len(results))
	for _, result := range results {
		paths[result.Path] = struct{}{}
	}
	return paths
}

func assertExpectedSources(t *testing.T, expectedSources []string, actualPaths map[string]struct{}, results []Result) {
	t.Helper()
	for _, expectedSource := range expectedSources {
		expectedFile := strings.SplitN(expectedSource, "#", 2)[0]
		if _, found := actualPaths[expectedFile]; !found {
			t.Errorf("expected source file %q absent from top 3; got %v", expectedFile, results)
		}
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller could not locate test source")
	}
	starts := []string{filepath.Dir(sourceFile)}
	if workingDirectory, err := os.Getwd(); err == nil {
		starts = append(starts, workingDirectory)
	}
	for _, start := range starts {
		if root, found := findRepositoryRoot(start); found {
			return root
		}
	}
	t.Fatal("repository root with project fixture not found")
	return ""
}

func findRepositoryRoot(start string) (string, bool) {
	for current := start; ; current = filepath.Dir(current) {
		fixture := filepath.Join(current, filepath.FromSlash(fixtureRelativePath))
		if _, err := os.Stat(fixture); err == nil {
			return current, true
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", false
		}
	}
}

func TestSearchUnicodeAndNoResults(t *testing.T) {
	root := newSearchRepo(t, map[string]string{"docs/a.md": "Cutleria inteligência\n"})
	response, err := Search(root, "product_docs", "CUTLERIA INTELIGÊNCIA", 3)
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}
	if len(response.Results) != 1 || response.Results[0].StartLine != 1 {
		t.Fatalf("unicode match results = %#v", response.Results)
	}

	response, err = Search(root, "product_docs", "inexistente", 3)
	if err != nil {
		t.Fatalf("Search() no results error = %v", err)
	}
	if response.Status != "no_results" || len(response.Results) != 0 {
		t.Fatalf("no results response = %+v", response)
	}
}

func TestSearchRejectsInvalidGroupAndLimit(t *testing.T) {
	root := newSearchRepo(t, map[string]string{"docs/a.md": "conteúdo\n"})
	if _, err := Search(root, "unknown", "conteúdo", 3); !hasCode(err, "group_not_found") {
		t.Fatalf("unknown group error = %v", err)
	}
	if _, err := Search(root, "product_docs", "conteúdo", 0); !hasCode(err, "invalid_limit") {
		t.Fatalf("invalid limit error = %v", err)
	}
}

func TestSearchRejectsEscapingSourceAndOversizedSource(t *testing.T) {
	root := newSearchRepo(t, map[string]string{})
	writeFixture(t, root, map[string][]string{"product_docs": {"../outside.md"}})
	outside := filepath.Join(filepath.Dir(root), "outside.md")
	if err := os.WriteFile(outside, []byte("secreto\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Search(root, "product_docs", "secreto", 3); !hasCode(err, "source_path_invalid") {
		t.Fatalf("escaping source error = %v", err)
	}

	largeRoot := newSearchRepo(t, map[string]string{"docs/large.md": strings.Repeat("oversizeword", maxSourceBytes+1)})
	if _, err := Search(largeRoot, "product_docs", "oversizeword", 3); !hasCode(err, "source_too_large") {
		t.Fatalf("oversized source error = %v", err)
	}
}

func TestSearchRejectsSymlinkEscape(t *testing.T) {
	root := newSearchRepo(t, map[string]string{})
	outside := filepath.Join(filepath.Dir(root), "outside-symlink.md")
	if err := os.WriteFile(outside, []byte("secreto\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "docs", "escape.md")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	writeFixture(t, root, map[string][]string{"product_docs": {"docs/escape.md"}})
	if _, err := Search(root, "product_docs", "secreto", 3); !hasCode(err, "source_path_invalid") {
		t.Fatalf("symlink escape error = %v", err)
	}
}

func newSearchRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for relative, content := range files {
		path := filepath.Join(root, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeFixture(t, root, map[string][]string{"product_docs": fileKeys(files)})
	return root
}

func writeFixture(t *testing.T, root string, groups map[string][]string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(fixtureRelativePath))
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	var body strings.Builder
	body.WriteString(`{"corpus_groups":{`)
	firstGroup := true
	for name, paths := range groups {
		if !firstGroup {
			body.WriteByte(',')
		}
		firstGroup = false
		body.WriteString(`"` + name + `":[`)
		for index, item := range paths {
			if index > 0 {
				body.WriteByte(',')
			}
			body.WriteString(`"` + item + `"`)
		}
		body.WriteByte(']')
	}
	body.WriteString(`}}`)
	if err := os.WriteFile(path, []byte(body.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}

func fileKeys(files map[string]string) []string {
	keys := make([]string, 0, len(files))
	for key := range files {
		keys = append(keys, key)
	}
	return keys
}

func hasCode(err error, code string) bool {
	if err == nil {
		return false
	}
	var searchErr *Error
	return errors.As(err, &searchErr) && searchErr.Code == code
}
