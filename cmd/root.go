package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/phil616/aicmsg/internal/commit"
	"github.com/phil616/aicmsg/internal/config"
	"github.com/phil616/aicmsg/pkg/version"
)

var opts commit.Options
var configAssignments []string

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "aicmsg",
	Short: "Generate AI commit messages from staged git changes",
	RunE: func(cmd *cobra.Command, args []string) error {
		showVersion, _ := cmd.Flags().GetBool("version")
		if showVersion {
			fmt.Printf("aicmsg %s (%s, %s)\n", version.Version, version.Commit, version.Date)
			return nil
		}

		for _, assignment := range configAssignments {
			path, err := config.SetPersistent(assignment)
			if err != nil {
				return err
			}
			fmt.Printf("Updated %s\n", path)
		}
		if len(configAssignments) > 0 {
			return nil
		}

		cfg, err := config.Load()
		if err != nil {
			return err
		}
		opts.NonTTY = !isTerminal()
		return commit.Run(cfg, opts)
	},
}

func init() {
	rootCmd.Flags().BoolVarP(&opts.All, "all", "a", false, "run git add . before committing")
	rootCmd.Flags().BoolVarP(&opts.Yolo, "yolo", "y", false, "skip pre-commit hooks with git commit --no-verify")
	rootCmd.Flags().BoolVarP(&opts.Short, "short", "s", false, "generate a short one-line commit message")
	rootCmd.Flags().StringVarP(&opts.Extra, "extra", "e", "", "additional instructions for the model")
	rootCmd.Flags().StringArrayVarP(&configAssignments, "config", "c", nil, "persist a config override, for example AICMSG_ENDPOINT=https://api.openai.com/v1")
	rootCmd.Flags().BoolVarP(&opts.DryRun, "dry-run", "d", false, "print the generated commit message without committing")
	rootCmd.Flags().BoolP("version", "v", false, "show version")
}

func isTerminal() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}
