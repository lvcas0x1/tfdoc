// Package templates embeds the files tfdoc init writes besides presets and
// agent prompts: the default sections and sample rules.
package templates

import "embed"

// FS holds the templates.
//
//go:embed tfdoc
var FS embed.FS
