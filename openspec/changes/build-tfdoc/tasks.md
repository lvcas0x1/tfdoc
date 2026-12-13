# Tasks

## 1. Project setup and early verification

- [x] 1.1 Create the Go module `github.com/lvcas0x1/tfdoc` (Go 1.27) with the repository layout in design D19 (including `.gitignore` for `internal/site/dist/`) with cobra v1.10.2, a `tfdoc version` command, and `make test`/`make lint`, and add the MIT `LICENSE`; verify `go build ./...` and `tfdoc version` succeed and the top-level directories match D19
- [x] 1.2 Add test fixtures: a sample Terraform repository with S3 resources (the MVP service: versioning, encryption, lifecycle, replication, public access block), `envs/prod.tfvars` and `envs/stg.tfvars`, a local module, a data-source reference, and `count`/`for_each`; verify `terraform validate` passes on the fixture with Terraform v1.17.3
- [x] 1.3 Push a test Markdown file to a GitHub repository with a relative link `../x.tf#L14 "tf:a.b"` and record whether github.com highlights the line and keeps the title; verify the result is written to design.md Risks with the observed behavior
- [x] 1.4 Add a CI workflow for the tfdoc repository that runs build, tests, and lint on pull requests; verify it passes on an empty PR (replaced on 2026-12-13 by the local `make ci`; GitHub Actions removed)
- [x] 1.5 Add a Go dependency license check (`make licenses`, google/go-licenses v2.0.1) to CI (now `make ci`) that allows only MIT, Apache-2.0, BSD, ISC, and MPL-2.0 (unmodified); verify it passes on the module and fails when the allow list excludes a license in use (npm dependencies are checked from task 10.3, when the viewer adds them)

## 2. Configuration and schemas

- [x] 2.1 Define Go structs for `config.yaml`, `sections.yaml`, `mapping.yaml`, `sla.yaml`, facts files, and document front matter (design D4), infer schemas with google/jsonschema-go v0.4.4, validate decoded YAML against them, and write the schemas to `schemas/` for editors; verify invalid fixtures fail with path-specific errors and the published schemas match the structs
- [x] 2.2 Write the default `sections.yaml` with the nine chapters, Japanese titles, `derivable` flags (service selection and migration = false), and required facts (the SLA chapter requires the SLA commitment facts); verify it validates against its schema
- [x] 2.3 Document the configuration file formats in `docs/configuration.md`; verify each example in it validates with the schemas

## 3. Fact extraction (`tfdoc scan`)

- [x] 3.1 Parse `.tf`/`.tfvars` with hcl/v2 and build a per-environment evaluation context (variable defaults, tfvars, locals, local and downloaded modules); verify unit tests resolve the S3 fixture's tfvars-driven `noncurrent_days` to `90` for prod and `7` for stg
- [x] 3.2 Record effective source locations (tfvars/default/local/resource line) and mark unresolvable references and unsupported functions as `unknown`; verify tests for the data-source case and the tfvars line case from the fact-extraction spec
- [x] 3.3 Apply `mapping.yaml` (service, chapter, fact, labels, ignore), generate unique fact IDs for repeated resources and instances, and report unmapped attributes; verify the two-cluster and unmapped-attribute scenarios
- [x] 3.4 Write deterministic `docs/services/<env>/<service>.facts.yaml`; verify golden-file tests and that two consecutive scans produce no diff
- [x] 3.5 Add `--plan-json` input with terraform-json v0.29.0 that fills only `unknown` facts and marks sensitive values without storing them; verify the plan-fill and sensitive scenarios with fixture plan JSON
- [x] 3.6 Rewrite fact-link destinations in documents when a fact's source moves, editing only link-destination byte ranges via goldmark segments; verify a golden test where only the `#L` anchor changes
- [x] 3.7 Implement derived facts (`distinct_count`, `count`, `all`, `any`) and SLA commitment selection from `sla.yaml` (design D16); verify the AZ-count, AZ-not-set, Multi-AZ-selected, and unknown-condition scenarios
- [x] 3.8 Measure scan time on the fixture and a 200-resource synthetic repository; verify it completes in under 2 seconds so it is usable from hooks
- [x] 3.9 Write the MVP S3 mapping and SLA catalog entries for the S3 fixture (versioning, encryption, lifecycle and storage classes, replication, public access block); verify scan produces facts for every chapter that has S3 attributes
- [x] 3.10 Attach Terraform comments on the same line or the line above a mapped attribute to its fact as `note`; verify the comment-beside-attribute scenario

