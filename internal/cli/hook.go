package cli

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/lvcas0x1/tfdoc/internal/hooks"
)

func newHookCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:    "hook",
		Short:  "Entry points for agent hooks (Claude Code and Codex); reads the hook JSON on stdin",
		Hidden: false,
	}
	cwd := func() string {
		d, _ := os.Getwd()
		return d
	}
	post := func(ev hooks.Event) func(*cobra.Command, []string) error {
		return func(c *cobra.Command, _ []string) error {
			return hooks.PostToolUse(ev, c.InOrStdin(), c.OutOrStdout(), cwd(), Version())
		}
	}
	stop := func(c *cobra.Command, _ []string) error {
		return hooks.Stop(c.InOrStdin(), c.OutOrStdout(), cwd())
	}
	cmd.AddCommand(
		&cobra.Command{Use: "claude-post-tool-use", Short: "Claude Code PostToolUse: scan after .tf/.tfvars edits", Args: cobra.NoArgs, RunE: post(hooks.ClaudePostToolUse)},
		&cobra.Command{Use: "claude-stop", Short: "Claude Code Stop: block finishing while check has agent errors", Args: cobra.NoArgs, RunE: stop},
		&cobra.Command{Use: "codex-post-tool-use", Short: "Codex PostToolUse: scan after patches that touch Terraform files", Args: cobra.NoArgs, RunE: post(hooks.CodexPostToolUse)},
		&cobra.Command{Use: "codex-stop", Short: "Codex Stop: block finishing while check has agent errors", Args: cobra.NoArgs, RunE: stop},
	)
	return cmd
}
