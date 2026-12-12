package cli

import (
	"github.com/spf13/cobra"

	"github.com/lvcas0x1/tfdoc/internal/mcpserver"
)

func newMCPCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Serve tfdoc commands as MCP tools over standard input and output",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return mcpserver.Serve(cmd.Context(), repoRoot(cmd), Version())
		},
	}
}
