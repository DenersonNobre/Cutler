package search

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

const (
	fixturePath     = "cutler/docs/plan/fixtures/cutler-project-intelligence-v1.json"
	maxSourceSize   = 1 << 20
	maxSnippetLines = 12
)

var stopWords = map[string]struct{}{
	"a": {}, "ao": {}, "aos": {}, "as": {}, "com": {}, "como": {}, "da": {}, "das": {},
	"de": {}, "do": {}, "dos": {}, "e": {}, "em": {}, "essa": {}, "esse": {}, "esta": {},
	"este": {}, "foi": {}, "is": {}, "na": {}, "nas": {}, "no": {}, "nos": {}, "o": {},
	"of": {}, "on": {}, "or": {}, "os": {}, "para": {}, "por": {}, "qual": {}, "quais": {},
	"que": {}, "the": {}, "um": {}, "uma": {}, "what": {}, "which": {}, "with": {},
}

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Message }

type Response struct {
	Query   string   `json:"query"`
	Group   string   `json:"group"`
	Results []Result `json:"results"`
	Status  string   `json:"status"`
}

type Result struct {
	Path         string   `json:"path"`
	StartLine    int      `json:"start_line"`
	EndLine      int      `json:"end_line"`
	Text         string   `json:"text"`
	MatchedTerms []string `json:"terms"`
	Score        int      `json:"score"`
}

type fixture struct {
	Groups map[string][]string `json:"corpus_groups"`
}

func Search(repoRoot, group, query string, limit int) (Response, error) {
	if limit < 1 || limit > 10 {
		return Response{}, fail("invalid_limit", "limit must be between 1 and 10")
	}
	queryTerms := tokenizeQuery(query)
	if len(queryTerms) == 0 {
		return Response{}, fail("invalid_query", "query must contain at least one non-stopword term")
	}
	root, err := os.OpenRoot(repoRoot)
	if err != nil {
		return Response{}, fail("repo_unavailable", "repository root cannot be opened")
	}
	defer root.Close()
	fixtureBytes, err := readBounded(root, fixturePath, 2<<20)
	if err != nil {
		return Response{}, fail("fixture_unavailable", "allowlist fixture cannot be read")
	}
	var config fixture
	if err := json.Unmarshal(fixtureBytes, &config); err != nil {
		return Response{}, fail("fixture_invalid", "allowlist fixture is invalid")
	}
	sources, exists := config.Groups[group]
	if !exists {
		return Response{}, fail("group_not_found", "corpus group is not allowlisted")
	}
	if len(sources) == 0 {
		return Response{}, fail("group_empty", "corpus group has no sources")
	}
	sourceContents := make([]sourceContent, 0, len(sources))
	for _, source := range sources {
		relative, err := cleanSourcePath(source)
		if err != nil {
			return Response{}, err
		}
		if err := validateResolvedPath(root.Name(), relative); err != nil {
			return Response{}, err
		}
		data, err := readBounded(root, filepath.FromSlash(relative), maxSourceSize)
		if err != nil {
			var searchErr *Error
			if errors.As(err, &searchErr) {
				return Response{}, err
			}
			return Response{}, fail("source_unavailable", "allowlisted source cannot be read")
		}
		sourceContents = append(sourceContents, sourceContent{path: relative, text: string(data)})
	}
	weights := queryWeights(queryTerms, sourceContents)
	results := make([]Result, 0)
	for _, source := range sourceContents {
		results = append(results, matchingSections(source.path, source.text, queryTerms, weights)...)
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].Score != results[j].Score {
			return results[i].Score > results[j].Score
		}
		if results[i].Path != results[j].Path {
			return results[i].Path < results[j].Path
		}
		return results[i].StartLine < results[j].StartLine
	})
	results = topSources(results, limit)
	status := "ok"
	if len(results) == 0 {
		status = "no_results"
	}
	return Response{Query: query, Group: group, Results: results, Status: status}, nil
}

func validateResolvedPath(root, relative string) error {
	rootPath, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fail("repo_unavailable", "repository root cannot be resolved")
	}
	resolved, err := filepath.EvalSymlinks(filepath.Join(rootPath, filepath.FromSlash(relative)))
	if err != nil {
		return nil
	}
	rel, err := filepath.Rel(rootPath, resolved)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return fail("source_path_invalid", "source resolves outside repository root")
	}
	return nil
}

func cleanSourcePath(source string) (string, error) {
	if source == "" || strings.Contains(source, "\\") || path.IsAbs(source) || filepath.IsAbs(source) {
		return "", fail("source_path_invalid", "allowlisted source path must be relative")
	}
	clean := path.Clean(source)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fail("source_path_invalid", "allowlisted source path escapes repository root")
	}
	return clean, nil
}

