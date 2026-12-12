# Spec Delta

## Purpose

Detects differences between Terraform state and the real AWS environment on a schedule and records them as Markdown without polluting the main branch history.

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

### Requirement: Scheduled read-only workflow
The generated drift workflow SHALL run daily at a configured time, assume a read-only IAM role through OIDC per environment, produce the refresh-only plan without acquiring the state lock, and run `tfdoc drift`.

#### Scenario: Daily run
- **WHEN** the scheduled time arrives
- **THEN** the workflow produces drift.md for every configured environment

### Requirement: Status branch
The drift workflow SHALL commit drift results to a dedicated `status` branch and SHALL NOT commit to the default branch.

#### Scenario: Drift committed
- **WHEN** the drift run finishes
- **THEN** the default branch history is unchanged and the `status` branch has the new results

### Requirement: Issue for new drift
The drift workflow SHALL open an Issue when drift appears that was not in the previous result, and SHALL NOT open a duplicate Issue for drift that is already reported.

#### Scenario: Same drift two days in a row
- **WHEN** the same drift is found on consecutive days
- **THEN** only one Issue exists for it
