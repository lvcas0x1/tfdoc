# Spec Delta

## Purpose

Detects differences between Terraform state and the real AWS environment when the agent runs a read-only refresh-only plan locally, and records them as Markdown outside the default branch history.

## ADDED Requirements

### Requirement: Convert refresh-only plan to Markdown
`tfdoc drift` SHALL read the JSON of a refresh-only plan for one environment and write `docs/status/<env>/drift.md` listing each drifted resource address, attribute name, value in state, and value in AWS.

#### Scenario: Changed attribute in AWS
- **WHEN** a security group rule was added in the console
- **THEN** drift.md lists the security group address and the changed attribute with both values

#### Scenario: No drift
- **WHEN** the plan contains no drift
- **THEN** drift.md states that no drift was found and when the check ran

### Requirement: Sensitive values are masked
`tfdoc drift` SHALL replace every value that the plan marks as sensitive with a fixed mask and SHALL NOT write it anywhere.

#### Scenario: Sensitive attribute drifted
- **WHEN** a drifted attribute is marked sensitive
- **THEN** drift.md shows the attribute name with masked values

### Requirement: Drift linked to documents
Each drifted attribute that is mapped to a fact SHALL be shown with the service, chapter, and fact ID it affects.

#### Scenario: Mapped attribute drifted
- **WHEN** `backup_retention_period` drifted
- **THEN** the drift entry links to the backup chapter of the Aurora document

### Requirement: Agent-run read-only drift check
The tfdoc Skill SHALL instruct the agent, when the user asks for a drift check, to produce a refresh-only plan per environment with the user's read-only credentials (`terraform plan -refresh-only -lock=false -out`, then `terraform show -json`), run `tfdoc drift`, delete the plan files, and report drifted facts with their chapters to the user. tfdoc itself SHALL NOT run Terraform.

#### Scenario: User asks for a drift check
- **WHEN** the user asks the agent to check prod for drift
- **THEN** the agent produces the plan JSON, runs `tfdoc drift --env prod`, deletes the plan files, and reports each drifted fact with its chapter

### Requirement: Status output stays local
`tfdoc drift` and `tfdoc history` SHALL write under `docs/status/`, which `tfdoc init` adds to `.gitignore`, so their results never change the default branch history.

#### Scenario: Drift written
- **WHEN** the drift check finishes
- **THEN** `docs/status/prod/drift.md` is updated and `git status` shows no change
