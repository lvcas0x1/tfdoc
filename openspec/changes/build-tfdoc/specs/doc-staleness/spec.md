# Spec Delta

## Purpose

Tracks which chapters were written against which facts, so that a Terraform change marks only the affected chapters for rewrite and the agent knows exactly what changed.

## ADDED Requirements

### Requirement: Lock file records validated facts per chapter
`.tfdoc/lock.json` SHALL record, for each environment, service, and chapter, a hash of the facts and declared values that the chapter was last validated against. Source line numbers SHALL NOT affect the hash.

#### Scenario: Only line numbers changed
- **WHEN** a value moves to a different line without changing
- **THEN** the chapter's hash is unchanged and the chapter is not stale

### Requirement: Locking requires a passing check
`tfdoc lock` SHALL update the lock entries only for chapters that have no error-level findings, and SHALL report the chapters it could not lock.

#### Scenario: Lock with a failing chapter
- **WHEN** `tfdoc lock` runs while the backup chapter has a value mismatch
- **THEN** the backup chapter's lock entry is unchanged and the command exits non-zero

### Requirement: Rewrite list
`tfdoc todo` SHALL list every chapter that is stale, missing, or has agent-assigned errors, with the environment, service, chapter, the reason, and for changed facts the fact ID with old and new values. It SHALL support JSON output.

#### Scenario: Retention changed
- **WHEN** `backup_retention_period` changed from `7` to `14` in `prod`
- **THEN** `tfdoc todo` lists `prod/aurora/backup_restore` with that fact, old value `7`, and new value `14`

#### Scenario: Nothing to do
- **WHEN** all chapters are locked and checks pass
- **THEN** `tfdoc todo` prints an empty list and exits 0

### Requirement: New services and environments
When facts exist for an environment and service that has no document, `tfdoc todo` SHALL list every chapter of that document as missing.

#### Scenario: New service added
- **WHEN** Terraform adds resources mapped to `elasticache` and no document exists
- **THEN** todo lists all chapters of `docs/services/<env>/elasticache.md` as missing

### Requirement: Removed services
When a document exists but its service has no facts for that environment, `tfdoc check` SHALL report it so a human decides whether to delete it.

#### Scenario: Service removed from Terraform
- **WHEN** all resources of a service are removed
- **THEN** check reports the orphaned document, assigned to a human
