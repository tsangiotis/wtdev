package main

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tsangiotis/wtdev/internal/lifecycle"
)

var downVolumes bool

var downCmd = &cobra.Command{
	Use:   "down [<wt>]",
	Short: "Bring a worktree's stack down",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		arg := ""
		if len(args) == 1 {
			arg = args[0]
		}
		res, c, err := resolveTarget(arg)
		if err != nil {
			return err
		}
		svc := lifecycle.Service{
			Config:   c,
			Worktree: res.Worktree,
			Stdout:   cmd.OutOrStdout(),
			Stderr:   cmd.ErrOrStderr(),
		}
		fmt.Fprintf(cmd.OutOrStdout(), "→ down %s/%s\n", res.Project.Name, res.Worktree.Path)
		return svc.Down(context.Background(), lifecycle.DownOpts{Volumes: downVolumes})
	},
}

func init() {
	downCmd.Flags().BoolVar(&downVolumes, "volumes", false, "also remove volumes (for `docker compose down -v`-aware down: commands)")
	rootCmd.AddCommand(downCmd)
}
