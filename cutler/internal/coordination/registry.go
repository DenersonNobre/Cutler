package coordination

import (
	"errors"
	"sync"
)

var (
	ErrClaimConflict = errors.New("claim conflicts with an active claim")
	ErrClaimNotFound = errors.New("claim not found")
)

// ClaimRegistry keeps active file claims in memory.
type ClaimRegistry struct {
	mu     sync.RWMutex
	active []Claim
}

func NewClaimRegistry() *ClaimRegistry {
	return &ClaimRegistry{active: make([]Claim, 0)}
}

func (registry *ClaimRegistry) Acquire(claim Claim) error {
	if err := claim.Validate(); err != nil {
		return err
	}

	registry.mu.Lock()
	defer registry.mu.Unlock()

	if len(DetectOverlaps(claim, registry.active)) > 0 {
		return ErrClaimConflict
	}
	registry.active = append(registry.active, cloneClaim(claim))
	return nil
}

func (registry *ClaimRegistry) Release(owner string, paths []string) error {
	registry.mu.Lock()
	defer registry.mu.Unlock()

	for index, claim := range registry.active {
		if claim.Owner != owner {
			continue
		}
		registry.active = append(registry.active[:index], registry.active[index+1:]...)
		return nil
	}
	return ErrClaimNotFound
}

func (registry *ClaimRegistry) ActiveFor(owner string) []Claim {
	registry.mu.RLock()
	defer registry.mu.RUnlock()

	claims := make([]Claim, 0)
	for _, claim := range registry.active {
		if claim.Owner == owner {
			claims = append(claims, cloneClaim(claim))
		}
	}
	return claims
}

func (registry *ClaimRegistry) ListActive() []Claim {
	registry.mu.RLock()
	defer registry.mu.RUnlock()

	claims := make([]Claim, len(registry.active))
	for index, claim := range registry.active {
		claims[index] = cloneClaim(claim)
	}
	return claims
}

func cloneClaim(claim Claim) Claim {
	claim.Paths = append([]string(nil), claim.Paths...)
	return claim
}
