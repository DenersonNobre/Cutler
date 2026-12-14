package query

import (
	"fmt"

	"cutler.local/cutler/internal/knowledge"
)

// Confidence is the qualitative confidence level of a formatted answer.
type Confidence string

const (
	ConfidenceHigh   Confidence = "high"
	ConfidenceMedium Confidence = "medium"
	ConfidenceLow    Confidence = "low"
)

// FormattedAnswer is a user-facing summary with qualitative confidence.
type FormattedAnswer struct {
	Summary    string
	Confidence Confidence
	Warnings   []string
}

// FormatResponse summarizes only supplied knowledge and its evidence.
func FormatResponse(resp QueryResponse) FormattedAnswer {
	answer := FormattedAnswer{Confidence: confidence(resp)}
	if resp.Status == StatusGap {
		answer.Summary = "Insufficient evidence is available to answer this question."
		return answer
	}

	claims := make([]string, 0, len(resp.Confirmed)+len(resp.Inferred))
	claims = appendClaims(claims, resp.Confirmed, "")
	claims = appendClaims(claims, resp.Inferred, "Inferred: ")
	if len(claims) == 0 {
		answer.Summary = "Insufficient supported evidence is available to answer this question."
	} else {
		answer.Summary = joinClaims(claims)
	}
	answer.Warnings = appendWarnings(answer.Warnings, resp.Conflicting, "Conflicting item")
	answer.Warnings = appendWarnings(answer.Warnings, resp.Stale, "Outdated item")
	return answer
}

func confidence(resp QueryResponse) Confidence {
	if len(resp.Conflicting) > 0 || resp.Status == StatusGap {
		return ConfidenceLow
	}
	if len(resp.Inferred) > 0 || len(resp.Stale) > 0 {
		return ConfidenceMedium
	}
	if len(resp.Confirmed) > 0 {
		return ConfidenceHigh
	}
	return ConfidenceLow
}

func appendClaims(claims []string, items []knowledge.KnowledgeItem, prefix string) []string {
	for _, item := range items {
		claim := prefix + item.Content
		for _, evidence := range item.Evidence {
			if evidence.Path != "" && evidence.StartLine > 0 && evidence.EndLine >= evidence.StartLine {
				claim += fmt.Sprintf(" [%s:%d-%d]", evidence.Path, evidence.StartLine, evidence.EndLine)
			}
		}
		claims = append(claims, claim)
	}
	return claims
}

func appendWarnings(warnings []string, items []knowledge.KnowledgeItem, label string) []string {
	for _, item := range items {
		warning := label
		if item.Content != "" {
			warning += ": " + item.Content
		}
		for _, evidence := range item.Evidence {
			if evidence.Path != "" && evidence.StartLine > 0 && evidence.EndLine >= evidence.StartLine {
				warning += fmt.Sprintf(" [%s:%d-%d]", evidence.Path, evidence.StartLine, evidence.EndLine)
			}
		}
		warnings = append(warnings, warning)
	}
	return warnings
}

func joinClaims(claims []string) string {
	result := claims[0]
	for _, claim := range claims[1:] {
		result += "\n" + claim
	}
	return result
}
