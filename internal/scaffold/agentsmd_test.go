package scaffold

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteAgentsMDKeepsOtherContent(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "AGENTS.md")
	if err := os.WriteFile(p, []byte("# Agents\n\nUse tabs.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	changed, err := WriteAgentsMD(root)
	if err != nil || !changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	b, _ := os.ReadFile(p)
	s := string(b)
	if !strings.HasPrefix(s, "# Agents\n\nUse tabs.\n\n"+BeginMarker) || !strings.Contains(s, "tfdoc todo") || !strings.HasSuffix(s, EndMarker+"\n") {
		t.Fatalf("AGENTS.md = %q", s)
	}
	if changed, _ := WriteAgentsMD(root); changed {
		t.Fatal("second run changed AGENTS.md")
	}
	// An updated section replaces only the marked block.
	if err := os.WriteFile(p, []byte(strings.Replace(s, "tfdoc todo", "OLD", 1)+"\n## Later\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if changed, _ := WriteAgentsMD(root); !changed {
		t.Fatal("outdated section was not updated")
	}
	b, _ = os.ReadFile(p)
	if strings.Contains(string(b), "OLD") || !strings.HasSuffix(string(b), "\n## Later\n") || strings.Count(string(b), BeginMarker) != 1 {
		t.Fatalf("AGENTS.md after update = %q", b)
	}
}

func copyFixture(t *testing.T, dst string) {
	t.Helper()
	src := filepath.Join("..", "..", "testdata", "repos", "s3-basic")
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
}

func git(t *testing.T, dir string, env []string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com"), env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// Scenario: Commit with stale documents (pre-commit safety net).
func TestPreCommitRejectsStaleDocuments(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	bin := t.TempDir()
	build := exec.Command("go", "build", "-o", filepath.Join(bin, "tfdoc"), "../../cmd/tfdoc")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build tfdoc: %v\n%s", err, out)
	}
	pathEnv := []string{"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH")}

	repo := t.TempDir()
	if out, err := git(t, repo, nil, "init", "-q"); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	copyFixture(t, repo)
	written, skipped, err := InstallPreCommit(repo)
	if err != nil || written != ".git/hooks/pre-commit" || skipped != "" {
		t.Fatalf("install: written=%q skipped=%q err=%v", written, skipped, err)
	}
	if out, err := git(t, repo, pathEnv, "add", "-A"); err != nil {
		t.Fatal(out)
	}
	if out, err := git(t, repo, pathEnv, "commit", "-q", "-m", "initial"); err != nil {
		t.Fatalf("clean commit rejected: %v\n%s", err, out)
	}
	tfvars := filepath.Join(repo, "envs", "prod.tfvars")
	b, _ := os.ReadFile(tfvars)
	if err := os.WriteFile(tfvars, []byte(strings.Replace(string(b), "= 90", "= 120", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := git(t, repo, pathEnv, "commit", "-q", "-am", "change retention only"); err == nil {
		t.Fatalf("commit with stale documents was accepted:\n%s", out)
	} else if !strings.Contains(out, "facts file is out of date") {
		t.Fatalf("rejection does not print the findings:\n%s", out)
	}
	// An existing hook is never overwritten.
	if _, skipped, _ := InstallPreCommit(repo); skipped != "" {
		t.Fatalf("reinstalling the same hook reported %q", skipped)
	}
	if err := os.WriteFile(filepath.Join(repo, ".git/hooks/pre-commit"), []byte("#!/bin/sh\necho custom\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if w, skipped, _ := InstallPreCommit(repo); w != "" || !strings.Contains(skipped, "already exists") {
		t.Fatalf("existing hook: written=%q skipped=%q", w, skipped)
	}
}