## 4. Document model and `tfdoc check`

- [x] 4.1 Parse documents with goldmark v1.8.7 into chapters, front matter, ADR blocks, fact links, and declared-value links; verify parser tests on valid and malformed documents
- [x] 4.2 Implement the findings model (severity, assignee agent/human, location) with text and JSON output and exit codes; verify the warnings-only and JSON scenarios
- [x] 4.3 Implement structure, required-facts, fact-link value/chapter, unknown-fact, unmapped, orphaned-document, and pending-approval checks with NFKC value comparison (design D6); verify one test per scenario in the document-validation spec
- [x] 4.4 Implement the bare-value check with exemptions and `config.yaml` allow patterns; verify the unlinked-number and heading-number scenarios plus full-width digit cases
- [x] 4.5 Embed OPA v1.23.2 (`opa/v1/rego`), evaluate `.tfdoc/rules/*.rego` with `{env, service, facts, declared, chapters}` input, and ship the sample `multi_az.rego` rule; verify the production-requires-Multi-AZ-SLA scenario
- [x] 4.6 Add the contradicting-comment warning (a number in a fact's note differs from its value); verify the outdated-comment scenario
- [x] 4.7 Document the document format, fact-link syntax, ADR format, and check catalogue in `docs/document-format.md`; verify its examples pass `tfdoc check` in a docs test

## 5. Staleness (`tfdoc lock`, `tfdoc todo`)

- [x] 5.1 Implement the canonical chapter hash and lock file with facts snapshots (design D7); verify the line-move-only scenario leaves the hash unchanged
- [x] 5.2 Implement `tfdoc lock` that locks only chapters without errors; verify the lock-with-failing-chapter scenario
- [x] 5.3 Implement the staleness error in check and `tfdoc todo` (stale, missing, agent-assigned errors, old/new values, grouping of identical changes across environments, JSON output); verify the retention-changed, nothing-to-do, and new-service scenarios

## 6. Agent integration

- [x] 6.1 Write the Skill source (procedure from the agent-integration spec, style.md usage, fact links, ADR drafting, draft-only chapters, check then lock) and render it to `.claude/skills/tfdoc/SKILL.md` and `.agents/skills/tfdoc/SKILL.md` with `name` and `description`; verify both files are generated and the frontmatter parses
- [x] 6.2 Implement `tfdoc hook claude-post-tool-use` reading `tool_input.file_path` and scanning only `.tf`/`.tfvars`; verify with recorded hook input JSON for both scenarios
- [x] 6.3 Implement `tfdoc hook claude-stop` emitting `{"decision":"block","reason":...}` for agent-assigned errors, with the stop counter reset on `stop_hook_active: false`; verify the stale-chapter, human-only-error, and fourth-attempt scenarios
- [x] 6.4 Verify the Codex `PostToolUse` and `Stop` hook input and blocking output formats in https://learn.chatgpt.com/docs/hooks, then implement the Codex adapter for the hook subcommands; verify with recorded Codex hook input
- [x] 6.5 Generate the `AGENTS.md` tfdoc section and a pre-commit hook running `tfdoc check`; verify the commit-with-stale-documents scenario in a temporary git repository
- [ ] 6.6 Generate Claude Code permission deny rules and CODEOWNERS entries (design D9); verify in a Claude Code session that editing `.tfdoc/rules/multi_az.rego` and `.tfdoc/sla.yaml` is denied
- [x] 6.7 Implement `tfdoc mcp` with go-sdk v1.9.1 exposing scan, check, todo, and lock (drift, history, and build are added by tasks 8.1, 9.2, and 10.6 when those commands exist); verify the todo-through-MCP scenario with an MCP client test
- [ ] 6.8 Run the MVP loop end-to-end on the S3 fixture (task 3.9 mapping) in Claude Code: change the lifecycle rule's noncurrent-version expiration days, confirm scan → stop block → Skill rewrite → check pass → lock; record the transcript outcome in `docs/e2e-mvp.md`

## 7. Service presets

- [x] 7.1 Implement the preset format (resource types keyed with their provider, one preset per resource type), copy-on-init behavior, not-applicable chapters, and repository overrides; verify the use-preset, upgrade, override, one-preset-per-type, and not-applicable scenarios
- [x] 7.2 Promote the MVP S3 mapping to the S3 preset (mapping, labels, required facts, `select: all` SLA entries per storage class, chapter examples, sample Terraform); verify the examples pass `tfdoc check` and the several-storage-classes scenario
- [x] 7.3 Build presets for Control Tower, Organizations, IAM, and IAM Identity Center (no published SLA; not-applicable chapters where relevant); verify each passes `tfdoc check` on its sample Terraform
- [x] 7.4 Build presets for Config, Security Hub, GuardDuty, and User Notifications; verify each passes `tfdoc check` on its sample Terraform
- [x] 7.5 Build presets for VPC (subnets, NAT gateways; NAT gateway SLA with `select: all`), Transit Gateway (Multi-AZ vs single), Security Group, and Route 53; verify each passes `tfdoc check` and the VPC-with-NAT-gateway scenario
- [x] 7.6 Build presets for CloudFront, WAF, EC2, and Directory Service; verify each passes `tfdoc check` on its sample Terraform
- [x] 7.7 Build presets for Aurora, ElastiCache, AWS Backup, Athena, and Glue; verify each passes `tfdoc check` on its sample Terraform
- [x] 7.8 Build the ROSA preset on the `terraform-redhat/rhcs` provider plus its `aws_*` prerequisites, with Red Hat as SLA publisher; verify the ROSA-cluster and ROSA-catalog scenarios
- [x] 7.9 Build the WorkSpaces preset (Personal and Pools); confirm from https://aws.amazon.com/workspaces/sla/ whether Pools is covered and record the result in the catalog; verify the preset passes `tfdoc check`
- [x] 7.10 Add the per-preset read-only IAM action lists (design D14); verify each action exists in the AWS Service Authorization Reference
- [x] 7.11 Review every preset's SLA catalog entry against the publisher's page (commitments, conditions, URL, "Last Updated" date) or `published: false` where the service is absent from https://aws.amazon.com/legal/service-level-agreements/ and has no other publisher; verify each entry's URL, percentage, and condition at review time

## 8. Drift (`tfdoc drift`)

- [x] 8.1 Convert `resource_drift` from a refresh-only plan JSON to `docs/status/<env>/drift.md` with fact/chapter links and masking of `before_sensitive`/`after_sensitive` values, and expose it as the `drift` MCP tool; verify the changed-attribute, no-drift, sensitive, and mapped-attribute scenarios with fixture plans
- [x] 8.2 Emit drift fingerprints (`env|address|attribute`) in JSON to compare runs; verify identical input yields identical fingerprints

## 9. Change history (`tfdoc history`)

- [x] 9.1 Fetch merged PRs with files, labels, and check results through the GitHub GraphQL API using a token from the environment or the logged-in GitHub CLI (`gh auth token`); verify with recorded API responses and the logged-in-with-gh and no-token scenarios
- [x] 9.2 Map changed files to Terraform files, document chapters, and ADR changes, and write `docs/status/history.md` incrementally, and expose it as the `history` MCP tool; verify the PR-changed-chapter, ADR-accepted, and second-run scenarios

## 10. Viewer (`tfdoc build`)

- [x] 10.1 Create a Figma design file with mockups of the three screens (service document with the prose-to-code connection and environment switch, history, drift) in both Catppuccin Latte and Mocha, using the palette as Figma variables and realistic content from the S3 fixture; verify every doc-viewer scenario is visible in at least one frame
- [ ] 10.2 Review the Figma mockups with the user and record the approved file URL and frame links in `docs/dashboard-design.md`; verify the user has approved the mockups before any of 10.3 to 10.7 starts
- [ ] 10.3 Create the viewer project (Vite 8.4.2, @vitejs/plugin-react 6.3.1, React 19.3.1, TypeScript 7.0.2, React Router 8.5.4 with `createHashRouter`, CSS Modules, Vitest 5.1.2 and Testing Library 16.3.3; design D12) and embed its build output via `go:embed`, and extend `make licenses` and `make ci` to check npm dependency licenses against the same allow list; verify `tfdoc build --out site/` produces a site that loads from a static file server and the npm license check fails when the allow list excludes a license in use
- [ ] 10.4 Generate the data bundle (document AST, facts, source excerpts, history, drift); verify a golden test of the bundle for the fixture
- [ ] 10.5 Implement the service document screen with the prose-to-code connection, environment switching with difference highlighting, and status indicators; verify with component tests for each doc-viewer scenario
- [ ] 10.6 Implement the history and drift screens with links to chapters, and expose `tfdoc build` as the `build` MCP tool; verify with component tests for the navigation and drift scenarios
- [ ] 10.7 Implement the Catppuccin Latte and Mocha themes (CSS custom properties generated from `@catppuccin/palette` 1.8.0, `data-theme` switch, `prefers-color-scheme` default, `localStorage` persistence) and Shiki 4.6.1 dual-theme highlighting with the `terraform` grammar; verify the switch-to-Mocha and dark-mode-first-visit scenarios and that code excerpts change theme without re-highlighting

## 11. `tfdoc init` and local operation

- [x] 11.1 Implement `tfdoc init` (config detection, presets, schema, rules, style.md, docs/) without overwriting existing files and with marked sections for shared files; verify the detected-environments and existing-AGENTS.md scenarios
- [x] 11.2 Remove CI workflow generation (decided 2026-12-13: tfdoc runs as an agent tool; checks run locally and review happens through the GitHub CLI): init generates no `.github/workflows`, adds `docs/status/` to `.gitignore`, and drops the GitHub OIDC trust policies and the `publish` config; verify init writes no workflows and ignores `docs/status/`
- [x] 11.3 Add the pull-request and drift-check procedures to the tfdoc Skill (check before `gh pr create`, PR body contents, read-only refresh-only plan, `tfdoc drift`, plan file deletion); verify the Skill test covers both procedures
- [x] 11.4 Let `tfdoc history` fall back to `gh auth token` when no token is set; verify the logged-in-with-gh and no-token scenarios
- [ ] 11.5 Print the manual steps with the least-privilege read-only IAM policy documents (design D14) and the code-owner setting; verify the policies pass IAM Access Analyzer policy validation without errors

## 12. Distribution

- [ ] 12.1 Configure GoReleaser v2.20.6 for darwin/linux × amd64/arm64, checksums, embedded viewer, and a Homebrew tap via `homebrew_casks`, shipping `LICENSE` and a generated `THIRD_PARTY_NOTICES` (with source URLs and versions of MPL-2.0 components, including hcl/v2, terraform-json, and the Shiki `terraform`/`hcl` grammars) in every archive; verify `goreleaser release --snapshot --clean` succeeds and the archives contain both files
- [x] 12.2 Record the tfdoc version in generated files and warn on newer major versions; verify the older-binary scenario
- [x] 12.3 Write the README with installation, quick start, and command reference; verify the quick start runs as written on the fixture

## 13. Import of existing documents

- [x] 13.1 Implement `tfdoc import collect` for Markdown (statements with stable IDs, file and line) and Terraform comments (attached to the attribute on the same line or the line below via `hclsyntax.LexConfig`); verify the existing-document and comment-above-attribute scenarios
- [x] 13.2 Define the claims file and import report formats (design D18) and implement `tfdoc import verify` (classification coverage, match/mismatch/no-fact/unknown, report); verify the unclassified, outdated-value, and value-not-in-Terraform scenarios
- [x] 13.3 Add unresolved-mismatch errors to `tfdoc check` and the initial `proposed`/`draft` status rule for imported chapters and ADRs; verify the unresolved-mismatch and imported-rationale scenarios
- [x] 13.4 Write the import Skill and render it for Claude Code and Codex, and add `import collect`/`import verify` to `tfdoc mcp`; verify both Skill files are generated and the MCP tools return the CLI's JSON
- [ ] 13.5 Run an import end-to-end on a fixture legacy Markdown document with one outdated value and one rationale paragraph; verify facts files are unchanged by the import, the mismatch reaches the report, and the rationale lands in a `draft` chapter
- [x] 13.6 Document the import workflow in `docs/import.md`; verify its commands run as written on the fixture

## 14. Integration checks

- [ ] 14.1 Run a full local scenario with an agent on a test repository: init → initial documents → Terraform change → hooks and check → PR with `gh pr create` → merge → `tfdoc history` and `tfdoc build` → drift check from a plan JSON with injected drift; verify each step's observable result matches the specs
- [ ] 14.2 Run `openspec validate build-tfdoc --strict`; verify it passes
