# Spec Delta

## Purpose

Brings existing Markdown design documents and Terraform comments into tfdoc documents, with AI organizing and rewriting the content and the CLI verifying every imported value against Terraform facts.

## ADDED Requirements

### Requirement: Collect existing Markdown documents
`tfdoc import collect` SHALL read the given Markdown files and write an import bundle that splits them into statements (paragraphs, list items, table rows, and headings), each with a stable ID and its source file and line.

#### Scenario: Existing design document
- **WHEN** `tfdoc import collect --from legacy/aurora.md` runs
- **THEN** the bundle lists each paragraph, list item, and table row of the file with its line number

### Requirement: Collect Terraform comments
`tfdoc import collect` SHALL include comments from the Terraform configuration as statements, each with its source location and the resource address and attribute it is attached to (the line above or the same line).

#### Scenario: Comment above an attribute
- **WHEN** `# 監査要件で 14 日保持` is on the line above `backup_retention_period` in `aws_rds_cluster.main`
- **THEN** the bundle lists the comment attached to `aws_rds_cluster.main.backup_retention_period`

### Requirement: Classification of every statement
The import Skill SHALL classify every statement in the bundle into a claims file, giving each statement one disposition: content for an environment, service, and chapter (with the fact ID and claimed value for any Terraform value it states), a declared value, an ADR, or discard with a reason.

#### Scenario: Unclassified statement
- **WHEN** `tfdoc import verify` runs and a bundle statement has no entry in the claims file
- **THEN** verify fails and lists the unclassified statement IDs

### Requirement: Verification of imported values
`tfdoc import verify` SHALL compare every claimed value with the current facts and record each as `match`, `mismatch`, `no-fact`, or `unknown` in an import report with the statement's source location.

#### Scenario: Legacy document states an outdated value
- **WHEN** the legacy document states a retention of 7 days and the fact value is `14`
- **THEN** the report lists a `mismatch` with the legacy file and line, the claimed `7`, and the fact `14`

#### Scenario: Value not in Terraform
- **WHEN** a statement claims an RPO of 5 minutes and no fact exists for it
- **THEN** the report lists it as `no-fact`, to become a declared value or be discarded by a human

### Requirement: Mismatches are decided by a human
The import Skill SHALL NOT change a mismatched value to the fact value on its own. `tfdoc check` SHALL report an error, assigned to a human, for each mismatch until the claims file records a resolution: the document was wrong, or Terraform is wrong (followed by an ADR or a Terraform change).

#### Scenario: Unresolved mismatch
- **WHEN** a mismatch has no resolution in the claims file
- **THEN** check fails with a finding assigned to a human

### Requirement: Imported content starts unapproved
Chapters written from imported content SHALL start as `proposed`, or `draft` for non-derivable chapters, and ADRs created from imported decisions SHALL start as `proposed` with the legacy source recorded in the import report.

#### Scenario: Imported service selection rationale
- **WHEN** the agent writes the service selection chapter from a legacy document
- **THEN** the chapter status is `draft`

### Requirement: Facts never come from imported text
Imported documents and comments SHALL NOT create or change facts. Values in the written chapters SHALL be fact links to Terraform facts, and import provenance SHALL be kept only in the import report, not in document prose.

#### Scenario: Import does not alter facts
- **WHEN** an import completes
- **THEN** every facts file is identical to what `tfdoc scan` produces without the import
