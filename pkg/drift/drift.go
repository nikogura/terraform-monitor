package drift

import "time"

// PlanOutcome represents the result of a terraform plan.
type PlanOutcome int

const (
	// PlanOutcomeClean indicates no changes detected.
	PlanOutcomeClean PlanOutcome = iota
	// PlanOutcomeDrift indicates infrastructure drift detected.
	PlanOutcomeDrift
	// PlanOutcomeError indicates the plan failed to execute.
	PlanOutcomeError
)

// String returns a human-readable representation of the outcome.
func (o PlanOutcome) String() (s string) {
	switch o {
	case PlanOutcomeClean:
		s = "clean"
	case PlanOutcomeDrift:
		s = "drift"
	case PlanOutcomeError:
		s = "error"
	default:
		s = "unknown"
	}

	return s
}

// ProjectIdentifier uniquely identifies a terraform project for metrics labeling.
type ProjectIdentifier struct {
	Name      string
	Dir       string
	Workspace string
}

// LabelValues returns the label values for Prometheus metrics in consistent order.
func (p ProjectIdentifier) LabelValues() (values []string) {
	values = []string{p.Workspace, p.Dir, p.Name}

	return values
}

// DriftResult holds the outcome of a single drift check.
type DriftResult struct {
	Outcome      PlanOutcome
	AddCount     int
	ChangeCount  int
	DestroyCount int
	Duration     time.Duration
	Timestamp    time.Time
	Output       string
	Error        string
	Project      ProjectIdentifier
}

// ResourceCount returns the total number of resources affected.
func (r DriftResult) ResourceCount() (count int) {
	count = r.AddCount + r.ChangeCount + r.DestroyCount

	return count
}
