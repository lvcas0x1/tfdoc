# Spec Delta

## Purpose

Ships ready-made classifications of AWS resource attributes into chapters, required facts, and writing examples, so a repository can document common services without writing mappings from scratch.

## ADDED Requirements

### Requirement: Built-in service presets
tfdoc SHALL ship presets for Control Tower, Organizations, IAM, IAM Identity Center, Config, Security Hub, GuardDuty, VPC (including subnets and NAT gateways), Transit Gateway, Security Group, Route 53, CloudFront, WAF, EC2, ROSA, Aurora, ElastiCache, S3, AWS Backup, Athena, Glue, User Notifications, WorkSpaces, and Directory Service.

#### Scenario: Use the Aurora preset
- **WHEN** `.tfdoc/mapping.yaml` includes the `aurora` preset
- **THEN** `aws_rds_cluster` and related attributes are classified without further mapping entries

### Requirement: Preset contents
Each preset SHALL define the resource types of the service with their provider, the chapter and fact name for each attribute, ignored attributes, value labels, required facts per chapter, and chapters not applicable to the service.

#### Scenario: Preset defines a required fact
- **WHEN** the S3 preset marks versioning status as required in the backup chapter
- **THEN** check fails for an S3 document whose backup chapter does not link that fact

### Requirement: Each resource type belongs to one preset
Each resource type SHALL be classified by at most one built-in preset, so that combining presets never assigns a resource to two services.

#### Scenario: Security groups with VPC
- **WHEN** both the VPC and Security Group presets are used
- **THEN** `aws_security_group` resources are classified only under the Security Group service

### Requirement: SLA catalog entries per preset
Each preset SHALL include SLA catalog entries for its service: each commitment's name, uptime percentage, applicability conditions over facts, publisher, SLA page URL, and the page's last-updated date as checked. A preset whose service has no published SLA, neither in the AWS SLA index nor from another publisher, SHALL record that no SLA is published.

#### Scenario: ROSA preset catalog
- **WHEN** the ROSA preset is used
- **THEN** `.tfdoc/sla.yaml` records Red Hat as publisher with Red Hat's SLA document URL

#### Scenario: Aurora preset catalog
- **WHEN** the Aurora preset is used
- **THEN** `.tfdoc/sla.yaml` contains Aurora's Multi-AZ and Single-AZ commitments with conditions and `https://aws.amazon.com/rds/aurora/sla/`

#### Scenario: Organizations preset catalog
- **WHEN** the Organizations preset is used
- **THEN** `.tfdoc/sla.yaml` records that no SLA is published for AWS Organizations, with the AWS SLA index URL as source

### Requirement: Presets are copied, not referenced
`tfdoc init` SHALL copy the selected presets into the repository's mapping and schema files, so later tfdoc upgrades do not change a repository's classification without a reviewed commit.

#### Scenario: tfdoc upgrade
- **WHEN** a newer tfdoc version changes the Aurora preset
- **THEN** existing repositories keep their mapping until a human updates it

### Requirement: Writing examples per chapter
Each preset SHALL include an example chapter text per chapter in `.tfdoc/style.md` format that uses fact links and passes `tfdoc check` against the preset's sample Terraform.

#### Scenario: Example validity
- **WHEN** the preset's examples are checked against its sample Terraform
- **THEN** `tfdoc check` reports no errors

### Requirement: Custom mappings
A repository SHALL be able to add, override, or ignore attributes and define new services in its mapping without modifying presets.

#### Scenario: Override a chapter
- **WHEN** the repository maps `aws_rds_cluster.deletion_protection` to `security` instead of the preset's chapter
- **THEN** scan uses the repository's mapping
