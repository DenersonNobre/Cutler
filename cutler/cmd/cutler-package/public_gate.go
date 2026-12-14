package main

import (
	"fmt"

	"cutler.local/cutler/internal/distribution"
)

// PublicGateError reports that a proposed public bundle failed its distribution gate.
type PublicGateError struct {
	Cause error
}

func (e *PublicGateError) Error() string {
	return fmt.Sprintf("public bundle rejected: %v", e.Cause)
}

func (e *PublicGateError) Unwrap() error {
	return e.Cause
}

// CheckPublicManifest evaluates the public bundle without changing private preview packaging.
func CheckPublicManifest(manifest distribution.PublicManifest, files map[string][]byte) error {
	if err := distribution.EvaluatePublicBundle(manifest, files); err != nil {
		return &PublicGateError{Cause: err}
	}
	return nil
}
