package coordination

import "errors"

var ErrInvalidWorkSlice = errors.New("invalid work slice")

type WorkSlice struct {
	Objective   string
	Boundaries  []string
	Acceptance  []string
	ContextRefs []string
	Gaps        []string
}

func (slice WorkSlice) Validate() error {
	if slice.Objective == "" || len(slice.Boundaries) == 0 || len(slice.Acceptance) == 0 {
		return ErrInvalidWorkSlice
	}
	return nil
}
