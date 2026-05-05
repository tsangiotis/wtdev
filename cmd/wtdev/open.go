package main

import (
	"fmt"
	"os/exec"
	"runtime"

	"github.com/spf13/cobra"
	"github.com/tsangiotis/wtdev/internal/lifecycle"
)

var openCmd = &cobra.Command{
	Use:   "open [<wt>]",
	Short: "Open the worktree's URL in the default browser",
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
		svc := lifecycle.Service{Config: c, Worktree: res.Worktree}
		url := svc.URLForOpen()
		if url == "" {
			return fmt.Errorf("project %q has no `url:` configured", res.Project.Name)
		}
		fmt.Fprintln(cmd.OutOrStdout(), url)
		return openInBrowser(url)
	},
}

func openInBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return fmt.Errorf("don't know how to open URLs on %s", runtime.GOOS)
	}
	return cmd.Start()
}

func init() {
	rootCmd.AddCommand(openCmd)
}
