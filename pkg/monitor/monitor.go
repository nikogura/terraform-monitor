package monitor

import (
	"context"
	"sync"
	"time"

	"github.com/nikogura/terraform-monitor/pkg/config"
	"github.com/nikogura/terraform-monitor/pkg/drift"
	"github.com/nikogura/terraform-monitor/pkg/executor"
	"github.com/nikogura/terraform-monitor/pkg/metrics"
)

// ResultHandler is a callback invoked after each drift check completes.
type ResultHandler func(result drift.DriftResult)

// DriftMonitor schedules and runs drift checks for configured projects.
type DriftMonitor struct {
	cfg            config.Config
	executor       executor.TerraformExecutor
	logger         executor.Logger
	resultHandlers []ResultHandler
	cancel         context.CancelFunc
	wg             sync.WaitGroup
	semaphore      chan struct{}
}

// NewDriftMonitor creates a new DriftMonitor.
func NewDriftMonitor(cfg config.Config, exec executor.TerraformExecutor, logger executor.Logger) (monitor *DriftMonitor) {
	monitor = &DriftMonitor{
		cfg:       cfg,
		executor:  exec,
		logger:    logger,
		semaphore: make(chan struct{}, cfg.Concurrency),
	}

	return monitor
}

// OnResult registers a callback to be invoked after each drift check.
func (m *DriftMonitor) OnResult(handler ResultHandler) {
	m.resultHandlers = append(m.resultHandlers, handler)
}

// Start begins scheduling drift checks for all configured projects.
func (m *DriftMonitor) Start(ctx context.Context) (err error) {
	var projects []config.ProjectConfig

	projects, err = m.cfg.ResolveProjects()
	if err != nil {
		return err
	}

	monitorCtx, cancel := context.WithCancel(ctx)
	m.cancel = cancel

	for _, project := range projects {
		m.wg.Add(1)

		go m.runProjectLoop(monitorCtx, project)
	}

	return err
}

// Stop cancels all running checks and waits for goroutines to finish.
func (m *DriftMonitor) Stop() {
	if m.cancel != nil {
		m.cancel()
	}

	m.wg.Wait()
}

func (m *DriftMonitor) runProjectLoop(ctx context.Context, project config.ProjectConfig) {
	defer m.wg.Done()

	interval := project.CheckInterval
	if interval == 0 {
		interval = m.cfg.CheckInterval
	}

	// Run immediately on startup.
	m.checkProject(ctx, project)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.checkProject(ctx, project)
		}
	}
}

func (m *DriftMonitor) checkProject(ctx context.Context, project config.ProjectConfig) {
	// Acquire concurrency semaphore.
	select {
	case m.semaphore <- struct{}{}:
	case <-ctx.Done():
		return
	}

	defer func() { <-m.semaphore }()

	m.logger.Infof("checking project: name=%s dir=%s workspace=%s", project.Name, project.Dir, project.Workspace)

	_, initErr := m.executor.Init(ctx, project)
	if initErr != nil {
		m.logger.Errf("init failed for project %s: %v", project.Name, initErr)

		result := drift.DriftResult{
			Outcome:   drift.PlanOutcomeError,
			Error:     initErr.Error(),
			Timestamp: time.Now(),
			Project: drift.ProjectIdentifier{
				Name:      project.Name,
				Dir:       project.Dir,
				Workspace: project.Workspace,
			},
		}

		m.recordResult(result)

		return
	}

	result, planErr := m.executor.Plan(ctx, project)
	if planErr != nil {
		m.logger.Errf("plan failed for project %s: %v", project.Name, planErr)
	}

	m.recordResult(result)

	m.logger.Infof("check complete: project=%s outcome=%s resources=%d duration=%s",
		project.Name, result.Outcome.String(), result.ResourceCount(), result.Duration)
}

func (m *DriftMonitor) recordResult(result drift.DriftResult) {
	metrics.RecordResult(result)

	for _, handler := range m.resultHandlers {
		handler(result)
	}
}
