package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lvcas0x1/tfdoc/internal/check"
	"github.com/lvcas0x1/tfdoc/internal/lock"
)

func scan(t *testing.T, repo string) {
	t.Helper()
	if _, err := Scan(ScanOptions{RepoRoot: repo, Version: "test"}); err != nil {
		t.Fatal(err)
	}
}

func todo(t *testing.T, repo string) *TodoResult {
	t.Helper()
	res, err := Todo(CheckOptions{RepoRoot: repo})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func findItem(res *TodoResult, key string) *TodoItem {
	for i, it := range res.Items {
		if lock.Key(it.Env, it.Service, it.Chapter) == key {
			return &res.Items[i]
		}
	}
	return nil
}

// Scenario: Only line numbers changed.
func TestLineMoveDoesNotMakeChaptersStale(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, "envs/prod.tfvars", `env = "prod"`, "# moved\n# down\n"+`env = "prod"`)
	scan(t, repo) // updates facts sources and document link targets
	rep := runCheck(t, repo)
	if rep.HasErrors() {
		t.Fatalf("line move made chapters stale: %+v", rep.Findings)
	}
	b, _ := os.ReadFile(filepath.Join(repo, prodDoc))
	if !strings.Contains(string(b), "envs/prod.tfvars#L10 ") {
		t.Fatal("scan did not move the link target")
	}
}

// Scenario: Lock with a failing chapter.
func TestLockSkipsChaptersWithAgentErrors(t *testing.T) {
	repo := copyRepo(t)
	before, _ := lock.Read(filepath.Join(repo, LockPath))
	edit(t, repo, "envs/prod.tfvars", "noncurrent_days      = 90", "noncurrent_days      = 120")
	scan(t, repo)
	res, err := Lock(CheckOptions{RepoRoot: repo})
	if err != nil {
		t.Fatal(err)
	}
	var unlocked []string
	for _, u := range res.Unlocked {
		unlocked = append(unlocked, u.Key)
	}
	if strings.Join(unlocked, ",") != "prod/s3/backup_restore" {
		t.Fatalf("unlocked = %v, want only prod/s3/backup_restore (its text says 90)", unlocked)
	}
	after, _ := lock.Read(filepath.Join(repo, LockPath))
	k := "prod/s3/backup_restore"
	if after.Chapters[k].Hash != before.Chapters[k].Hash {
		t.Fatal("the failing chapter's lock entry changed")
	}
}

// Scenario: Retention changed (todo lists old and new values).
func TestTodoListsChangedFacts(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, "envs/prod.tfvars", "noncurrent_days      = 90", "noncurrent_days      = 120")
	scan(t, repo)
	it := findItem(todo(t, repo), "prod/s3/backup_restore")
	if it == nil {
		t.Fatal("prod/s3/backup_restore not listed")
	}
	if it.Reasons[0] != ReasonStale {
		t.Fatalf("reasons = %v", it.Reasons)
	}
	found := false
	for _, c := range it.Changes {
		if c.Fact == "noncurrent_days__data" && c.Old == float64(90) && c.New == float64(120) {
			found = true
		}
	}
	if !found {
		t.Fatalf("changes = %+v, want noncurrent_days__data 90 -> 120", it.Changes)
	}
	if !strings.Contains(strings.Join(it.Reasons, " "), "fact-link") {
		t.Fatalf("reasons should include the value mismatch: %v", it.Reasons)
	}
	rep := runCheck(t, repo)
	expect(t, rep, check.CheckStale, check.Error, check.Agent, "noncurrent_days__data: 90 -> 120")
}

// Scenario: Nothing to do.
func TestTodoNothingToDo(t *testing.T) {
	if res := todo(t, copyRepo(t)); len(res.Items) != 0 {
		t.Fatalf("items = %+v", res.Items)
	}
}

// Scenario: New service added (document missing: every chapter listed).
func TestTodoMissingDocument(t *testing.T) {
	repo := copyRepo(t)
	if err := os.Remove(filepath.Join(repo, "docs/services/stg/s3.md")); err != nil {
		t.Fatal(err)
	}
	res := todo(t, repo)
	n := 0
	for _, it := range res.Items {
		if it.Env == "stg" && it.Reasons[0] == ReasonMissing {
			n++
		}
	}
	if n != 9 {
		t.Fatalf("missing chapters = %d, want 9: %+v", n, res.Items)
	}
}

func TestTodoGroupsIdenticalChangesAcrossEnvironments(t *testing.T) {
	repo := copyRepo(t)
	edit(t, repo, "variables.tf", "default = 30\n}\n\nvariable \"enable_replication\"", "default = 45\n}\n\nvariable \"enable_replication\"")
	scan(t, repo)
	res := todo(t, repo)
	prod, stg := findItem(res, "prod/s3/availability"), findItem(res, "stg/s3/availability")
	if prod == nil || stg == nil || prod.Group == "" || prod.Group != stg.Group {
		t.Fatalf("prod=%+v stg=%+v, want a shared group", prod, stg)
	}
}

func TestLockPrunesRemovedChapters(t *testing.T) {
	repo := copyRepo(t)
	lf, _ := lock.Read(filepath.Join(repo, LockPath))
	lf.Chapters["prod/aurora/overview"] = lock.Entry{Hash: "sha256:x"}
	if _, err := lock.Write(filepath.Join(repo, LockPath), lf); err != nil {
		t.Fatal(err)
	}
	if _, err := Lock(CheckOptions{RepoRoot: repo}); err != nil {
		t.Fatal(err)
	}
	after, _ := lock.Read(filepath.Join(repo, LockPath))
	if _, ok := after.Chapters["prod/aurora/overview"]; ok {
		t.Fatal("lock kept an entry for a removed service")
	}
}
