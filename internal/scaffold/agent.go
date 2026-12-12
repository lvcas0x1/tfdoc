// Package scaffold writes the files that tfdoc installs into a Terraform
// repository (agent integration, configuration, workflows).
package scaffold

import (
	"bytes"
	"os"
	"path/filepath"

	"github.com/lvcas0x1/tfdoc/agent"
)

// WriteSkills installs the tfdoc Skill for Claude Code and Codex. Existing
// files are left alone unless overwrite is true. It returns the written paths.
func WriteSkills(root string, overwrite bool) ([]string, error) {
	var written []string
	for _, rel := range agent.SkillPaths {
		ok, err := writeFile(root, rel, []byte(agent.Skill), overwrite)
		if err != nil {
			return written, err
		}
		if ok {
			written = append(written, rel)
		}
	}
	return written, nil
}

// writeFile writes content to root/rel. Without overwrite it never replaces
// an existing file. It reports whether it wrote.
func writeFile(root, rel string, content []byte, overwrite bool) (bool, error) {
	p := filepath.Join(root, filepath.FromSlash(rel))
	if old, err := os.ReadFile(p); err == nil {
		if !overwrite || bytes.Equal(old, content) {
			return false, nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(p, content, 0o644)
}
