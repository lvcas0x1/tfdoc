package hooks

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func copyRepo(t *testing.T) string {
	t.Helper()
	src := filepath.Join("..", "..", "testdata", "repos", "s3-basic")
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

// input loads a recorded hook payload and fills in the repository path.
func input(t *testing.T, name, repo string, active bool) *bytes.Reader {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	s := strings.ReplaceAll(string(b), "{{REPO}}", repo)
	s = strings.ReplaceAll(s, "{{ACTIVE}}", map[bool]string{true: "true", false: "false"}[active])
	return bytes.NewReader([]byte(s))
}

func edit(t *testing.T, repo, rel, old, new string) {
	t.Helper()
	p := filepath.Join(repo, rel)
	b, _ := os.ReadFile(p)
	if !strings.Contains(string(b), old) {
		t.Fatalf("%s lacks %q", rel, old)
	}
	if err := os.WriteFile(p, []byte(strings.Replace(string(b), old, new, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func factsFile(t *testing.T, repo string) string {
	b, err := os.ReadFile(filepath.Join(repo, "docs/services/prod/s3.facts.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Scenario: Agent edits a Terraform file (Claude Code).
func TestClaudePostToolUseScansTerraformEdits(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, "envs/prod.tfvars", "noncurrent_days      = 90", "noncurrent_days      = 120")
	var out bytes.Buffer
	if err := PostToolUse(ClaudePostToolUse, input(t, "claude-post-tool-use-tf.json", repo, false), &out, "/", "test"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(factsFile(t, repo), "value: 120") {
		t.Fatal("scan did not run")
	}
	if !strings.Contains(out.String(), "tfdoc: updated docs/services/prod/s3.facts.yaml") {
		t.Fatalf("output = %q", out.String())
	}
}

// Scenario: Agent edits a Markdown file.
func TestClaudePostToolUseIgnoresOtherFiles(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, "envs/prod.tfvars", "noncurrent_days      = 90", "noncurrent_days      = 120")
	if err := PostToolUse(ClaudePostToolUse, input(t, "claude-post-tool-use-md.json", repo, false), &bytes.Buffer{}, "/", "test"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(factsFile(t, repo), "value: 120") {
		t.Fatal("scan ran for a Markdown edit")
	}
}

// Scenario: Codex edits a Terraform file (apply_patch).
func TestCodexPostToolUse(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, "envs/prod.tfvars", "noncurrent_days      = 90", "noncurrent_days      = 120")
	if err := PostToolUse(CodexPostToolUse, input(t, "codex-post-tool-use-bash.json", repo, false), &bytes.Buffer{}, "/", "test"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(factsFile(t, repo), "value: 120") {
		t.Fatal("scan ran for a Bash command")
	}
	if err := PostToolUse(CodexPostToolUse, input(t, "codex-post-tool-use-apply-patch.json", repo, false), &bytes.Buffer{}, "/", "test"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(factsFile(t, repo), "value: 120") {
		t.Fatal("scan did not run after apply_patch on a .tfvars file")
	}
}

func stop(t *testing.T, payload, repo string, active bool) *Decision {
	t.Helper()
	var out bytes.Buffer
	if err := Stop(input(t, payload, repo, active), &out, "/"); err != nil {
		t.Fatal(err)
	}
	if out.Len() == 0 {
		return nil
	}
	var d Decision
	if err := json.Unmarshal(out.Bytes(), &d); err != nil {
		t.Fatalf("invalid decision %q: %v", out.String(), err)
	}
	return &d
}

func makeStale(t *testing.T, repo string) {
	t.Helper()
	edit(t, repo, "envs/prod.tfvars", "noncurrent_days      = 90", "noncurrent_days      = 120")
	if err := PostToolUse(ClaudePostToolUse, input(t, "claude-post-tool-use-tf.json", repo, false), &bytes.Buffer{}, "/", "test"); err != nil {
		t.Fatal(err)
	}
}

// Scenario: Stale chapter at finish.
func TestStopBlocksOnStaleChapter(t *testing.T) {
	for _, payload := range []string{"claude-stop.json", "codex-stop.json"} {
		t.Run(payload, func(t *testing.T) {
			repo := copyRepo(t)
			makeStale(t, repo)
			d := stop(t, payload, repo, false)
			if d == nil || d.Decision != "block" {
				t.Fatalf("decision = %+v, want block", d)
			}
			if !strings.Contains(d.Reason, "tfdoc todo") || !strings.Contains(d.Reason, "backup_restore") && !strings.Contains(d.Reason, "stale") {
				t.Fatalf("reason does not guide the agent: %q", d.Reason)
			}
		})
	}
}

// Scenario: Only human-assigned errors.
func TestStopAllowsHumanOnlyErrors(t *testing.T) {
	repo := copyRepo(t)
	rule := "package tfdoc.rules\n\ndeny contains msg if {\n\tinput.env == \"prod\"\n\tmsg := \"needs a human decision\"\n}\n"
	if err := os.WriteFile(filepath.Join(repo, ".tfdoc/rules/human.rego"), []byte(rule), 0o644); err != nil {
		t.Fatal(err)
	}
	if d := stop(t, "claude-stop.json", repo, false); d != nil {
		t.Fatalf("blocked on a human-only error: %+v", d)
	}
}

func TestStopAllowsCleanRepository(t *testing.T) {
	if d := stop(t, "claude-stop.json", copyRepo(t), false); d != nil {
		t.Fatalf("blocked a clean repository: %+v", d)
	}
}

// Scenario: Fourth attempt (retry limit).
func TestStopRetryLimit(t *testing.T) {
	repo := copyRepo(t)
	makeStale(t, repo)
	for i := 1; i <= MaxBlocks; i++ {
		d := stop(t, "claude-stop.json", repo, i > 1)
		if d == nil {
			t.Fatalf("attempt %d was not blocked", i)
		}
		last := strings.Contains(d.Reason, "last automatic retry")
		if last != (i == MaxBlocks) {
			t.Fatalf("attempt %d: last-retry notice = %v", i, last)
		}
	}
	if d := stop(t, "claude-stop.json", repo, true); d != nil {
		t.Fatalf("fourth attempt was blocked: %+v", d)
	}
	// A fresh attempt (stop_hook_active false) starts counting again.
	if d := stop(t, "claude-stop.json", repo, false); d == nil {
		t.Fatal("a fresh attempt after the limit should block again")
	}
}

func TestFindRepoRoot(t *testing.T) {
	repo := copyRepo(t)
	got, err := FindRepoRoot(filepath.Join(repo, "modules", "s3-bucket"))
	if err != nil {
		t.Fatal(err)
	}
	want, _ := filepath.EvalSymlinks(repo)
	gotReal, _ := filepath.EvalSymlinks(got)
	if gotReal != want {
		t.Fatalf("root = %s, want %s", got, repo)
	}
	if _, err := FindRepoRoot(t.TempDir()); err == nil {
		t.Fatal("expected an error outside a tfdoc repository")
	}
}
