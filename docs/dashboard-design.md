# Dashboard design (viewer mockups)

Status: **awaiting approval** (task 10.2). Viewer implementation (tasks 10.3 to 10.7) starts only after the mockups below are approved.

Figma file: https://www.figma.com/design/rOoYFOapT0vA9slvoUyIjh

| Screen | Catppuccin Latte | Catppuccin Mocha |
|---|---|---|
| Service document | [Document — Latte](https://www.figma.com/design/rOoYFOapT0vA9slvoUyIjh?node-id=3-2) | [Document — Mocha](https://www.figma.com/design/rOoYFOapT0vA9slvoUyIjh?node-id=5-28) |
| History | [History — Latte](https://www.figma.com/design/rOoYFOapT0vA9slvoUyIjh?node-id=4-2) | [History — Mocha](https://www.figma.com/design/rOoYFOapT0vA9slvoUyIjh?node-id=5-296) |
| Drift | [Drift — Latte](https://www.figma.com/design/rOoYFOapT0vA9slvoUyIjh?node-id=4-115) | [Drift — Mocha](https://www.figma.com/design/rOoYFOapT0vA9slvoUyIjh?node-id=5-416) |

Scenario coverage note: [Scenario coverage](https://www.figma.com/design/rOoYFOapT0vA9slvoUyIjh?node-id=4-637).

## Design decisions

- Colors: every fill and stroke is bound to the local variable collection `Catppuccin` with modes `Latte` and `Mocha`. Values are from `@catppuccin/palette` 1.8.0 (`css/catppuccin.css`). The Mocha frames are the Latte frames with the collection mode switched, so the implementation can generate one set of CSS custom properties per flavor (design D12).
- Translucent highlights (badges, differing values, the selected code line) use a tint layer with layer opacity instead of paint opacity. Figma resets paint opacity on variable-bound colors when the mode changes; in CSS the equivalent is `color-mix()` or an alpha channel on the custom property.
- Fonts in the mockups: Noto Sans JP (prose and UI) and JetBrains Mono (code, IDs, paths).
- Document screen layout: sidebar (service, environment switch, chapters with status), prose, and a code panel. Selecting a fact link shows the fact ID, its value, the other environment's value, the source location, and the Terraform excerpt with the source line highlighted. An SVG overlay connects the link to the line.
- Status semantics: green accepted, yellow draft/proposed (承認待ち), red stale (要更新), peach drift and values that differ from the other environment, dashed outline for unknown facts. The breadcrumb shows the check result and the number of pending ADRs.

## Doc-viewer scenarios

| Scenario | Frame |
|---|---|
| Reader selects a value | Document: `90 日間` selected, `envs/prod.tfvars#L8` highlighted and connected |
| Compare prod and stg | Document: environment switch; differing facts highlighted with the stg value |
| Switch to Mocha | Mocha row (theme switch on Mocha) |
| First visit on a dark-mode system | Mocha row |
| Draft chapter | Document: chapters 2 and 8 marked 承認待ち |
| Navigate from PR to chapter | History: affected-chapter links (PR #12 in hover state) |
| Drifted fact | Drift: prod table links to chapter 7; the document marks chapter 7 with drift |

The sample content is from the S3 fixture (`testdata/repos/s3-basic`); history and drift entries are illustrative.
