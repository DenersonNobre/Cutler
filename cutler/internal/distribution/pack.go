package distribution

import (
	"fmt"
	"strings"
)

// PackManifest describes a separately distributable extension pack.
type PackManifest struct {
	ID                string
	Name              string
	Version           string
	License           string
	Origin            string
	RightsConfirmed   bool
	CoreCompatibility string
	Dependencies      []string
}

// ValidatePackManifest rejects incomplete or unsafe pack metadata.
func ValidatePackManifest(p PackManifest) error {
	if p.ID == "" {
		return fmt.Errorf("pack ID must not be empty")
	}
	if p.Name == "" {
		return fmt.Errorf("pack name must not be empty")
	}
	if p.Version == "" {
		return fmt.Errorf("pack version must not be empty")
	}
	if p.License == "" {
		return fmt.Errorf("pack license must not be empty")
	}
	if p.Origin == "" {
		return fmt.Errorf("pack origin must not be empty")
	}
	if p.CoreCompatibility == "" {
		return fmt.Errorf("core compatibility must not be empty")
	}
	if !p.RightsConfirmed {
		return fmt.Errorf("redistribution rights must be confirmed")
	}

	switch strings.ToLower(p.License) {
	case "reserved", "private", "proprietary":
		return fmt.Errorf("license %q is not allowed for redistribution", p.License)
	}

	for _, dependency := range p.Dependencies {
		if dependency == "" {
			return fmt.Errorf("dependency must not be empty")
		}
		if dependency == p.ID {
			return fmt.Errorf("pack %q must not depend on itself", p.ID)
		}
	}

	return nil
}
