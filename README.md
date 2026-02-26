# terraform-monitor

Terraform drift detection service with Prometheus metrics.

Terraform applies once and exits. There is no background convergence. Drift goes
undetected until someone runs `terraform plan`, which could be days or never.
terraform-monitor closes that gap by running `terraform plan -detailed-exitcode`
on a schedule against multiple directories, exposing Prometheus metrics for drift
detection, and producing structured JSON logs for Loki/Grafana.

## Features

- **Scheduled drift detection** for multiple terraform directories.
- **Prometheus metrics** for alerting on drift, plan failures, and stale checks.
- **Atlantis compatibility** --- reads `atlantis.yaml` project definitions directly.
- **Multi-version support** --- each project can target a different terraform version.
- **OpenTofu support** --- configurable distribution per project.
- **Concurrency control** --- limits parallel plan executions.
- **Structured JSON logging** --- ready for Loki/Grafana ingestion.
- **Kubernetes-native** --- Kustomize manifests, ServiceMonitor, Grafana dashboard.

## How It Works

```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│   Scheduler  │────▶│ terraform    │────▶│  Prometheus   │
│  (per project│     │ init + plan  │     │  /metrics     │
│   interval)  │     │              │     │               │
└──────────────┘     └──────────────┘     └──────────────┘
                           │                     │
                           ▼                     ▼
                     ┌──────────────┐     ┌──────────────┐
                     │  JSON logs   │     │   Grafana     │
                     │  (stdout)    │     │  dashboard    │
                     └──────────────┘     └──────────────┘
```

For each configured project, terraform-monitor:

1. Runs `terraform init -input=false -no-color`.
2. Runs `terraform plan -input=false -detailed-exitcode -no-color`.
3. Interprets the exit code (0=clean, 2=drift, 1=error).
4. Parses resource counts from plan output.
5. Updates Prometheus metrics and emits a structured log line.

## Quick Start

### Binary

```bash
# Build from source
make build

# Run with a config file
./bin/terraform-monitor serve --config examples/config.yaml
```

### Docker

```bash
docker run -d \
  -p 9090:9090 \
  -v /path/to/config.yaml:/etc/terraform-monitor/config.yaml:ro \
  -v /path/to/terraform:/terraform:ro \
  ghcr.io/nikogura/terraform-monitor:latest
```

### Kubernetes

```bash
# Deploy base (customize the configmap first)
kubectl apply -k kubernetes/base

# Or use an overlay
cp -r kubernetes/overlays/example kubernetes/overlays/myenv
# Edit config.yaml and kustomization.yaml
kubectl apply -k kubernetes/overlays/myenv
```

See [kubernetes/README.md](kubernetes/README.md) for full deployment documentation.

## Configuration

terraform-monitor is configured via a YAML file passed with `--config`.

### Minimal Config

```yaml
projects:
  - name: networking-prod
    dir: /terraform/prod/networking
    workspace: prod
```

### Full Config Reference

See [examples/config.yaml](examples/config.yaml) for all options with documentation.

### Atlantis Config Mode

Instead of maintaining a separate project list, point terraform-monitor at an
existing `atlantis.yaml`:

```yaml
atlantis_config_file: atlantis.yaml
atlantis_repo_dir: /path/to/terraform/repo
```

terraform-monitor reads `projects[].dir`, `workspace`, `terraform_version`, and
`terraform_distribution` from the atlantis config. No Atlantis imports --- it
parses the YAML directly.

See [examples/atlantis-mode.yaml](examples/atlantis-mode.yaml).

## Prometheus Metrics

| Metric | Type | Description |
|--------|------|-------------|
| `terraform_drift_detected` | gauge | Whether drift was detected (1=drift, 0=clean). |
| `terraform_drift_resources` | gauge | Number of resources with drift. |
| `terraform_drift_last_check_timestamp` | gauge | Unix timestamp of the last check. |
| `terraform_plan_success` | gauge | Whether the last plan succeeded (1=success, 0=error). |
| `terraform_plan_duration_seconds` | gauge | Duration of the last plan in seconds. |
| `terraform_drift_detections_total` | counter | Total number of drift detections. |

All metrics carry `workspace`, `directory`, and `project` labels.

### Alerting Rules

Pre-built Prometheus alerting rules are provided in
[deploy/prometheus/alerts.yml](deploy/prometheus/alerts.yml):

- **TerraformDriftDetected** --- drift present for more than 5 minutes.
- **TerraformPlanFailing** --- plan errors for more than 15 minutes.
- **TerraformDriftCheckStale** --- no check completed in 2 hours.
- **TerraformDriftHighResourceCount** --- more than 10 drifted resources.

### Grafana Dashboard

Import [deploy/grafana/dashboard.json](deploy/grafana/dashboard.json) into Grafana
for a pre-built dashboard with drift status, resource counts, plan success rates,
plan duration, detection rate, and check staleness panels.

## Endpoints

| Path | Description |
|------|-------------|
| `/metrics` | Prometheus metrics (text format). |
| `/healthz` | Health check (returns `{"status":"ok"}`). |

## Multi-Version Terraform

terraform-monitor resolves the terraform binary per project:

```
<terraform_bin_dir>/<distribution><terraform_version>
```

For example, with `terraform_bin_dir: /usr/local/bin` and `terraform_version: "1.5.7"`:

```
/usr/local/bin/terraform1.5.7
```

For OpenTofu: set `distribution: tofu` and `terraform_version: "1.6.0"` to resolve:

```
/usr/local/bin/tofu1.6.0
```

This matches the binary naming convention used by Atlantis.

## Architecture

```
terraform-monitor/
├── cmd/                     # Cobra CLI commands
│   ├── root.go              # Root command + --config flag
│   ├── serve.go             # serve subcommand (main entry point)
│   └── version.go           # version subcommand
├── pkg/
│   ├── config/              # YAML config loading + atlantis.yaml parser
│   ├── drift/               # Core types (PlanOutcome, DriftResult)
│   ├── executor/            # TerraformExecutor interface + plan output parser
│   ├── metrics/             # Prometheus metric definitions
│   ├── monitor/             # Drift check scheduler with concurrency control
│   └── server/              # HTTP server (/metrics, /healthz)
├── kubernetes/              # Kustomize deployment manifests
├── deploy/                  # Grafana dashboard + Prometheus alerts
└── examples/                # Example configuration files
```

### Atlantis PR-Back Strategy

terraform-monitor is designed for dual use: standalone service and PR-able back
into Atlantis as a scheduled job. The `TerraformExecutor` interface decouples
plan execution from the monitor. In standalone mode, `DirectExecutor` calls the
terraform binary via `os/exec`. When contributed to Atlantis, the same interface
gets an adapter wrapping `tfclient.Client` that constructs a minimal
`ProjectContext`. The monitor, metrics, parser, and config code transfers
unchanged --- only the executor implementation swaps.

## Development

```bash
# Install dependencies
go mod download

# Install linters
go install github.com/nikogura/namedreturns@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run linters
make lint

# Run tests
make test

# Build binary
make build

# Build Docker image
make docker-build
```

## License

MIT License. See [LICENSE](LICENSE).
