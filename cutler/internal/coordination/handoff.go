package coordination

import "errors"

var (
	ErrInvalidHandoff = errors.New("invalid handoff")
	ErrHandoffBlocked = errors.New("handoff blocked")
)

type Handoff struct {
	FromOwner      string
	ToOwner        string
	SliceObjective string
	EvidenceRefs   []string
	OpenGaps       []string
	Gates          []GateResult
}

func BuildHandoff(proposal Proposal, fromOwner, toOwner string) (Handoff, error) {
	if fromOwner == "" || toOwner == "" {
		return Handoff{}, ErrInvalidHandoff
	}
	if proposal.Status == ProposalBlocked || hasIncompleteGate(proposal.Gates) {
		return Handoff{}, ErrHandoffBlocked
	}
	return Handoff{
		FromOwner:      fromOwner,
		ToOwner:        toOwner,
		SliceObjective: proposal.Slice.Objective,
		EvidenceRefs:   append([]string(nil), proposal.Slice.ContextRefs...),
		OpenGaps:       append([]string(nil), proposal.Gaps...),
		Gates:          cloneGateResults(proposal.Gates),
	}, nil
}

func hasIncompleteGate(gates []GateResult) bool {
	for _, gate := range gates {
		if gate.Status == GateFailed || gate.Status == GateNotRun {
			return true
		}
	}
	return false
}

func cloneGateResults(gates []GateResult) []GateResult {
	cloned := make([]GateResult, len(gates))
	for index, gate := range gates {
		cloned[index] = GateResult{
			Name:     gate.Name,
			Status:   gate.Status,
			Evidence: append([]string(nil), gate.Evidence...),
		}
	}
	return cloned
}
