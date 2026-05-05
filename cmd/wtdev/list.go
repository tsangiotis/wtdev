package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/tsangiotis/wtdev/internal/config"
	"github.com/tsangiotis/wtdev/internal/docker"
	"github.com/tsangiotis/wtdev/internal/git"
	"github.com/tsangiotis/wtdev/internal/registry"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List every worktree across every registered project",
	RunE: func(cmd *cobra.Command, args []string) error {
		reg, err := registry.Load()
		if err != nil {
			return err
		}
		ctx := context.Background()

		w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 2, 2, ' ', 0)
		fmt.Fprintln(w, "PROJECT\tWORKTREE\tBRANCH\tSTATUS")
		for i := range reg.Projects {
			p := &reg.Projects[i]
			c, err := loadProjectConfig(p)
			if err != nil {
				fmt.Fprintf(w, "%s\t(error)\t-\terror: %v\n", p.Name, err)
				continue
			}
			wts, err := git.List(ctx, p.Path)
			if err != nil {
				fmt.Fprintf(w, "%s\t(error)\t-\terror: %v\n", p.Name, err)
				continue
			}
			for _, wt := range wts {
				name := worktreeLabel(wt)
				slug := config.ResolveSlug(c, wt.Path, wt.Branch, wt.IsMain)
				v := config.Vars{Name: c.Name, Slug: slug, Branch: wt.Branch}
				v.Project = config.Render(c.ProjectName, v)
				cs, _ := docker.ListContainers(ctx, v.Project)
				status := docker.Summarize(cs).Status()
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", p.Name, name, branchLabel(wt), status)
			}
		}
		return w.Flush()
	},
}

func worktreeLabel(wt git.Worktree) string {
	if wt.IsMain {
		return "(main)"
	}
	return filepath.Base(wt.Path)
}

func branchLabel(wt git.Worktree) string {
	if wt.Branch == "" {
		return "(detached)"
	}
	return wt.Branch
}

func loadProjectConfig(p *registry.Project) (*config.Config, error) {
	data, err := os.ReadFile(filepath.Join(p.Path, ".wtdev.yml"))
	if err != nil {
		return nil, err
	}
	c, err := config.Parse(data)
	if err != nil {
		return nil, err
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	c.WithDefaults()
	return c, nil
}

func init() {
	rootCmd.AddCommand(listCmd)
}
