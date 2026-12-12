# Proposal

## Why

Basic design documents for AWS infrastructure drift away from the Terraform code that actually defines it: values are copied by hand, changes are not reflected, and nobody can tell which sentence is still true. tfdoc treats Terraform as the single source of truth, lets an AI agent write only the prose, and mechanically verifies that every value in the prose matches Terraform, so design documents stay correct as part of the same change that edits the infrastructure.

## Premises and Out of Scope

Premises:
- The target AWS environment, new or existing, is built and managed with Terraform. Terraform code is the source of truth.
- The Terraform code is managed in GitHub. CI, history, Issues, PR comments, CODEOWNERS, and the default publication target rely on GitHub.
- Terraform state is stored in an S3 backend. This is what the least-privilege drift and plan roles are designed for.

Out of scope:
- AWS resources not managed by Terraform. They appear only as drift.
- Source hosting other than GitHub (GitLab, Bitbucket, and so on) and CI systems other than GitHub Actions.
- State backends other than S3.

## What Changes

Build tfdoc from scratch (greenfield) as one change covering the full roadmap:

- A Go CLI (`tfdoc`) that never calls an AI and provides `init`, `scan`, `check`, `todo`, `lock`, `import`, `drift`, `history`, `build`, and `mcp`.
- Fact extraction: static evaluation of HCL (literals, locals, variable defaults, per-environment tfvars), classified into fixed chapters by a human-owned mapping, written to `facts.yaml` per environment and service. Plan JSON is an optional input that fills values static evaluation cannot resolve.
- Design documents in Markdown, one per environment and service (`docs/services/<env>/<service>.md`), with a fixed set of nine chapters. Every value in the prose is a Markdown link to the Terraform source line, titled with a fact ID (`tf:<chapter>.<fact>`), so the documents remain readable on GitHub without the tool.
- Guardrail checks: chapter structure, required facts, fact-link values, unlinked ("bare") values, unmapped attributes, design principles written as Rego rules, staleness against a lock file, and pending approvals.
- Staleness tracking: when a fact changes, only the affected chapters are marked for rewrite, and `tfdoc todo` lists them with old and new values for the agent.
- Decision records (ADR) embedded at the end of the relevant chapter, drafted by the agent as `proposed` and accepted in PR review. Chapters that Terraform cannot determine (service selection, migration) are drafted only as `draft` and confirmed by a human.
- SLA as a service specification: the SLA chapter states the published SLA commitments that apply to the deployed configuration (for example, Aurora's Multi-AZ vs Single-AZ commitment, or S3 commitments per storage class in use). A human-maintained SLA catalog (`.tfdoc/sla.yaml`) holds each service's commitments, their applicability conditions, the publisher (AWS, or Red Hat for ROSA), and the SLA page URL; scan selects the applicable commitments from the facts. Services with no published SLA are stated as such.
- Agent integration: a Skill and hooks for Claude Code and Codex (scan after `.tf` edits, check before stopping), an `AGENTS.md` procedure, a git pre-commit check as a safety net, an MCP server (`tfdoc mcp`), and write protection for human-owned rule files.
- CI integration: `tfdoc check` as a required PR check, a PR comment with the plan summary and updated documents, and site publication after merge.
- Drift reporting: a scheduled, read-only `terraform plan -refresh-only` per environment converted to `drift.md` on a separate `status` branch, with sensitive values masked and an Issue opened for new drift.
- Change history: PRs fetched from GitHub and mapped to the documents they changed (`history.md`).
- A static viewer (dashboard) generated from the Markdown with three screens: service design document (links prose values to Terraform lines), change history, and drift; switchable between the Catppuccin Latte and Mocha color themes.
- Import of existing Markdown design documents and Terraform comments: the CLI collects statements with their sources, an import Skill classifies and rewrites them into the fixed chapters, and the CLI verifies every imported value against the facts. Mismatches go to a human; imported content starts unapproved. Terraform comments are also kept as notes on facts at every scan.
- Built-in mappings, SLA catalog entries, and writing examples for 24 services: Control Tower, Organizations, IAM, IAM Identity Center, Config, Security Hub, GuardDuty, VPC (including subnets and NAT gateways), Transit Gateway, Security Group, Route 53, CloudFront, WAF, EC2, Red Hat OpenShift Service on AWS (ROSA), Aurora, ElastiCache, S3, AWS Backup, Athena, Glue, User Notifications, WorkSpaces, and Directory Service. S3 is the MVP service used to prove the end-to-end loop first.
- Distribution as a single binary for macOS and Linux through GitHub Releases and a Homebrew tap.

## Capabilities

### New Capabilities

- `fact-extraction`: Turning Terraform configuration into per-environment, per-service facts classified by chapter, including source locations, unknown values, unmapped attributes, and optional plan JSON input.
- `design-documents`: The document model: file layout per environment, the fixed chapter set, fact-link syntax, chapter and ADR statuses, and human-declared values.
- `document-validation`: The `tfdoc check` guardrails and their pass/fail and warning behavior.
- `doc-staleness`: Detecting which chapters are outdated after facts change, listing rewrite work (`tfdoc todo`), and recording validated state (`tfdoc lock`).
- `agent-integration`: How AI agents are driven to update documents: Skill, hooks, AGENTS.md, pre-commit, MCP server, retry limit, and protection of human-owned files.
- `ci-integration`: Pull request checks and comments, and publication after merge.
- `drift-reporting`: Scheduled drift detection, conversion to Markdown, masking, the status branch, and Issue creation.
- `change-history`: Mapping GitHub pull requests to the documents and Terraform files they changed.
- `doc-viewer`: The generated static site, its three screens, and its color themes.
- `doc-import`: Collecting existing Markdown documents and Terraform comments, AI classification into chapters, verification of imported values, and human resolution of mismatches.
- `service-mappings`: The built-in per-service mappings, required facts, and writing examples shipped with tfdoc.
- `project-scaffolding`: `tfdoc init` and the files it generates in a Terraform repository.
- `cli-distribution`: Installing and versioning the tfdoc binary.

### Modified Capabilities

None. The project has no existing specs.

## Impact

- New Go module and repository layout for the CLI, a TypeScript viewer bundled into the binary, release configuration, and test fixtures (sample Terraform repositories).
- Target repositories gain `docs/`, `.tfdoc/`, `.claude/` (skill, hooks, permissions), `AGENTS.md`, a pre-commit hook, `CODEOWNERS` entries, and GitHub Actions workflows.
- External dependencies: Terraform CLI (for optional plan and drift), GitHub API (history, Issues, PR comments), AWS via GitHub Actions OIDC with a read-only role (drift only).
- Generated document headings and prose default to Japanese; chapter titles come from `sections.yaml` and can be changed.
