package coordination

import "errors"

var ErrInvalidProposal = errors.New("invalid proposal")

type ProposalStatus string

const (
	ProposalProposed ProposalStatus = "proposed"
	ProposalBlocked  ProposalStatus = "blocked"
	ProposalReady    ProposalStatus = "ready"
)

type Proposal struct {
	Slice     WorkSlice
	Claim     Claim
	Status    ProposalStatus
	Conflicts []Conflict
	Gates     []GateResult
	Gaps      []string
}

func ProposeWork(slice WorkSlice, claim Claim, active []Claim, gates []GateInput) (Proposal, error) {
	if err := slice.Validate(); err != nil {
		return Proposal{}, err
	}
	if err := claim.Validate(); err != nil {
		return Proposal{}, err
	}

	conflicts := DetectOverlaps(claim, active)
	gateResults := evaluateGates(gates)
	status := ProposalProposed
	switch {
	case len(conflicts) > 0 || hasFailedGate(gateResults):
		status = ProposalBlocked
	case len(slice.Gaps) == 0 && allGatesPassed(gateResults):
		status = ProposalReady
	}
	return Proposal{
		Slice: slice, Claim: claim, Status: status, Conflicts: conflicts,
		Gates: gateResults, Gaps: append([]string(nil), slice.Gaps...),
	}, nil
}

func hasFailedGate(gates []GateResult) bool {
	for _, gate := range gates {
		if gate.Status == GateFailed {
			return true
		}
	}
	return false
}

func allGatesPassed(gates []GateResult) bool {
	if len(gates) == 0 {
		return false
	}
	for _, gate := range gates {
		if gate.Status != GatePassed {
			return false
		}
	}
	return true
}
