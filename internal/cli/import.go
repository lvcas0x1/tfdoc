package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/lvcas0x1/tfdoc/internal/app"
)

func newImportCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "import",
		Short: "Import existing Markdown design documents and Terraform comments",
	}
	var from []string
	var format string
	collect := &cobra.Command{
		Use:   "collect",
		Short: "Split Markdown files and Terraform comments into statements in .tfdoc/import/bundle.json",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			res, err := app.ImportCollect(repoRoot(c), from)
			if err != nil {
				return err
			}
			if format == "json" {
				return writeJSON(c, res)
			}
			fmt.Fprintf(c.OutOrStdout(), "%s: %d statement(s)\n", res.File, res.Statements)
			return nil
		},
	}
	collect.Flags().StringSliceVar(&from, "from", nil, "Markdown files to import, relative to the repository root (repeatable)")
	collect.Flags().StringVar(&format, "format", "text", "output format: text or json")

	var vformat string
	verify := &cobra.Command{
		Use:   "verify",
		Short: "Compare the claims in .tfdoc/import/claims.yaml with the facts and write .tfdoc/import/report.md",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			res, err := app.ImportVerify(repoRoot(c))
			if err != nil {
				return err
			}
			if vformat == "json" {
				if err := writeJSON(c, res); err != nil {
					return err
				}
			} else {
				out := c.OutOrStdout()
				fmt.Fprintf(out, "%s: %d verified value(s), %d unresolved mismatch(es)\n", res.File, len(res.Result.Items), len(res.Result.UnresolvedMismatches()))
				for _, id := range res.Result.Unclassified {
					fmt.Fprintln(out, "unclassified:", id)
				}
				for _, m := range res.Result.Invalid {
					fmt.Fprintln(out, "invalid:", m)
				}
			}
			if res.Result.Failed() {
				return errFindings
			}
			return nil
		},
	}
	verify.Flags().StringVar(&vformat, "format", "text", "output format: text or json")
	cmd.AddCommand(collect, verify)
	return cmd
}
