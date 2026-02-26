package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Default configuration values.
const (
	DefaultListenAddr    = ":9090"
	DefaultCheckInterval = 30 * time.Minute
	DefaultPlanTimeout   = 10 * time.Minute
	DefaultConcurrency   = 2
	DefaultLogLevel      = "info"
	DefaultDistribution  = "terraform"
)

// Config holds the top-level configuration for the terraform-monitor service.
type Config struct {
	ListenAddr              string          `yaml:"listen_addr"`
	CheckInterval           time.Duration   `yaml:"check_interval"`
	TerraformBinDir         string          `yaml:"terraform_bin_dir"`
	DefaultTerraformVersion string          `yaml:"default_terraform_version"`
	DefaultDistribution     string          `yaml:"default_distribution"`
	DownloadAllowed         bool            `yaml:"download_allowed"`
	LogLevel                string          `yaml:"log_level"`
	PlanTimeout             time.Duration   `yaml:"plan_timeout"`
	Concurrency             int             `yaml:"concurrency"`
	Projects                []ProjectConfig `yaml:"projects"`
	AtlantisConfigFile      string          `yaml:"atlantis_config_file"`
	AtlantisRepoDir         string          `yaml:"atlantis_repo_dir"`
}

// ProjectConfig holds configuration for a single terraform project to monitor.
type ProjectConfig struct {
	Name             string            `yaml:"name"`
	Dir              string            `yaml:"dir"`
	Workspace        string            `yaml:"workspace"`
	TerraformVersion string            `yaml:"terraform_version"`
	Distribution     string            `yaml:"distribution"`
	CheckInterval    time.Duration     `yaml:"check_interval"`
	InitArgs         []string          `yaml:"init_args"`
	PlanArgs         []string          `yaml:"plan_args"`
	EnvVars          map[string]string `yaml:"env_vars"`
}

// LoadConfig reads and parses a YAML configuration file.
func LoadConfig(path string) (cfg Config, err error) {
	var data []byte

	data, err = os.ReadFile(path)
	if err != nil {
		err = fmt.Errorf("reading config file: %w", err)

		return cfg, err
	}

	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		err = fmt.Errorf("parsing config file: %w", err)

		return cfg, err
	}

	applyDefaults(&cfg)

	err = validate(&cfg)
	if err != nil {
		return cfg, err
	}

	return cfg, err
}

// ResolveProjects returns the list of projects to monitor, either from inline
// configuration or by parsing an atlantis.yaml file.
func (c Config) ResolveProjects() (projects []ProjectConfig, err error) {
	if len(c.Projects) > 0 {
		projects = c.Projects

		return projects, err
	}

	if c.AtlantisConfigFile != "" {
		projects, err = ParseAtlantisConfig(c.AtlantisRepoDir, c.AtlantisConfigFile)
		if err != nil {
			err = fmt.Errorf("parsing atlantis config: %w", err)

			return projects, err
		}

		return projects, err
	}

	err = errors.New("no projects configured: set either 'projects' or 'atlantis_config_file'")

	return projects, err
}

func applyDefaults(cfg *Config) {
	if cfg.ListenAddr == "" {
		cfg.ListenAddr = DefaultListenAddr
	}

	if cfg.CheckInterval == 0 {
		cfg.CheckInterval = DefaultCheckInterval
	}

	if cfg.PlanTimeout == 0 {
		cfg.PlanTimeout = DefaultPlanTimeout
	}

	if cfg.Concurrency == 0 {
		cfg.Concurrency = DefaultConcurrency
	}

	if cfg.LogLevel == "" {
		cfg.LogLevel = DefaultLogLevel
	}

	if cfg.DefaultDistribution == "" {
		cfg.DefaultDistribution = DefaultDistribution
	}

	for i := range cfg.Projects {
		if cfg.Projects[i].Workspace == "" {
			cfg.Projects[i].Workspace = "default"
		}

		if cfg.Projects[i].Distribution == "" {
			cfg.Projects[i].Distribution = cfg.DefaultDistribution
		}

		if cfg.Projects[i].TerraformVersion == "" {
			cfg.Projects[i].TerraformVersion = cfg.DefaultTerraformVersion
		}
	}
}

func validate(cfg *Config) (err error) {
	if cfg.Concurrency < 1 {
		err = fmt.Errorf("concurrency must be at least 1, got %d", cfg.Concurrency)

		return err
	}

	for i, p := range cfg.Projects {
		if p.Dir == "" {
			err = fmt.Errorf("project %d: dir is required", i)

			return err
		}

		if p.Name == "" {
			err = fmt.Errorf("project %d: name is required", i)

			return err
		}
	}

	return err
}
