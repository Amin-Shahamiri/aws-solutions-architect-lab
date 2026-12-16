# IAM Best Practices

This guide applies the least-privilege, security, operational, and cost
principles from the [IAM architecture](/Users/nasri/AI/aws-solutions-architect-lab/01-iam/architecture.md)
to the initial learning lab.

## Core IAM Principles

| Principle | Recommended practice |
|---|---|
| Least privilege | Start with the minimum actions and resources needed, then add only demonstrated requirements |
| Temporary credentials | Use roles and AWS STS instead of static access keys for people and AWS workloads |
| Centralized identity | Use IAM Identity Center or an identity provider for human access |
| Separation of duties | Separate administrator, learner, Terraform, and application identities |
| Traceability | Use CloudTrail and consistent ownership and lab tags |
| Small blast radius | Scope permissions by account, region, resource, and lab name |
| Defense in depth | Combine policies, permissions boundaries, SCPs, and resource policies |

## Human Access

### Recommended

- Use a central identity provider or IAM Identity Center for Amin and Alireza.
- Assign people to groups or permission sets instead of applying policies
  directly to individual users.
- Use separate roles for read-only learning and lab administration.
- Require multi-factor authentication for console access where supported.
- Rotate or revoke temporary sessions and browser credentials when a lab ends.
- Use short role-session durations for interactive and Terraform work.

### Avoid

- Creating shared IAM users.
- Creating long-lived access keys for console users.
- Attaching administrator policies to everyday identities.
- Giving both learners the same local IAM user credentials.
- Disabling MFA because the local emulator does not support it.

## Workload Access

AWS services should receive permissions through IAM roles.

Examples include:

- An EC2 instance profile for an application running on EC2.
- A role for Terraform execution instead of credentials in provider settings.
- A task role for ECS tasks.
- A role for Lambda functions.

The role trust policy must allow only the AWS service or principal that needs
it. The role permissions policy must allow only the actions required by that
workload.

Do not:

- Store access keys in EC2 user data.
- Store secrets in application source code.
- Put credentials in Terraform variables or state.
- Reuse one broad role across unrelated workloads.

## Policies

### Write narrow policies

