package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tsangiotis/wtdev/internal/registry"
)

var unregisterCmd = &cobra.Command{
	Use:   "unregister [path]",
	Short: "Remove a repo from the global registry (does NOT delete .wtdev.yml)",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := resolveRepoPath(args)
		if err != nil {
			return err
		}
		reg, err := registry.Load()
		if err != nil {
			return err
		}
		if !reg.Remove(path) {
			return fmt.Errorf("%s is not in the registry", path)
		}
		if err := reg.Save(); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "unregistered %s\n", path)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(unregisterCmd)
}
