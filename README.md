# tfdoc

tfdoc keeps the basic design documents of AWS infrastructure in sync with the Terraform code that defines it. Terraform is the source of truth: tfdoc extracts facts from it, an AI agent writes only the prose, and tfdoc checks that every value in the prose matches Terraform.

- **Facts from Terraform, prose from AI.** Values are extracted mechanically; the agent writes readable chapters around them.
- **Fixed structure.** Every document has the same nine chapters: overview, service selection, SLA, availability, performance, scalability, backup and restore, migration, and security.
- **Works inside your agent.** Claude Code and Codex hooks update the documents in the same task that changes Terraform.
- **Plain Markdown on GitHub.** Every value is a link to the Terraform line that defines it, so the documents stay readable without tfdoc.

```markdown
## 7. バックアップ・リストア

旧バージョンは[90 日間](../../../envs/prod.tfvars#L8 "tf:backup_restore.noncurrent_days__data")保持する。
```

> Status: under development. See [`openspec/changes/build-tfdoc`](openspec/changes/build-tfdoc) for the plan.

## Install

```sh
go install github.com/lvcas0x1/tfdoc/cmd/tfdoc@latest
```

Requires Go 1.27 or later. Release binaries and a Homebrew tap are planned.

## Quick start

In a Terraform repository managed on GitHub:

```sh
tfdoc init --preset s3 --owner @your-org/platform
tfdoc scan
tfdoc todo
```

`tfdoc init` detects your environments (for example `envs/prod.tfvars` and `envs/stg.tfvars`) and writes the configuration, the agent skill and hooks, and read-only IAM policy templates without overwriting existing files. tfdoc adds no CI: your agent runs the checks locally, and you review on GitHub with the GitHub CLI (`gh auth login`). Follow the next steps it prints.

Then ask your agent (Claude Code or Codex) to "update the design documents". The tfdoc skill reads `tfdoc todo`, writes the listed chapters with fact links, and finishes with:

```sh
tfdoc check
tfdoc lock
```

From then on, whenever the agent edits Terraform, the hooks run `tfdoc scan` and keep the agent working until `tfdoc check` passes.

## Commands

| Command | What it does |
|---|---|
| `tfdoc init` | Set up tfdoc in a repository (presets, skills, hooks, IAM templates) |
| `tfdoc scan` | Extract facts from Terraform into `docs/services/<env>/<service>.facts.yaml` and update link targets |
| `tfdoc check` | Verify documents against facts, the fixed chapters, and design principles (Rego rules) |
| `tfdoc todo` | List the chapters to write or rewrite, with old and new values |
| `tfdoc lock` | Record the facts each chapter was validated against |
| `tfdoc drift` | Convert a refresh-only plan into `docs/status/<env>/drift.md` |
| `tfdoc history` | Map merged pull requests to the chapters they changed |
| `tfdoc import collect` / `verify` | Import existing Markdown documents and Terraform comments |
| `tfdoc mcp` | Serve the commands as MCP tools |
| `tfdoc hook ...` | Entry points for Claude Code and Codex hooks |

Every command accepts `--repo <dir>`, and most accept `--format json`.

## Documentation

- [Configuration files](docs/configuration.md)
- [Design document format and checks](docs/document-format.md)
- [Importing existing documents](docs/import.md)

## Development

Run every project check locally before pushing or merging (the project uses no hosted CI):

```sh
make ci   # gofmt + go vet, tests, build, dependency license check
```

## License

[MIT](LICENSE)
