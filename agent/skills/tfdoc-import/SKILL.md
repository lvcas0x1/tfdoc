---
name: tfdoc-import
description: Import existing Markdown design documents and Terraform comments into tfdoc design documents. Classifies every statement, rewrites content into the fixed chapters with fact links, and never changes values to match Terraform on its own.
---

# tfdoc import: bring existing documents into tfdoc

Use this when the user asks to import existing design documents (Markdown) or Terraform comments. The tfdoc CLI collects and verifies; you classify and write. Follow the main tfdoc skill for all writing rules.

## Procedure

1. Run `tfdoc scan` so the facts are current.
2. Run `tfdoc import collect --from <file.md> [--from <file.md> ...]`. It writes `.tfdoc/import/bundle.json`: every heading, paragraph, list item, and table row of the files, and every Terraform comment, each with an ID and its source line.
3. Write `.tfdoc/import/claims.yaml` with exactly one entry per statement ID:

   ```yaml
   claims:
     - id: s3-design-1a2b3c4d
       disposition: chapter          # chapter | declared | adr | discard
       env: prod
       service: s3
       chapter: backup_restore
       fact: backup_restore.noncurrent_days__data   # when the statement states a Terraform value
       claimed: "7 日"                               # the value exactly as the statement states it
     - id: s3-design-5e6f7a8b
       disposition: declared
       declared: rpo_minutes
       claimed: "5 分"
     - id: s3-design-9c0d1e2f
       disposition: discard
       reason: duplicated by the overview chapter
   ```

   - `chapter`: content for a chapter of one environment and service. Add `fact` and `claimed` whenever the statement states a value that Terraform defines.
   - `declared`: a design target Terraform cannot provide (RPO, RTO).
   - `adr`: a past decision; give `service` and `chapter`.
   - `discard`: not carried over; `reason` is required.
4. Run `tfdoc import verify`. Fix every unclassified or invalid entry until it passes. Read `.tfdoc/import/report.md`.
5. Write the chapters following the main tfdoc skill:
   - Values come from the facts, always as fact links.
   - For a `mismatch`, do not decide which side is right and do not set `resolution`. Write the chapter from the facts, and tell the user the legacy value, the Terraform value, and the source line. A human records `resolution: doc_wrong` or `resolution: terraform_wrong`.
   - `no-fact` values become `declared` values (ask the user to confirm them) or prose without numbers.
   - Rationale and history go to the service selection or migration chapters (status `draft`) or to ADRs (status `proposed`).
   - Imported chapters start as `proposed` (or `draft` for chapters with `derivable: false`). Never mark them `accepted`.
   - Do not copy provenance (file names, line numbers of the legacy document) into the documents; it stays in the import report.
6. Run `tfdoc check` and `tfdoc lock` as in the main skill. `tfdoc check` reports unresolved mismatches to a human; that does not block you.
7. Tell the user that `.tfdoc/import/` (bundle, claims, report) belongs in the import pull request for review and can be deleted after merge.

Never edit facts files or `.tfdoc/` configuration. Imported text never changes facts.
