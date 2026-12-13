# Spec Delta

## Purpose

Sets up tfdoc in an existing Terraform repository with one command, generating configuration and agent integration. tfdoc generates no CI workflows: the agent runs every check locally, and the user reviews results on GitHub through the `gh` CLI they are logged in to.

## ADDED Requirements

### Requirement: Initialize a repository
`tfdoc init` SHALL create `.tfdoc/config.yaml`, `.tfdoc/schema/sections.yaml`, `.tfdoc/mapping.yaml`, `.tfdoc/rules/`, `.tfdoc/style.md`, and `docs/`, using the Terraform root directories, environments with their tfvars files, and presets given as options or detected in the repository.

#### Scenario: Initialize with detected environments
- **WHEN** `tfdoc init --preset aurora` runs in a repository with `envs/prod.tfvars` and `envs/stg.tfvars`
- **THEN** config.yaml declares environments `prod` and `stg` with those tfvars files

### Requirement: Generate agent integration
`tfdoc init` SHALL generate the Claude Code Skill, hooks, and permission settings, the Codex Skill, hooks, and `AGENTS.md` section, a pre-commit hook, and `CODEOWNERS` entries. It SHALL NOT generate CI workflows.

#### Scenario: Files generated
- **WHEN** `tfdoc init` completes
- **THEN** each of these files exists and `tfdoc check` runs without configuration errors

### Requirement: Existing files are not overwritten
`tfdoc init` SHALL NOT overwrite existing files. For files it must extend, such as `AGENTS.md`, `CODEOWNERS`, and Claude Code settings, it SHALL add or update only a tfdoc-marked section and report what it changed.

#### Scenario: Existing AGENTS.md
- **WHEN** `AGENTS.md` already exists with other content
- **THEN** init appends a tfdoc section and leaves the other content unchanged

### Requirement: Manual setup steps are listed
`tfdoc init` SHALL print the steps it cannot perform, including attaching the least-privilege read-only IAM policies to the identity the agent uses for `terraform plan`, and enabling code owner review on the default branch.

#### Scenario: After init
- **WHEN** init completes
- **THEN** it prints the remaining manual steps with the IAM policy documents to apply
