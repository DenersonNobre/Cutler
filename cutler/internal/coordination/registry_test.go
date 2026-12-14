package coordination

import (
	"errors"
	"testing"
)

func TestClaimRegistryAcquireValidatesAndRejectsConflictsAtomically(t *testing.T) {
	registry := NewClaimRegistry()
	if err := registry.Acquire(Claim{Owner: "agent-a", Paths: []string{"pkg/coordination"}}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Acquire(Claim{Owner: "agent-b", Paths: []string{"pkg/coordination/registry.go"}}); !errors.Is(err, ErrClaimConflict) {
		t.Fatalf("conflicting Acquire() error = %v, want ErrClaimConflict", err)
	}
	if got := registry.ListActive(); len(got) != 1 || got[0].Owner != "agent-a" {
		t.Fatalf("active claims after conflict = %#v, want original claim only", got)
	}
	if err := registry.Acquire(Claim{Owner: "", Paths: []string{"pkg/file"}}); !errors.Is(err, ErrInvalidClaim) {
		t.Fatalf("invalid Acquire() error = %v, want ErrInvalidClaim", err)
	}
}

func TestClaimRegistryReleaseAndNotFound(t *testing.T) {
	registry := NewClaimRegistry()
	if err := registry.Release("agent-a", nil); !errors.Is(err, ErrClaimNotFound) {
		t.Fatalf("missing Release() error = %v, want ErrClaimNotFound", err)
	}
	if err := registry.Acquire(Claim{Owner: "agent-a", Paths: []string{"pkg/file"}}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Release("agent-a", []string{"pkg/file"}); err != nil {
		t.Fatal(err)
	}
	if got := registry.ListActive(); len(got) != 0 {
		t.Fatalf("active claims after release = %#v, want none", got)
	}
}

func TestClaimRegistryListsDefensiveCopies(t *testing.T) {
	registry := NewClaimRegistry()
	if err := registry.Acquire(Claim{Owner: "agent-a", Paths: []string{"pkg/file"}}); err != nil {
		t.Fatal(err)
	}
	for _, claims := range [][]Claim{registry.ActiveFor("agent-a"), registry.ListActive()} {
		claims[0].Owner = "changed"
		claims[0].Paths[0] = "changed"
		claims[0].Paths = append(claims[0].Paths, "extra")
	}
	got := registry.ActiveFor("agent-a")
	if len(got) != 1 || got[0].Owner != "agent-a" || len(got[0].Paths) != 1 || got[0].Paths[0] != "pkg/file" {
		t.Fatalf("registry state changed through returned copy: %#v", got)
	}
}
