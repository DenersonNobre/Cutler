package evaluation

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"cutler.local/cutler/internal/search"
)

const (
	fixturePath    = "cutler/docs/plan/fixtures/cutler-project-intelligence-v1.json"
	maxFixtureSize = 2 << 20
	resultLimit    = 3
)

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Message }

type Report struct {
	Fixture   string           `json:"fixture"`
	Questions []QuestionResult `json:"questions"`
}

type QuestionResult struct {
	ID                   string     `json:"id"`
	Question             string     `json:"question"`
	CorpusGroup          string     `json:"corpus_group"`
	ExpectedSourcePaths  []string   `json:"expected_source_paths"`
	RetrievedSourcePaths []string   `json:"retrieved_source_paths"`
	Results              []Evidence `json:"results"`
}

type Evidence struct {
	Path         string   `json:"path"`
	StartLine    int      `json:"start_line"`
	EndLine      int      `json:"end_line"`
	Text         string   `json:"text"`
	MatchedTerms []string `json:"terms"`
}

type fixture struct {
	SchemaVersion int                 `json:"schema_version"`
	Groups        map[string][]string `json:"corpus_groups"`
	Questions     []question          `json:"questions"`
}

type question struct {
	ID              string   `json:"id"`
	Question        string   `json:"question"`
	CorpusGroup     string   `json:"corpus_group"`
	ExpectedSources []string `json:"expected_sources"`
}

func Evaluate(repoRoot string) (Report, error) {
	config, err := readFixture(repoRoot)
	if err != nil {
		return Report{}, err
	}
	questions, err := validateQuestions(config)
	if err != nil {
		return Report{}, err
	}
	report := Report{Fixture: fixturePath, Questions: make([]QuestionResult, 0, len(questions))}
	for _, item := range questions {
		questionResult, err := evaluateQuestion(repoRoot, item)
		if err != nil {
			return Report{}, err
		}
		report.Questions = append(report.Questions, questionResult)
	}
	return report, nil
}

func evaluateQuestion(repoRoot string, item question) (QuestionResult, error) {
	response, err := search.Search(repoRoot, item.CorpusGroup, item.Question, resultLimit)
	if err != nil {
		return QuestionResult{}, fail("search_failed", "fixture question could not be searched")
	}
	retrievedPaths := make([]string, 0, len(response.Results))
	evidence := make([]Evidence, 0, len(response.Results))
	for _, result := range response.Results {
		retrievedPaths = append(retrievedPaths, result.Path)
		evidence = append(evidence, Evidence{
			Path: result.Path, StartLine: result.StartLine, EndLine: result.EndLine,
			Text: result.Text, MatchedTerms: append([]string{}, result.MatchedTerms...),
		})
	}
	return QuestionResult{
		ID: item.ID, Question: item.Question, CorpusGroup: item.CorpusGroup,
		ExpectedSourcePaths:  item.ExpectedSources,
		RetrievedSourcePaths: retrievedPaths, Results: evidence,
	}, nil
}

func readFixture(repoRoot string) (fixture, error) {
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return fixture{}, fail("repo_unavailable", "repository root cannot be opened")
	}
	defer root.Close()
	file, err := root.Open(filepath.FromSlash(fixturePath))
	if err != nil {
		return fixture{}, fail("fixture_unavailable", "evaluation fixture cannot be read")
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxFixtureSize {
		return fixture{}, fail("fixture_invalid", "evaluation fixture is not a bounded regular file")
	}
	data, err := io.ReadAll(io.LimitReader(file, maxFixtureSize+1))
	if err != nil || len(data) > maxFixtureSize {
		return fixture{}, fail("fixture_invalid", "evaluation fixture is not a bounded regular file")
	}
	var config fixture
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&config); err != nil {
		return fixture{}, fail("fixture_invalid", "evaluation fixture contains invalid JSON")
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return fixture{}, fail("fixture_invalid", "evaluation fixture contains trailing data")
	}
	if config.SchemaVersion != 1 || config.Groups == nil || len(config.Questions) == 0 {
		return fixture{}, fail("fixture_invalid", "evaluation fixture is incomplete or unsupported")
	}
	return config, nil
}

func validateQuestions(config fixture) ([]question, error) {
	seenIDs := make(map[string]struct{}, len(config.Questions))
	questions := make([]question, len(config.Questions))
	for index, item := range config.Questions {
		id := strings.TrimSpace(item.ID)
		prompt := strings.TrimSpace(item.Question)
		group := strings.TrimSpace(item.CorpusGroup)
		if id == "" || prompt == "" || group == "" || len(item.ExpectedSources) == 0 {
			return nil, fail("question_invalid", "every question requires an id, prompt, group, and expected source")
		}
		if _, exists := seenIDs[id]; exists {
			return nil, fail("duplicate_question_id", "question identifiers must be unique")
		}
		seenIDs[id] = struct{}{}
		allowed, exists := config.Groups[group]
		if !exists || len(allowed) == 0 {
			return nil, fail("group_not_allowlisted", "question group is not allowlisted")
		}
		expected, err := validateExpectedSources(item.ExpectedSources, allowed)
		if err != nil {
			return nil, err
		}
		item.ID, item.Question, item.CorpusGroup, item.ExpectedSources = id, prompt, group, expected
		questions[index] = item
	}
	return questions, nil
}

func validateExpectedSources(expectedSources, allowedSources []string) ([]string, error) {
	allowed := make(map[string]struct{}, len(allowedSources))
	for _, source := range allowedSources {
		normalized, err := cleanSourcePath(source)
		if err != nil {
			return nil, err
		}
		allowed[normalized] = struct{}{}
	}
	normalized := make([]string, 0, len(expectedSources))
	seen := make(map[string]struct{}, len(expectedSources))
	for _, source := range expectedSources {
		cleaned, err := cleanSourcePath(source)
		if err != nil {
			return nil, err
		}
		if _, exists := allowed[cleaned]; !exists {
			return nil, fail("expected_source_not_allowlisted", "expected source is outside the question corpus group")
		}
		if _, exists := seen[cleaned]; exists {
			continue
		}
		seen[cleaned] = struct{}{}
		normalized = append(normalized, cleaned)
	}
	return normalized, nil
}

func cleanSourcePath(source string) (string, error) {
	file := strings.SplitN(source, "#", 2)[0]
	if file == "" || strings.Contains(file, "\\") {
		return "", fail("expected_source_invalid", "expected source path must be relative")
	}
	cleaned := path.Clean(file)
	if path.IsAbs(cleaned) || filepath.IsAbs(cleaned) || filepath.VolumeName(cleaned) != "" || hasWindowsDrivePrefix(cleaned) {
		return "", fail("expected_source_invalid", "expected source path must be relative")
	}
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", fail("expected_source_invalid", "expected source path escapes repository root")
	}
	return cleaned, nil
}

func hasWindowsDrivePrefix(file string) bool {
	if len(file) < 2 || file[1] != ':' {
		return false
	}
	letter := file[0]
	return (letter >= 'A' && letter <= 'Z') || (letter >= 'a' && letter <= 'z')
}

func fail(code, message string) *Error { return &Error{Code: code, Message: message} }
