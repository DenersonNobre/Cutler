package query

import (
	"errors"
	"reflect"
	"testing"

	"cutler.local/cutler/internal/knowledge"
)

func TestAnswerQueryFiltersProjectMatchesTermsAndSeparatesStatuses(t *testing.T) {
	evidence := []knowledge.Evidence{{Path: "docs/auth.md", StartLine: 4, EndLine: 6}}
	items := []knowledge.KnowledgeItem{
		{ProjectID: "p1", Category: "security", Content: "OAuth token expires quickly", Status: knowledge.Confirmed, Evidence: evidence},
		{ProjectID: "p1", Category: "security", Content: "OAuth may need refresh", Status: knowledge.Inferred, Evidence: evidence},
		{ProjectID: "p1", Category: "security", Content: "OAuth expiry is disputed", Status: knowledge.Conflicting, Evidence: evidence},
		{ProjectID: "p1", Category: "security", Content: "OAuth expiry policy is old", Status: knowledge.Stale, Evidence: evidence},
		{ProjectID: "p2", Category: "security", Content: "OAuth token is shared", Status: knowledge.Confirmed, Evidence: evidence},
		{ProjectID: "p1", Category: "billing", Content: "Invoice retention period", Status: knowledge.Confirmed, Evidence: evidence},
	}

	response := AnswerQuery("p1", items, "  OAUTH   TOKEN ")

	if response.Status != "ok" {
		t.Fatalf("Status = %q, want ok", response.Status)
	}
	if got := []int{len(response.Confirmed), len(response.Inferred), len(response.Conflicting), len(response.Stale)}; !reflect.DeepEqual(got, []int{1, 1, 1, 1}) {
		t.Fatalf("category counts = %v, want [1 1 1 1]", got)
	}
	for _, group := range [][]knowledge.KnowledgeItem{response.Confirmed, response.Inferred, response.Conflicting, response.Stale} {
		for _, item := range group {
			if item.ProjectID != "p1" {
				t.Errorf("leaked project item: %+v", item)
			}
			if !reflect.DeepEqual(item.Evidence, evidence) {
				t.Errorf("evidence = %+v, want preserved %+v", item.Evidence, evidence)
			}
		}
	}
}

func TestAnswerQueryReturnsGapForNoRelevantItems(t *testing.T) {
	items := []knowledge.KnowledgeItem{{ProjectID: "p1", Content: "Invoices are retained", Status: knowledge.Confirmed}}
	response := AnswerQuery("p1", items, "OAuth token")
	if response.Status != "gap" {
		t.Fatalf("Status = %q, want gap", response.Status)
	}
	if response.Answer != "" || response.Total() != 0 {
		t.Fatalf("gap must not invent an answer or include items: %+v", response)
	}
}

func TestAnswerQueryEmptyQuestionReturnsTypedErrorAndGap(t *testing.T) {
	response := AnswerQuery("p1", nil, " \t ")
	if response.Status != "gap" {
		t.Fatalf("Status = %q, want gap", response.Status)
	}
	var queryErr *Error
	if !errors.As(response.Err, &queryErr) || queryErr.Code != "invalid_query" {
		t.Fatalf("Err = %#v, want typed invalid_query error", response.Err)
	}
}
