package cli

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/lvcas0x1/tfdoc/internal/app"
)

func newScanCmd() *cobra.Command {
	var opts app.ScanOptions
	var format string
	cmd := &cobra.Command{
		Use:   "scan",
		Short: "Extract facts from Terraform and write docs/services/<env>/<service>.facts.yaml",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts.RepoRoot = repoRoot(cmd)
			opts.Version = Version()
			res, err := app.Scan(opts)
			if err != nil {
				return err
			}
			if format == "json" {
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				return enc.Encode(res)
			}
			out := cmd.OutOrStdout()
			if len(res.Changed) == 0 {
				fmt.Fprintln(out, "facts are up to date")
			}
			for _, c := range res.Changed {
				fmt.Fprintln(out, "updated", c)
			}
			for _, u := range res.Unmapped {
				fmt.Fprintf(out, "unmapped: %s %s %s (%s)\n", u.Env, u.Address, u.Path, u.Source)
			}
			for _, w := range res.Warnings {
				fmt.Fprintln(cmd.ErrOrStderr(), "warning:", w)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&opts.Env, "env", "", "scan only this environment")
	cmd.Flags().StringVar(&opts.PlanJSON, "plan-json", "", "plan JSON (terraform show -json) for --env, used to fill unknown facts")
	cmd.Flags().StringVar(&format, "format", "text", "output format: text or json")
	return cmd
}
