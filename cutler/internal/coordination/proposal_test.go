package coordination

import "testing"

func TestWorkSliceRequiresCoreFields(t *testing.T) {
	tests := []struct {
		name  string
		slice WorkSlice
	}{
		{name: "objective", slice: WorkSlice{Boundaries: []string{"pkg"}, Acceptance: []string{"works"}}},
		{name: "boundaries", slice: WorkSlice{Objective: "implement", Acceptance: []string{"works"}}},
		{name: "acceptance", slice: WorkSlice{Objective: "implement", Boundaries: []string{"pkg"}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.slice.Validate(); err == nil {
				t.Fatal("Validate() accepted an empty required field")
			}
		})
	}
}

func TestClaimRequiresOwnerAndPaths(t *testing.T) {
	for _, claim := range []Claim{{Paths: []string{"cutler/internal/coordination"}}, {Owner: "cdx01@cutleria"}} {
		if err := claim.Validate(); err == nil {
			t.Fatal("Validate() accepted an empty owner or paths")
		}
	}
}

func TestDetectOverlapsAcrossOwnersWithoutMutatingActive(t *testing.T) {
	active := []Claim{{Owner: "agent-a", Paths: []string{"cutler/internal/coordination"}}}
	before := []string{active[0].Owner, active[0].Paths[0]}
	conflicts := DetectOverlaps(Claim{Owner: "agent-b", Paths: []string{"cutler/internal/coordination/proposal.go"}}, active)
	if len(conflicts) != 1 {
		t.Fatalf("got %d conflicts, want 1", len(conflicts))
	}
	if active[0].Owner != before[0] || active[0].Paths[0] != before[1] {
		t.Fatal("DetectOverlaps mutated active claims")
	}
	if sameOwner := DetectOverlaps(Claim{Owner: "agent-a", Paths: []string{"cutler/internal/coordination"}}, active); len(sameOwner) != 0 {
		t.Fatal("same owner was reported as a conflict")
	}
}

func TestGateResultRequiresExplicitEvidence(t *testing.T) {
	if got := EvaluateGate(GateInput{}); got != GateNotRun {
		t.Fatalf("empty input status = %v, want not_run", got)
	}
	if got := EvaluateGate(GateInput{Failed: true, Evidence: []string{"test failed"}}); got != GateFailed {
		t.Fatalf("failure evidence status = %v, want failed", got)
	}
	if got := EvaluateGate(GateInput{Approved: true, Evidence: []string{"tests passed"}}); got != GatePassed {
		t.Fatalf("explicit approval status = %v, want passed", got)
	}
}

func TestProposeWorkDerivesStatusConflictsGatesAndGaps(t *testing.T) {
	active := []Claim{{Owner: "agent-a", Paths: []string{"cutler/internal/coordination"}}}
	proposal, err := ProposeWork(
		WorkSlice{Objective: "coordinate", Boundaries: []string{"cutler/internal/coordination"}, Acceptance: []string{"evidence"}, Gaps: []string{"context decision missing"}},
		Claim{Owner: "agent-b", Paths: []string{"cutler/internal/coordination/proposal.go"}},
		active,
		[]GateInput{{Name: "tests"}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if proposal.Status != ProposalBlocked || len(proposal.Conflicts) != 1 {
		t.Fatalf("status/conflicts = %v/%d, want blocked/1", proposal.Status, len(proposal.Conflicts))
	}
	if len(proposal.Gates) != 1 || proposal.Gates[0].Status != GateNotRun {
		t.Fatalf("gate results = %#v, want one not_run gate", proposal.Gates)
	}
	if len(proposal.Gaps) != 1 || proposal.Gaps[0] != "context decision missing" {
		t.Fatalf("gaps = %#v", proposal.Gaps)
	}
	ready, err := ProposeWork(
		WorkSlice{Objective: "coordinate", Boundaries: []string{"cutler/internal/coordination"}, Acceptance: []string{"evidence"}},
		Claim{Owner: "agent-b", Paths: []string{"cutler/internal/coordination/proposal.go"}},
		nil,
		[]GateInput{{Name: "tests", Approved: true, Evidence: []string{"passed"}}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if ready.Status != ProposalReady {
		t.Fatalf("status = %v, want ready", ready.Status)
	}
}
