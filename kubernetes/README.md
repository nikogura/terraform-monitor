# Terraform Monitor Kubernetes Deployment

Kustomize manifests for deploying terraform-monitor to Kubernetes.

## Quick Start

```bash
# Preview what will be deployed
kubectl kustomize kubernetes/base

# Deploy the base configuration
kubectl apply -k kubernetes/base

# Or create your own overlay (recommended)
cp -r kubernetes/overlays/example kubernetes/overlays/myenv
# Edit kubernetes/overlays/myenv/kustomization.yaml and config.yaml
kubectl apply -k kubernetes/overlays/myenv
```

## Structure

```
kubernetes/
├── base/                    # Base resources
│   ├── kustomization.yaml
│   ├── namespace.yaml
│   ├── deployment.yaml
│   ├── service.yaml
│   ├── serviceaccount.yaml
│   ├── servicemonitor.yaml
│   └── configmap.yaml
└── overlays/
    └── example/             # Example overlay
        ├── kustomization.yaml
        └── config.yaml
```

## Setting the Version

Update the image tag in your overlay's `kustomization.yaml`:

```yaml
images:
  - name: ghcr.io/nikogura/terraform-monitor
    newTag: "0.0.1"
```

Or use kustomize CLI:

```bash
cd kubernetes/overlays/myenv
kustomize edit set image ghcr.io/nikogura/terraform-monitor:0.0.1
```

## Configuration

The base configmap ships with an empty project list. Override it in your overlay
by providing a `config.yaml` file and adding a `configMapGenerator` to your
overlay's kustomization:

```yaml
configMapGenerator:
  - name: terraform-monitor
    behavior: replace
    files:
      - config.yaml
```

See `examples/config.yaml` in the repository root for all available options.

### Inline Projects

```yaml
projects:
  - name: networking-prod
    dir: /terraform/prod/networking
    workspace: prod
    terraform_version: "1.5.7"
  - name: compute-staging
    dir: /terraform/staging/compute
    workspace: staging
    check_interval: 15m
```

### Atlantis Config Mode

Point at an existing `atlantis.yaml` instead of maintaining a second project list:

```yaml
atlantis_config_file: atlantis.yaml
atlantis_repo_dir: /terraform/repo
```

## Terraform Binary Access

The deployment must have access to the terraform binary. Options:

1. **Init container** that downloads the required terraform versions into a shared volume.
2. **Custom image** that bundles terraform alongside terraform-monitor.
3. **Volume mount** from a host path or PVC containing pre-installed binaries.

Example init container patch for your overlay:

```yaml
patches:
  - patch: |-
      - op: add
        path: /spec/template/spec/initContainers
        value:
          - name: install-terraform
            image: hashicorp/terraform:1.5.7
            command: ["cp", "/bin/terraform", "/terraform-bin/terraform1.5.7"]
            volumeMounts:
              - name: terraform-bin
                mountPath: /terraform-bin
      - op: add
        path: /spec/template/spec/volumes/-
        value:
          name: terraform-bin
          emptyDir: {}
      - op: add
        path: /spec/template/spec/containers/0/volumeMounts/-
        value:
          name: terraform-bin
          mountPath: /usr/local/bin
          readOnly: true
    target:
      kind: Deployment
      name: terraform-monitor
```

## AWS Authentication (IRSA)

When running in an EKS or IRSA-enabled Kubernetes cluster, terraform-monitor
authenticates to AWS using IAM Roles for Service Accounts. This lets the pod
assume an IAM role without static credentials.

### How it works

1. An OIDC identity provider is registered in IAM for your cluster.
2. An IAM role trusts the OIDC provider with a condition matching
   `system:serviceaccount:<namespace>:<service-account>`.
3. The Kubernetes ServiceAccount is annotated with the role ARN.
4. AWS SDKs in the pod (and by extension, `terraform`) automatically pick up
   the projected token and assume the role.

### ServiceAccount annotation

Add the IRSA annotation in your overlay's ServiceAccount or via a kustomize
patch:

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: terraform-monitor
  annotations:
    eks.amazonaws.com/role-arn: arn:aws:iam::ACCOUNT_ID:role/terraform-monitor
```

### IAM role requirements

The IAM role needs at minimum:

| Permission | Resource | Purpose |
|------------|----------|---------|
| `s3:GetObject`, `s3:ListBucket` | State buckets + `/*` | Read terraform state |
| `dynamodb:GetItem`, `dynamodb:PutItem`, `dynamodb:DeleteItem` | Lock tables | State locking during plan |
| `sts:AssumeRole` | Target account roles | Cross-account provider assume_role |

For cross-account setups, each target account needs a role that the
terraform-monitor role can assume. These target-account roles need enough
permissions for `terraform plan` to read resource state (typically read-only
access to the services managed by terraform).

An example Terraform module for the IAM role is provided in
[examples/irsa-role.tf](../examples/irsa-role.tf).

### Trust policy

The OIDC trust policy on the IAM role should look like:

```json
{
  "Effect": "Allow",
  "Principal": {
    "Federated": "arn:aws:iam::ACCOUNT_ID:oidc-provider/OIDC_URL"
  },
  "Action": "sts:AssumeRoleWithWebIdentity",
  "Condition": {
    "StringEquals": {
      "OIDC_URL:sub": "system:serviceaccount:terraform-monitor:terraform-monitor",
      "OIDC_URL:aud": "sts.amazonaws.com"
    }
  }
}
```

Replace `ACCOUNT_ID` and `OIDC_URL` with your values.

## Prometheus Integration

The base includes a `ServiceMonitor` for Prometheus Operator. If you do not use
Prometheus Operator, remove `servicemonitor.yaml` from the base `kustomization.yaml`
and scrape `/metrics` on port 9090 directly.

Alerting rules are provided in `deploy/prometheus/alerts.yml` in the repository root.

## Health Checks

The deployment includes liveness and readiness probes on the `/healthz` endpoint
(port 9090). Adjust timing in your overlay if terraform init/plan takes a long time
on first startup.

## Mounting Terraform State Directories

The base deploys an `emptyDir` for `/terraform`. In production, replace this with
a volume that contains (or clones) your terraform configuration directories:

```yaml
patches:
  - patch: |-
      - op: replace
        path: /spec/template/spec/volumes/1
        value:
          name: terraform-dirs
          persistentVolumeClaim:
            claimName: terraform-state
    target:
      kind: Deployment
      name: terraform-monitor
```

Or use a git-sync sidecar to keep directories up to date.