func readBounded(root *os.Root, name string, max int64) ([]byte, error) {
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fail("source_path_invalid", "source must be a regular file")
	}
	if info.Size() > max {
		return nil, fail("source_too_large", fmt.Sprintf("source exceeds %d bytes", max))
	}
	data, err := io.ReadAll(io.LimitReader(file, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > max {
		return nil, fail("source_too_large", fmt.Sprintf("source exceeds %d bytes", max))
	}
	return data, nil
}

func tokenize(value string) map[string]struct{} {
	terms := make(map[string]struct{})
	var current strings.Builder
	flush := func() {
		if current.Len() > 0 {
			terms[strings.ToLower(current.String())] = struct{}{}
			current.Reset()
		}
	}
	for _, char := range value {
		if unicode.IsLetter(char) || unicode.IsDigit(char) {
			current.WriteRune(char)
		} else {
			flush()
		}
	}
	flush()
	return terms
}

func tokenizeQuery(value string) map[string]struct{} {
	terms := tokenize(value)
	for term := range terms {
		if _, ignored := stopWords[term]; ignored {
			delete(terms, term)
		}
	}
	return terms
}

type sourceContent struct {
	path string
	text string
}

func queryWeights(query map[string]struct{}, sources []sourceContent) map[string]int {
	frequencies := make(map[string]int, len(query))
	sectionCount := 0
	for _, source := range sources {
		sourceSectionCount, sourceFrequencies := countSourceFrequencies(query, source.text)
		sectionCount += sourceSectionCount
		addFrequencies(frequencies, sourceFrequencies)
	}
	weights := make(map[string]int, len(query))
	for term := range query {
		frequency := frequencies[term]
		weights[term] = 1000 + int(math.Round(float64(sectionCount-frequency)*1000/float64(sectionCount)))
	}
	return weights
}

func countSourceFrequencies(query map[string]struct{}, content string) (int, map[string]int) {
	lines := strings.Split(content, "\n")
	sections := splitSections(lines)
	frequencies := make(map[string]int, len(query))
	for _, section := range sections {
		sectionText := strings.Join(lines[section.start:section.end+1], "\n")
		addFrequencies(frequencies, matchingQueryFrequencies(query, sectionText))
	}
	return len(sections), frequencies
}

func matchingQueryFrequencies(query map[string]struct{}, content string) map[string]int {
	contentTerms := tokenize(content)
	frequencies := make(map[string]int, len(query))
	for term := range query {
		if _, exists := contentTerms[term]; exists {
			frequencies[term] = 1
		}
	}
	return frequencies
}

func addFrequencies(destination, addition map[string]int) {
	for term, frequency := range addition {
		destination[term] += frequency
	}
}

func topSources(results []Result, limit int) []Result {
	selected := make([]Result, 0, limit)
	seenPaths := make(map[string]struct{}, limit)
	for _, result := range results {
		if _, seen := seenPaths[result.Path]; seen {
			continue
		}
		seenPaths[result.Path] = struct{}{}
		selected = append(selected, result)
		if len(selected) == limit {
			return selected
		}
	}
	return selected
}

func matchingSections(relative, content string, query map[string]struct{}, weights map[string]int) []Result {
	lines := strings.Split(content, "\n")
	results := make([]Result, 0)
	for _, section := range splitSections(lines) {
		result, exists := sectionResult(relative, lines, section, query, weights)
		if exists {
			results = append(results, result)
		}
	}
	return results
}

type lineRange struct {
	start int
	end   int
}

func splitSections(lines []string) []lineRange {
	sections := make([]lineRange, 0)
	start := 0
	for index, line := range lines {
		if !isMarkdownHeading(line) || index == start {
			continue
		}
		sections = append(sections, trimRange(lines, lineRange{start: start, end: index - 1}))
		start = index
	}
	sections = append(sections, trimRange(lines, lineRange{start: start, end: len(lines) - 1}))
	return sections
}

func isMarkdownHeading(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || trimmed[0] != '#' {
		return false
	}
	index := 0
	for index < len(trimmed) && trimmed[index] == '#' {
		index++
	}
	return index <= 6 && index < len(trimmed) && trimmed[index] == ' '
}

func trimRange(lines []string, section lineRange) lineRange {
	for section.start <= section.end && strings.TrimSpace(lines[section.start]) == "" {
		section.start++
	}
	for section.end >= section.start && strings.TrimSpace(lines[section.end]) == "" {
		section.end--
	}
	return section
}

func sectionResult(relative string, lines []string, section lineRange, query map[string]struct{}, weights map[string]int) (Result, bool) {
	if section.start > section.end {
		return Result{}, false
	}
	selected := bestWindow(lines, section, query, weights)
	text := strings.Join(lines[selected.start:selected.end+1], "\n")
	found := matchingTerms(text, query)
	if len(found) == 0 {
		return Result{}, false
	}
	return Result{
		Path: relative, StartLine: selected.start + 1, EndLine: selected.end + 1,
		Text: text, MatchedTerms: found, Score: termScore(found, weights),
	}, true
}

func bestWindow(lines []string, section lineRange, query map[string]struct{}, weights map[string]int) lineRange {
	sectionLength := section.end - section.start + 1
	windowSize := min(sectionLength, maxSnippetLines)
	best := lineRange{start: section.start, end: section.start + windowSize - 1}
	bestScore := -1
	for start := section.start; start+windowSize-1 <= section.end; start++ {
		window := lineRange{start: start, end: start + windowSize - 1}
		text := strings.Join(lines[window.start:window.end+1], "\n")
		score := termScore(matchingTerms(text, query), weights)
		if score > bestScore {
			best, bestScore = window, score
		}
	}
	return best
}

func matchingTerms(text string, query map[string]struct{}) []string {
	found := make([]string, 0)
	for term := range tokenize(text) {
		if _, exists := query[term]; exists {
			found = append(found, term)
		}
	}
	sort.Strings(found)
	return found
}

func termScore(terms []string, weights map[string]int) int {
	score := 0
	for _, term := range terms {
		score += weights[term]
	}
	return score
}

func fail(code, message string) *Error { return &Error{Code: code, Message: message} }
