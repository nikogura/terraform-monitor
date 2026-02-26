package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// atlantisConfig represents the top-level atlantis.yaml structure.
type atlantisConfig struct {
	Projects []atlantisProject `yaml:"projects"`
}

// atlantisProject represents a single project entry in atlantis.yaml.
type atlantisProject struct {
	Name                  string `yaml:"name"`
	Dir                   string `yaml:"dir"`
	Workspace             string `yaml:"workspace"`
	TerraformVersion      string `yaml:"terraform_version"`
	TerraformDistribution string `yaml:"terraform_distribution"`
}

// ParseAtlantisConfig reads an atlantis.yaml file and converts its project
// definitions into terraform-monitor ProjectConfig entries.
func ParseAtlantisConfig(repoDir string, configFile string) (projects []ProjectConfig, err error) {
	configPath := configFile
	if !filepath.IsAbs(configPath) {
		configPath = filepath.Join(repoDir, configPath)
	}

	var data []byte

	data, err = os.ReadFile(configPath)
	if err != nil {
		err = fmt.Errorf("reading atlantis config: %w", err)

		return projects, err
	}

	var ac atlantisConfig

	err = yaml.Unmarshal(data, &ac)
	if err != nil {
		err = fmt.Errorf("parsing atlantis config: %w", err)

		return projects, err
	}

	projects = make([]ProjectConfig, 0, len(ac.Projects))

	for _, ap := range ac.Projects {
		pc := convertAtlantisProject(ap, repoDir)
		projects = append(projects, pc)
	}

	return projects, err
}

func convertAtlantisProject(ap atlantisProject, repoDir string) (pc ProjectConfig) {
	pc.Name = ap.Name
	pc.Workspace = ap.Workspace
	pc.TerraformVersion = ap.TerraformVersion
	pc.Distribution = ap.TerraformDistribution

	// Atlantis uses relative paths from repo root.
	if filepath.IsAbs(ap.Dir) {
		pc.Dir = ap.Dir
	} else {
		pc.Dir = filepath.Join(repoDir, ap.Dir)
	}

	if pc.Name == "" {
		pc.Name = ap.Dir
	}

	if pc.Workspace == "" {
		pc.Workspace = "default"
	}

	return pc
}
