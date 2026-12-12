# Spec Delta

## Purpose

Defines the guardrails `tfdoc check` enforces so that AI-written prose cannot diverge from Terraform facts, the fixed structure, or the design principles.

## ADDED Requirements

### Requirement: Check result and exit status
`tfdoc check` SHALL report every finding with its environment, service, chapter, file, line, check name, and who must act (agent or human). It SHALL exit non-zero when any error-level finding exists, and zero when only warnings or no findings exist. It SHALL support a machine-readable JSON output.

#### Scenario: Only warnings
- **WHEN** the only finding is a chapter left in `draft`
- **THEN** `tfdoc check` prints the warning and exits with status 0

#### Scenario: JSON output
- **WHEN** `tfdoc check --format json` runs
- **THEN** it prints all findings as JSON with the fields above

### Requirement: Chapter structure check
`tfdoc check` SHALL fail when a document is missing a chapter from `sections.yaml`, has chapters out of order, or has any other `##` heading.

#### Scenario: Extra chapter
- **WHEN** a document contains `## 補足`, which is not in `sections.yaml`
- **THEN** check reports an error for that heading, to be fixed by the agent

### Requirement: Required facts check
`tfdoc check` SHALL fail when a chapter does not reference, through a fact link, every fact that `sections.yaml` marks as required for that chapter and that exists in the service's facts.

#### Scenario: Availability without failover
- **WHEN** the availability chapter references the AZ count but not the failover method
- **THEN** check reports a missing required fact for that chapter

### Requirement: Fact-link value check
`tfdoc check` SHALL fail when a fact link's ID does not exist in the facts, when its value in the link text differs from the fact value, or when the fact belongs to a different chapter than the one containing the link.

#### Scenario: Value mismatch
- **WHEN** the link text says `7 日間` and the fact value is `14`
- **THEN** check reports a value mismatch

#### Scenario: Fact in the wrong chapter
- **WHEN** a `backup_restore` fact is linked from the security chapter
- **THEN** check reports a chapter mismatch

### Requirement: Bare value check
`tfdoc check` SHALL fail when prose contains a number or a value equal to a known fact value that is not inside a fact link. Heading numbers, ADR IDs and dates, and patterns allowed in `config.yaml` SHALL be exempt.

#### Scenario: Unlinked number
- **WHEN** a sentence says `保持期間は 14 日` without a link
- **THEN** check reports a bare value

#### Scenario: Chapter number in heading
- **WHEN** a heading is `## 7. バックアップ・リストア`
- **THEN** the number `7` is not reported

### Requirement: Unknown facts are flagged
`tfdoc check` SHALL report a warning when prose links to a fact whose status is `unknown`, and SHALL NOT treat the link text as a mismatch.

#### Scenario: Linked unknown value
- **WHEN** a link references a fact with status `unknown`
- **THEN** check emits a warning that the value is unverified

### Requirement: Contradicting comment warning
`tfdoc check` SHALL warn when a fact's note contains a number that differs from the fact's numeric value.

#### Scenario: Outdated comment
- **WHEN** the note says `7 日保持` and the fact value is `14`
- **THEN** check warns about the contradicting comment and exits 0 if there are no errors

### Requirement: Unmapped attribute check
`tfdoc check` SHALL fail when scan reports unmapped attributes, and SHALL assign the finding to a human, who must update the mapping.

#### Scenario: Unmapped attribute
- **WHEN** an attribute is neither mapped nor ignored
- **THEN** check fails with a finding assigned to a human

### Requirement: Principle rules
`tfdoc check` SHALL evaluate every rule in `.tfdoc/rules/` against the facts, declared values, and chapter statuses of each document, and SHALL fail with the rule's message for each violation, assigned to a human.

#### Scenario: Production requires the Multi-AZ SLA
- **WHEN** a rule requires the `prod` environment to be covered by a Multi-AZ SLA commitment, and the selected Aurora commitment for `prod` is Single-AZ
- **THEN** check fails with the rule's message, to be resolved by an ADR or a Terraform fix

### Requirement: Pending approvals warning
`tfdoc check` SHALL emit a warning, not an error, for each chapter in `draft` or `proposed` status and each ADR in `proposed` status.

#### Scenario: Proposed ADR
- **WHEN** a document contains an ADR with status `proposed`
- **THEN** check warns and still exits 0 if there are no errors

### Requirement: Staleness check
`tfdoc check` SHALL fail when the lock file shows that a chapter was last validated against facts that differ from the current facts.

#### Scenario: Fact changed since last lock
- **WHEN** a backup fact changed and the backup chapter has not been re-locked
- **THEN** check reports the chapter as needing an update by the agent
