package knowledge

import (
	"errors"
	"fmt"
)

// Extractor derives candidate knowledge items from already supplied content.
type Extractor interface {
	Extract(content []byte) ([]KnowledgeItem, error)
}

// ExtractionError reports a rejected source or an extraction failure.
type ExtractionError struct {
	Reason string
	Cause  error
}

func (e *ExtractionError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("knowledge extraction failed: %s: %v", e.Reason, e.Cause)
	}
	return "knowledge extraction failed: " + e.Reason
}

func (e *ExtractionError) Unwrap() error { return e.Cause }

// ExtractFromSource extracts only from an authorized source owned by projectID.
// It performs no filesystem access; content must be supplied by the caller.
func ExtractFromSource(extractor Extractor, projectID string, src Source, content []byte) ([]KnowledgeItem, error) {
	if !src.Authorized {
		return nil, &ExtractionError{Reason: "source is not authorized"}
	}
	if projectID == "" || src.ProjectID != projectID {
		return nil, &ExtractionError{Reason: "source belongs to a different project"}
	}
	if src.Path == "" {
		return nil, &ExtractionError{Reason: "source path is empty"}
	}
	if extractor == nil {
		return nil, &ExtractionError{Reason: "extractor is nil"}
	}

	items, err := extractor.Extract(content)
	if err != nil {
		return nil, &ExtractionError{Reason: "extractor returned an error", Cause: err}
	}

	result := make([]KnowledgeItem, len(items))
	for index, item := range items {
		item.Evidence = append([]Evidence(nil), item.Evidence...)
		valid := item.SourceVersion == src.Version && len(item.Evidence) > 0
		for _, evidence := range item.Evidence {
			if evidence.Path == "" || evidence.Path != src.Path || evidence.StartLine < 1 || evidence.EndLine < evidence.StartLine {
				valid = false
			}
		}
		if item.Status == Confirmed && !valid {
			item.Status = Inferred
		}
		result[index] = item
	}
	return result, nil
}

var _ = errors.As
