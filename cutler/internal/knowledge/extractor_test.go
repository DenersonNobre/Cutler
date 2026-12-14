package knowledge

import (
	"errors"
	"testing"
	"time"
)

type stubExtractor struct {
	items []KnowledgeItem
	err   error
	calls int
}

func (s *stubExtractor) Extract(_ []byte) ([]KnowledgeItem, error) {
	s.calls++
	return s.items, s.err
}

func validSource() Source {
	return Source{
		ProjectID:  "project-a",
		Path:       "docs/architecture.md",
		Authorized: true,
		Version:    SourceVersion{Hash: "sha256:abc", ObservedAt: time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)},
	}
}

func candidate(status Status) KnowledgeItem {
	return KnowledgeItem{
		Content:       "A afirmação sustentada",
		Status:        status,
		Evidence:      []Evidence{{Path: "docs/architecture.md", StartLine: 3, EndLine: 5}},
		SourceVersion: SourceVersion{Hash: "sha256:abc", ObservedAt: time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)},
	}
}

func TestStatusValues(t *testing.T) {
	if Confirmed != "confirmed" || Inferred != "inferred" || Conflicting != "conflicting" || Stale != "stale" {
		t.Fatalf("unexpected status constants: %q %q %q %q", Confirmed, Inferred, Conflicting, Stale)
	}
}

func TestExtractFromSourcePreservesProvenance(t *testing.T) {
	src := validSource()
	extractor := &stubExtractor{items: []KnowledgeItem{candidate(Confirmed)}}
	items, err := ExtractFromSource(extractor, "project-a", src, []byte("content"))
	if err != nil || len(items) != 1 {
		t.Fatalf("ExtractFromSource() = %v, %v; want one item", items, err)
	}
	item := items[0]
	if item.Status != Confirmed || len(item.Evidence) == 0 {
		t.Fatalf("item lacks confirmed evidence: %+v", item)
	}
	for _, evidence := range item.Evidence {
		if evidence.Path == "" || evidence.Path != src.Path || evidence.StartLine < 1 || evidence.EndLine < evidence.StartLine {
			t.Errorf("invalid or divergent provenance: %+v", evidence)
		}
	}
	if item.SourceVersion != src.Version {
		t.Errorf("SourceVersion = %+v, want %+v", item.SourceVersion, src.Version)
	}
}

func TestInvalidProvenanceCannotBeConfirmed(t *testing.T) {
	tests := map[string]func(*KnowledgeItem){
		"no evidence":       func(item *KnowledgeItem) { item.Evidence = nil },
		"line below one":    func(item *KnowledgeItem) { item.Evidence[0].StartLine = 0 },
		"reversed range":    func(item *KnowledgeItem) { item.Evidence[0].StartLine = 6 },
		"different path":    func(item *KnowledgeItem) { item.Evidence[0].Path = "private/elsewhere.md" },
		"different version": func(item *KnowledgeItem) { item.SourceVersion.Hash = "sha256:other" },
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			item := candidate(Confirmed)
			mutate(&item)
			extractor := &stubExtractor{items: []KnowledgeItem{item}}
			items, err := ExtractFromSource(extractor, "project-a", validSource(), nil)
			if err != nil || len(items) != 1 {
				t.Fatalf("ExtractFromSource() = %v, %v", items, err)
			}
			if items[0].Status == Confirmed {
				t.Fatalf("invalid provenance was confirmed: %+v", items[0])
			}
		})
	}
}

func TestExtractionFailureIsTypedAndReturnsNoConfirmedItems(t *testing.T) {
	wantErr := errors.New("parser failed")
	extractor := &stubExtractor{items: []KnowledgeItem{candidate(Confirmed)}, err: wantErr}
	items, err := ExtractFromSource(extractor, "project-a", validSource(), nil)
	var extractionErr *ExtractionError
	if !errors.As(err, &extractionErr) {
		t.Fatalf("error = %T %v, want *ExtractionError", err, err)
	}
	if !errors.Is(err, wantErr) || len(items) != 0 {
		t.Fatalf("items = %v, err = %v; want no items and wrapped cause", items, err)
	}
}

func TestUnauthorizedOrForeignSourceFailsWithoutExtraction(t *testing.T) {
	tests := map[string]func(*Source, *string){
		"unauthorized":    func(src *Source, _ *string) { src.Authorized = false },
		"foreign project": func(src *Source, projectID *string) { *projectID = "project-b" },
	}
	for name, alter := range tests {
		t.Run(name, func(t *testing.T) {
			src, projectID := validSource(), "project-a"
			alter(&src, &projectID)
			extractor := &stubExtractor{items: []KnowledgeItem{candidate(Confirmed)}}
			items, err := ExtractFromSource(extractor, projectID, src, nil)
			var extractionErr *ExtractionError
			if !errors.As(err, &extractionErr) || len(items) != 0 {
				t.Fatalf("items = %v, err = %T %v; want typed error and no items", items, err, err)
			}
			if extractor.calls != 0 {
				t.Fatalf("extractor called %d times for rejected source", extractor.calls)
			}
		})
	}
}

func TestUncertainStatusesArePreserved(t *testing.T) {
	for _, status := range []Status{Inferred, Conflicting, Stale} {
		t.Run(string(status), func(t *testing.T) {
			item := candidate(status)
			extractor := &stubExtractor{items: []KnowledgeItem{item}}
			items, err := ExtractFromSource(extractor, "project-a", validSource(), nil)
			if err != nil || len(items) != 1 || items[0].Status != status {
				t.Fatalf("items = %v, err = %v; want status %q preserved", items, err, status)
			}
		})
	}
}
