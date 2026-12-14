package coordination

import (
	"errors"
	"path/filepath"
	"strings"
)

var ErrInvalidClaim = errors.New("invalid claim")

type Claim struct {
	Owner string
	Paths []string
}

type Conflict struct {
	ProposedOwner string
	ActiveOwner   string
	ProposedPath  string
	ActivePath    string
}

func (claim Claim) Validate() error {
	if strings.TrimSpace(claim.Owner) == "" || len(claim.Paths) == 0 {
		return ErrInvalidClaim
	}
	for _, path := range claim.Paths {
		if strings.TrimSpace(path) == "" {
			return ErrInvalidClaim
		}
	}
	return nil
}

func DetectOverlaps(proposed Claim, active []Claim) []Conflict {
	conflicts := make([]Conflict, 0)
	for _, current := range active {
		if proposed.Owner == current.Owner {
			continue
		}
		for _, proposedPath := range proposed.Paths {
			for _, activePath := range current.Paths {
				if pathsOverlap(proposedPath, activePath) {
					conflicts = append(conflicts, Conflict{
						ProposedOwner: proposed.Owner,
						ActiveOwner:   current.Owner,
						ProposedPath:  proposedPath,
						ActivePath:    activePath,
					})
				}
			}
		}
	}
	return conflicts
}

func pathsOverlap(first, second string) bool {
	first = filepath.Clean(first)
	second = filepath.Clean(second)
	return first == second || strings.HasPrefix(first, second+string(filepath.Separator)) || strings.HasPrefix(second, first+string(filepath.Separator))
}
