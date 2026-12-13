// Package presets embeds the built-in service presets. Each directory holds
// a mapping fragment (mapping.yaml), SLA catalog entries (sla.yaml), example
// chapters (examples.md), and the read-only IAM actions the provider needs to
// refresh the preset's resources (iam.yaml). tfdoc init copies the selected presets
// into a repository; later tfdoc versions never change a repository's copy.
package presets

import "embed"

// FS holds every preset directory.
//
//go:embed */*.yaml */*.md
var FS embed.FS
