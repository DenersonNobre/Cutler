package knowledge

import "strings"

// MarkStaleIfSourceChanged returns a copy with items referencing a changed
// source in the same project marked stale.
func MarkStaleIfSourceChanged(items []KnowledgeItem, latest Source) []KnowledgeItem {
	result := cloneKnowledgeItems(items)
	for index := range result {
		item := &result[index]
		if item.ProjectID != latest.ProjectID || item.SourceVersion.Hash == latest.Version.Hash {
			continue
		}
		if referencesPath(item.Evidence, latest.Path) {
			item.Status = Stale
		}
	}
	return result
}

// DetectConflicts marks items that disagree within a project's category.
func DetectConflicts(items []KnowledgeItem) []KnowledgeItem {
	result := cloneKnowledgeItems(items)
	for left := range result {
		if result[left].Category == "" {
			continue
		}
		for right := left + 1; right < len(result); right++ {
			if sameConflictGroup(result[left], result[right]) && normalizedContent(result[left].Content) != normalizedContent(result[right].Content) {
				result[left].Status = Conflicting
				result[right].Status = Conflicting
			}
		}
	}
	return result
}

func cloneKnowledgeItems(items []KnowledgeItem) []KnowledgeItem {
	result := make([]KnowledgeItem, len(items))
	for index, item := range items {
		result[index] = item
		result[index].Evidence = append([]Evidence(nil), item.Evidence...)
	}
	return result
}

func referencesPath(evidence []Evidence, path string) bool {
	for _, item := range evidence {
		if item.Path == path {
			return true
		}
	}
	return false
}

func sameConflictGroup(left, right KnowledgeItem) bool {
	return right.Category != "" && left.ProjectID == right.ProjectID && left.Category == right.Category
}

func normalizedContent(content string) string {
	return strings.TrimSpace(content)
}
