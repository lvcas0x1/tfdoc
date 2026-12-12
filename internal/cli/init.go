package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lvcas0x1/tfdoc/internal/scaffold"
	"github.com/lvcas0x1/tfdoc/presets"
	"github.com/lvcas0x1/tfdoc/templates"
)

func newInitCmd() *cobra.Command {
	var opts scaffold.InitOptions
	var format string
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Set up tfdoc in a Terraform repository without overwriting existing files",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			opts.Root = repoRoot(cmd)
			opts.Version = Version()
			opts.PresetFS = presets.FS
			opts.Templates = templates.FS
			res, err := scaffold.Init(opts)
			if err != nil {
				return err
			}
			if format == "json" {
				return writeJSON(cmd, res)
			}
			out := cmd.OutOrStdout()
			for _, c := range res.Changes {
				line := fmt.Sprintf("%-9s %s", c.Action, c.Path)
				if c.Note != "" {
					line += " (" + c.Note + ")"
				}
				fmt.Fprintln(out, line)
			}
			fmt.Fprintln(out, "\nNext steps:")
			for i, s := range res.ManualSteps {
				fmt.Fprintf(out, "%d. %s\n", i+1, s)
			}
			return nil
		},
	}
	ids, _ := scaffold.PresetIDs(presets.FS)
	cmd.Flags().StringSliceVar(&opts.Presets, "preset", nil, "service presets to copy into .tfdoc/mapping.yaml and sla.yaml (available: "+strings.Join(ids, ", ")+")")
	cmd.Flags().StringSliceVar(&opts.Owners, "owner", nil, "code owners for human-owned tfdoc files, e.g. @org/platform")
	cmd.Flags().StringVar(&format, "format", "text", "output format: text or json")
	return cmd
}
