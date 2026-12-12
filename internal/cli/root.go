// Package cli defines the tfdoc command tree.
package cli

import (
	"io"

	"github.com/spf13/cobra"
)

// newRootCmd builds the root command. Subcommands are attached here.
func newRootCmd(stdout, stderr io.Writer) *cobra.Command {
	root := &cobra.Command{
		Use:           "tfdoc",
		Short:         "Generate and verify design documents from Terraform",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.PersistentFlags().String("repo", ".", "root directory of the Terraform repository")
	root.AddCommand(newVersionCmd(), newScanCmd(), newCheckCmd(), newLockCmd(), newTodoCmd(), newHookCmd(), newMCPCmd(), newDriftCmd(), newHistoryCmd(), newImportCmd())
	return root
}

func repoRoot(cmd *cobra.Command) string {
	r, _ := cmd.Flags().GetString("repo")
	return r
}

// Execute runs tfdoc with args and returns the process exit code.
func Execute(args []string, stdout, stderr io.Writer) int {
	root := newRootCmd(stdout, stderr)
	root.SetArgs(args)
	if err := root.Execute(); err != nil {
		if err != errFindings {
			root.PrintErrln("Error:", err)
		}
		return 1
	}
	return 0
}
