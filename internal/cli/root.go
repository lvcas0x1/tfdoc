// Package cli defines the tfdoc command tree.
package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/lvcas0x1/tfdoc/internal/app"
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
	root.PersistentPreRun = func(cmd *cobra.Command, _ []string) {
		if w := app.VersionWarning(repoRoot(cmd), Version()); w != "" {
			fmt.Fprintln(cmd.ErrOrStderr(), "warning:", w)
		}
	}
	root.AddCommand(newVersionCmd(), newScanCmd(), newCheckCmd(), newLockCmd(), newTodoCmd(), newHookCmd(), newMCPCmd(), newDriftCmd(), newHistoryCmd(), newImportCmd(), newInitCmd())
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
