# Example IAM role for terraform-monitor using IRSA (IAM Roles for Service Accounts).
#
# This role allows a Kubernetes ServiceAccount to authenticate to AWS via an
# OIDC identity provider, giving terraform-monitor the permissions it needs
# to run terraform plan against your state.
#
# Adjust the OIDC provider, account IDs, bucket names, and target roles
# for your environment.

# --- Variables ---

variable "oidc_provider_arn" {
  description = "ARN of the OIDC identity provider for your EKS/K8s cluster"
  type        = string
}

variable "oidc_provider_url" {
  description = "URL of the OIDC identity provider (without https://)"
  type        = string
}

variable "terraform_monitor_namespace" {
  description = "Kubernetes namespace where terraform-monitor runs"
  type        = string
  default     = "terraform-monitor"
}

variable "terraform_monitor_service_account" {
  description = "Kubernetes ServiceAccount name for terraform-monitor"
  type        = string
  default     = "terraform-monitor"
}

variable "terraform_state_bucket_arns" {
  description = "ARNs of S3 buckets containing terraform state files"
  type        = list(string)
}

variable "dynamodb_lock_table_arns" {
  description = "ARNs of DynamoDB tables used for terraform state locking"
  type        = list(string)
  default     = []
}

variable "target_account_role_arns" {
  description = "ARNs of roles in target accounts that terraform-monitor can assume for cross-account plans"
  type        = list(string)
  default     = []
}

# --- IAM Role ---

resource "aws_iam_role" "terraform_monitor" {
  name = "terraform-monitor"

  assume_role_policy = jsonencode({
    "Version" : "2012-10-17",
    "Statement" : [
      {
        "Effect" : "Allow",
        "Principal" : {
          "Federated" : var.oidc_provider_arn,
        },
        "Action" : "sts:AssumeRoleWithWebIdentity",
        "Condition" : {
          "StringEquals" : {
            "${var.oidc_provider_url}:sub" : "system:serviceaccount:${var.terraform_monitor_namespace}:${var.terraform_monitor_service_account}",
            "${var.oidc_provider_url}:aud" : "sts.amazonaws.com",
          }
        }
      }
    ]
  })
}

# --- IAM Policy ---

resource "aws_iam_policy" "terraform_monitor" {
  name = "terraform-monitor"

  policy = jsonencode({
    "Version" : "2012-10-17",
    "Statement" : concat(
      [
        # Read-only access to terraform state buckets.
        # terraform plan needs to read state but does not need to write it.
        {
          "Effect" : "Allow",
          "Action" : [
            "s3:GetObject",
            "s3:ListBucket",
          ],
          "Resource" : flatten([
            for arn in var.terraform_state_bucket_arns : [arn, "${arn}/*"]
          ]),
        },
      ],

      # DynamoDB state locking (optional).
      # terraform init acquires a lock even for plan-only runs.
      length(var.dynamodb_lock_table_arns) > 0 ? [
        {
          "Effect" : "Allow",
          "Action" : [
            "dynamodb:GetItem",
            "dynamodb:PutItem",
            "dynamodb:DeleteItem",
          ],
          "Resource" : var.dynamodb_lock_table_arns,
        },
      ] : [],

      # Cross-account role assumption (optional).
      # Required when terraform providers assume into target accounts.
      length(var.target_account_role_arns) > 0 ? [
        {
          "Effect" : "Allow",
          "Action" : [
            "sts:AssumeRole",
          ],
          "Resource" : var.target_account_role_arns,
        },
      ] : [],
    )
  })
}

resource "aws_iam_role_policy_attachment" "terraform_monitor" {
  policy_arn = aws_iam_policy.terraform_monitor.arn
  role       = aws_iam_role.terraform_monitor.name
  depends_on = [
    aws_iam_role.terraform_monitor,
    aws_iam_policy.terraform_monitor,
  ]
}

# --- Outputs ---

output "terraform_monitor_role_arn" {
  description = "ARN to use in the ServiceAccount eks.amazonaws.com/role-arn annotation"
  value       = aws_iam_role.terraform_monitor.arn
}
