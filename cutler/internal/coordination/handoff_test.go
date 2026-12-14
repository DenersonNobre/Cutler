package coordination

import (
	"errors"
	"reflect"
	"testing"
)

func TestBuildHandoffRequiresOwners(t *testing.T) {
	proposal := readyProposal()
	for _, owners := range []struct {
		from string
		to   string
	}{
		{from: "", to: "next"},
		{from: "current", to: ""},
	} {
		if _, err := BuildHandoff(proposal, owners.from, owners.to); !errors.Is(err, ErrInvalidHandoff) {
			t.Errorf("BuildHandoff(%q, %q) error = %v, want ErrInvalidHandoff", owners.from, owners.to, err)
		}
	}
}

func TestBuildHandoffRejectsBlockedAndIncompleteGates(t *testing.T) {
	for _, test := range []struct {
		name     string
		proposal Proposal
	}{
		{name: "blocked proposal", proposal: Proposal{Status: ProposalBlocked}},
		{name: "failed gate", proposal: Proposal{Status: ProposalReady, Gates: []GateResult{{Status: GateFailed}}}},
		{name: "not run gate", proposal: Proposal{Status: ProposalReady, Gates: []GateResult{{Status: GateNotRun}}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := BuildHandoff(test.proposal, "current", "next"); !errors.Is(err, ErrHandoffBlocked) {
				t.Fatalf("BuildHandoff error = %v, want ErrHandoffBlocked", err)
			}
		})
	}
}

func TestBuildHandoffCopiesEvidenceGapsAndGates(t *testing.T) {
	proposal := readyProposal()
	handoff, err := BuildHandoff(proposal, "current", "next")
	if err != nil {
		t.Fatalf("BuildHandoff error = %v", err)
	}
	if handoff.FromOwner != "current" || handoff.ToOwner != "next" || handoff.SliceObjective != proposal.Slice.Objective {
		t.Fatalf("handoff metadata = %#v", handoff)
	}
	if !reflect.DeepEqual(handoff.EvidenceRefs, proposal.Slice.ContextRefs) || !reflect.DeepEqual(handoff.OpenGaps, proposal.Gaps) || !reflect.DeepEqual(handoff.Gates, proposal.Gates) {
		t.Fatalf("handoff did not preserve proposal context: %#v", handoff)
	}
	proposal.Slice.ContextRefs[0] = "changed evidence"
	proposal.Gaps[0] = "changed gap"
	proposal.Gates[0].Evidence[0] = "changed gate evidence"
	if handoff.EvidenceRefs[0] != "spec.md" || handoff.OpenGaps[0] != "clarify rollout" || handoff.Gates[0].Evidence[0] != "tests.log" {
		t.Fatalf("handoff shares mutable proposal data: %#v", handoff)
	}
}

func readyProposal() Proposal {
	return Proposal{
		Slice:  WorkSlice{Objective: "deliver handoff", ContextRefs: []string{"spec.md"}},
		Status: ProposalReady,
		Gaps:   []string{"clarify rollout"},
		Gates:  []GateResult{{Name: "tests", Status: GatePassed, Evidence: []string{"tests.log"}}},
	}
}
