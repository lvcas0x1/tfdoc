package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func gitRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

type fakePR struct {
	number          int
	merged, updated string
	oid             string
	files           []string
}

// graphQLServer answers the pull request query with prs, newest update first.
func graphQLServer(t *testing.T, prs *[]fakePR, calls *int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(calls, 1)
		if r.Header.Get("Authorization") != "Bearer test-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		var nodes []map[string]any
		for _, p := range *prs {
			var files []map[string]any
			for _, f := range p.files {
				files = append(files, map[string]any{"path": f})
			}
			nodes = append(nodes, map[string]any{
				"number": p.number, "title": fmt.Sprintf("Change %d", p.number), "url": fmt.Sprintf("https://github.com/example/infra/pull/%d", p.number),
				"mergedAt": p.merged, "updatedAt": p.updated,
				"author":      map[string]any{"login": "octo"},
				"mergeCommit": map[string]any{"oid": p.oid},
				"labels":      map[string]any{"nodes": []map[string]any{{"name": "terraform"}}},
				"files":       map[string]any{"nodes": files},
				"commits":     map[string]any{"nodes": []map[string]any{{"commit": map[string]any{"statusCheckRollup": map[string]any{"state": "SUCCESS"}}}}},
			})
		}
		resp := map[string]any{"data": map[string]any{"repository": map[string]any{"pullRequests": map[string]any{
			"pageInfo": map[string]any{"hasNextPage": false, "endCursor": nil}, "nodes": nodes,
		}}}}
		_ = json.NewEncoder(w).Encode(resp)
	}))
}

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestHistory(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	repo := copyRepo(t)
	gitRun(t, repo, "init", "-q")
	gitRun(t, repo, "add", "-A")
	gitRun(t, repo, "commit", "-q", "-m", "base")

	// PR #42: Terraform change plus the backup chapter rewrite, ADR proposed.
	edit(t, repo, "envs/prod.tfvars", "noncurrent_days      = 90", "noncurrent_days      = 120")
	edit(t, repo, prodDoc, "旧バージョンは[90 日間]", "旧バージョンは[120 日間]")
	edit(t, repo, prodDoc, "- status: accepted", "- status: proposed")
	gitRun(t, repo, "commit", "-q", "-am", "retention 120")
	oid42 := gitRun(t, repo, "rev-parse", "HEAD")
	// PR #43: ADR accepted in review.
	edit(t, repo, prodDoc, "- status: proposed", "- status: accepted")
	gitRun(t, repo, "commit", "-q", "-am", "accept ADR")
	oid43 := gitRun(t, repo, "rev-parse", "HEAD")

	prs := []fakePR{
		{43, "2026-12-13T02:00:00Z", "2026-12-13T02:00:05Z", oid43, []string{prodDoc}},
		{42, "2026-12-13T01:00:00Z", "2026-12-13T01:00:05Z", oid42, []string{"envs/prod.tfvars", prodDoc, "docs/services/prod/s3.facts.yaml"}},
	}
	var calls int32
	srv := graphQLServer(t, &prs, &calls)
	defer srv.Close()
	opts := HistoryOptions{RepoRoot: repo, GitHubRepo: "example/infra", Endpoint: srv.URL, Getenv: env(map[string]string{"GITHUB_TOKEN": "test-token"}), GHToken: func() string { t.Fatal("gh is not consulted when a token is set"); return "" }}

	res, err := History(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(res.Added) != "[43 42]" {
		t.Fatalf("added = %v", res.Added)
	}
	md, _ := os.ReadFile(filepath.Join(repo, HistoryPath))
	s := string(md)
	// Scenario: PR changed Terraform and a chapter.
	for _, want := range []string{
		"## [#42](https://github.com/example/infra/pull/42) Change 42",
		"- Terraform: `envs/prod.tfvars`",
		"- Document [prod/s3](../services/prod/s3.md): `backup_restore`",
		"checks success",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("history.md lacks %q:\n%s", want, s)
		}
	}
	// Scenario: ADR accepted in a PR.
	if !strings.Contains(s, "- ADR-s3-001 旧バージョンの保持期間 (backup_restore): proposed → accepted") {
		t.Errorf("history.md lacks the accepted ADR:\n%s", s)
	}
	if strings.Index(s, "#43") > strings.Index(s, "#42") {
		t.Error("entries are not newest first")
	}

	// Scenario: Second run fetches only the new PR.
	edit(t, repo, prodDoc, "大量のオブジェクトを", "大量のログとオブジェクトを")
	gitRun(t, repo, "commit", "-q", "-am", "selection wording")
	oid44 := gitRun(t, repo, "rev-parse", "HEAD")
	prs = append([]fakePR{{44, "2026-12-13T03:00:00Z", "2026-12-13T03:00:05Z", oid44, []string{prodDoc}}}, prs...)
	res, err = History(context.Background(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(res.Added) != "[44]" {
		t.Fatalf("second run added %v, want [44]", res.Added)
	}
	md, _ = os.ReadFile(filepath.Join(repo, HistoryPath))
	if strings.Count(string(md), "<!-- tfdoc:pr #42 -->") != 1 || !strings.Contains(string(md), "`service_selection`") {
		t.Fatalf("second run output:\n%s", md)
	}
}

// Scenario: No token.
func TestHistoryRequiresToken(t *testing.T) {
	_, err := History(context.Background(), HistoryOptions{RepoRoot: copyRepo(t), Getenv: env(nil), GHToken: func() string { return "" }})
	if err == nil || !strings.Contains(err.Error(), "gh auth login") || !strings.Contains(err.Error(), "GITHUB_TOKEN") {
		t.Fatalf("err = %v", err)
	}
}

func TestGitHubRepoFromRemote(t *testing.T) {
	for in, want := range map[string]string{
		"git@github.com:example/infra.git":   "example/infra",
		"https://github.com/example/infra":   "example/infra",
		"https://github.com/example/infra/":  "example/infra",
		"ssh://git@github.com/example/infra": "example/infra",
	} {
		m := remoteRe.FindStringSubmatch(in)
		if m == nil || m[1]+"/"+m[2] != want {
			t.Errorf("%s -> %v, want %s", in, m, want)
		}
	}
}

// Scenario: Logged in with gh.
func TestHistoryUsesGitHubCLIToken(t *testing.T) {
	repo := copyRepo(t)
	gitRun(t, repo, "init", "-q")
	prs := []fakePR{}
	var calls int32
	srv := graphQLServer(t, &prs, &calls)
	defer srv.Close()
	_, err := History(context.Background(), HistoryOptions{RepoRoot: repo, GitHubRepo: "example/infra", Endpoint: srv.URL, Getenv: env(nil), GHToken: func() string { return "test-token" }})
	if err != nil || calls == 0 {
		t.Fatalf("err = %v, calls = %d", err, calls)
	}
}
