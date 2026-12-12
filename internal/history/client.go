// Package history maps merged GitHub pull requests to the Terraform files,
// document chapters, and decision records they changed (change-history spec).
package history

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultEndpoint is the GitHub GraphQL API.
const DefaultEndpoint = "https://api.github.com/graphql"

// PR is a merged pull request.
type PR struct {
	Number      int       `json:"number"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
	Author      string    `json:"author"`
	MergedAt    time.Time `json:"merged_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	MergeCommit string    `json:"merge_commit"`
	Labels      []string  `json:"labels"`
	Files       []string  `json:"files"`
	Checks      string    `json:"checks"` // status check rollup state of the last commit, e.g. SUCCESS
}

// Client fetches merged pull requests through the GitHub GraphQL API.
type Client struct {
	HTTP     *http.Client
	Endpoint string
	Token    string
}

const query = `query($owner: String!, $name: String!, $cursor: String) {
  repository(owner: $owner, name: $name) {
    pullRequests(states: MERGED, first: 50, after: $cursor, orderBy: {field: UPDATED_AT, direction: DESC}) {
      pageInfo { hasNextPage endCursor }
      nodes {
        number title url mergedAt updatedAt
        author { login }
        mergeCommit { oid }
        labels(first: 20) { nodes { name } }
        files(first: 100) { nodes { path } }
        commits(last: 1) { nodes { commit { statusCheckRollup { state } } } }
      }
    }
  }
}`

type response struct {
	Data struct {
		Repository *struct {
			PullRequests struct {
				PageInfo struct {
					HasNextPage bool   `json:"hasNextPage"`
					EndCursor   string `json:"endCursor"`
				} `json:"pageInfo"`
				Nodes []struct {
					Number      int                                     `json:"number"`
					Title       string                                  `json:"title"`
					URL         string                                  `json:"url"`
					MergedAt    time.Time                               `json:"mergedAt"`
					UpdatedAt   time.Time                               `json:"updatedAt"`
					Author      *struct{ Login string }                 `json:"author"`
					MergeCommit *struct{ Oid string }                   `json:"mergeCommit"`
					Labels      struct{ Nodes []struct{ Name string } } `json:"labels"`
					Files       struct{ Nodes []struct{ Path string } } `json:"files"`
					Commits     struct {
						Nodes []struct {
							Commit struct {
								StatusCheckRollup *struct{ State string } `json:"statusCheckRollup"`
							} `json:"commit"`
						} `json:"nodes"`
					} `json:"commits"`
				} `json:"nodes"`
			} `json:"pullRequests"`
		} `json:"repository"`
	} `json:"data"`
	Errors []struct{ Message string } `json:"errors"`
}

// MergedSince returns pull requests merged after since, newest first. Pull
// requests are listed by update time (GitHub cannot order by merge time), and
// a merge always updates a pull request, so listing stops at the first one
// last updated at or before since.
func (c *Client) MergedSince(ctx context.Context, owner, name string, since time.Time) ([]PR, error) {
	var out []PR
	cursor := ""
	for {
		var resp response
		vars := map[string]any{"owner": owner, "name": name}
		if cursor != "" {
			vars["cursor"] = cursor
		}
		if err := c.post(ctx, map[string]any{"query": query, "variables": vars}, &resp); err != nil {
			return nil, err
		}
		if len(resp.Errors) > 0 {
			msgs := make([]string, len(resp.Errors))
			for i, e := range resp.Errors {
				msgs[i] = e.Message
			}
			return nil, fmt.Errorf("GitHub GraphQL: %s", strings.Join(msgs, "; "))
		}
		if resp.Data.Repository == nil {
			return nil, fmt.Errorf("repository %s/%s not found or not accessible", owner, name)
		}
		prs := resp.Data.Repository.PullRequests
		for _, n := range prs.Nodes {
			if !since.IsZero() && !n.UpdatedAt.After(since) {
				return sortByMerge(out), nil
			}
			if !n.MergedAt.After(since) {
				continue
			}
			pr := PR{Number: n.Number, Title: n.Title, URL: n.URL, MergedAt: n.MergedAt, UpdatedAt: n.UpdatedAt}
			if n.Author != nil {
				pr.Author = n.Author.Login
			}
			if n.MergeCommit != nil {
				pr.MergeCommit = n.MergeCommit.Oid
			}
			for _, l := range n.Labels.Nodes {
				pr.Labels = append(pr.Labels, l.Name)
			}
			for _, f := range n.Files.Nodes {
				pr.Files = append(pr.Files, f.Path)
			}
			if len(n.Commits.Nodes) > 0 && n.Commits.Nodes[0].Commit.StatusCheckRollup != nil {
				pr.Checks = n.Commits.Nodes[0].Commit.StatusCheckRollup.State
			}
			out = append(out, pr)
		}
		if !prs.PageInfo.HasNextPage {
			return sortByMerge(out), nil
		}
		cursor = prs.PageInfo.EndCursor
	}
}

func sortByMerge(prs []PR) []PR {
	for i := 1; i < len(prs); i++ {
		for j := i; j > 0 && prs[j].MergedAt.After(prs[j-1].MergedAt); j-- {
			prs[j], prs[j-1] = prs[j-1], prs[j]
		}
	}
	return prs
}

func (c *Client) post(ctx context.Context, body any, out any) error {
	if c.Token == "" {
		return errors.New("no GitHub token")
	}
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	endpoint := c.Endpoint
	if endpoint == "" {
		endpoint = DefaultEndpoint
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "tfdoc")
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 60 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub GraphQL: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	return json.Unmarshal(data, out)
}
