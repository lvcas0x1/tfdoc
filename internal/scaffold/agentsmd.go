package scaffold

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/lvcas0x1/tfdoc/agent"
)

// Markers delimit the tfdoc-owned section of shared files.
const (
	BeginMarker = "<!-- tfdoc:begin -->"
	EndMarker   = "<!-- tfdoc:end -->"
)

// MergeSection adds or replaces the tfdoc section of a Markdown file,
// leaving everything outside the markers unchanged. It reports whether the
// file changed.
func MergeSection(root, rel, section string) (bool, error) {
	p := filepath.Join(root, filepath.FromSlash(rel))
	block := BeginMarker + "\n" + strings.TrimRight(section, "\n") + "\n" + EndMarker + "\n"
	old, err := os.ReadFile(p)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	s := string(old)
	var out string
	if i := strings.Index(s, BeginMarker); i >= 0 {
		j := strings.Index(s[i:], EndMarker)
		if j < 0 {
			return false, errors.New(rel + ": " + BeginMarker + " without " + EndMarker)
		}
		end := i + j + len(EndMarker)
		if end < len(s) && s[end] == '\n' {
			end++
		}
		out = s[:i] + block + s[end:]
	} else if s == "" {
		out = block
	} else {
		out = strings.TrimRight(s, "\n") + "\n\n" + block
	}
	if out == s {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(p, []byte(out), 0o644)
}

// WriteAgentsMD adds or updates the tfdoc section of AGENTS.md.
func WriteAgentsMD(root string) (bool, error) {
	return MergeSection(root, "AGENTS.md", agent.AgentsMD)
}

// PreCommit is the git pre-commit hook that tfdoc installs.
const PreCommit = `#!/bin/sh
# tfdoc: reject commits whose design documents fail tfdoc check.
exec tfdoc check
`

// InstallPreCommit writes .git/hooks/pre-commit when no hook exists there.
// It returns the path it wrote, or an empty path with a reason when it left
// an existing hook alone.
func InstallPreCommit(root string) (written string, skipped string, err error) {
	gitDir := filepath.Join(root, ".git")
	info, err := os.Stat(gitDir)
	if err != nil || !info.IsDir() {
		return "", "no .git directory (not a repository root or a worktree); add `tfdoc check` to your pre-commit hook manually", nil
	}
	rel := ".git/hooks/pre-commit"
	p := filepath.Join(root, filepath.FromSlash(rel))
	if b, err := os.ReadFile(p); err == nil {
		if string(b) == PreCommit {
			return "", "", nil
		}
		return "", rel + " already exists; add `tfdoc check` to it", nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(p, []byte(PreCommit), 0o755); err != nil {
		return "", "", err
	}
	return rel, "", nil
}
