package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadConfigValid(t *testing.T) {
	t.Parallel()

	content := `
listen_addr: ":8080"
check_interval: 15m
terraform_bin_dir: /usr/local/bin
default_terraform_version: "1.5.7"
default_distribution: terraform
log_level: debug
plan_timeout: 5m
concurrency: 4

projects:
  - name: networking-prod
    dir: /terraform/prod/networking
    workspace: prod
    terraform_version: "1.5.7"
  - name: compute-staging
    dir: /terraform/staging/compute
    workspace: staging
    check_interval: 10m
`

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")

	writeErr := os.WriteFile(cfgPath, []byte(content), 0o600)
	if writeErr != nil {
		t.Fatalf("writing test config: %v", writeErr)
	}

	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.ListenAddr != ":8080" {
		t.Errorf("ListenAddr = %q, want %q", cfg.ListenAddr, ":8080")
	}

	if cfg.CheckInterval != 15*time.Minute {
		t.Errorf("CheckInterval = %v, want %v", cfg.CheckInterval, 15*time.Minute)
	}

	if cfg.Concurrency != 4 {
		t.Errorf("Concurrency = %d, want %d", cfg.Concurrency, 4)
	}

	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, "debug")
	}

	if len(cfg.Projects) != 2 {
		t.Fatalf("len(Projects) = %d, want 2", len(cfg.Projects))
	}

	if cfg.Projects[0].Name != "networking-prod" {
		t.Errorf("Projects[0].Name = %q, want %q", cfg.Projects[0].Name, "networking-prod")
	}

	if cfg.Projects[0].TerraformVersion != "1.5.7" {
		t.Errorf("Projects[0].TerraformVersion = %q, want %q", cfg.Projects[0].TerraformVersion, "1.5.7")
	}

	if cfg.Projects[1].CheckInterval != 10*time.Minute {
		t.Errorf("Projects[1].CheckInterval = %v, want %v", cfg.Projects[1].CheckInterval, 10*time.Minute)
	}
}

func TestLoadConfigDefaults(t *testing.T) {
	t.Parallel()

	content := `
projects:
  - name: test
    dir: /terraform/test
`

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")

	writeErr := os.WriteFile(cfgPath, []byte(content), 0o600)
	if writeErr != nil {
		t.Fatalf("writing test config: %v", writeErr)
	}

	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if cfg.ListenAddr != DefaultListenAddr {
		t.Errorf("ListenAddr = %q, want %q", cfg.ListenAddr, DefaultListenAddr)
	}

	if cfg.CheckInterval != DefaultCheckInterval {
		t.Errorf("CheckInterval = %v, want %v", cfg.CheckInterval, DefaultCheckInterval)
	}

	if cfg.PlanTimeout != DefaultPlanTimeout {
		t.Errorf("PlanTimeout = %v, want %v", cfg.PlanTimeout, DefaultPlanTimeout)
	}

	if cfg.Concurrency != DefaultConcurrency {
		t.Errorf("Concurrency = %d, want %d", cfg.Concurrency, DefaultConcurrency)
	}

	if cfg.Projects[0].Workspace != "default" {
		t.Errorf("Projects[0].Workspace = %q, want %q", cfg.Projects[0].Workspace, "default")
	}

	if cfg.Projects[0].Distribution != DefaultDistribution {
		t.Errorf("Projects[0].Distribution = %q, want %q", cfg.Projects[0].Distribution, DefaultDistribution)
	}
}

func TestLoadConfigMissingFile(t *testing.T) {
	t.Parallel()

	_, err := LoadConfig("/nonexistent/config.yaml")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestLoadConfigInvalidYAML(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")

	writeErr := os.WriteFile(cfgPath, []byte("{{invalid yaml"), 0o600)
	if writeErr != nil {
		t.Fatalf("writing test config: %v", writeErr)
	}

	_, err := LoadConfig(cfgPath)
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestLoadConfigValidationErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		content string
	}{
		{
			name: "missing project dir",
			content: `
projects:
  - name: test
`,
		},
		{
			name: "missing project name",
			content: `
projects:
  - dir: /terraform/test
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			cfgPath := filepath.Join(dir, "config.yaml")

			writeErr := os.WriteFile(cfgPath, []byte(tt.content), 0o600)
			if writeErr != nil {
				t.Fatalf("writing test config: %v", writeErr)
			}

			_, err := LoadConfig(cfgPath)
			if err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestResolveProjectsInline(t *testing.T) {
	t.Parallel()

	cfg := Config{
		Projects: []ProjectConfig{
			{Name: "test", Dir: "/test", Workspace: "default"},
		},
	}

	projects, err := cfg.ResolveProjects()
	if err != nil {
		t.Fatalf("ResolveProjects() error = %v", err)
	}

	if len(projects) != 1 {
		t.Fatalf("len(projects) = %d, want 1", len(projects))
	}

	if projects[0].Name != "test" {
		t.Errorf("projects[0].Name = %q, want %q", projects[0].Name, "test")
	}
}

func TestResolveProjectsNoConfig(t *testing.T) {
	t.Parallel()

	cfg := Config{}

	_, err := cfg.ResolveProjects()
	if err == nil {
		t.Fatal("expected error when no projects configured")
	}
}
