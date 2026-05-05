package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

// version is set at build time via `-ldflags "-X github.com/tsangiotis/wtdev/cmd/wtdev.version=…"`.
var version = "dev"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the wtdev version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
