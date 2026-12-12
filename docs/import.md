# Importing existing design documents

tfdoc can bring existing Markdown design documents and Terraform comments into its design documents. The CLI collects and verifies; an AI agent (the `tfdoc-import` skill) classifies and writes; a human decides every disagreement between the old text and Terraform. Imported text never changes facts.

## Steps

1. Collect the statements:

   ```sh
   tfdoc scan
   tfdoc import collect --from legacy/s3-design.md
   ```

   `.tfdoc/import/bundle.json` lists every heading, paragraph, list item, and table row of the given files, and every comment in the Terraform configuration, each with a stable ID and its file and line. Comments on an attribute's line or directly above it are attached to that resource attribute.

2. Ask the agent to import, for example "import legacy/s3-design.md with the tfdoc-import skill". The agent writes `.tfdoc/import/claims.yaml` with one entry per statement:

   | Disposition | Use | Fields |
   |---|---|---|
   | `chapter` | Content of a chapter | `env`, `service`, `chapter`; `fact` and `claimed` when the statement states a Terraform value |
   | `declared` | A design target Terraform cannot provide (RPO, RTO) | `declared`, `claimed` |
   | `adr` | A past decision | `service`, `chapter` |
   | `discard` | Not carried over | `reason` |

3. Verify:

   ```sh
   tfdoc import verify
   ```

   It fails while any statement is unclassified or a claim is invalid, and writes `.tfdoc/import/report.md`:

   | Status | Meaning |
   |---|---|
   | `match` | The old text agrees with Terraform |
   | `mismatch` | The old text and Terraform disagree |
   | `no-fact` | Terraform does not define the value |
   | `unknown` | The fact is unknown or sensitive in Terraform |

4. The agent writes the chapters from the facts, with fact links. Imported chapters start as `proposed`, or `draft` for service selection and migration; ADRs start as `proposed`.

5. A human decides every mismatch by adding a resolution to its claim:

   ```yaml
   - id: s3-design-1a2b3c4d
     disposition: chapter
     env: prod
     service: s3
     chapter: backup_restore
     fact: backup_restore.noncurrent_days__data
     claimed: "7 日"
     resolution: doc_wrong        # or terraform_wrong, followed by an ADR or a Terraform change
   ```

   Until then, `tfdoc check` reports the mismatch as an error assigned to a human. The agent never sets a resolution.

6. Commit `.tfdoc/import/` with the documents so reviewers see where each statement came from. Delete it after the import pull request is merged; documents never carry provenance.

## Commands

| Command | Writes | Fails when |
|---|---|---|
| `tfdoc import collect --from <file.md> ...` | `.tfdoc/import/bundle.json` | a file cannot be read |
| `tfdoc import verify` | `.tfdoc/import/report.md` | a statement is unclassified or a claim is invalid |

Both accept `--format json`, and the MCP server exposes them as `import_collect` and `import_verify`.
