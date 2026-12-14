package knowledge

import "testing"

func TestMarkStaleIfSourceChanged(t *testing.T) {
	items := []KnowledgeItem{
		{ProjectID: "project-a", Status: Confirmed, Evidence: []Evidence{{Path: "docs/spec.md"}}, SourceVersion: SourceVersion{Hash: "old"}},
		{ProjectID: "project-a", Status: Confirmed, Evidence: []Evidence{{Path: "docs/spec.md"}}, SourceVersion: SourceVersion{Hash: "new"}},
		{ProjectID: "project-b", Status: Confirmed, Evidence: []Evidence{{Path: "docs/spec.md"}}, SourceVersion: SourceVersion{Hash: "old"}},
	}
	latest := Source{ProjectID: "project-a", Path: "docs/spec.md", Version: SourceVersion{Hash: "new"}}

	got := MarkStaleIfSourceChanged(items, latest)
	if got[0].Status != Stale || got[1].Status != Confirmed || got[2].Status != Confirmed {
		t.Fatalf("statuses = %q, %q, %q; want stale, confirmed, confirmed", got[0].Status, got[1].Status, got[2].Status)
	}
	if items[0].Status != Confirmed {
		t.Fatalf("input slice was mutated: %+v", items[0])
	}
}

func TestDetectConflictsPreservesBothSidesAndEvidence(t *testing.T) {
	items := []KnowledgeItem{
		{ProjectID: "project-a", Category: "architecture", Content: "  Use PostgreSQL ", Status: Confirmed, Evidence: []Evidence{{Path: "a.md"}}},
		{ProjectID: "project-a", Category: "architecture", Content: "Use SQLite", Status: Confirmed, Evidence: []Evidence{{Path: "b.md"}}},
		{ProjectID: "project-b", Category: "architecture", Content: "Use SQLite", Status: Confirmed},
		{ProjectID: "project-a", Category: "operations", Content: "Use SQLite", Status: Confirmed},
		{ProjectID: "project-a", Content: "Use SQLite", Status: Confirmed},
	}

	got := DetectConflicts(items)
	if got[0].Status != Conflicting || got[1].Status != Conflicting {
		t.Fatalf("conflicting pair statuses = %q, %q", got[0].Status, got[1].Status)
	}
	if len(got[0].Evidence) != 1 || len(got[1].Evidence) != 1 {
		t.Fatalf("evidence was discarded: %+v, %+v", got[0].Evidence, got[1].Evidence)
	}
	for index := 2; index < len(got); index++ {
		if got[index].Status != Confirmed {
			t.Errorf("unrelated item %d status = %q, want confirmed", index, got[index].Status)
		}
	}
}
