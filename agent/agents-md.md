## Design documents (tfdoc)

This repository keeps basic design documents in `docs/services/<env>/<service>.md` in sync with Terraform using tfdoc. After you change any `.tf` or `.tfvars` file, and before you finish:

1. Run `tfdoc scan`.
2. Run `tfdoc todo` and update only the listed chapters, following the tfdoc skill (`.agents/skills/tfdoc/SKILL.md`) and `.tfdoc/style.md`.
3. Run `tfdoc check` until it reports no errors assigned to `agent`, then run `tfdoc lock`.
4. Report findings assigned to `human` to the user.

Commit the Terraform change and the document change together. Never edit facts files, `.tfdoc/mapping.yaml`, `.tfdoc/sla.yaml`, `.tfdoc/schema/`, `.tfdoc/rules/`, or `.tfdoc/lock.json` by hand. A pre-commit hook runs `tfdoc check` and rejects commits with errors.
