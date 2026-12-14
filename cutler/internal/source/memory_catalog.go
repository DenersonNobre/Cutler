package source

import (
	"context"
	"sort"
	"sync"
)

// MemoryCatalog is an in-memory deterministic SourceCatalog implementation.
type MemoryCatalog struct {
	mu      sync.RWMutex
	sources map[string]map[string]Source
}

// NewMemoryCatalog creates an empty MemoryCatalog.
func NewMemoryCatalog() *MemoryCatalog {
	return &MemoryCatalog{
		sources: make(map[string]map[string]Source),
	}
}

// Save stores or updates a source scoped by ProjectID and ID.
func (m *MemoryCatalog) Save(_ context.Context, src Source) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	projectSources, ok := m.sources[src.ProjectID]
	if !ok {
		projectSources = make(map[string]Source)
		m.sources[src.ProjectID] = projectSources
	}
	projectSources[src.ID] = src
	return nil
}

// ListAuthorized returns a sorted slice of authorized sources for projectID.
func (m *MemoryCatalog) ListAuthorized(_ context.Context, projectID string) ([]Source, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	projectSources := m.sources[projectID]
	if len(projectSources) == 0 {
		return nil, nil
	}

	result := make([]Source, 0, len(projectSources))
	for _, src := range projectSources {
		if src.Authorized {
			result = append(result, src)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].RelativePath < result[j].RelativePath
	})
	return result, nil
}
