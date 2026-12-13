# Design

## Context

Greenfield project; see proposal.md for motivation and specs/ for required behavior. Constraints that shape the approach:

- The CLI must be deterministic and never call an AI (agent-integration). All prose is written by the agent through a Skill.
- `tfdoc scan` runs on every `.tf` edit from an agent hook, so it must be fast and work without AWS credentials or state access (fact-extraction).
- Documents are split per environment (`docs/services/<env>/<service>.md`), as decided by the user.
- All data lives as Markdown/YAML in the Terraform repository; there is no database.

Versions below were confirmed as latest stable on 2026-12-12 from pkg.go.dev / proxy.golang.org, npm, and the official release pages.

## Goals / Non-Goals

**Goals:**
- One Go binary implementing every command, with the viewer embedded.
- Facts, checks, and lock behavior that are reproducible byte-for-byte in CI and locally.
- The same Skill text and procedure for Claude Code and Codex.

**Non-Goals:**
- tfdoc does not run `terraform`. Workflows run Terraform and pass JSON files to tfdoc.
- tfdoc does not provision hosting or authentication (S3, CloudFront, Okta). `tfdoc build` outputs static files only, and the workflow can upload them to a bucket.
- tfdoc does not create IAM roles or change GitHub settings. `tfdoc init` prints the policies and settings for a human to apply.
- No AI-quality checks on prose (readability is reviewed in PRs, guided by `style.md`).

## Decisions

### D1. Language and CLI framework: Go with cobra
Go 1.27 (go1.27.5) with `github.com/spf13/cobra` v1.10.2. Same ecosystem as the HashiCorp HCL and terraform-json libraries; single static binary.
Alternative: TypeScript/Node — rejected: needs a runtime and has no first-party HCL parser.
Sources: https://go.dev/dl/ , https://pkg.go.dev/github.com/spf13/cobra

