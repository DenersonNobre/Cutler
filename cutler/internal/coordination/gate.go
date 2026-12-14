package coordination

type GateStatus string

const (
	GateNotRun GateStatus = "not_run"
	GatePassed GateStatus = "passed"
	GateFailed GateStatus = "failed"
)

type GateInput struct {
	Name     string
	Evidence []string
	Failed   bool
	Approved bool
}

type GateResult struct {
	Name     string
	Status   GateStatus
	Evidence []string
}

func EvaluateGate(input GateInput) GateStatus {
	if input.Failed {
		return GateFailed
	}
	if len(input.Evidence) == 0 {
		return GateNotRun
	}
	if input.Approved {
		return GatePassed
	}
	return GateNotRun
}

func evaluateGates(inputs []GateInput) []GateResult {
	results := make([]GateResult, 0, len(inputs))
	for _, input := range inputs {
		results = append(results, GateResult{Name: input.Name, Status: EvaluateGate(input), Evidence: append([]string(nil), input.Evidence...)})
	}
	return results
}
