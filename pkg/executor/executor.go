package executor

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/nikogura/terraform-monitor/pkg/config"
	"github.com/nikogura/terraform-monitor/pkg/drift"
)

// Logger defines the logging interface for executor operations.
type Logger interface {
	Debugf(format string, a ...any)
	Infof(format string, a ...any)
	Warnf(format string, a ...any)
	Errf(format string, a ...any)
}

// TerraformExecutor defines the interface for running terraform commands.
type TerraformExecutor interface {
	Init(ctx context.Context, project config.ProjectConfig) (output string, err error)
	Plan(ctx context.Context, project config.ProjectConfig) (result drift.DriftResult, err error)
}

// DirectExecutor implements TerraformExecutor by calling the terraform binary directly.
type DirectExecutor struct {
	BinDir         string
	DefaultVersion string
	PlanTimeout    time.Duration
	Logger         Logger
}

// NewDirectExecutor creates a new DirectExecutor with the given configuration.
func NewDirectExecutor(binDir string, defaultVersion string, planTimeout time.Duration, logger Logger) (executor *DirectExecutor) {
	executor = &DirectExecutor{
		BinDir:         binDir,
		DefaultVersion: defaultVersion,
		PlanTimeout:    planTimeout,
		Logger:         logger,
	}

	return executor
}

// Init runs terraform init for the given project.
func (e *DirectExecutor) Init(ctx context.Context, project config.ProjectConfig) (output string, err error) {
	bin := e.resolveBinary(project)
	args := []string{"init", "-input=false", "-no-color"}
	args = append(args, project.InitArgs...)

	e.Logger.Infof("running terraform init: dir=%s workspace=%s", project.Dir, project.Workspace)

	output, err = e.runCommand(ctx, bin, project.Dir, project.EnvVars, args...)
	if err != nil {
		err = fmt.Errorf("terraform init failed: %w", err)

		return output, err
	}

	return output, err
}

// Plan runs terraform plan with detailed-exitcode and returns a DriftResult.
func (e *DirectExecutor) Plan(ctx context.Context, project config.ProjectConfig) (result drift.DriftResult, err error) {
	bin := e.resolveBinary(project)
	args := []string{"plan", "-input=false", "-detailed-exitcode", "-no-color"}
	args = append(args, project.PlanArgs...)

	result.Project = drift.ProjectIdentifier{
		Name:      project.Name,
		Dir:       project.Dir,
		Workspace: project.Workspace,
	}

	start := time.Now()

	e.Logger.Infof("running terraform plan: dir=%s workspace=%s", project.Dir, project.Workspace)

	output, runErr := e.runCommand(ctx, bin, project.Dir, project.EnvVars, args...)

	result.Duration = time.Since(start)
	result.Timestamp = time.Now()
	result.Output = output

	result, err = interpretPlanResult(result, output, runErr)

	return result, err
}

func interpretPlanResult(result drift.DriftResult, output string, runErr error) (interpreted drift.DriftResult, err error) {
	interpreted = result

	if runErr == nil {
		// Exit code 0: no changes.
		interpreted.Outcome = drift.PlanOutcomeClean

		return interpreted, err
	}

	exitErr, ok := asExitError(runErr)
	if !ok {
		// Not an exit code error (e.g., binary not found).
		interpreted.Outcome = drift.PlanOutcomeError
		interpreted.Error = runErr.Error()
		err = fmt.Errorf("terraform plan execution failed: %w", runErr)

		return interpreted, err
	}

	interpreted = handleExitCode(interpreted, output, exitErr.ExitCode())

	return interpreted, err
}

func handleExitCode(result drift.DriftResult, output string, exitCode int) (handled drift.DriftResult) {
	handled = result

	switch exitCode {
	case 2:
		// Exit code 2: drift detected.
		handled.Outcome = drift.PlanOutcomeDrift

		counts, parseErr := ParsePlanOutput(output)
		if parseErr == nil {
			handled.AddCount = counts.Add
			handled.ChangeCount = counts.Change
			handled.DestroyCount = counts.Destroy
		}
	default:
		// Exit code 1 or other: error.
		handled.Outcome = drift.PlanOutcomeError
		handled.Error = fmt.Sprintf("terraform plan exited with code %d", exitCode)
	}

	return handled
}

func asExitError(err error) (exitErr *exec.ExitError, ok bool) {
	ok = errors.As(err, &exitErr)

	return exitErr, ok
}

func (e *DirectExecutor) resolveBinary(project config.ProjectConfig) (bin string) {
	version := project.TerraformVersion
	if version == "" {
		version = e.DefaultVersion
	}

	if version != "" && e.BinDir != "" {
		distribution := project.Distribution
		if distribution == "" {
			distribution = "terraform"
		}

		bin = filepath.Join(e.BinDir, distribution+version)

		return bin
	}

	bin = "terraform"

	return bin
}

func (e *DirectExecutor) runCommand(ctx context.Context, bin string, dir string, envVars map[string]string, args ...string) (output string, err error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir

	cmd.Env = append(cmd.Environ(), "TF_IN_AUTOMATION=true")

	for k, v := range envVars {
		cmd.Env = append(cmd.Env, k+"="+v)
	}

	var stdout, stderr bytes.Buffer

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	output = stdout.String() + stderr.String()

	return output, err
}