### D2. Static evaluation with hcl/v2 and go-cty, not terraform-config-inspect
`github.com/hashicorp/hcl/v2` v2.25.0 parses `.tf`/`.tfvars`; `github.com/zclconf/go-cty` v1.20.0 evaluates expressions. tfdoc builds an evaluation context per environment from variable defaults, the environment's tfvars, locals, and local-path module inputs (and downloaded modules under `.terraform/modules` when present). References to resources, data sources, or unsupported functions yield `unknown`.
`terraform-config-inspect` was considered and rejected: its `Resource` type exposes only mode, type, name, provider, and position — no attribute values (https://github.com/hashicorp/terraform-config-inspect).
Terraform's own function library is internal to Terraform and not importable; tfdoc supports the go-cty stdlib subset and treats other functions as unknown. Coverage gaps are filled by optional plan JSON (D3).
Sources: https://pkg.go.dev/github.com/hashicorp/hcl/v2 , https://pkg.go.dev/github.com/zclconf/go-cty

### D3. Plan JSON through terraform-json; tfdoc never executes Terraform
`github.com/hashicorp/terraform-json` v0.29.0 reads `terraform show -json <planfile>`. `scan --plan-json` uses `planned_values` to fill `unknown` facts, and `after_sensitive`/`before_sensitive` to mark sensitive values (sensitive leaves are `true`). `drift` reads `resource_drift`, whose entries have the shape of `resource_changes`.
`terraform-exec` is not used, because Terraform is invoked only by workflows. This keeps tfdoc free of credentials and Terraform version coupling. Tested against Terraform v1.17.3.
Sources: https://developer.hashicorp.com/terraform/internals/json-format , https://github.com/hashicorp/terraform/releases

### D4. Repository data formats
- `.tfdoc/config.yaml`: environments (`name`, `root`, `tfvars[]`, optional `plan_json`), services in scope, bare-value allow patterns, publish target.
- `.tfdoc/schema/sections.yaml`: ordered chapters (`id`, `title`, `derivable: true|false`, `required_facts[]`).
- `.tfdoc/mapping.yaml`: per resource type and attribute → `service`, `chapter`, `fact`, optional `labels` (value → display text) and `unit`; `ignore[]`; `derived[]` facts (`distinct_count`, `count`, `all`, `any` over another fact across the service's resources); `not_applicable[]` chapters per service; `required_facts[]` per service and chapter (added during implementation so presets can define service-specific required facts, which sections.yaml cannot).
- `.tfdoc/sla.yaml`: per service, `select: first|all`, and an ordered list of commitments (`name`, `uptime_percent`, `when[]` conditions as `{fact, op, value}`, `publisher`, `source_url`, `checked_last_updated`), or `published: false` with the AWS SLA index URL (see D16).
- `docs/services/<env>/<service>.facts.yaml`: grouped by chapter; each fact has `value` or `status: unknown`, `sensitive`, `origin: static|plan`, `address`, `source: <path>#L<n>`. Keys sorted, stable YAML output.
- Document front matter (YAML): `tfdoc_version`, `env`, `service`, `chapters: {<id>: accepted|proposed|draft}`, `declared: {<key>: <value>}`.
- ADR block: `### 決定事項` then `#### ADR-<service>-<nnn>: <title>` with a field list `status`, `date`, `decision`, `reason`.
- Fact link: `[text](<relative path>#L<n> "tf:<chapter>.<fact>")`; SLA fact: `[99.99%](https://aws.amazon.com/rds/aurora/sla/ "tf:sla.uptime_percent")`; declared value: `[text](#declared "decl:<key>")`.
All config files are validated with `github.com/google/jsonschema-go` v0.4.4 (MIT, standard library only). Schemas are inferred from the Go structs with `jsonschema.For[T]()`, so the structs are the single definition; YAML is decoded and checked with `Resolved.Validate` (draft 2020-12). The same inferred schemas are published so editors can complete and validate the YAML files. The MCP Go SDK already depends on this module, so it adds no new dependency (https://github.com/google/jsonschema-go , https://github.com/modelcontextprotocol/go-sdk/blob/main/go.mod).
Alternative: `santhosh-tekuri/jsonschema/v6` — rejected: a second schema library next to the one the MCP SDK brings, and hand-written schema files would duplicate the Go structs.

### D5. Markdown parsing and in-place link rewriting with goldmark
`github.com/yuin/goldmark` v1.8.7 parses documents into an AST to extract headings, links, and text nodes. When scan updates link targets (source moved), it edits only the byte ranges of link destinations using AST segment offsets and never re-renders Markdown, so prose and formatting stay byte-identical.
Alternative: regex-based extraction — rejected: breaks on code spans, nested emphasis, and escaped brackets.
Source: https://pkg.go.dev/github.com/yuin/goldmark

### D6. Value comparison and bare-value detection
Text is NFKC-normalized (full-width digits become ASCII) and thousands separators are removed. Numeric facts match when the first numeric token in the link text equals the value. Facts with labels match when the longest label contained in the link text is the value's label; labels appear inside sentences ("[有効](…)にする"), and the longest-label rule tells apart labels that contain each other (公開されている / 公開されていない). Booleans without mapping labels use 有効/無効, and `sla.published` uses 公開されている/公開されていない. Other string facts match when the link text contains the value; lists match when it contains every element. (Changed during implementation from "equals the label", which failed on labels embedded in sentences.)
Bare values are standalone numbers (not part of identifiers such as S3, EC2, us-east-1) and known fact string values of 4+ characters in prose outside links, code spans, and code blocks. Adjacent text nodes are merged first, because goldmark splits text at emphasis delimiters such as `_`. Heading numbers, ADR IDs, ISO dates, product names whose digits belong to the name (`Route 53`), and `config.yaml` allow patterns are exempt.

### D7. Lock and staleness
`lock.json` stores, per `env/service/chapter`, a SHA-256 over the canonical JSON of the chapter's facts (`id`, `value` or `unknown`, `sensitive`) plus the declared values and required-facts list that apply to it. `source` is excluded, so line moves do not cause staleness. `tfdoc lock` recomputes and writes entries only for chapters with no agent-assigned error-level findings (stale findings excluded). Human-assigned findings (principle violations, unmapped attributes) do not block locking: the lock certifies that the prose matches the facts, and if human findings blocked it, the agent's stale error would never clear and the Stop hook would keep blocking for a human decision, contradicting "only human-assigned errors → finishing is allowed" (decided during implementation). A chapter with no lock entry is reported as stale ("not locked yet"), so newly written chapters count as done only after `tfdoc lock`. Entries for chapters whose service or document no longer exists are pruned. `todo` compares the lock to the current facts and reports old/new values; old values come from a facts snapshot stored next to each lock entry. Items in different environments are grouped when their changes match by base fact name (instance suffixes removed) and old/new values.

### D8. Principle rules with embedded OPA
OPA v1.23.2 embedded through `github.com/open-policy-agent/opa/v1/rego` (the root `opa/rego` package is deprecated for new projects). Rules use Rego v1 syntax, which OPA 1.x enforces by default. Input per document: `{env, service, facts, declared, chapters}` (facts include the selected SLA commitment); rules return `deny` messages. The shipped sample rule `multi_az.rego` requires `prod` to be covered by a Multi-AZ commitment.
Sources: https://pkg.go.dev/github.com/open-policy-agent/opa/v1/rego , https://www.openpolicyagent.org/docs/v0-compatibility

### D9. Claude Code integration
- Skill at `.claude/skills/tfdoc/SKILL.md` (https://code.claude.com/docs/en/skills).
- `PostToolUse` hook with matcher `Edit|Write` reads `tool_input.file_path` from stdin and runs `tfdoc scan` only for `.tf`/`.tfvars` (https://code.claude.com/docs/en/hooks).
- `Stop` hook runs `tfdoc check --format json`. If agent-assigned errors exist, it prints `{"decision":"block","reason":"<todo summary>"}`. Retry limit: a counter in `.tfdoc/.state/stop-count` (gitignored) increments on each block and resets when the hook input has `stop_hook_active: false` or check passes. At 3, it stops blocking and returns the findings for the user. Hooks are implemented as `tfdoc hook claude-post-tool-use` / `tfdoc hook claude-stop` subcommands, not shell scripts.
- Permissions: `deny` rules `Edit(/.tfdoc/schema/**)`, `Edit(/.tfdoc/mapping.yaml)`, `Edit(/.tfdoc/sla.yaml)`, `Edit(/.tfdoc/rules/**)`, `Edit(/.tfdoc/lock.json)`. Edit rules cover all built-in file-edit tools including Write; they do not restrict Bash (https://code.claude.com/docs/en/permissions). CODEOWNERS plus the required CI check are therefore the binding control.

### D10. Codex integration
Codex reads `AGENTS.md` (https://learn.chatgpt.com/docs/agent-configuration/agents-md), supports hooks including `PostToolUse` and `Stop` through `.codex/hooks.json` in trusted projects (https://learn.chatgpt.com/docs/hooks), and loads skills from `.agents/skills/` with required `name` and `description` frontmatter (https://learn.chatgpt.com/docs/build-skills). tfdoc renders one Skill source to both `.claude/skills/tfdoc/SKILL.md` and `.agents/skills/tfdoc/SKILL.md`, always including `name` and `description`. Codex hook commands reuse the same `tfdoc hook` subcommands with a Codex input adapter. The tfdoc design note stated Codex lacked hooks; that is no longer true.
Verified in https://learn.chatgpt.com/docs/hooks.md (task 6.4): Codex edits files with the `apply_patch` tool (matchers `Edit` and `Write` also match it), passes the patch text in `tool_input.command`, and documents no changed-file path field; Stop hooks receive `stop_hook_active` and block with `{"decision":"block","reason":...}` on stdout, like Claude Code; hooks run in the session cwd with no documented project-directory variable. Therefore `tfdoc hook codex-post-tool-use` scans whenever the patch text mentions `.tf` (scan takes milliseconds), and every hook finds the repository root by walking up from the input `cwd` to `.tfdoc/config.yaml`.

### D11. MCP server
`github.com/modelcontextprotocol/go-sdk` v1.9.1 over stdio. Each tool calls the same internal function as the CLI command and returns its JSON output.
Source: https://github.com/modelcontextprotocol/go-sdk/releases

### D12. Viewer (dashboard)
The dashboard is exactly the three screens in the doc-viewer spec; there is no separate overview screen. It is built during the tfdoc release and embedded with `go:embed`. `tfdoc build` copies the assets and writes a data bundle (documents as AST JSON, facts, Terraform source excerpts around each fact source, history, drift).

| Role | Choice | Version |
|---|---|---|
| Build | Vite, @vitejs/plugin-react | 8.4.2, 6.3.1 |
| UI | React, react-dom | 19.3.1 |
| Language | TypeScript | 7.0.2 |
| Routing | React Router with `createHashRouter`, so any static host works without server rewrites | 8.5.4 |
| Code highlighting | Shiki with the `terraform` and `hcl` grammars | 4.6.1 |
| Colors | `@catppuccin/palette` (Latte and Mocha) and Shiki's `catppuccin-latte` / `catppuccin-mocha` themes | 1.8.0 |
| Styling | CSS Modules (built into Vite) with CSS custom properties per theme | — |
| Tests | Vitest, Testing Library for React | 5.1.2, 16.3.3 |
| Prose-to-code connection | SVG overlay between the selected link and the code excerpt | — |

Mockups first: before any viewer code, the three screens are designed in Figma in both Latte and Mocha, with the Catppuccin palette defined as Figma variables, and the user approves them. The approved frames are the visual reference for implementation and component tests; the doc-viewer spec stays the behavioral contract. This settles layout, the prose-to-code connection, and theme contrast while changes are still cheap, and does not block the CLI work, so it can run in parallel with groups 2 to 9.

Themes: one set of CSS custom properties per flavor, generated from `@catppuccin/palette` at build time and selected with a `data-theme` attribute on the root element. The first visit follows `prefers-color-scheme`; the reader's choice is stored in `localStorage`. Shiki renders both themes at once (dual themes), so switching does not re-highlight. Tailwind CSS and chart libraries are not used.
Sources: https://www.npmjs.com/package/vite , https://www.npmjs.com/package/react , https://www.npmjs.com/package/typescript , https://www.npmjs.com/package/react-router , https://www.npmjs.com/package/shiki , https://www.npmjs.com/package/@catppuccin/palette , https://catppuccin.com , https://github.com/shikijs/textmate-grammars-themes (grammar and theme lists)
Alternative: Go html/template only — rejected: the interactive connection view and environment comparison need client-side state.

### D13. CI workflows (generated by init)
- Auth: `aws-actions/configure-aws-credentials@v6` (v6.3.2) with `permissions: id-token: write` and `contents: read` (the latter needed for checkout once a permissions block is set; not stated in the action README) (https://github.com/aws-actions/configure-aws-credentials).
- PR: `tfdoc scan` → fail if facts differ from committed (`git diff --exit-code`) → `tfdoc check`. Optional plan step with a read-only role produces plan JSON for the comment. The comment is found and updated by a hidden marker.
- Post-merge: `tfdoc history` → commit history.md to `status` branch → fetch `docs/status/` from `status` → `tfdoc build` → GitHub Pages deploy or S3 sync.
- Drift: daily cron per environment: `terraform plan -refresh-only -lock=false -out=plan.bin` then `terraform show -json plan.bin` → `tfdoc drift` → commit to `status` → issue per new drift fingerprint (`env|address|attribute`) found by a hidden marker in open issues with label `tfdoc-drift`. The plan file is deleted and never uploaded, since plan files may contain sensitive values in cleartext.
`-lock=false` is documented as "Don't hold a state lock during the operation" (https://developer.hashicorp.com/terraform/cli/commands/plan). A refresh-only plan does not write state, so skipping the lock lets the drift role omit lock-file permissions.

### D14. Least-privilege IAM for drift and PR plan roles
For an S3 backend, the role needs `s3:ListBucket` on the bucket (limited by `s3:prefix`) and `s3:GetObject` on the state keys only. `s3:PutObject` is not needed because the role never writes state, and lock-file permissions are not needed because of `-lock=false` (https://developer.hashicorp.com/terraform/language/backend/s3). Add `kms:Decrypt` only on the state encryption key if one is used. Provider refresh actions are listed per preset as specific `Describe*`/`Get*`/`List*` actions for that service, instead of the AWS managed `ReadOnlyAccess`, which also grants data reads such as object downloads. The trust policy restricts `token.actions.githubusercontent.com:sub` to the repository and branch or environment.
Each preset lists its refresh actions in `presets/<id>/iam.yaml`, derived from the hashicorp/aws provider's Read functions (including tag reads) and checked against the Service Authorization Reference. `tfdoc init` merges the selected presets' lists into `.tfdoc/iam/provider-read.json` with `Resource: "*"` (most Describe/Get/List actions do not support resource-level permissions). A preset's actions must start with Describe, Get, List, BatchGet, BatchDescribe, Search, or Lookup, and known data reads (`s3:GetObject`, `secretsmanager:GetSecretValue`, `ssm:GetParameter*`, `athena:GetQueryResults`, `kms:Decrypt`, and similar) are rejected. Exceptions recorded during implementation: S3 includes `s3:ListBucket` because the provider calls HeadBucket on every refresh (it lists keys but cannot read objects); ROSA has no `iam.yaml` because the rhcs provider authenticates to OpenShift Cluster Manager and its Read makes no AWS calls.

### D15. Release
GoReleaser v2.20.6 builds darwin/linux × amd64/arm64 with checksums and publishes to a Homebrew tap using `homebrew_casks`; `brews` is deprecated (soft since v2.10, deprecated since v2.16) (https://goreleaser.com/deprecations/).

### D16. SLA as a service specification, selected from a catalog
The SLA chapter documents the AWS-published commitment, not a design target. AWS SLAs depend on the deployed configuration, so the applicable commitment is derivable from facts. Examples:
- Aurora has a Multi-AZ commitment for a cluster "deployed across two or more AZ's" and a Single-AZ commitment for one that "limits all instances ... to a common Availability Zone" (https://aws.amazon.com/rds/aurora/sla/).
- EC2 has a Region-Level commitment for instances across two or more AZs and an Instance-Level commitment (https://aws.amazon.com/compute/sla/).
- ElastiCache selects among Serverless, Multi-AZ, Cross-AZ, Previous Generation Multi-AZ, and Single-AZ commitments by configuration (https://aws.amazon.com/elasticache/sla/).
- Transit Gateway has a Multi-AZ commitment for gateways deployed across two or more AZs and a Single Transit Gateway commitment (https://aws.amazon.com/transit-gateway/sla/).
- S3 commitments differ by storage class (S3 Standard and others vs. Standard-IA, One Zone-IA, Intelligent-Tiering, Glacier Instant Retrieval) (https://aws.amazon.com/s3/sla/). Several classes can be in use at once, so S3 uses `select: all` and conditions on the storage classes in lifecycle transitions.
- VPC and subnets have no SLA; NAT Gateway has its own SLA (https://aws.amazon.com/vpc/sla/). The VPC service uses `select: all` with a NAT gateway commitment conditioned on a NAT gateway existing.
- ROSA's SLA is published by Red Hat, not AWS (Red Hat Product Appendix 4, https://www.redhat.com/en/about/appendices; referenced by https://docs.aws.amazon.com/rosa/latest/userguide/what-is-rosa.html), so catalog entries carry a `publisher`.
- Not in the AWS SLA index: Control Tower, Organizations, IAM Identity Center, User Notifications; for IAM only IAM Access Analyzer appears (https://aws.amazon.com/legal/service-level-agreements/).

Each built-in resource type belongs to one preset: `aws_security_group` belongs to Security Group, not VPC. ROSA resources come from the `terraform-redhat/rhcs` provider (https://registry.terraform.io/providers/terraform-redhat/rhcs/latest/docs), so the mapping keys resource types with their provider and the scanner does not assume `aws_`.

`scan` evaluates each service's commitments in order and takes the first whose `when` conditions hold; conditions referencing an `unknown` fact make the result `unknown`. The catalog is human-owned: tfdoc never fetches AWS pages (the CLI works offline), and `checked_last_updated` records the "Last Updated" date of the SLA page when a human last reviewed it. When Terraform leaves an attribute such as an instance's `availability_zone` unset, static evaluation cannot know it; for existing resources, plan JSON `planned_values` can supply it (unknown values are omitted from `planned_values`, https://developer.hashicorp.com/terraform/internals/json-format).
Alternative: human-declared SLA target in front matter — rejected: the SLA is AWS's specification for the configuration, so declaring it by hand duplicates and can contradict the configuration.

### D17. Open source under MIT
Project checks run locally with `make ci` (gofmt and go vet, tests, build, dependency license check). The project uses no hosted CI: GitHub Actions was removed on 2026-12-13 to avoid cost, so every change is verified with `make ci` before it is merged. The workflows that `tfdoc init` generates for users' repositories (D13) are a product feature and are unaffected.
tfdoc is published under the MIT License. Licenses of direct dependencies were checked against each official LICENSE file:
- MIT: go-cty, goldmark, google/jsonschema-go, Vite, React, GoReleaser.
- Apache-2.0: cobra, OPA, TypeScript.
- MPL-2.0: hcl/v2, terraform-json, and the `terraform`/`hcl` TextMate grammars that Shiki bundles (from hashicorp/syntax).
- MIT (dashboard): React Router, Shiki, `@catppuccin/palette`, the Catppuccin Shiki themes, Vitest, Testing Library.
- MCP go-sdk is in transition from MIT to Apache-2.0, so both apply.
- Unicode-DFS-2016: the Unicode data tables in `github.com/apparentlymart/go-textseg/v15`, an indirect dependency of hcl/v2 and go-cty (the module itself is MIT). SPDX lists it as OSI-approved (https://spdx.org/licenses/Unicode-DFS-2016.html), so it is on the license allow list with MIT, Apache-2.0, BSD-2-Clause, BSD-3-Clause, ISC, and MPL-2.0. Found by the license check on 2026-12-12.
- MIT-0: `github.com/segmentio/asm`, reached through the MCP Go SDK (`segmentio/encoding`). go-licenses cannot classify MIT-0, so the Makefile ignores this package after manual verification of its LICENSE (https://github.com/segmentio/asm/blob/main/LICENSE); SPDX lists MIT-0 as OSI-approved (https://spdx.org/licenses/MIT-0.html). Its own dependencies are still checked.

All are compatible with an MIT project. MPL-2.0 is file-level copyleft. Mozilla's MPL 2.0 FAQ Q8 allows distributing executables that include unmodified MPL code under a license of your choosing, provided recipients are told where to get the MPL source (https://www.mozilla.org/en-US/MPL/2.0/FAQ/). Therefore:
- MPL files are never vendored with modifications.
- Release archives include `THIRD_PARTY_NOTICES` with the module source URLs and versions.

Terraform CLI is BUSL-1.1 (https://github.com/hashicorp/terraform/blob/main/LICENSE). tfdoc neither embeds nor redistributes it, because users' workflows run their own Terraform (D3).

YAML uses `go.yaml.in/yaml/v4`, maintained by the YAML organization with active development (https://github.com/yaml/go-yaml). `gopkg.in/yaml.v3` is archived and unmaintained.

### D18. Import of existing Markdown and Terraform comments
Import follows the same split as the rest of tfdoc: the CLI is deterministic, the agent writes prose.
1. `tfdoc import collect --from <md files>` parses the Markdown with goldmark and splits it into statements (paragraph, list item, table row, heading) with IDs derived from file and content hash. It also lexes Terraform with `hclsyntax.LexConfig`, which returns comments as `TokenComment` tokens with positions (https://github.com/hashicorp/hcl/blob/main/hclsyntax/token.go), and attaches each comment to the attribute on the same line or the line below. The result is `.tfdoc/import/bundle.json`.
2. The import Skill (rendered to both Claude Code and Codex like the main Skill) writes `.tfdoc/import/claims.yaml`: one disposition per statement (`chapter` with optional `fact`+`claimed`, `declared`, `adr`, or `discard` with reason). It then writes the chapters with fact links, following the main Skill's rules.
3. `tfdoc import verify` compares claimed values with facts using the D6 comparison rules, requires every statement to be classified, and writes `.tfdoc/import/report.md` (match / mismatch / no-fact / unknown with source lines). Mismatches need `resolution: doc_wrong | terraform_wrong` in claims; `check` reports unresolved ones as human-assigned errors.
The bundle, claims, and report are committed in the import PR so reviewers see provenance, and can be deleted after merge; documents never carry provenance.
Scan uses the same comment attachment to store `note` on facts (fact-extraction); `check` warns when a note's number contradicts the value (document-validation).
Decided during implementation: the import Skill writes imported chapters as `proposed`/`draft`; while `.tfdoc/import/claims.yaml` exists, `check` warns (human) when such a chapter is `accepted`, rather than failing, because a human accepting it after review is legitimate. Comments not attached to any attribute (for example above a nested block) are collected too, with file and line only. MCP tool names are `import_collect` and `import_verify` (tool names cannot contain spaces).
Alternative: let the agent import directly without a claims file — rejected: values could be silently "corrected" to match Terraform, losing the evidence that the legacy document or the infrastructure was wrong.

### D19. Repository layout
One repository and one Go module, `github.com/lvcas0x1/tfdoc`. There is no long-running backend: the dashboard is a static site, its data is produced by `tfdoc build`, and the MCP server is the `tfdoc mcp` subcommand of the same binary.

```
tfdoc/
├── cmd/tfdoc/main.go          # entry point only
├── internal/
│   ├── app/                   # use cases (Scan, Check, Todo, Lock, Import, ...) shared by CLI and MCP
│   ├── cli/                   # cobra commands and text/JSON rendering
│   ├── mcpserver/             # MCP tool definitions calling app
│   ├── hooks/                 # Claude Code / Codex hook input-output adapters
│   ├── config/                # config structs and schema inference (google/jsonschema-go)
│   ├── terraform/             # HCL parsing, cty evaluation, comment extraction, plan JSON
│   ├── facts/                 # mapping, derived facts, SLA selection, facts.yaml I/O
│   ├── document/              # goldmark parsing, front matter, fact links, ADR, link rewriting
│   ├── check/                 # checks and findings
│   ├── policy/                # OPA evaluation
│   ├── lock/                  # lock and todo
│   ├── importer/              # import collect / verify
│   ├── drift/                 # drift.md generation
│   ├── history/               # GitHub GraphQL
│   ├── scaffold/              # tfdoc init (template rendering)
│   └── site/                  # data bundle and embedded viewer
│       └── dist/              # viewer build output (gitignored)
├── viewer/                    # dashboard (Vite + React + TypeScript)
│   ├── src/{screens,components,theme,data}/
│   ├── tests/
│   └── package.json
├── agent/                     # agent prompts: skills/tfdoc, skills/tfdoc-import, agents-md.tmpl, style.md, embed.go
├── presets/                   # one directory per service: mapping.yaml, sla.yaml, examples.md, iam.yaml; embed.go (sample Terraform in testdata/presets/<id>/)
├── templates/                 # init templates: github/, claude/, codex/, git/, tfdoc/; embed.go
├── schemas/                   # JSON Schemas generated from config structs (published; `make test` checks they are current)
├── testdata/                  # fixtures: Terraform repositories, plan JSON, legacy Markdown, golden files
├── e2e/                       # end-to-end scenarios
├── docs/                      # tfdoc's own documentation
├── openspec/
└── .goreleaser.yaml, Makefile (`make ci`), go.mod, LICENSE, README.md
```

Rationale:
- Go code lives in `cmd/` and `internal/`, as the official layout guide recommends: "placing all commands in a repository into a `cmd` directory" and "keep packages in `internal` as much as possible" (https://go.dev/doc/modules/layout). tfdoc exposes no importable Go API.
- CLI and MCP share `internal/app`, so "MCP returns the same results as the CLI" (agent-integration) holds by construction.
- The viewer builds into `internal/site/dist/` because `//go:embed` patterns "may not contain '.' or '..'" and are relative to the package directory (https://pkg.go.dev/embed).
- `agent/`, `presets/`, and `templates/` are content rather than code, so they sit at the top level for contributors, each with its own `embed.go`.
- Fixtures live in `testdata/`, which `./...` package patterns skip (`go help packages`), so sample Terraform never enters the Go build.
- One repository, because the viewer, presets, and prompts are embedded in and released with the binary.

## Risks / Trade-offs

- [AWS changes an SLA page and the catalog becomes outdated] → Each entry records the page URL and the reviewed "Last Updated" date; the PR comment lists catalog entries for changed services so reviewers can recheck the page. Updating the catalog is a human, CODEOWNERS-reviewed change.
- [SLA conditions need facts that Terraform leaves to AWS (e.g., instance AZ)] → The commitment is `unknown` with a warning; plan JSON in CI fills it for existing resources; repositories that want a determinate SLA set `availability_zone` explicitly.

- [google/jsonschema-go is pre-1.0 (v0.4.4), so its API may change] → Keep its use behind one internal validation package and pin the version; the MCP SDK upgrade path moves it in step.
- [Static evaluation misses values computed by unsupported functions or remote modules] → Record them as `unknown`, warn in check, and fill them from plan JSON in CI.
- [Per-environment documents duplicate prose for chapters with identical facts] → `todo` groups identical changes across environments so the agent writes once and applies the text to each; non-derivable chapters are reviewed once per PR.
- [Claude Code edit-deny rules do not stop Bash writes] → CODEOWNERS on `.tfdoc/schema`, `mapping.yaml`, `rules/`; the required check recomputes facts and lock state in CI.
- [The agent could run `tfdoc lock` after superficial edits] → lock succeeds only when all fact links match; PR review of the changed chapter text and ADR is still required.
- [Bare-value false positives in Japanese prose] → NFKC normalization, exemptions, and `config.yaml` allow patterns; report rules with exact positions.
- [GitHub rendering of fact links] → Verified on 2026-12-12 (task 1.3) on a temporary branch of lvcas0x1/tfdoc. github.com rendered `[14 日間](../x.tf#L14 "tf:a.b")` in `docs/link-test.md` as `<a href="/lvcas0x1/tfdoc/blob/verify-gh-links/x.tf#L14" title="tf:a.b">`: the relative link resolves to the blob URL with the line anchor, and the title is kept. GitHub documents that `#L<n>` on a blob URL highlights the line (https://docs.github.com/en/get-started/writing-on-github/working-with-advanced-formatting/creating-a-permanent-link-to-a-code-snippet). The REST contents API with `application/vnd.github.html+json` returns the link unresolved (`href="../x.tf#L14"`), so only the web UI resolves it. tfdoc reads titles from the Markdown source, so check and viewer do not depend on rendering.
- [Codex Stop-hook blocking output format not yet verified] → Task 6.4 verifies it against the Codex hooks docs before implementing the adapter; the pre-commit hook covers the gap meanwhile.
- [`-lock=false` concurrency warning] → Acceptable because refresh-only plans in drift never apply or write state.

## Migration Plan

Greenfield, so there is no data migration. Adoption in a repository: `tfdoc init` → the human applies the IAM, branch-protection, and code-owner steps → the agent writes the initial documents through `todo` → a PR adds them. Rollback: delete `.tfdoc/`, the generated hooks and workflows; `docs/` remains plain Markdown readable on GitHub.

## Open Questions

- License and repository visibility of tfdoc itself (does not affect behavior).
- Default daily drift time and timezone: decided as 00:00 UTC (configurable).
- Preset gaps found while building presets (follow-up candidates, not required by the specs): attribute paths into object-valued attributes (`x = { ... }`, used heavily by rhcs and `manifest_json`-style JSON), a derived operation that counts list elements (needed for the Transit Gateway Multi-AZ commitment, so that preset records only the single Transit Gateway commitment), and unset optional attributes producing `unknown` facts.
