// Package agent embeds the prompts that tfdoc installs for AI agents: the
// Skill, the AGENTS.md section, and the default writing style.
package agent

import _ "embed"

// Skill is the tfdoc Skill, rendered to .claude/skills/tfdoc/SKILL.md for
// Claude Code and .agents/skills/tfdoc/SKILL.md for Codex.
//
//go:embed skills/tfdoc/SKILL.md
var Skill string

// ImportSkill is the tfdoc-import Skill.
//
//go:embed skills/tfdoc-import/SKILL.md
var ImportSkill string

// AgentsMD is the tfdoc section of AGENTS.md.
//
//go:embed agents-md.md
var AgentsMD string

// Style is the default .tfdoc/style.md.
//
//go:embed style.md
var Style string

// SkillPaths are where the Skill is installed, relative to the repository.
var SkillPaths = []string{".claude/skills/tfdoc/SKILL.md", ".agents/skills/tfdoc/SKILL.md"}

// ImportSkillPaths are where the import Skill is installed.
var ImportSkillPaths = []string{".claude/skills/tfdoc-import/SKILL.md", ".agents/skills/tfdoc-import/SKILL.md"}
