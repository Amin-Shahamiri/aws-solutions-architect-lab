# Repository Overview

This repository is a shared AWS Solutions Architect study lab. The intended
structure is documentation and infrastructure for the numbered labs; each lab
documents an architecture, implementation practices, exam relevance, and
AWS Well-Architected considerations.

The repository is not yet a complete deployed application or Terraform project:

- `01-iam/` is the only substantive lab section.
- `02-vpc/` through `05-rds/` currently contain placeholders.
- `main.go` is a small standalone Go HTTP server, separate from the AWS lab
  documentation.
- There is currently no `go.mod`, Terraform source, test suite, or lint
  configuration.

## Repository Layout

- `01-iam/` through `05-rds/`: numbered hands-on AWS lab areas.
- Each lab uses the pattern `README.md`, `architecture.md`,
  `best-practices.md`, `exam.md`, and `well-architected.md`.
- `notes/`: cross-lab study notes and learned mistakes.
- `environment/aws-emulator.md`: emulator setup and emulator-specific caveats.
- `main.go`: root-level Go demo server.

## Build, Run, and Test

### Go demo server

The project has no Go module, so run source files by filename from the repository
root:

```bash
gofmt -w main.go
go vet main.go
go build -o lab-server main.go
./lab-server
```

Run it through `go run` instead when no binary is needed:

```bash
PORT=8080 go run main.go
curl http://localhost:8080/
curl http://localhost:8080/health
```

There are currently no Go tests. For a test file added with package `main`,
run the full suite with `go test main.go <test-file>` or, after adding a
`go.mod`, use `go test ./...`. Run one test with
`go test -run '^TestName$' main.go <test-file>` (or `go test ./... -run
'^TestName$'` in module mode).

### Terraform

No Terraform configuration is present yet. In a lab directory containing `.tf`
files, use:

```bash
terraform init
terraform fmt -check
terraform validate
terraform plan
terraform apply
terraform destroy
```

There is no repository-wide lint or test command. Do not claim a test suite,
`terraform validate`, or CI status unless the relevant files and tools exist.

## Architecture and Lab Conventions

### Documentation

- Keep each lab's README as the entry point and the other documents focused:
  architecture, best practices, exam relevance, and Well-Architected analysis.
- The existing IAM documents are the strongest model for structure and detail.
- Use relative Markdown links for repository files. Mermaid diagrams are used
  for architecture views.
- Clearly distinguish real-AWS behavior from emulator-supported behavior.
  Emulator limitations, especially missing STS or CloudTrail behavior, must not
  be presented as AWS behavior.
- Preserve test results and failure lessons in `notes/` when they are reusable
  across labs.

### AWS and Terraform

- Prefer IAM roles and temporary STS credentials over IAM users or access keys.
- Configure Terraform to assume a role or use an approved AWS CLI profile.
- Start with explicit, least-privilege actions and resource ARNs.
- Model roles and policies separately: trust policies describe who may assume a
  role; permissions policies describe what the role may do.
- Use permissions boundaries as maximum delegated permissions, never as a
  substitute for an allow policy.
- Scope resources by account, region, lab name, and owner where AWS supports it.
- Use consistent lab tags: `Project`, `Lab`, `Owner`, `Environment`, and
  `ManagedBy` where applicable.
- Test both an approved action and a denied action, and record which policy,
  boundary, SCP, trust policy, or condition caused the result.

Secrets and state:

- Never hard-code AWS access keys or secrets in Go, Terraform, variables,
  documentation, or state.
- Do not commit `.tfstate`, `.tfstate.backup`, `.tfvars`, `.pem`, or `.key`
  files. The repository `.gitignore` already excludes these patterns.
- Treat Terraform state as sensitive and use a secure remote backend for
  shared real-AWS work.
- Terraform outputs must not expose credentials or secrets.

### IAM-specific test patterns

For an authenticated IAM environment, use read-only AWS CLI checks such as:

```bash
aws sts get-caller-identity
aws iam list-attached-role-policies --role-name LAB_ROLE_NAME
aws iam list-role-policies --role-name LAB_ROLE_NAME
aws iam get-policy-version \
  --policy-arn POLICY_ARN \
  --version-id POLICY_VERSION
```

Positive and negative authorization tests should use resources the learner owns
and unrelated resources respectively. Clean up created IAM resources, instance
profiles, and policies in dependency order; real deployments should finish with
`terraform destroy` followed by a manual review.
