package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseAtlantisConfig(t *testing.T) {
	t.Parallel()

	content := `
version: 3
projects:
  - name: networking
    dir: envs/prod/networking
    workspace: prod
    terraform_version: "1.5.7"
    terraform_distribution: terraform
  - name: compute
    dir: envs/staging/compute
    workspace: staging
  - dir: envs/dev/storage
`

	repoDir := t.TempDir()
	cfgPath := filepath.Join(repoDir, "atlantis.yaml")

	writeErr := os.WriteFile(cfgPath, []byte(content), 0o600)
	if writeErr != nil {
		t.Fatalf("writing atlantis config: %v", writeErr)
	}

	projects, err := ParseAtlantisConfig(repoDir, "atlantis.yaml")
	if err != nil {
		t.Fatalf("ParseAtlantisConfig() error = %v", err)
	}

	if len(projects) != 3 {
		t.Fatalf("len(projects) = %d, want 3", len(projects))
	}

	// First project: fully specified.
	if projects[0].Name != "networking" {
		t.Errorf("projects[0].Name = %q, want %q", projects[0].Name, "networking")
	}

	expectedDir := filepath.Join(repoDir, "envs/prod/networking")
	if projects[0].Dir != expectedDir {
		t.Errorf("projects[0].Dir = %q, want %q", projects[0].Dir, expectedDir)
	}

	if projects[0].Workspace != "prod" {
		t.Errorf("projects[0].Workspace = %q, want %q", projects[0].Workspace, "prod")
	}

	if projects[0].TerraformVersion != "1.5.7" {
		t.Errorf("projects[0].TerraformVersion = %q, want %q", projects[0].TerraformVersion, "1.5.7")
	}

	if projects[0].Distribution != "terraform" {
		t.Errorf("projects[0].Distribution = %q, want %q", projects[0].Distribution, "terraform")
	}

	// Second project: name and workspace specified.
	if projects[1].Name != "compute" {
		t.Errorf("projects[1].Name = %q, want %q", projects[1].Name, "compute")
	}

	if projects[1].Workspace != "staging" {
		t.Errorf("projects[1].Workspace = %q, want %q", projects[1].Workspace, "staging")
	}

	// Third project: minimal - name defaults to dir.
	if projects[2].Name != "envs/dev/storage" {
		t.Errorf("projects[2].Name = %q, want %q", projects[2].Name, "envs/dev/storage")
	}

	if projects[2].Workspace != "default" {
		t.Errorf("projects[2].Workspace = %q, want %q", projects[2].Workspace, "default")
	}
}

func TestParseAtlantisConfigAbsolutePath(t *testing.T) {
	t.Parallel()

	content := `
version: 3
projects:
  - name: test
    dir: /absolute/path
    workspace: prod
`

	repoDir := t.TempDir()
	cfgPath := filepath.Join(repoDir, "atlantis.yaml")

	writeErr := os.WriteFile(cfgPath, []byte(content), 0o600)
	if writeErr != nil {
		t.Fatalf("writing atlantis config: %v", writeErr)
	}

	projects, err := ParseAtlantisConfig(repoDir, cfgPath)
	if err != nil {
		t.Fatalf("ParseAtlantisConfig() error = %v", err)
	}

	if projects[0].Dir != "/absolute/path" {
		t.Errorf("projects[0].Dir = %q, want %q", projects[0].Dir, "/absolute/path")
	}
}

func TestParseAtlantisConfigMissingFile(t *testing.T) {
	t.Parallel()

	_, err := ParseAtlantisConfig("/nonexistent", "atlantis.yaml")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestParseAtlantisConfigInvalidYAML(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "atlantis.yaml")

	writeErr := os.WriteFile(cfgPath, []byte("{{invalid"), 0o600)
	if writeErr != nil {
		t.Fatalf("writing atlantis config: %v", writeErr)
	}

	_, err := ParseAtlantisConfig(dir, "atlantis.yaml")
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}
