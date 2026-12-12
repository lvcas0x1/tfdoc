// Package templates embeds the files tfdoc init writes besides presets and
// agent prompts: the default sections, sample rules, and workflows.
package templates

import "embed"

// FS holds the templates.
//
//go:embed tfdoc github
var FS embed.FS
