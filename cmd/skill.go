package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"dbear/skills"
	"github.com/spf13/cobra"
)

var skillDir string

var skillCmd = &cobra.Command{Use: "skill", Short: "Install or print the coding-agent skill"}

var skillInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Write <dir>/dbear/SKILL.md (default dir: ~/.claude/skills), overwriting",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir := skillDir
		if dir == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return fmt.Errorf("HOME is not set, pass --dir: %w", err)
			}
			dir = filepath.Join(home, ".claude", "skills")
		}
		path, err := installSkill(dir)
		if err != nil {
			return err
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(map[string]string{"installed": path})
	},
}

var skillPrintCmd = &cobra.Command{
	Use:   "print",
	Short: "Print SKILL.md to stdout",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		_, err := fmt.Fprint(cmd.OutOrStdout(), skills.DBear)
		return err
	},
}

// installSkill writes <base>/dbear/SKILL.md atomically and returns its path.
func installSkill(base string) (string, error) {
	dir := filepath.Join(base, "dbear")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, ".SKILL-*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString(skills.DBear); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return "", err
	}
	path := filepath.Join(dir, "SKILL.md")
	return path, os.Rename(tmp.Name(), path)
}

func init() {
	skillInstallCmd.Flags().StringVar(&skillDir, "dir", "", "skills directory (default ~/.claude/skills)")
	skillCmd.AddCommand(skillInstallCmd, skillPrintCmd)
	rootCmd.AddCommand(skillCmd)
}
