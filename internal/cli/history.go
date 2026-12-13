package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/lvcas0x1/tfdoc/internal/app"
)

func newHistoryCmd() *cobra.Command {
	var opts app.HistoryOptions
	var format string
	cmd := &cobra.Command{
		Use:   "history",
		Short: "Fetch merged pull requests from GitHub and write docs/status/history.md",
		Long:  "Reads the token from GITHUB_TOKEN (or GH_TOKEN), or from the logged-in GitHub CLI (gh auth token). Needs the full git history to tell which chapters each pull request changed.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts.RepoRoot = repoRoot(cmd)
			res, err := app.History(cmd.Context(), opts)
			if err != nil {
				return err
			}
			if format == "json" {
				return writeJSON(cmd, res)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s: added %d pull request(s)\n", res.File, len(res.Added))
			return nil
		},
	}
	cmd.Flags().StringVar(&opts.GitHubRepo, "github-repo", "", "GitHub repository as owner/name (default: GITHUB_REPOSITORY, then the origin remote)")
	cmd.Flags().BoolVar(&opts.Full, "full", false, "rebuild the history from all merged pull requests")
	cmd.Flags().StringVar(&format, "format", "text", "output format: text or json")
	return cmd
}
