// Package presets embeds the built-in service presets. Each directory holds
// a mapping fragment (mapping.yaml), SLA catalog entries (sla.yaml), and
// example chapters (examples.md). tfdoc init copies the selected presets
// into a repository; later tfdoc versions never change a repository's copy.
package presets

import "embed"

// FS holds every preset directory.
//
//go:embed */mapping.yaml */sla.yaml */examples.md
var FS embed.FS
