package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/lvcas0x1/tfdoc/internal/app"
)

func newDriftCmd() *cobra.Command {
	var opts app.DriftOptions
	var format string
	cmd := &cobra.Command{
		Use:   "drift",
		Short: "Convert a refresh-only plan (terraform show -json) to docs/status/<env>/drift.md",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if opts.Env == "" || opts.PlanJSON == "" {
				return errors.New("--env and --plan-json are required")
			}
			opts.RepoRoot = repoRoot(cmd)
			res, err := app.Drift(opts)
			if err != nil {
				return err
			}
			if format == "json" {
				return writeJSON(cmd, res)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s: %d drifted attribute(s)\n", res.File, len(res.Report.Entries))
			return nil
		},
	}
	cmd.Flags().StringVar(&opts.Env, "env", "", "environment the plan belongs to")
	cmd.Flags().StringVar(&opts.PlanJSON, "plan-json", "", "refresh-only plan in JSON form")
	cmd.Flags().StringVar(&format, "format", "text", "output format: text or json (json includes fingerprints for issue deduplication)")
	return cmd
}
