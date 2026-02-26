package drift

import (
	"testing"
	"time"
)

func TestPlanOutcomeString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		outcome  PlanOutcome
		expected string
	}{
		{name: "clean", outcome: PlanOutcomeClean, expected: "clean"},
		{name: "drift", outcome: PlanOutcomeDrift, expected: "drift"},
		{name: "error", outcome: PlanOutcomeError, expected: "error"},
		{name: "unknown", outcome: PlanOutcome(99), expected: "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.outcome.String()
			if got != tt.expected {
				t.Errorf("PlanOutcome(%d).String() = %q, want %q", tt.outcome, got, tt.expected)
			}
		})
	}
}

func TestProjectIdentifierLabelValues(t *testing.T) {
	t.Parallel()

	p := ProjectIdentifier{
		Name:      "networking-prod",
		Dir:       "/terraform/prod/networking",
		Workspace: "prod",
	}

	values := p.LabelValues()

	if len(values) != 3 {
		t.Fatalf("expected 3 label values, got %d", len(values))
	}

	if values[0] != "prod" {
		t.Errorf("values[0] = %q, want %q", values[0], "prod")
	}

	if values[1] != "/terraform/prod/networking" {
		t.Errorf("values[1] = %q, want %q", values[1], "/terraform/prod/networking")
	}

	if values[2] != "networking-prod" {
		t.Errorf("values[2] = %q, want %q", values[2], "networking-prod")
	}
}

func TestDriftResultResourceCount(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		result   DriftResult
		expected int
	}{
		{
			name:     "all zeros",
			result:   DriftResult{},
			expected: 0,
		},
		{
			name: "mixed counts",
			result: DriftResult{
				AddCount:     3,
				ChangeCount:  2,
				DestroyCount: 1,
			},
			expected: 6,
		},
		{
			name: "adds only",
			result: DriftResult{
				AddCount: 5,
			},
			expected: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.result.ResourceCount()
			if got != tt.expected {
				t.Errorf("ResourceCount() = %d, want %d", got, tt.expected)
			}
		})
	}
}

func TestDriftResultFields(t *testing.T) {
	t.Parallel()

	now := time.Now()
	result := DriftResult{
		Outcome:      PlanOutcomeDrift,
		AddCount:     1,
		ChangeCount:  2,
		DestroyCount: 3,
		Duration:     5 * time.Second,
		Timestamp:    now,
		Output:       "plan output",
		Error:        "some error",
		Project: ProjectIdentifier{
			Name:      "test",
			Dir:       "/test",
			Workspace: "default",
		},
	}

	if result.Outcome != PlanOutcomeDrift {
		t.Errorf("Outcome = %v, want %v", result.Outcome, PlanOutcomeDrift)
	}

	if result.AddCount != 1 {
		t.Errorf("AddCount = %d, want %d", result.AddCount, 1)
	}

	if result.ChangeCount != 2 {
		t.Errorf("ChangeCount = %d, want %d", result.ChangeCount, 2)
	}

	if result.DestroyCount != 3 {
		t.Errorf("DestroyCount = %d, want %d", result.DestroyCount, 3)
	}

	if result.Duration != 5*time.Second {
		t.Errorf("Duration = %v, want %v", result.Duration, 5*time.Second)
	}

	if result.Timestamp != now {
		t.Errorf("Timestamp = %v, want %v", result.Timestamp, now)
	}

	if result.Output != "plan output" {
		t.Errorf("Output = %q, want %q", result.Output, "plan output")
	}

	if result.Error != "some error" {
		t.Errorf("Error = %q, want %q", result.Error, "some error")
	}

	if result.Project.Name != "test" {
		t.Errorf("Project.Name = %q, want %q", result.Project.Name, "test")
	}
}
