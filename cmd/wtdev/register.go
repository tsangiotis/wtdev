package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/tsangiotis/wtdev/internal/config"
	"github.com/tsangiotis/wtdev/internal/registry"
)

var registerCmd = &cobra.Command{
	Use:   "register [path]",
	Short: "Add a repo with .wtdev.yml to the global registry",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := resolveRepoPath(args)
		if err != nil {
			return err
		}
		cfgPath := filepath.Join(path, ".wtdev.yml")
		data, err := os.ReadFile(cfgPath)
		if err != nil {
			return fmt.Errorf("read %s: %w", cfgPath, err)
		}
		c, err := config.Parse(data)
		if err != nil {
			return err
		}
		if err := c.Validate(); err != nil {
			return err
		}

		reg, err := registry.Load()
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		reg.Add(registry.Project{Name: c.Name, Path: path, ConfigHash: hex.EncodeToString(sum[:])})
		if err := reg.Save(); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "registered %s as %q\n", path, c.Name)
		return nil
	},
}

func resolveRepoPath(args []string) (string, error) {
	if len(args) == 1 {
		abs, err := filepath.Abs(args[0])
		if err != nil {
			return "", err
		}
		return abs, nil
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return filepath.Abs(cwd)
}

func init() {
	rootCmd.AddCommand(registerCmd)
}
