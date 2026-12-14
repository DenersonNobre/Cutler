package knowledge

import "time"

// Status describes the epistemic state of a knowledge item.
type Status string

const (
	Confirmed   Status = "confirmed"
	Inferred    Status = "inferred"
	Conflicting Status = "conflicting"
	Stale       Status = "stale"
)

// SourceVersion identifies the observed contents and observation time of a source.
type SourceVersion struct {
	Hash       string
	ObservedAt time.Time
}

// Source is an explicitly authorized input associated with one project.
type Source struct {
	ProjectID  string
	Path       string
	Authorized bool
	Version    SourceVersion
}

// Evidence points to an inclusive line range in a relative source path.
type Evidence struct {
	Path      string
	StartLine int
	EndLine   int
}

// KnowledgeItem is an extracted statement with its evidence and source version.
type KnowledgeItem struct {
	ProjectID     string
	Category      string
	Content       string
	Status        Status
	Evidence      []Evidence
	SourceVersion SourceVersion
}
