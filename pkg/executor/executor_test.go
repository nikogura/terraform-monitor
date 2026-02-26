package executor

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/nikogura/terraform-monitor/pkg/config"
	"github.com/nikogura/terraform-monitor/pkg/drift"
)

type testLogger struct{}

func (l *testLogger) Debugf(_ string, _ ...any) {}
func (l *testLogger) Infof(_ string, _ ...any)  {}
func (l *testLogger) Warnf(_ string, _ ...any)  {}
func (l *testLogger) Errf(_ string, _ ...any)   {}

func TestResolveBinary(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		binDir         string
		defaultVersion string
		project        config.ProjectConfig
		expected       string
	}{
		{
			name:           "versioned binary in bin dir",
			binDir:         "/usr/local/bin",
			defaultVersion: "1.5.7",
			project:        config.ProjectConfig{TerraformVersion: "1.5.7", Distribution: "terraform"},
			expected:       "/usr/local/bin/terraform1.5.7",
		},
		{
			name:           "default version",
			binDir:         "/usr/local/bin",
			defaultVersion: "1.4.0",
			project:        config.ProjectConfig{Distribution: "terraform"},
			expected:       "/usr/local/bin/terraform1.4.0",
		},
		{
			name:           "no version no bin dir",
			binDir:         "",
			defaultVersion: "",
			project:        config.ProjectConfig{},
			expected:       "terraform",
		},
		{
			name:           "opentofu distribution",
			binDir:         "/usr/local/bin",
			defaultVersion: "1.6.0",
			project:        config.ProjectConfig{TerraformVersion: "1.6.0", Distribution: "tofu"},
			expected:       "/usr/local/bin/tofu1.6.0",
		},
		{
			name:           "default distribution when empty",
			binDir:         "/usr/local/bin",
			defaultVersion: "1.5.0",
			project:        config.ProjectConfig{TerraformVersion: "1.5.0"},
			expected:       "/usr/local/bin/terraform1.5.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			executor := &DirectExecutor{
				BinDir:         tt.binDir,
				DefaultVersion: tt.defaultVersion,
				Logger:         &testLogger{},
			}

			got := executor.resolveBinary(tt.project)
			if got != tt.expected {
				t.Errorf("resolveBinary() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestInterpretPlanResultClean(t *testing.T) {
	t.Parallel()

	result := drift.DriftResult{
		Project: drift.ProjectIdentifier{Name: "test"},
	}

	interpreted, err := interpretPlanResult(result, "No changes.", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if interpreted.Outcome != drift.PlanOutcomeClean {
		t.Errorf("Outcome = %v, want %v", interpreted.Outcome, drift.PlanOutcomeClean)
	}
}

func TestInterpretPlanResultDrift(t *testing.T) {
	t.Parallel()

	result := drift.DriftResult{
		Project: drift.ProjectIdentifier{Name: "test"},
	}

	output := "Plan: 1 to add, 2 to change, 3 to destroy."

	// Simulate exit code 2.
	exitErr := createExitError(t, 2)

	interpreted, err := interpretPlanResult(result, output, exitErr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if interpreted.Outcome != drift.PlanOutcomeDrift {
		t.Errorf("Outcome = %v, want %v", interpreted.Outcome, drift.PlanOutcomeDrift)
	}

	if interpreted.AddCount != 1 {
		t.Errorf("AddCount = %d, want %d", interpreted.AddCount, 1)
	}

	if interpreted.ChangeCount != 2 {
		t.Errorf("ChangeCount = %d, want %d", interpreted.ChangeCount, 2)
	}

	if interpreted.DestroyCount != 3 {
		t.Errorf("DestroyCount = %d, want %d", interpreted.DestroyCount, 3)
	}
}

func TestInterpretPlanResultError(t *testing.T) {
	t.Parallel()

	result := drift.DriftResult{
		Project: drift.ProjectIdentifier{Name: "test"},
	}

	// Simulate exit code 1.
	exitErr := createExitError(t, 1)

	interpreted, err := interpretPlanResult(result, "Error: something went wrong", exitErr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if interpreted.Outcome != drift.PlanOutcomeError {
		t.Errorf("Outcome = %v, want %v", interpreted.Outcome, drift.PlanOutcomeError)
	}
}

func TestInitRunsCommand(t *testing.T) {
	t.Parallel()

	// Create a fake terraform binary that always succeeds.
	binDir := t.TempDir()
	projectDir := t.TempDir()

	fakeBin := filepath.Join(binDir, "terraform1.0.0")

	writeErr := os.WriteFile(fakeBin, []byte("#!/bin/sh\necho 'init success'\n"), 0o755)
	if writeErr != nil {
		t.Fatalf("writing fake binary: %v", writeErr)
	}

	executor := NewDirectExecutor(binDir, "1.0.0", time.Minute, &testLogger{})

	project := config.ProjectConfig{
		Name:             "test",
		Dir:              projectDir,
		Workspace:        "default",
		TerraformVersion: "1.0.0",
		Distribution:     "terraform",
	}

	ctx := context.Background()

	output, err := executor.Init(ctx, project)
	if err != nil {
		t.Fatalf("Init() error = %v", err)
	}

	if output == "" {
		t.Error("expected non-empty output from init")
	}
}

func TestPlanCleanResult(t *testing.T) {
	t.Parallel()

	binDir := t.TempDir()
	projectDir := t.TempDir()

	// Fake terraform that exits 0 (no changes).
	fakeBin := filepath.Join(binDir, "terraform1.0.0")

	writeErr := os.WriteFile(fakeBin, []byte("#!/bin/sh\necho 'No changes. Your infrastructure matches the configuration.'\n"), 0o755)
	if writeErr != nil {
		t.Fatalf("writing fake binary: %v", writeErr)
	}

	executor := NewDirectExecutor(binDir, "1.0.0", time.Minute, &testLogger{})

	project := config.ProjectConfig{
		Name:             "test",
		Dir:              projectDir,
		Workspace:        "default",
		TerraformVersion: "1.0.0",
		Distribution:     "terraform",
	}

	ctx := context.Background()

	result, err := executor.Plan(ctx, project)
	if err != nil {
		t.Fatalf("Plan() error = %v", err)
	}

	if result.Outcome != drift.PlanOutcomeClean {
		t.Errorf("Outcome = %v, want %v", result.Outcome, drift.PlanOutcomeClean)
	}

	if result.Project.Name != "test" {
		t.Errorf("Project.Name = %q, want %q", result.Project.Name, "test")
	}
}

func TestPlanDriftResult(t *testing.T) {
	t.Parallel()

	binDir := t.TempDir()
	projectDir := t.TempDir()

	// Fake terraform that exits 2 (drift detected).
	fakeBin := filepath.Join(binDir, "terraform1.0.0")
	script := `#!/bin/sh
echo 'Plan: 1 to add, 2 to change, 3 to destroy.'
exit 2
`

	writeErr := os.WriteFile(fakeBin, []byte(script), 0o755)
	if writeErr != nil {
		t.Fatalf("writing fake binary: %v", writeErr)
	}

	executor := NewDirectExecutor(binDir, "1.0.0", time.Minute, &testLogger{})

	project := config.ProjectConfig{
		Name:             "test",
		Dir:              projectDir,
		Workspace:        "default",
		TerraformVersion: "1.0.0",
		Distribution:     "terraform",
	}

	ctx := context.Background()

	result, err := executor.Plan(ctx, project)
	if err != nil {
		t.Fatalf("Plan() error = %v", err)
	}

	if result.Outcome != drift.PlanOutcomeDrift {
		t.Errorf("Outcome = %v, want %v", result.Outcome, drift.PlanOutcomeDrift)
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
}

// createExitError creates an *exec.ExitError with the given exit code.
func createExitError(t *testing.T, code int) (exitErr *exec.ExitError) {
	t.Helper()

	// Run a command that exits with the desired code.
	cmd := exec.Command("sh", "-c", "exit "+string(rune('0'+code)))
	runErr := cmd.Run()

	if !errors.As(runErr, &exitErr) {
		t.Fatalf("expected *exec.ExitError, got %T", runErr)
	}

	return exitErr
}
