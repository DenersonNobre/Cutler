package query

import (
	"strings"
	"testing"

	"cutler.local/cutler/internal/knowledge"
)

func TestFormatResponseConfidenceAndSupportedSummary(t *testing.T) {
	resp := QueryResponse{Status: "ok", Confirmed: []knowledge.KnowledgeItem{{Content: "TTL is 30 days", Evidence: []knowledge.Evidence{{Path: "docs/cache.md", StartLine: 4, EndLine: 6}}}}}
	got := FormatResponse(resp)
	if got.Confidence != "high" {
		t.Fatalf("Confidence = %q, want high", got.Confidence)
	}
	if !strings.Contains(got.Summary, "TTL is 30 days") || !strings.Contains(got.Summary, "docs/cache.md:4-6") {
		t.Fatalf("Summary = %q, missing supported claim/evidence", got.Summary)
	}
}

func TestFormatResponseClassifiesUncertaintyAndWarnings(t *testing.T) {
	item := knowledge.KnowledgeItem{Content: "TTL is 30 days", Evidence: []knowledge.Evidence{{Path: "docs/cache.md", StartLine: 4, EndLine: 6}}}
	tests := []struct {
		name string
		resp QueryResponse
		want Confidence
	}{
		{"inferred", QueryResponse{Status: "ok", Inferred: []knowledge.KnowledgeItem{item}}, "medium"},
		{"stale", QueryResponse{Status: "ok", Stale: []knowledge.KnowledgeItem{item}}, "medium"},
		{"conflict", QueryResponse{Status: "ok", Conflicting: []knowledge.KnowledgeItem{item}}, "low"},
		{"gap", QueryResponse{Status: "gap"}, "low"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := FormatResponse(test.resp)
			if got.Confidence != test.want {
				t.Errorf("Confidence = %q, want %q", got.Confidence, test.want)
			}
			if test.name == "gap" && (!strings.Contains(strings.ToLower(got.Summary), "insuf") || strings.Contains(got.Summary, "TTL")) {
				t.Errorf("gap Summary = %q, want explicit insufficiency without an invented answer", got.Summary)
			}
			if (test.name == "stale" || test.name == "conflict") && len(got.Warnings) == 0 {
				t.Errorf("Warnings = %v, want explicit status warning", got.Warnings)
			}
		})
	}
}
