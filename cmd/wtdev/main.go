// Command wtdev is the CLI entrypoint.
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "wtdev",
	Short: "Worktree dev environment manager",
	Long: `wtdev manages Docker Compose dev environments for git worktrees.

See https://github.com/tsangiotis/wtdev for documentation.`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
