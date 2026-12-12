# Spec Delta

## Purpose

Defines the format of tfdoc design documents so that they are readable on GitHub without the tool and machine-checkable against Terraform facts.

## ADDED Requirements

### Requirement: One document per environment and service
Each design document SHALL be stored at `docs/services/<env>/<service>.md` next to its facts file. Environments are the ones declared in `.tfdoc/config.yaml`.

#### Scenario: Two environments
- **WHEN** `config.yaml` declares environments `prod` and `stg` and the service `aurora`
- **THEN** the documents are `docs/services/prod/aurora.md` and `docs/services/stg/aurora.md`

### Requirement: Fixed chapter set
Each document SHALL contain exactly the chapters defined in `.tfdoc/schema/sections.yaml`, in that order, as `##` headings. The default set is the nine chapters: overview, service selection, SLA, availability, performance, scalability, backup and restore, migration, and security, with Japanese titles.

#### Scenario: Default headings
- **WHEN** a new document is generated with the default schema
- **THEN** it has nine `##` headings in the order defined in `sections.yaml` and no other `##` headings

### Requirement: Chapters not applicable to a service
A service preset or mapping SHALL be able to mark a chapter as not applicable to that service with a reason. The chapter heading SHALL remain, its body SHALL state the reason, and its required facts SHALL NOT apply.

#### Scenario: Scalability for AWS Organizations
- **WHEN** the Organizations preset marks the scalability chapter as not applicable
- **THEN** the document keeps the scalability heading with the stated reason, and check does not require facts for it

### Requirement: Fact-link syntax
Every fact value in prose SHALL be written as a Markdown link whose title is `tf:<chapter>.<fact>`. The target SHALL be the relative path and line anchor of the fact's Terraform source, or the AWS SLA page URL for facts selected from the SLA catalog.

#### Scenario: Retention period in prose
- **WHEN** the backup chapter states the retention period
- **THEN** it is written as `[14 日間](../../../modules/data/aurora.tf#L14 "tf:backup_restore.backup_retention_period")`

#### Scenario: Read without tfdoc
- **WHEN** the document is opened on GitHub
- **THEN** the value renders as an ordinary link that opens the Terraform file at that line

### Requirement: Display of non-numeric values
Link text for boolean and enumerated facts SHALL use the label that the mapping defines for that value, and link text for numeric facts SHALL contain the value, optionally followed by a unit.

#### Scenario: Boolean fact
- **WHEN** the mapping labels `storage_encrypted = true` as `有効`
- **THEN** the link text for that fact is `有効`

### Requirement: Chapter status
Each chapter SHALL have a status recorded in the document front matter: `accepted`, `proposed`, or `draft`. Chapters whose content cannot be derived from Terraform or the SLA catalog (service selection and migration by default) SHALL be created as `draft`, and only a human SHALL change them to `accepted`.

#### Scenario: Agent writes the service selection chapter
- **WHEN** the agent writes the service selection chapter for the first time
- **THEN** the chapter status is `draft`

#### Scenario: Agent writes the SLA chapter
- **WHEN** the agent writes the SLA chapter and the applicable SLA commitments are known
- **THEN** the chapter is written with a fact link to the commitment and is not forced to `draft`

### Requirement: SLA chapter states the service SLA
The SLA chapter SHALL state each published SLA commitment that applies to the environment's configuration, as a fact link whose target is the publisher's SLA page (AWS, or Red Hat for ROSA), together with the configuration facts that make it apply. When the service has no published SLA, the chapter SHALL state that.

#### Scenario: Multi-AZ Aurora cluster
- **WHEN** the applicable commitment is Aurora's Multi-AZ commitment
- **THEN** the chapter links the commitment value to `https://aws.amazon.com/rds/aurora/sla/` and links the AZ count fact that qualifies it

#### Scenario: Service without a published SLA
- **WHEN** the catalog records that AWS Organizations has no published SLA
- **THEN** the SLA chapter states that no SLA is published, as a fact link to that catalog fact

### Requirement: Embedded decision records
Decision records (ADR) SHALL be written under a `### 決定事項` heading at the end of the chapter they concern. Each record SHALL have an ID, a date, a status (`proposed`, `accepted`, `superseded`), the decision, and its reason.

#### Scenario: Agent drafts an ADR from a Terraform change
- **WHEN** a Terraform change alters `backup_retention_period`
- **THEN** the agent adds a record with status `proposed` under the backup chapter's decision heading

### Requirement: Human-declared values
Design targets that neither Terraform nor the SLA catalog can provide, such as RPO and RTO, SHALL be declared in the document front matter under `declared`, each with a key and value, and SHALL be usable by fact links (`decl:<key>`) and by principle rules.

#### Scenario: RPO declared
- **WHEN** the front matter declares `rpo_minutes: 5`
- **THEN** the backup chapter references it as a link titled `decl:rpo_minutes` and principle rules can read it
