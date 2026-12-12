# Writing style for design documents

This file guides the agent that writes chapter prose. Reviewers check it in pull requests; `tfdoc check` does not.

## Language

Write the documents in Japanese unless this file says otherwise. Keep technical terms and AWS service names in their usual form (S3, Multi-AZ, KMS).

## Rules

- Keep each sentence to 60 characters or fewer.
- State the conclusion first, then the reason.
- One topic per paragraph. Prefer short paragraphs over long lists.
- Use plain declarative style (である調, ending with 〜する / 〜である).
- Write what the design is, not how Terraform implements it. Mention resource names only when readers need them.
- Values always appear as fact links; never write them as bare numbers.

## Chapter guide

| Chapter | Content |
|---|---|
| 概要 | What the service holds and who uses it |
| サービス選定 | Why this AWS service, and alternatives considered (draft until a human accepts it) |
| SLA | The published commitments that apply, and the configuration that qualifies them |
| 可用性 | AZ layout, redundancy, failover, replication |
| 性能 | Capacity and performance settings, or why none are needed |
| 拡張性 | Scaling limits and how capacity grows |
| バックアップ・リストア | What is kept, for how long, and how it is restored |
| 移行性 | How data and workloads move in and out (draft until a human accepts it) |
| セキュリティ | Access control, encryption, public exposure |

## Example

```markdown
## 7. バックアップ・リストア

バージョニングを[有効](../../../modules/s3-bucket/main.tf#L13 "tf:backup_restore.versioning_status__data")にし、
旧バージョンは[90 日間](../../../envs/prod.tfvars#L8 "tf:backup_restore.noncurrent_days__data")保持する。
誤操作で消えたオブジェクトは、保持期間内の旧バージョンから戻す。
```
