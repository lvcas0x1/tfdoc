# Spec Delta

## Purpose

Provides a static website generated from the Markdown documents that makes the relationship between prose and Terraform visible, along with change history and drift.

## ADDED Requirements

### Requirement: Static site generation
`tfdoc build` SHALL generate a self-contained static site into an output directory from `docs/`, the facts, and the referenced Terraform source lines, without requiring a server at runtime.

#### Scenario: Build output
- **WHEN** `tfdoc build --out site/` runs
- **THEN** `site/` contains a site that works when served by any static file host

### Requirement: Service document screen
The viewer SHALL show each environment's service document with its chapters, and when a reader selects a fact link it SHALL show the Terraform source lines of that fact beside the prose and draw a connection between them.

#### Scenario: Reader selects a value
- **WHEN** the reader selects `14 日間` in the backup chapter
- **THEN** the viewer shows the Terraform lines that define the value and connects them to the selected text

### Requirement: Environment switching
The viewer SHALL let the reader switch between environments of the same service and SHALL highlight facts whose values differ between environments.

#### Scenario: Compare prod and stg
- **WHEN** the reader switches from `prod` to `stg` for Aurora
- **THEN** facts with different values are highlighted

### Requirement: Catppuccin color themes
The viewer SHALL offer two color themes, Catppuccin Latte (light) and Catppuccin Mocha (dark), applied to the whole interface and to Terraform code excerpts. The first visit SHALL follow the operating system's light or dark preference, and the reader's choice SHALL persist across visits in the same browser.

#### Scenario: Switch to Mocha
- **WHEN** the reader switches from Latte to Mocha
- **THEN** the interface and code excerpts use the Mocha palette, and the next visit opens in Mocha

#### Scenario: First visit on a dark-mode system
- **WHEN** a reader with a dark operating system preference opens the viewer for the first time
- **THEN** the viewer uses Mocha

### Requirement: Status indicators
The viewer SHALL show each chapter's status, pending ADRs, stale chapters, and unknown facts.

#### Scenario: Draft chapter
- **WHEN** the service selection chapter is `draft`
- **THEN** the viewer marks it as awaiting approval

### Requirement: History screen
The viewer SHALL show the change history with links from each pull request to the affected chapters.

#### Scenario: Navigate from PR to chapter
- **WHEN** the reader selects a chapter listed under a PR
- **THEN** the viewer opens that chapter

### Requirement: Drift screen
The viewer SHALL show the latest drift results per environment from the `status` branch, with links to the affected chapters.

#### Scenario: Drifted fact
- **WHEN** drift exists for a mapped fact
- **THEN** the drift screen links the entry to its chapter and the chapter shows a drift indicator
