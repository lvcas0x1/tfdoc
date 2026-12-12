# Spec Delta

## Purpose

Turns Terraform configuration into machine-generated facts per environment and service, classified by design chapter, so documents can reference values that are never typed by hand.

## ADDED Requirements

### Requirement: Static evaluation of Terraform values
`tfdoc scan` SHALL resolve resource attribute values from HCL without contacting AWS or Terraform state, using literals, locals, variable defaults, the environment's tfvars files, and module input variables that resolve to these.

#### Scenario: Value set through a tfvars file
- **WHEN** `aws_rds_cluster.main` sets `backup_retention_period = var.retention` and the `prod` environment's tfvars sets `retention = 14`
- **THEN** the `prod` facts record the value `14` for that attribute

#### Scenario: Scan runs without credentials
- **WHEN** `tfdoc scan` runs on a machine with no AWS credentials and no state access
- **THEN** it completes and writes facts for every value it can resolve statically

### Requirement: Unresolvable values are recorded as unknown
When a value depends on data sources, resource outputs, or functions that static evaluation cannot resolve, `tfdoc scan` SHALL record the fact with status `unknown` instead of guessing or omitting it.

#### Scenario: Value from a data source
- **WHEN** an attribute is set from `data.aws_kms_key.main.arn`
- **THEN** the fact is written with status `unknown` and its source location

### Requirement: Optional plan JSON input
`tfdoc scan` SHALL accept a Terraform plan in JSON form for an environment and use its planned values to fill facts that static evaluation left `unknown`. Planned values SHALL NOT override statically resolved values.

#### Scenario: Plan fills an unknown value
- **WHEN** `tfdoc scan --env prod --plan-json plan.json` runs and the plan contains a known value for a fact that is `unknown`
- **THEN** the fact takes the planned value and is marked as sourced from the plan

#### Scenario: Plan value marked sensitive
- **WHEN** the plan marks an attribute as sensitive
- **THEN** the fact records that the value is sensitive and does not store the value itself

### Requirement: Classification by mapping
`tfdoc scan` SHALL assign each extracted attribute to a service, a chapter, and a fact name according to `.tfdoc/mapping.yaml`, and SHALL write the facts for each environment and service to `docs/services/<env>/<service>.facts.yaml`.

#### Scenario: Attribute mapped to a chapter
- **WHEN** the mapping assigns `aws_rds_cluster.backup_retention_period` to service `aurora`, chapter `backup_restore`
- **THEN** `docs/services/prod/aurora.facts.yaml` contains a fact under `backup_restore` with the value, resource address, and source location

### Requirement: Source location of each fact
Each fact SHALL record the resource address and the file and line where the effective value is defined, which is the tfvars, variable default, local, or resource line that supplied it.

#### Scenario: Value defined in tfvars
- **WHEN** the effective value comes from `envs/prod.tfvars` line 3
- **THEN** the fact's source points to `envs/prod.tfvars#L3`, not to the resource block

### Requirement: Unique fact IDs for repeated resources
Fact IDs SHALL be unique within a document. When a mapping matches several resources or `count`/`for_each` instances in the same service, the fact name SHALL include the resource name and instance key.

#### Scenario: Two clusters in one service
- **WHEN** service `aurora` contains `aws_rds_cluster.main` and `aws_rds_cluster.reporting`
- **THEN** their retention facts have distinct IDs that include `main` and `reporting`

### Requirement: Derived facts
The mapping SHALL be able to define facts derived from other facts of the same service, such as the number of distinct Availability Zones across a cluster's instances. A derived fact SHALL be `unknown` when any input it needs is `unknown`.

#### Scenario: AZ count across instances
- **WHEN** an Aurora cluster has three instances whose availability zones resolve to two distinct values
- **THEN** the derived AZ count fact is `2`

#### Scenario: AZ not set in Terraform
- **WHEN** an instance has no `availability_zone` in configuration and no plan JSON is given
- **THEN** the derived AZ count fact is `unknown`

### Requirement: Resources from non-AWS providers
`tfdoc scan` SHALL extract and classify resources of any Terraform provider named in the mapping, not only the AWS provider.

#### Scenario: ROSA cluster
- **WHEN** the mapping includes `rhcs_cluster_rosa_hcp` from the `terraform-redhat/rhcs` provider
- **THEN** its mapped attributes become facts of the `rosa` service

### Requirement: SLA commitment selection
`tfdoc scan` SHALL select, for each environment and service, the commitments in `.tfdoc/sla.yaml` whose conditions hold for the facts (the first match by default, or every match when the catalog entry selects all), and SHALL write each as SLA chapter facts: name, uptime percentage, publisher, and SLA page URL as source.

#### Scenario: Several S3 storage classes in use
- **WHEN** the S3 catalog entry selects all matches and lifecycle rules transition objects from S3 Standard to S3 Standard-IA
- **THEN** the SLA chapter facts hold both the S3 Standard commitment and the S3 Standard-IA commitment

#### Scenario: VPC with a NAT gateway
- **WHEN** the VPC service contains a NAT gateway and the catalog records no SLA for VPC itself and a commitment conditioned on a NAT gateway existing
- **THEN** the SLA chapter facts hold the NAT gateway commitment only

#### Scenario: Multi-AZ commitment selected
- **WHEN** the Aurora catalog has a Multi-AZ commitment conditioned on AZ count of at least 2, and the AZ count fact is `2`
- **THEN** the SLA chapter facts hold the Multi-AZ commitment, its percentage, and source `https://aws.amazon.com/rds/aurora/sla/`

### Requirement: Undeterminable or unpublished SLA
`tfdoc scan` SHALL write the SLA commitment facts as `unknown` when a condition depends on an unknown fact, and SHALL write a no-SLA fact when the catalog records that the service has no published SLA.

#### Scenario: Condition depends on an unknown fact
- **WHEN** the AZ count fact is `unknown`
- **THEN** the SLA commitment facts are `unknown`

#### Scenario: No published SLA
- **WHEN** the catalog records `published: false` for AWS Organizations
- **THEN** the SLA chapter facts hold a no-SLA fact with the AWS SLA index URL as source

### Requirement: Terraform comments as notes
`tfdoc scan` SHALL attach the comment on the line above or the same line as a mapped attribute to that fact as a `note`. Notes SHALL NOT be treated as fact values.

#### Scenario: Comment beside an attribute
- **WHEN** `backup_retention_period = 14 # 監査要件` is in the configuration
- **THEN** the fact has the note `監査要件` and its value is `14`

### Requirement: Unmapped attributes are reported
`tfdoc scan` SHALL list every attribute of an in-scope resource type that the mapping neither classifies nor explicitly ignores.

#### Scenario: New attribute appears
- **WHEN** a resource sets an attribute that has no mapping entry and no ignore entry
- **THEN** scan reports it as unmapped with its resource address and source location

### Requirement: Facts files are deterministic
`tfdoc scan` SHALL produce byte-identical facts files for identical inputs, and SHALL NOT be edited by hand; manual edits are overwritten on the next scan.

#### Scenario: Repeated scan
- **WHEN** `tfdoc scan` runs twice without changes to Terraform or configuration
- **THEN** the second run leaves every facts file unchanged

### Requirement: Fact-link targets follow source moves
When a fact's source line moves, `tfdoc scan` SHALL update the link target of every fact link with that fact ID in the documents, without changing link text or prose.

#### Scenario: Lines inserted above a value
- **WHEN** three lines are inserted above `backup_retention_period` in `aurora.tf`
- **THEN** every link titled `tf:backup_restore.backup_retention_period` points to the new line and its text is unchanged
