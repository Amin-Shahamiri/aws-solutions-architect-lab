# IAM Architecture

## Learning Objective

Design and deploy a small, least-privilege AWS identity architecture for the
shared learning environment. This lab demonstrates how people and applications
receive permissions without embedding credentials in Terraform, application
code, or repository files.

## Target Architecture

```mermaid
flowchart LR
    Learner["Learners<br/>Amin and Alireza"] -->|"Federated sign-in or IAM sign-in"| Console["AWS Management Console"]
    Learner --> CLI["AWS CLI"]
    CLI --> STS["AWS STS"]
    Console --> STS
    STS -->|"Temporary credentials"| Role["Lab Role<br/>least-privilege permissions"]
    Role --> S3["Amazon S3"]
    Role --> EC2["Amazon EC2"]
    Role --> RDS["Amazon RDS"]
    Role --> IAMRead["IAM read-only scope"]

    Terraform["Terraform"] -->|"Uses assumed role"| STS
    Terraform -->|"Creates lab resources"| S3
    Terraform -->|"Creates lab resources"| EC2
    Terraform -->|"Creates lab resources"| RDS
```

## Architecture Decisions

### 1. Separate human and application identities

- Use named IAM users only when a user account is required for a focused IAM
  lab. For normal learning and shared work, prefer a central identity provider
  such as AWS IAM Identity Center.
- Use IAM roles, not IAM users or access keys, for AWS services and Terraform
  automation.
- Do not create or distribute long-term access keys for learners.

### 2. Use least-privilege permissions

- Start with explicit permissions required for the exercise.
- Attach a policy that allows the learner to manage resources created for the
  lab, while preventing access to unrelated AWS services.
- Scope resource-level permissions with account ID, region, and lab name where
  supported.
- Use AWS managed policies only when they are a suitable introduction to the
  service. Add customer managed policies when a finer or auditable permission
  boundary is needed.

Example policy grouping:

| Principal | Permission scope | Intended use |
|---|---|---|
| Learner role | Read-only AWS permissions | Review resources and troubleshoot |
| Lab administrator role | Selected IAM, VPC, EC2, S3, and RDS actions | Build and test labs |
| EC2 application role | Access to one explicitly named lab S3 bucket | Application workload |
| Terraform execution role | Required service operations and state storage permissions | Infrastructure deployment |

### 3. Prefer temporary credentials

- AWS STS issues temporary credentials when a role is assumed.
- Terraform should assume a role instead of relying on IAM access keys.
- EC2, Lambda, ECS, and other AWS services should use instance or task roles,
  not embedded credentials.
- Exercise secret rotation by removing or replacing credentials. IAM roles
  eliminate the need to rotate static credentials used by AWS workloads.

### 4. Apply permission boundaries

Use an IAM permissions boundary as a guardrail for lab roles that learners
create or assume. A permissions boundary sets the maximum permissions that
identity-based policies can grant; it does not grant permissions by itself.

The boundary for this lab should deny or prevent:

- Resource creation outside the lab region or account;
- Access to IAM actions that can create privileged users or policies;
- Modification of organization or account security settings;
- Use of permissions to outside the approved learning services.

### 5. Enable control and visibility

- Record API activity with AWS CloudTrail.
- Protect CloudTrail logs with encryption and restricted access.
- Tag roles and policies with `Project`, `Lab`, and `Owner` where appropriate.
- Review `IAM Credential Report` and IAM Access Analyzer findings periodically.

## Component Responsibilities

| Component | Responsibility |
|---|---|
| IAM Identity Center or identity provider | Authenticate learners and map users or groups to roles |
| IAM groups | Simplify assignment of permissions to people; not a credential |
| IAM roles | Provide temporary permissions to people and AWS workloads |
| Customer managed policies | Define reusable, versioned, auditable permission sets |
| Permissions boundary | Define the maximum permissions for delegated lab identities |
| AWS STS | Issue temporary credentials for assumed roles |
| CloudTrail | Record identity and resource API activity |
| IAM Access Analyzer | Identify and help reduce unintended resource access |

## Authentication and Authorization Flow

1. The learner authenticates through IAM Identity Center or a configured
   identity provider.
2. The learner selects an approved permission set or assumes a lab role.
3. AWS STS returns temporary credentials.
4. IAM evaluates the request using identity-based policies, resource policies,
   permission boundaries, session policies, and AWS Organizations policies.
5. AWS allows or denies the request. Explicit deny rules take precedence.
6. CloudTrail records the API activity.

IAM authentication proves who is making a request. IAM authorization decides
what that identity is allowed to do.

## Terraform Scope

The initial implementation should remain small:

- Create a lab policy for approved IAM read actions.
- Create a lab role and attach the lab policy.
- Add a permissions boundary for delegated identities.
- Add an EC2 instance role with its instance profile for a future EC2 lab.
- Create IAM group and permission-set resources only when the emulator or AWS
  account supports the selected provider.
- Configure `assume_role` in provider settings or an AWS CLI profile rather
  than storing access keys in `.tfvars`.

Use variables for account ID, AWS region, lab name, and learner names. Add
default values only when they do not expose credentials or bypass a security
boundary.

## Testing

After deployment, verify at least the following:

- An approved learner can assume the lab role.
- The learner cannot perform an action that is outside the lab policy.
- The EC2 workload role can access only its approved resource.
- Terraform does not contain a hard-coded access key or secret.
- No wildcard resource is used unless the AWS API requires it.
- CloudTrail contains successful and denied API events.
- A permissions boundary prevents delegation beyond the intended scope.

Useful read-only checks include listing the role, listing attached policies,
getting the policy version, and checking the identity currently used by STS.
Use `aws sts get-caller-identity` to confirm the assumed principal.

## Troubleshooting

Start with these checks when an IAM request is denied:

1. Confirm that the credential is for the correct account and assumed role.
2. Confirm that the action and resource are covered by a policy.
3. Check for an explicit deny in any applicable policy or permission boundary.
4. Check AWS Organizations SCPs if the account belongs to an organization.
5. Confirm that the policy is attached to the principal or inherited through a
   group.
6. Check session and resource-policy conditions, especially conditions based on
   MFA, source IP, account, or tags.

Use IAM Policy Simulator or Access Analyzer when available. Prefer diagnosis
from effective permissions rather than adding broad permissions as a trial.

## Resource Cleanup

Before removing the lab:

1. Delete or deactivate access keys or sessions that are no longer needed.
2. Remove IAM role attachments and instance profiles.
3. Delete policies and roles in dependency order.
4. Confirm no CloudTrail, user, group, or permission set resource was created
   outside the lab scope.
5. Remove Terraform state and backup files securely. Never commit state to
   Git.

Use `terraform destroy` for resources created by Terraform and perform a manual
review afterward.

## SAA-C03 Relevance

- **Design Secure Architectures:** identity federation, least privilege,
  role-based access, permissions boundaries, temporary credentials, and
  resource policies.
- **Design Resilient Architectures:** separate identities and automated
  Terraform deployments avoid reliance on one person's static credentials.
- **Design Cost-Optimized Architectures:** IAM, STS, Identity Center, and
  CloudTrail feature usage are primarily architecture and governance choices;
  avoid over-provisioning identities and use logs to control retention.

## Out of Scope

This lab introduces the smallest set of IAM concepts needed before using EC2,
S3, RDS, and VPC. Detailed directory federation, IAM Identity Center
provisioning, AWS Organizations, SCP strategy, and IAM policy unit testing can
be documented in later exercises.