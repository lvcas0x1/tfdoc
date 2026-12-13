package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/lvcas0x1/tfdoc/internal/history"
)

// HistoryPath is the repository-relative path of the change history.
const HistoryPath = "docs/status/history.md"

// HistoryOptions configure tfdoc history.
type HistoryOptions struct {
	RepoRoot   string
	GitHubRepo string // owner/name; defaults to GITHUB_REPOSITORY, then the origin remote
	Full       bool   // rebuild from all merged pull requests
	Endpoint   string // GraphQL endpoint; defaults to GitHub's
	Getenv     func(string) string
	GHToken    func() string // token of the logged-in GitHub CLI; defaults to `gh auth token`
}

// HistoryResult reports the pull requests added to the history.
type HistoryResult struct {
	File    string          `json:"file"`
	Added   []int           `json:"added"`
	Entries []history.Entry `json:"entries"`
	Changed bool            `json:"changed"`
}

// TokenEnv names the environment variables tfdoc history reads the token from.
var TokenEnv = []string{"GITHUB_TOKEN", "GH_TOKEN"}

// History fetches pull requests merged since the newest entry of
// docs/status/history.md (all of them with Full) and writes the file.
func History(ctx context.Context, opts HistoryOptions) (*HistoryResult, error) {
	getenv := opts.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	token := ""
	for _, k := range TokenEnv {
		if token = getenv(k); token != "" {
			break
		}
	}
	if token == "" {
		ghToken := opts.GHToken
		if ghToken == nil {
			ghToken = ghAuthToken
		}
		token = ghToken()
	}
	if token == "" {
		return nil, fmt.Errorf("no GitHub token: run `gh auth login`, or set %s (or %s) to a token that can read pull requests", TokenEnv[0], TokenEnv[1])
	}
	p, err := LoadProject(opts.RepoRoot, true)
	if err != nil {
		return nil, err
	}
	owner, name, err := githubRepo(opts.RepoRoot, opts.GitHubRepo, getenv)
	if err != nil {
		return nil, err
	}
	abs := p.path(HistoryPath)
	existing := ""
	if b, err := os.ReadFile(abs); err == nil && !opts.Full {
		existing = string(b)
	}
	last := history.LastMerged(existing)
	client := &history.Client{Endpoint: opts.Endpoint, Token: token}
	prs, err := client.MergedSince(ctx, owner, name, last)
	if err != nil {
		return nil, err
	}
	out := &HistoryResult{File: HistoryPath, Added: []int{}, Entries: []history.Entry{}}
	git := history.RepoGit(opts.RepoRoot)
	for _, pr := range prs {
		e := history.Analyze(pr, p.Sections, git)
		out.Entries = append(out.Entries, e)
		if len(e.Terraform) > 0 || len(e.Documents) > 0 || len(e.ADRs) > 0 {
			out.Added = append(out.Added, pr.Number)
		}
	}
	md := history.Render(out.Entries, existing, last)
	if old, err := os.ReadFile(abs); err == nil && string(old) == md {
		return out, nil
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return nil, err
	}
	out.Changed = true
	return out, os.WriteFile(abs, []byte(md), 0o644)
}

var remoteRe = regexp.MustCompile(`github\.com[:/]([^/]+)/([^/]+?)(?:\.git)?/?$`)

func githubRepo(root, flag string, getenv func(string) string) (string, string, error) {
	slug := flag
	if slug == "" {
		slug = getenv("GITHUB_REPOSITORY")
	}
	if slug == "" {
		cmd := exec.Command("git", "remote", "get-url", "origin")
		cmd.Dir = root
		if out, err := cmd.Output(); err == nil {
			if m := remoteRe.FindStringSubmatch(strings.TrimSpace(string(out))); m != nil {
				slug = m[1] + "/" + m[2]
			}
		}
	}
	owner, name, ok := strings.Cut(slug, "/")
	if !ok || owner == "" || name == "" {
		return "", "", errors.New("cannot tell the GitHub repository: pass --github-repo owner/name or set GITHUB_REPOSITORY")
	}
	return owner, name, nil
}

// ghAuthToken returns the token of the logged-in GitHub CLI, or "" when gh
// is not installed or not logged in (https://cli.github.com/manual/gh_auth_token).
func ghAuthToken() string {
	if _, err := exec.LookPath("gh"); err != nil {
		return ""
	}
	out, err := exec.Command("gh", "auth", "token").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
