# Spec Delta

## Purpose

Makes AI coding agents update design documents in the same task that changes Terraform, while keeping the agent's freedom limited to chapter prose and ADR drafts.

## ADDED Requirements

### Requirement: Scan after Terraform edits
In Claude Code, a hook SHALL run `tfdoc scan` after the agent edits or writes a `.tf` or `.tfvars` file, and SHALL NOT run for other files.

#### Scenario: Agent edits a Terraform file
- **WHEN** the agent edits `modules/data/aurora.tf`
- **THEN** `tfdoc scan` runs and the facts are updated before the agent continues

#### Scenario: Agent edits a Markdown file
- **WHEN** the agent edits `README.md`
- **THEN** scan does not run

### Requirement: Check before the agent finishes
In Claude Code, a hook SHALL run `tfdoc check` when the agent tries to finish. If agent-assigned errors exist, the hook SHALL prevent finishing and instruct the agent to update the listed chapters through the tfdoc Skill.

#### Scenario: Stale chapter at finish
- **WHEN** the agent tries to finish while `prod/aurora/backup_restore` is stale
- **THEN** finishing is blocked and the agent receives the rewrite list

#### Scenario: Only human-assigned errors
- **WHEN** the only errors are assigned to a human, such as a principle violation
- **THEN** finishing is allowed and the agent reports those findings to the user

### Requirement: Retry limit
The finish hook SHALL block at most three consecutive times within one task. After the third block it SHALL allow finishing and tell the agent to hand the remaining findings to the user.

#### Scenario: Fourth attempt
- **WHEN** the agent tries to finish a fourth time with errors still present
- **THEN** finishing is allowed and the remaining findings are reported to the user

### Requirement: Skill procedure
The tfdoc Skill SHALL instruct the agent to read `tfdoc todo`, rewrite only the listed chapters following `.tfdoc/style.md`, express every Terraform value as a fact link, draft ADRs as `proposed` for changed facts, write non-derivable chapters only as `draft`, run `tfdoc check`, and run `tfdoc lock` once check passes.

#### Scenario: One chapter stale
- **WHEN** todo lists only the backup chapter
- **THEN** the agent rewrites only that chapter and leaves other chapters' text unchanged

### Requirement: Codex support
tfdoc SHALL provide the same Skill for Codex in Codex's skill location, the same procedure in `AGENTS.md`, and Codex hooks that run `tfdoc scan` after Terraform edits and `tfdoc check` when the agent tries to finish.

#### Scenario: Codex edits a Terraform file
- **WHEN** Codex edits `modules/data/aurora.tf` in a trusted project
- **THEN** `tfdoc scan` runs through the Codex hook

### Requirement: Pre-commit safety net
A git pre-commit hook SHALL run `tfdoc check` and reject the commit on errors, regardless of which agent or person made the change.

#### Scenario: Commit with stale documents
- **WHEN** a commit includes a Terraform change whose chapters are stale
- **THEN** the pre-commit hook rejects the commit and prints the findings

### Requirement: MCP server
`tfdoc mcp` SHALL expose `scan`, `check`, `todo`, `lock`, `import collect`, `import verify`, `drift`, `history`, and `build` as MCP tools over standard input and output, returning the same results as the CLI.

#### Scenario: Agent calls todo through MCP
- **WHEN** an MCP client calls the `todo` tool
- **THEN** it receives the same JSON as `tfdoc todo --format json`

### Requirement: Human-owned files are protected
The generated Claude Code settings SHALL deny the agent's file-edit tools on `.tfdoc/schema/`, `.tfdoc/mapping.yaml`, `.tfdoc/sla.yaml`, `.tfdoc/rules/`, and `.tfdoc/lock.json`, and the generated `CODEOWNERS` SHALL require human review for all of them except `lock.json`. Merge-time review is the binding control, because edit-tool rules do not cover shell commands.

#### Scenario: Agent tries to edit a rule
- **WHEN** the agent attempts to edit `.tfdoc/rules/multi_az.rego` or `.tfdoc/sla.yaml`
- **THEN** the edit is denied by the agent's permission settings

### Requirement: The CLI never calls an AI
No tfdoc command SHALL call an AI model or send repository content to an AI service.

#### Scenario: Offline check
- **WHEN** `tfdoc check` runs without network access
- **THEN** it completes with the same result as with network access
