package main

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/tsangiotis/wtdev/internal/config"
	"github.com/tsangiotis/wtdev/internal/git"
	"github.com/tsangiotis/wtdev/internal/lifecycle"
	"github.com/tsangiotis/wtdev/internal/registry"
	"github.com/tsangiotis/wtdev/internal/resolver"
)

var (
	upNoWait     bool
	upTimeoutSec int
)

var upCmd = &cobra.Command{
	Use:   "up [<wt>]",
	Short: "Bring a worktree's stack up",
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
		fmt.Fprintf(cmd.OutOrStdout(), "→ up %s/%s\n", res.Project.Name, res.Worktree.Path)
		return svc.Up(context.Background(), lifecycle.UpOpts{NoWait: upNoWait, TimeoutSec: upTimeoutSec})
	},
}

// resolveTarget loads the registry, gathers worktrees, resolves arg, and loads
// the matching project's config. Shared by up/down/open.
func resolveTarget(arg string) (*resolver.Resolution, *config.Config, error) {
	reg, err := registry.Load()
	if err != nil {
		return nil, nil, err
	}
	cwd, _ := os.Getwd()
	fix := resolver.Fixture{Projects: reg.Projects, Worktrees: map[string][]git.Worktree{}}
	for i := range reg.Projects {
		p := &reg.Projects[i]
		wts, err := git.List(context.Background(), p.Path)
		if err != nil {
			continue // skip broken projects
		}
		fix.Worktrees[p.Path] = wts
	}
	res, err := resolver.Resolve(arg, fix, cwd)
	if err != nil {
		return nil, nil, err
	}
	c, err := loadProjectConfig(res.Project)
	if err != nil {
		return nil, nil, err
	}
	return res, c, nil
}

func init() {
	upCmd.Flags().BoolVar(&upNoWait, "no-wait", false, "return as soon as the up command exits, skip health probe")
	upCmd.Flags().IntVar(&upTimeoutSec, "timeout", 120, "health-wait timeout in seconds")
	rootCmd.AddCommand(upCmd)
}
