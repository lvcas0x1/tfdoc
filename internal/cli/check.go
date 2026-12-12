package cli

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/lvcas0x1/tfdoc/internal/app"
)

// errFindings makes the command exit non-zero without printing an extra
// error line: the report already explains the failure.
var errFindings = errors.New("check failed")

func newCheckCmd() *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Verify documents against Terraform facts, the fixed structure, and the design principles",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			rep, err := app.Check(app.CheckOptions{RepoRoot: repoRoot(cmd)})
			if err != nil {
				return err
			}
			if format == "json" {
				if err := rep.WriteJSON(cmd.OutOrStdout()); err != nil {
					return err
				}
			} else {
				rep.WriteText(cmd.OutOrStdout())
			}
			if rep.HasErrors() {
				return errFindings
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&format, "format", "text", "output format: text or json")
	return cmd
}