Prefer explicit actions and resource ARNs:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "ReadLabBucket",
      "Effect": "Allow",
      "Action": [
        "s3:GetObject",
        "s3:ListBucket"
      ],
      "Resource": [
        "arn:aws:s3:::learning-lab-example",
        "arn:aws:s3:::learning-lab-example/*"
      ]
    }
  ]
}
```

This example uses a placeholder bucket name. The resource names in each lab
should come from Terraform outputs or variables.

### Policy rules

- Separate statements by purpose.
- Use `Effect: "Deny"` for clear account or workload guardrails.
- Avoid wildcard actions and resources unless the AWS API or learning exercise
  requires them.
- Use conditions to limit session source, MFA, region, account, or tags when
  appropriate.
- Add policy versions deliberately and test each change.
- Use policy variables such as `${aws:username}` or `${aws:PrincipalTag}` only
  when the identity provider provides those values consistently.

Never use an allow policy to override an explicit deny. IAM evaluates explicit
denies before grants.

## Permissions Boundaries

A permissions boundary is useful when learners create or assume roles for
independent exercises.

Use it to establish a maximum:

- Allowed AWS services.
- Allowed regions.
- Allowed resource tags or names.
- Denied privileged IAM actions.
- Denied access to organization or account configuration.

Remember:

- A permissions boundary does not grant permissions by itself.
- The role needs both an allow from its identity or resource policy and an
  allow from the permissions boundary.
- An SCP is an additional organization-level guardrail.

## Roles and Trust Policies

For a cross-account or Terraform role:

- Trust the specific role or identity ARN that needs access.
- Do not trust `arn:aws:iam::*:root` unless cross-account access is actually
  required and the account and external conditions are understood.
- Use `sts:AssumeRole` as the purpose of the trust relationship.
- Add external ID only for documented third-party cross-account integrations;
  do not add it without a real need.
- Require MFA for high-impact interactive roles when supported.

For application roles:

- Allow the AWS service principal to assume the role.
- Keep the trust policy separate from application permissions.
- Give the role only the permissions required for the workload.

## Terraform Practices

### Configuration

- Configure the AWS provider to assume a role or use the local AWS CLI profile.
- Store AWS account IDs and region names in variables.
- Use Terraform data sources where they reduce hard-coded account information.
- Use data sources or generated names for resources that require unique names.
- Add tags for `Project`, `Lab`, `Owner`, and `Environment`.
- Set access keys and secrets only through an external credential provider.

Example provider pattern:

```hcl
provider "aws" {
  region = var.aws_region

  assume_role {
    role_arn = var.lab_role_arn
  }

  default_tags {
    tags = {
      Project = "aws-solutions-architect-lab"
      Lab     = "iam"
      Owner   = var.owner
    }
  }
}
```

The emulator may not support role assumption or STS. In that environment,
configure a local development role or credentials through the emulator's
supported mechanism and keep real account credentials separate.

### State and secrets

- Never commit `.tfstate` or `.tfstate.backup`.
- Keep state outside Git.
- Use a secure remote backend for shared work when real AWS is used.
- Enable encryption and restricted access for the backend.
- Enable state locking when the backend supports it.
- Treat state as sensitive even when no credentials appear in the Terraform
  source.

## CloudTrail and Auditing

For real AWS environments:

- Enable CloudTrail organization-wide or account-wide logging.
- Send management events to a protected S3 bucket.
- Enable log file integrity validation.
- Restrict access to CloudTrail configuration and log storage.
- Define an appropriate retention period for lab and identity events.
- Review denied API calls and unexpected assumed-role sessions.

CloudTrail is an audit log, not a substitute for preventive IAM controls.

The emulator can be used to test basic role and policy behavior, but it may
not reproduce CloudTrail, IAM Identity Center, or full STS behavior. Clearly
document which tests require real AWS.

## Tagging

Use a small and consistent tag set:

| Tag | Example |
|---|---|
| `Project` | `aws-solutions-architect-lab` |
| `Lab` | `iam` |
| `Owner` | `amin` or `alireza` |
| `Environment` | `lab` |
| `ManagedBy` | `terraform` |

Tags help identify resources and can also be used in policy conditions. Do not
assume that tags protect resources automatically; the account still needs an
allow policy and no conflicting deny.

## Common Mistakes

| Mistake | Better approach |
|---|---|
| `Action: "*"` and `Resource: "*"` | Add only required actions and scope resources where supported |
| Using an IAM user for EC2 or Terraform | Use a role or external identity |
| Hard-coding access keys | Use AWS profiles, role assumption, or a credential provider |
| Applying a policy to both users | Use groups and permission sets |
| Attaching `AdministratorAccess` for a lab | Use a narrow policy and add permissions incrementally |
| Adding more permissions after one denial | Diagnose the policy, boundary, SCP, trust, or condition |
| Confusing permissions boundary with grant | Attach both the boundary and an allow policy |
| Creating a role without a trust policy | Define which principal or service may assume it |
| Granting MFA but failing to enforce it | Add conditions that require MFA for sensitive actions |
| Treating CloudTrail as real-time prevention | Combine audit logs with SCPs, boundaries, and policy tests |
| Committing Terraform state | Protect and exclude state; use a secure backend |

## Verification Checklist

Before completing the IAM lab, confirm:

- [ ] No access keys are stored in source, variables, or state.
- [ ] Human access uses groups or permission sets where supported.
- [ ] Terraform assumes a role or uses an approved emulator credential.
- [ ] Lab roles use a least-privilege permissions policy.
- [ ] Every role has a narrow trust policy.
- [ ] Permission boundaries are applied to delegated identities.
- [ ] Policies use resource ARNs where the service supports them.
- [ ] Sensitive actions require MFA if the lab has human MFA enabled.
- [ ] CloudTrail or emulator audit logs capture identity activity.
- [ ] Tags identify project, lab, and owner.
- [ ] Terraform outputs do not print secrets or credentials.
- [ ] A denied request is tested and documented.
- [ ] `terraform destroy` removes the lab resources.

## Testing Commands

From an authenticated environment:

```bash
aws sts get-caller-identity
aws iam list-attached-role-policies --role-name LAB_ROLE_NAME
aws iam list-role-policies --role-name LAB_ROLE_NAME
aws iam get-policy-version \
  --policy-arn POLICY_ARN \
  --version-id POLICY_VERSION
```

Test one positive case and one negative case for each policy:

```bash
# Positive test: replace with a resource you own
aws s3 ls s3://LAB_BUCKET_NAME

# Negative test: verify that unauthorized access is denied
aws s3 ls s3://UNRELATED_BUCKET_NAME
```

Record whether a failure was caused by:

- Missing identity permissions.
- Missing resource policy access.
- A permissions boundary.
- An organization SCP.
- A session or resource condition.
- An unsupported emulator feature.

## Cleanup and Next Steps

Before destroying the lab:

1. Remove temporary sessions and access keys.
2. Remove role attachments and instance profiles.
3. Delete customer managed policies that are no longer needed.
4. Delete roles and permission sets after checking dependencies.
5. Preserve a record of test results and mistakes in the learning notes.
6. Run `terraform destroy`.

After completing these practices, continue to the VPC lab with a clear
identity boundary, role assumptions, and Terraform credential flow.