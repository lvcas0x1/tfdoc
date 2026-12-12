# Design document format

A tfdoc design document is ordinary Markdown that GitHub renders without tfdoc. `tfdoc check` verifies it against the Terraform facts. This page describes the format and every check.

## Files

| Path | Content | Written by |
|---|---|---|
| `docs/services/<env>/<service>.md` | The design document of one service in one environment | agent, reviewed by humans |
| `docs/services/<env>/<service>.facts.yaml` | Facts extracted from Terraform | `tfdoc scan` only |

Each environment in `.tfdoc/config.yaml` has its own documents. See [configuration.md](configuration.md) for the facts file format.

## Front matter

Every document starts with YAML front matter:

```yaml
---
env: prod
service: s3
chapters:
  overview: accepted
  service_selection: draft
  # ... one entry per chapter in sections.yaml
declared:
  rpo_minutes: 15
---
```

- `env` and `service` must match the file path.
- `chapters` holds one status per chapter: `accepted`, `proposed`, or `draft`. Chapters with `derivable: false` in `sections.yaml` (service selection and migration by default) start as `draft`, and only a human accepts them.
- `declared` holds design targets that neither Terraform nor the SLA catalog provides, such as RPO and RTO.

## Chapters

The document has exactly the chapters of `.tfdoc/schema/sections.yaml`, in that order, as `##` headings. A leading number such as `7.` is optional and ignored. No other `##` heading is allowed; use `###` and below inside a chapter.

A chapter that `mapping.yaml` marks as not applicable to the service keeps its heading, and its body must contain the stated reason.

## Fact links

Every value that comes from Terraform or the SLA catalog is a link titled with its fact ID:

```markdown
旧バージョンは[90 日間](../../../envs/prod.tfvars#L8 "tf:backup_restore.noncurrent_days__data")保持する。
通常のストレージクラスは[99.9%](https://aws.amazon.com/s3/sla/ "tf:sla.uptime_percent__standard_classes")を約束する。
目標復旧時点は[15 分](#declared "decl:rpo_minutes")とする。
```

- The title is `tf:<chapter>.<fact>`, where `<fact>` is the name in the facts file (repeated resources have suffixes such as `__data`).
- The destination is the relative path and line of the fact's source, or the SLA page URL for SLA facts. `tfdoc scan` keeps destinations up to date when lines move; it never changes link text.
- Declared values use `[text](#declared "decl:<key>")`.
- On GitHub the link opens the Terraform file at that line.

The link text must state the fact's value:

| Value | Rule | Example |
|---|---|---|
| Number | The first number in the text equals the value (full-width digits and thousands separators are normalized) | `[90 日間]` for 90 |
| Value with labels in `mapping.yaml` | The longest label contained in the text is the value's label | `[有効]` for `Enabled` with `{Enabled: 有効}` |
| Boolean without labels | Labels 有効 / 無効 | `[有効]` for `true` |
| `sla.published` | Labels 公開されている / 公開されていない | `[公開されている]` for `true` |
| Other string | The text contains the value | `[aws:kms]` |
| List | The text contains every element | |

Numbers and Terraform string values in prose must be inside a fact link. Heading numbers, ADR IDs, ISO dates, and patterns in `bare_value_allow` are exempt.

## Decision records (ADR)

Decisions go under a `### 決定事項` heading at the end of the chapter they concern:

```markdown
### 決定事項

#### ADR-s3-001: 旧バージョンの保持期間

- status: accepted
- date: 2026-12-13
- decision: 旧バージョンを[90 日間](../../../envs/prod.tfvars#L8 "tf:backup_restore.noncurrent_days__data")保持する
- reason: 監査で過去の状態を参照するため
```

- ID: `ADR-<service>-<nnn>`.
- `status`: `proposed` (drafted by the agent), `accepted` (after PR review), or `superseded`.
- `date` in `YYYY-MM-DD`, plus `decision` and `reason`.

## Example

A complete document that passes `tfdoc check` against the S3 fixture ([`testdata/repos/s3-basic`](../testdata/repos/s3-basic)):

<!-- example: testdata/repos/s3-basic/docs/services/prod/s3.md -->
See [`testdata/repos/s3-basic/docs/services/prod/s3.md`](../testdata/repos/s3-basic/docs/services/prod/s3.md). A test runs `tfdoc check` on it and on the snippets above.

## Checks

`tfdoc check` exits non-zero when any error exists. Warnings never fail it. `--format json` prints every finding with severity, assignee, check, environment, service, chapter, file, line, and message.

| Check | Severity | Assignee | Meaning | Fix |
|---|---|---|---|---|
| `config` | error | human | A configuration file is invalid | Fix `.tfdoc/` |
| `facts-file` | error | agent | A facts file differs from what scan produces | Run `tfdoc scan` |
| `unmapped` | error | human | An attribute is neither mapped nor ignored | Add it to `mapping.yaml` |
| `document` | error | agent | A service has facts but no document | Write it from `tfdoc todo` |
| `orphaned-document` | error | human | A document's service has no facts any more | Decide whether to delete it |
| `front-matter` | error | agent | Front matter is missing, invalid, or does not match the path | Fix the front matter |
| `structure` | error | agent | A chapter is missing, repeated, out of order, or an extra `##` exists | Restore the fixed chapters |
| `not-applicable` | error | agent | A not-applicable chapter does not state its reason | State the reason |
| `required-facts` | error | agent | A required fact is not linked in its chapter | Link the fact |
| `fact-link` | error | agent | A fact ID does not exist, is in another chapter, or the text does not match the value | Fix the link |
| `bare-value` | error | agent | A number or Terraform value appears without a fact link | Link it or rephrase |
| `adr` | error | agent | An ADR has an invalid status, date, or missing field | Fix the record |
| `principle` | error | human | A rule in `.tfdoc/rules/` is violated | Record an ADR or change Terraform |
| `stale` | error | agent | A chapter was validated against facts that have changed | Rewrite the chapter, then `tfdoc lock` |
| `unknown-fact` | warning | human | A linked fact is unknown or sensitive, so the text is unverified | Provide plan JSON or set the value explicitly |
| `pending-approval` | warning | human | A chapter is `draft`/`proposed` or an ADR is `proposed` | Review and accept |
| `contradicting-comment` | warning | human | A Terraform comment contains a number that differs from the value | Fix the comment or the value |
