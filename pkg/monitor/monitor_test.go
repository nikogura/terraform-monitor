package monitor

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/nikogura/terraform-monitor/pkg/config"
	"github.com/nikogura/terraform-monitor/pkg/drift"
)

type mockExecutor struct {
	mu         sync.Mutex
	initCalls  int
	planCalls  int
	initResult string
	initErr    error
	planResult drift.DriftResult
	planErr    error
}

func (m *mockExecutor) Init(_ context.Context, _ config.ProjectConfig) (output string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.initCalls++
	output = m.initResult
	err = m.initErr

	return output, err
}

func (m *mockExecutor) Plan(_ context.Context, project config.ProjectConfig) (result drift.DriftResult, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.planCalls++
	result = m.planResult
	result.Project = drift.ProjectIdentifier{
		Name:      project.Name,
		Dir:       project.Dir,
		Workspace: project.Workspace,
	}
	err = m.planErr

	return result, err
}

func (m *mockExecutor) getInitCalls() (count int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	count = m.initCalls

	return count
}

func (m *mockExecutor) getPlanCalls() (count int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	count = m.planCalls

	return count
}

type testLogger struct{}

func (l *testLogger) Debugf(_ string, _ ...any) {}
func (l *testLogger) Infof(_ string, _ ...any)  {}
func (l *testLogger) Warnf(_ string, _ ...any)  {}
func (l *testLogger) Errf(_ string, _ ...any)   {}

func TestDriftMonitorStartStop(t *testing.T) {
	t.Parallel()

	mock := &mockExecutor{
		planResult: drift.DriftResult{
			Outcome:   drift.PlanOutcomeClean,
			Timestamp: time.Now(),
		},
	}

	cfg := config.Config{
		CheckInterval: time.Second,
		Concurrency:   2,
		Projects: []config.ProjectConfig{
			{Name: "test", Dir: "/tmp", Workspace: "default"},
		},
	}

	mon := NewDriftMonitor(cfg, mock, &testLogger{})

	ctx := context.Background()

	startErr := mon.Start(ctx)
	if startErr != nil {
		t.Fatalf("Start() error = %v", startErr)
	}

	// Wait for at least one check cycle.
	time.Sleep(200 * time.Millisecond)

	mon.Stop()

	if mock.getInitCalls() < 1 {
		t.Error("expected at least one init call")
	}

	if mock.getPlanCalls() < 1 {
		t.Error("expected at least one plan call")
	}
}

func TestDriftMonitorResultHandler(t *testing.T) {
	t.Parallel()

	mock := &mockExecutor{
		planResult: drift.DriftResult{
			Outcome:      drift.PlanOutcomeDrift,
			AddCount:     1,
			ChangeCount:  2,
			DestroyCount: 3,
			Timestamp:    time.Now(),
		},
	}

	cfg := config.Config{
		CheckInterval: time.Hour,
		Concurrency:   1,
		Projects: []config.ProjectConfig{
			{Name: "test", Dir: "/tmp", Workspace: "default"},
		},
	}

	mon := NewDriftMonitor(cfg, mock, &testLogger{})

	var mu sync.Mutex

	var results []drift.DriftResult

	mon.OnResult(func(result drift.DriftResult) {
		mu.Lock()
		defer mu.Unlock()

		results = append(results, result)
	})

	ctx := context.Background()

	startErr := mon.Start(ctx)
	if startErr != nil {
		t.Fatalf("Start() error = %v", startErr)
	}

	// Wait for the initial check.
	time.Sleep(200 * time.Millisecond)

	mon.Stop()

	mu.Lock()
	defer mu.Unlock()

	if len(results) < 1 {
		t.Fatal("expected at least one result")
	}

	if results[0].Outcome != drift.PlanOutcomeDrift {
		t.Errorf("Outcome = %v, want %v", results[0].Outcome, drift.PlanOutcomeDrift)
	}

	if results[0].Project.Name != "test" {
		t.Errorf("Project.Name = %q, want %q", results[0].Project.Name, "test")
	}
}

func TestDriftMonitorInitError(t *testing.T) {
	t.Parallel()

	mock := &mockExecutor{
		initErr: context.DeadlineExceeded,
	}

	cfg := config.Config{
		CheckInterval: time.Hour,
		Concurrency:   1,
		Projects: []config.ProjectConfig{
			{Name: "test", Dir: "/tmp", Workspace: "default"},
		},
	}

	mon := NewDriftMonitor(cfg, mock, &testLogger{})

	var mu sync.Mutex

	var results []drift.DriftResult

	mon.OnResult(func(result drift.DriftResult) {
		mu.Lock()
		defer mu.Unlock()

		results = append(results, result)
	})

	ctx := context.Background()

	startErr := mon.Start(ctx)
	if startErr != nil {
		t.Fatalf("Start() error = %v", startErr)
	}

	time.Sleep(200 * time.Millisecond)

	mon.Stop()

	mu.Lock()
	defer mu.Unlock()

	if len(results) < 1 {
		t.Fatal("expected at least one result")
	}

	if results[0].Outcome != drift.PlanOutcomeError {
		t.Errorf("Outcome = %v, want %v", results[0].Outcome, drift.PlanOutcomeError)
	}
}

func TestDriftMonitorConcurrency(t *testing.T) {
	t.Parallel()

	mock := &mockExecutor{
		planResult: drift.DriftResult{
			Outcome:   drift.PlanOutcomeClean,
			Timestamp: time.Now(),
		},
	}

	cfg := config.Config{
		CheckInterval: time.Hour,
		Concurrency:   1,
		Projects: []config.ProjectConfig{
			{Name: "proj1", Dir: "/tmp", Workspace: "default"},
			{Name: "proj2", Dir: "/tmp", Workspace: "staging"},
			{Name: "proj3", Dir: "/tmp", Workspace: "prod"},
		},
	}

	mon := NewDriftMonitor(cfg, mock, &testLogger{})

	ctx := context.Background()

	startErr := mon.Start(ctx)
	if startErr != nil {
		t.Fatalf("Start() error = %v", startErr)
	}

	// Wait for all initial checks to complete.
	time.Sleep(500 * time.Millisecond)

	mon.Stop()

	// All three projects should have been checked.
	if mock.getPlanCalls() < 3 {
		t.Errorf("expected at least 3 plan calls, got %d", mock.getPlanCalls())
	}
}
