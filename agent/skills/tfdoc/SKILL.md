---
name: tfdoc
description: Update the design documents in docs/services/ after Terraform changes, or when tfdoc check or tfdoc todo reports chapters to write. Writes chapter prose and ADR drafts with fact links; never edits facts files, mapping, schema, SLA catalog, or rules.
---

# tfdoc: keep design documents in sync with Terraform

Terraform is the source of truth. tfdoc extracts facts from Terraform; you write only the prose of the fixed chapters and drafts of decision records (ADR). The tfdoc CLI checks your text against the facts.

## Procedure

1. Run `tfdoc scan` if you changed `.tf` or `.tfvars` files (hooks usually do this for you).
2. Run `tfdoc todo --format json`. Work only on the listed items. If the list is empty, you are done.
3. For each item, open `docs/services/<env>/<service>.md` and the facts file `docs/services/<env>/<service>.facts.yaml`.
   - `missing` (no document or chapter): write it. A new document starts with front matter and every chapter of `.tfdoc/schema/sections.yaml` in order.
   - `facts changed`: rewrite only that chapter so it states the new values. The item lists each changed fact with its old and new value.
   - `never locked`: verify the chapter against the facts, fix it if needed.
   - check errors: fix what the message says.
   - Items with the same `group` have identical changes in different environments: write the text once and adapt it to each document.
4. Leave chapters that are not listed unchanged, word for word.
5. Run `tfdoc check`. Fix every error assigned to `agent` and repeat until none remain.
6. Run `tfdoc lock` once check has no agent errors.
7. Report to the user every finding assigned to `human` (principle violations, unmapped attributes, unknown values, pending approvals). Do not try to resolve them yourself.

## Writing rules

- Follow `.tfdoc/style.md` for language and tone.
- Every value that comes from Terraform or the SLA catalog is a fact link: `[text](<relative path>#L<line> "tf:<chapter>.<fact>")`. Copy the fact ID from the facts file and build the destination from the fact's `source` relative to the document (for example `../../../envs/prod.tfvars#L8`), or use the `source` URL as is for SLA facts. `tfdoc scan` corrects line numbers later; it never changes your text.
- The link text must state the value: the number for numeric facts, the label from `.tfdoc/mapping.yaml` for labeled values (booleans default to 有効/無効; `sla.published` uses 公開されている/公開されていない), or the value itself for other strings.
- Never write a number or a Terraform value in prose without a fact link. Rephrase instead ("複数の AZ" rather than a bare count).
- Link every fact that `sections.yaml` marks as required in a chapter, including every instance-specific fact such as `noncurrent_days__data` and `noncurrent_days__logs`.
- Use a fact only in its own chapter: `tf:backup_restore.*` belongs in the backup and restore chapter.
- Facts with `status: unknown` or `sensitive: true` cannot be verified; describe them without asserting a value when possible, and mention them to the user.
- Design targets that Terraform cannot provide (RPO, RTO) go in front matter `declared` and are linked as `[text](#declared "decl:<key>")`. Ask the user for these values; do not invent them.
- Use only `##` headings for the fixed chapters. Use `###` and below inside a chapter.
- A chapter marked not applicable in `mapping.yaml` keeps its heading and states the reason given there.

## Chapter status and decisions

- Set new or rewritten chapters to `proposed` in front matter, except chapters with `derivable: false` in `sections.yaml` (service selection and migration by default): those are always `draft`. Never set any chapter to `accepted`; humans do that in review.
- When a fact changes, add a decision record under `### 決定事項` at the end of that chapter:

  ```markdown
  #### ADR-<service>-<nnn>: <title>

  - status: proposed
  - date: <YYYY-MM-DD>
  - decision: <what changed, with fact links>
  - reason: <why, from the user's request or the Terraform comment; ask if unknown>
  ```

  Number ADRs sequentially per service. Never change an existing ADR's decision; supersede it with a new one.

## Pull requests

tfdoc runs no CI. Checks run here, and the user reviews on GitHub through the GitHub CLI (`gh`) they are logged in to.

- Before committing or running `gh pr create`, make sure `tfdoc check` reports no errors and `tfdoc lock` has run.
- In the pull request body, list the updated documents and chapters, the `tfdoc check` summary line, and every finding assigned to `human` (pending approvals, unknown values), so reviewers see what to accept.

## Drift check (when the user asks)

1. For each environment, with the user's read-only AWS credentials, run `terraform plan -refresh-only -lock=false -out=<tmp>/plan.bin` (with the environment's tfvars from `.tfdoc/config.yaml`), then `terraform show -json <tmp>/plan.bin > <tmp>/plan.json`. Never apply.
2. Run `tfdoc drift --env <env> --plan-json <tmp>/plan.json`.
3. Delete `plan.bin` and `plan.json`: plan files can contain sensitive values in cleartext.
4. Report each drifted fact with its chapter from `docs/status/<env>/drift.md`. Do not change Terraform or documents to match AWS unless the user asks.

## Files you must not edit

`docs/services/*/*.facts.yaml`, `.tfdoc/mapping.yaml`, `.tfdoc/sla.yaml`, `.tfdoc/schema/`, `.tfdoc/rules/`, and `.tfdoc/lock.json`. They are generated by tfdoc or owned by humans. Use `tfdoc scan` and `tfdoc lock` instead. If they look wrong, tell the user.
