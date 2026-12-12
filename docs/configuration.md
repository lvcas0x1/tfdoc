# Configuration files

tfdoc keeps its configuration in `.tfdoc/` of the Terraform repository and writes generated files under `docs/`. Each format has a JSON Schema in [`schemas/`](../schemas). To get completion and validation in editors that use yaml-language-server, add a modeline such as:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/lvcas0x1/tfdoc/main/schemas/config.schema.json
```

| File | Schema | Written by | Edited by agents |
|---|---|---|---|
| `.tfdoc/config.yaml` | `config.schema.json` | human (`tfdoc init` creates it) | no |
| `.tfdoc/schema/sections.yaml` | `sections.schema.json` | human | no |
| `.tfdoc/mapping.yaml` | `mapping.schema.json` | human (presets are copied in) | no |
| `.tfdoc/sla.yaml` | `sla.schema.json` | human (presets are copied in) | no |
| `docs/services/<env>/<service>.facts.yaml` | `facts.schema.json` | `tfdoc scan` | no |
| front matter of `docs/services/<env>/<service>.md` | `front-matter.schema.json` | agent and human | yes |

IDs (services, chapters, facts) use lowercase letters, digits, and underscores, and start with a letter. Environment names may also contain hyphens. Unknown keys are rejected.

## `.tfdoc/config.yaml`

Environments to document, services in scope, bare-value exemptions, and the publication target.

<!-- kind: config -->
```yaml
environments:
  - name: prod
    root: .
    tfvars: [envs/prod.tfvars]
  - name: stg
    root: .
    tfvars: [envs/stg.tfvars]
    plan_json: plans/stg.json
services: [s3]
bare_value_allow:
  - '20[0-9]{2}年'
publish:
  target: s3
  bucket: example-tfdoc-site
  prefix: docs/
```

- `environments` (required, at least one): `name`, the Terraform root module `root`, and `tfvars` applied in order. `plan_json` is optional and fills facts that static evaluation cannot resolve.
- `services`: services to document. All mapped services are documented when omitted.
- `bare_value_allow`: regular expressions for text that the bare-value check ignores.
- `publish.target`: `github_pages` or `s3`. `bucket` is required for `s3`.

## `.tfdoc/schema/sections.yaml`

The fixed chapters of every document, in order. `tfdoc init` writes the default nine chapters.

<!-- kind: sections -->
```yaml
chapters:
  - id: overview
    title: 概要
    derivable: true
  - id: service_selection
    title: サービス選定
    derivable: false
  - id: sla
    title: SLA
    derivable: true
    required_facts: [published, commitment, uptime_percent]
```

- `derivable: false`: the chapter cannot come from Terraform or the SLA catalog. It starts as `draft` and only a human accepts it.
- `required_facts`: fact names the chapter must link when they exist. A name also matches instance-specific facts named `<name>__<suffix>`.

## `.tfdoc/mapping.yaml`

Which resource attributes become facts, in which service and chapter.

<!-- kind: mapping -->
```yaml
resources:
  - provider: hashicorp/aws
    type: aws_s3_bucket_versioning
    service: s3
    attributes:
      - path: versioning_configuration.status
        chapter: backup_restore
        fact: versioning_status
        labels: {Enabled: 有効, Suspended: 停止}
    ignore: [expected_bucket_owner]
  - provider: hashicorp/aws
    type: aws_s3_bucket_lifecycle_configuration
    service: s3
    attributes:
      - path: rule.noncurrent_version_expiration.noncurrent_days
        chapter: backup_restore
        fact: noncurrent_days
        unit: 日
derived:
  - service: aurora
    chapter: availability
    fact: az_count
    op: distinct_count
    of: availability.instance_az
not_applicable:
  - service: organizations
    chapter: scalability
    reason: 組織の構成管理であり、拡張性に関わる設定を持たない
```

- `resources[].provider` and `type` identify the resource type; each type appears once. Attribute `path` joins nested blocks with dots.
- `labels` give the display text for boolean and enumerated values; `unit` follows numeric values.
- `ignore` lists attributes deliberately not documented, so they are not reported as unmapped.
- `derived` facts are computed over another fact (`of: <chapter>.<fact>`) across the service's resources. `op` is `distinct_count`, `count`, `all`, or `any`; `all` and `any` compare with `value`.
- `not_applicable` keeps the chapter heading with the stated reason and lifts its required facts.

## `.tfdoc/sla.yaml`

Published SLA commitments per service and when each applies (design D16).

<!-- kind: sla -->
```yaml
services:
  - service: s3
    select: all
    commitments:
      - name: S3 Standard
        uptime_percent: 99.9
        when:
          - {fact: availability.storage_classes, op: in, value: [STANDARD]}
        publisher: AWS
        source_url: https://aws.amazon.com/s3/sla/
        checked_last_updated: "2025-01-01"
  - service: organizations
    published: false
    source_url: https://aws.amazon.com/legal/service-level-agreements/
```

- `select`: `first` (default) takes the first commitment whose `when` conditions all hold; `all` takes every match.
- `when[].op`: `eq`, `ne`, `gt`, `gte`, `lt`, `lte`, `in` (value is a list), or `exists`.
- `published: false` records that the service has no published SLA; `source_url` then points to the page that shows it, and `commitments` must be empty.
- `checked_last_updated` is the "Last Updated" date of the SLA page when a human last reviewed it. Quote dates so YAML keeps them as strings.

## `docs/services/<env>/<service>.facts.yaml`

Generated by `tfdoc scan`. Do not edit it; the next scan overwrites it.

<!-- kind: facts -->
```yaml
env: prod
service: s3
chapters:
  backup_restore:
    noncurrent_days__data:
      value: 90
      origin: static
      address: module.bucket["data"].aws_s3_bucket_lifecycle_configuration.this
      source: envs/prod.tfvars#L8
      note: 監査要件
  security:
    kms_key__data:
      status: unknown
      origin: static
      address: module.bucket["data"].aws_s3_bucket_server_side_encryption_configuration.this
      source: modules/s3-bucket/main.tf#L23
```

- `value` is absent when `status: unknown` or `sensitive: true`.
- `origin`: `static`, `plan`, `derived`, or `sla_catalog`.
- `source` is where the effective value is defined (`<path>#L<n>`), or the SLA page URL for SLA facts.
- `note` is the Terraform comment attached to the attribute. It is never treated as the value.

## Document front matter

The YAML front matter at the top of each design document.

<!-- kind: front-matter -->
```yaml
env: prod
service: s3
chapters:
  overview: accepted
  service_selection: draft
  sla: proposed
declared:
  rpo_minutes: 5
```

- `chapters`: status per chapter, `accepted`, `proposed`, or `draft`.
- `declared`: design targets that neither Terraform nor the SLA catalog provides, referenced in prose as `[5 分](#declared "decl:rpo_minutes")`.
