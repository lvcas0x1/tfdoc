// Package hooks adapts tfdoc to agent hook events (design D9, D10). Claude
// Code and Codex both send JSON on stdin and accept
// {"decision":"block","reason":...} on stdout from Stop hooks.
package hooks

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/lvcas0x1/tfdoc/internal/app"
	"github.com/lvcas0x1/tfdoc/internal/check"
)

// MaxBlocks is how many consecutive times the Stop hook blocks finishing.
const MaxBlocks = 3

// counterPath stores consecutive Stop blocks (gitignored local state).
const counterPath = ".tfdoc/.state/stop-count"

// Input is the subset of hook stdin fields tfdoc uses.
type Input struct {
	Cwd            string `json:"cwd"`
	ToolName       string `json:"tool_name"`
	StopHookActive bool   `json:"stop_hook_active"`
	ToolInput      struct {
		FilePath string `json:"file_path"` // Claude Code Edit/Write
		Command  string `json:"command"`   // Codex apply_patch patch text
	} `json:"tool_input"`
}

func readInput(r io.Reader) (Input, error) {
	var in Input
	b, err := io.ReadAll(r)
	if err != nil {
		return in, err
	}
	if len(strings.TrimSpace(string(b))) == 0 {
		return in, nil
	}
	return in, json.Unmarshal(b, &in)
}

// FindRepoRoot walks up from dir to the directory containing
// .tfdoc/config.yaml.
func FindRepoRoot(dir string) (string, error) {
	d, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(d, filepath.FromSlash(app.ConfigPath))); err == nil {
			return d, nil
		}
		parent := filepath.Dir(d)
		if parent == d {
			return "", errors.New("no .tfdoc/config.yaml found in this directory or its parents")
		}
		d = parent
	}
}

func root(in Input, fallback string) (string, error) {
	start := in.Cwd
	if start == "" {
		start = fallback
	}
	return FindRepoRoot(start)
}

func isTerraformFile(p string) bool {
	return strings.HasSuffix(p, ".tf") || strings.HasSuffix(p, ".tfvars")
}

// Event selects the agent flavor of a PostToolUse event.
type Event int

// Hook events.
const (
	ClaudePostToolUse Event = iota
	CodexPostToolUse
)

// PostToolUse runs tfdoc scan after an agent edits Terraform. Claude Code
// reports the edited file in tool_input.file_path. Codex edits files with
// apply_patch and passes only the patch text, so any patch mentioning a
// Terraform file triggers a scan (scan takes milliseconds).
func PostToolUse(ev Event, stdin io.Reader, stdout io.Writer, cwd, version string) error {
	in, err := readInput(stdin)
	if err != nil {
		return err
	}
	switch ev {
	case ClaudePostToolUse:
		if !isTerraformFile(in.ToolInput.FilePath) {
			return nil
		}
	case CodexPostToolUse:
		if !strings.Contains(in.ToolInput.Command, ".tf") {
			return nil
		}
	}
	repo, err := root(in, cwd)
	if err != nil {
		return err
	}
	res, err := app.Scan(app.ScanOptions{RepoRoot: repo, Version: version})
	if err != nil {
		return err
	}
	for _, c := range res.Changed {
		fmt.Fprintln(stdout, "tfdoc: updated", c)
	}
	for _, u := range res.Unmapped {
		fmt.Fprintf(stdout, "tfdoc: unmapped %s %s %s (tell the user)\n", u.Env, u.Address, u.Path)
	}
	return nil
}

// Decision is the Stop hook output that keeps the agent working.
type Decision struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

// Stop runs tfdoc check when the agent tries to finish. With agent-assigned
// errors it blocks, at most MaxBlocks consecutive times; the last block tells
// the agent to hand remaining findings to the user. Human-assigned errors
// never block.
func Stop(stdin io.Reader, stdout io.Writer, cwd string) error {
	in, err := readInput(stdin)
	if err != nil {
		return err
	}
	repo, err := root(in, cwd)
	if err != nil {
		return err
	}
	count := readCounter(repo)
	if !in.StopHookActive {
		count = 0 // a fresh attempt to finish, not a continuation we caused
	}
	rep, err := app.Check(app.CheckOptions{RepoRoot: repo})
	if err != nil {
		return err
	}
	agentErrs := rep.AgentErrors()
	if len(agentErrs) == 0 || count >= MaxBlocks {
		return writeCounter(repo, 0)
	}
	count++
	if err := writeCounter(repo, count); err != nil {
		return err
	}
	return json.NewEncoder(stdout).Encode(Decision{Decision: "block", Reason: reason(agentErrs, count)})
}

func reason(errs []check.Finding, attempt int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "tfdoc check found %d error(s) in the design documents. Use the tfdoc skill: run `tfdoc todo`, rewrite the listed chapters, run `tfdoc check`, then `tfdoc lock`.\n", len(errs))
	const max = 20
	for i, f := range errs {
		if i == max {
			fmt.Fprintf(&b, "... and %d more\n", len(errs)-max)
			break
		}
		loc := f.File
		if f.Line > 0 {
			loc += ":" + strconv.Itoa(f.Line)
		}
		fmt.Fprintf(&b, "- %s (%s): %s\n", loc, f.Check, f.Message)
	}
	if attempt >= MaxBlocks {
		b.WriteString("This is the last automatic retry. If errors remain after this attempt, stop and report them to the user.\n")
	}
	return b.String()
}

func readCounter(repo string) int {
	b, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(counterPath)))
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	return n
}

func writeCounter(repo string, n int) error {
	p := filepath.Join(repo, filepath.FromSlash(counterPath))
	if n == 0 {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(strconv.Itoa(n)+"\n"), 0o644)
}
