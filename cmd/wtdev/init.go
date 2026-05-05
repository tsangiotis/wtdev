package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/tsangiotis/wtdev/internal/config"
	"github.com/tsangiotis/wtdev/internal/registry"
)

var (
	initName  string
	initUp    string
	initDown  string
	initURL   string
	initForce bool
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Write a .wtdev.yml in the current repo",
	RunE: func(cmd *cobra.Command, args []string) error {
		if initName == "" {
			return errors.New("--name is required (e.g. --name mechbase)")
		}
		if initUp == "" || initDown == "" {
			return errors.New("--up and --down are required (e.g. --up 'make dev' --down 'make dev-down')")
		}

		repoRoot, err := os.Getwd()
		if err != nil {
			return err
		}
		repoRoot, _ = filepath.Abs(repoRoot)
		target := filepath.Join(repoRoot, ".wtdev.yml")
		if _, err := os.Stat(target); err == nil && !initForce {
			return fmt.Errorf("%s already exists; pass --force to overwrite", target)
		}

		body := fmt.Sprintf(`name: %s
up: %q
down: %q
`, initName, initUp, initDown)
		if initURL != "" {
			body += fmt.Sprintf("url: %s\n", initURL)
		}

		// Validate before writing — fail fast on malformed input.
		c, err := config.Parse([]byte(body))
		if err != nil {
			return err
		}
		if err := c.Validate(); err != nil {
			return err
		}

		if err := os.WriteFile(target, []byte(body), 0o644); err != nil {
			return err
		}

		// Auto-register.
		reg, err := registry.Load()
		if err != nil {
			return err
		}
		hash := hashFile(target)
		reg.Add(registry.Project{Name: initName, Path: repoRoot, ConfigHash: hash})
		if err := reg.Save(); err != nil {
			return err
		}

		fmt.Fprintf(cmd.OutOrStdout(), "wrote %s\nregistered %s as %q\n", target, repoRoot, initName)
		return nil
	},
}

func hashFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func init() {
	initCmd.Flags().StringVar(&initName, "name", "", "project name (required, [a-z0-9-]+, max 32)")
	initCmd.Flags().StringVar(&initUp, "up", "", "command to bring the stack up (required)")
	initCmd.Flags().StringVar(&initDown, "down", "", "command to bring the stack down (required)")
	initCmd.Flags().StringVar(&initURL, "url", "", "URL template, e.g. http://{slug}.myapp.localhost")
	initCmd.Flags().BoolVar(&initForce, "force", false, "overwrite an existing .wtdev.yml")
	rootCmd.AddCommand(initCmd)
}
