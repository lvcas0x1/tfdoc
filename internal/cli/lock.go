package cli

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/lvcas0x1/tfdoc/internal/app"
)

func writeJSON(cmd *cobra.Command, v any) error {
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func newLockCmd() *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use:   "lock",
		Short: "Record the facts each chapter was validated against, for chapters without agent errors",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			res, err := app.Lock(app.CheckOptions{RepoRoot: repoRoot(cmd)})
			if err != nil {
				return err
			}
			if format == "json" {
				if err := writeJSON(cmd, res); err != nil {
					return err
				}
			} else {
				out := cmd.OutOrStdout()
				for _, k := range res.Locked {
					fmt.Fprintln(out, "locked", k)
				}
				for _, u := range res.Unlocked {
					fmt.Fprintf(out, "not locked %s: %s\n", u.Key, strings.Join(u.Findings, "; "))
				}
				if len(res.Locked) == 0 && len(res.Unlocked) == 0 {
					fmt.Fprintln(out, "lock is up to date")
				}
			}
			if len(res.Unlocked) > 0 {
				return errFindings
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&format, "format", "text", "output format: text or json")
	return cmd
}

func newTodoCmd() *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use:   "todo",
		Short: "List the chapters the agent must write or rewrite",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			res, err := app.Todo(app.CheckOptions{RepoRoot: repoRoot(cmd)})
			if err != nil {
				return err
			}
			if format == "json" {
				return writeJSON(cmd, res)
			}
			out := cmd.OutOrStdout()
			if len(res.Items) == 0 {
				fmt.Fprintln(out, "nothing to do")
				return nil
			}
			for _, it := range res.Items {
				target := it.Env + "/" + it.Service
				if it.Chapter != "" {
					target += "/" + it.Chapter
				}
				group := ""
				if it.Group != "" {
					group = " [group " + it.Group + "]"
				}
				fmt.Fprintf(out, "%s (%s)%s: %s\n", target, it.File, group, strings.Join(it.Reasons, "; "))
				for _, c := range it.Changes {
					fmt.Fprintf(out, "  %s: %v -> %v\n", c.Fact, orNone(c.Old), orNone(c.New))
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&format, "format", "text", "output format: text or json")
	return cmd
}

func orNone(v any) any {
	if v == nil {
		return "(none)"
	}
	return v
}
