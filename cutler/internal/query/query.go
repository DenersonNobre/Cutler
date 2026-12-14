package query

import (
	"strings"
	"unicode"

	"cutler.local/cutler/internal/knowledge"
)

// QueryStatus is the epistemic outcome of a query.
type QueryStatus string

const (
	StatusOK  QueryStatus = "ok"
	StatusGap QueryStatus = "gap"
)

const ErrCodeInvalidQuery = "invalid_query"

// Error describes an expected query validation failure.
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

// QueryResponse separates retrieved knowledge by epistemic status.
type QueryResponse struct {
	Status      QueryStatus
	Answer      string
	Confirmed   []knowledge.KnowledgeItem
	Inferred    []knowledge.KnowledgeItem
	Conflicting []knowledge.KnowledgeItem
	Stale       []knowledge.KnowledgeItem
	Err         error
}

// Total returns the number of relevant knowledge items in the response.
func (r QueryResponse) Total() int {
	return len(r.Confirmed) + len(r.Inferred) + len(r.Conflicting) + len(r.Stale)
}

// AnswerQuery retrieves matching items from one project and preserves their evidence.
func AnswerQuery(projectID string, items []knowledge.KnowledgeItem, question string) QueryResponse {
	terms := tokenize(question)
	if len(terms) == 0 {
		return QueryResponse{Status: StatusGap, Err: &Error{Code: ErrCodeInvalidQuery, Message: "question must contain at least one searchable term"}}
	}

	response := QueryResponse{
		Confirmed:   make([]knowledge.KnowledgeItem, 0),
		Inferred:    make([]knowledge.KnowledgeItem, 0),
		Conflicting: make([]knowledge.KnowledgeItem, 0),
		Stale:       make([]knowledge.KnowledgeItem, 0),
	}
	for _, item := range items {
		if item.ProjectID != projectID || !matchesAny(item.Content, terms) {
			continue
		}
		switch item.Status {
		case knowledge.Confirmed:
			response.Confirmed = append(response.Confirmed, item)
		case knowledge.Inferred:
			response.Inferred = append(response.Inferred, item)
		case knowledge.Conflicting:
			response.Conflicting = append(response.Conflicting, item)
		case knowledge.Stale:
			response.Stale = append(response.Stale, item)
		}
	}
	if response.Total() == 0 {
		response.Status = StatusGap
		return response
	}
	response.Status = StatusOK
	return response
}

func tokenize(value string) map[string]struct{} {
	terms := make(map[string]struct{})
	var current strings.Builder
	flush := func() {
		if current.Len() == 0 {
			return
		}
		terms[strings.ToLower(current.String())] = struct{}{}
		current.Reset()
	}
	for _, char := range value {
		if unicode.IsLetter(char) || unicode.IsDigit(char) {
			current.WriteRune(char)
			continue
		}
		flush()
	}
	flush()
	return terms
}

func matchesAny(content string, terms map[string]struct{}) bool {
	for term := range tokenize(content) {
		if _, found := terms[term]; found {
			return true
		}
	}
	return false
}
