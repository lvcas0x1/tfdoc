# Spec Delta

## Purpose

Shows which pull request changed which Terraform files and which design document chapters, so readers can trace why a document says what it says.

## ADDED Requirements

### Requirement: History from merged pull requests
`tfdoc history` SHALL fetch merged pull requests of the repository from GitHub and write `docs/status/history.md` listing, per pull request, its number, title, author, merge date, labels, check results, changed Terraform files, and changed documents with environment, service, and chapter.

#### Scenario: PR changed Terraform and a chapter
- **WHEN** PR #42 changed `aurora.tf` and the backup chapter of `prod/aurora.md`
- **THEN** history.md lists #42 with that file and `prod/aurora/backup_restore`

### Requirement: Decision records in history
Each history entry SHALL list the ADRs added or whose status changed in that pull request.

#### Scenario: ADR accepted in a PR
- **WHEN** a PR changes an ADR from `proposed` to `accepted`
- **THEN** the history entry lists that ADR with its new status

### Requirement: Incremental update
`tfdoc history` SHALL fetch only pull requests merged after the newest entry already in history.md, unless a full rebuild is requested.

#### Scenario: Second run
- **WHEN** history runs again after one new PR was merged
- **THEN** only that PR is fetched and added

### Requirement: Authentication through the GitHub CLI or a token
`tfdoc history` SHALL authenticate to GitHub with a token from the environment or, when none is set, with the token of the logged-in GitHub CLI (`gh auth token`), and SHALL fail with a clear message when neither is available.

#### Scenario: Logged in with gh
- **WHEN** no token is set in the environment and the user is logged in with `gh auth login`
- **THEN** history uses the GitHub CLI's token

#### Scenario: No token
- **WHEN** no GitHub token is set and the GitHub CLI is not logged in
- **THEN** history exits non-zero and says to run `gh auth login` or set the environment variable
