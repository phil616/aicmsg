package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"github.com/mattn/go-isatty"
	"github.com/phil616/aicmsg/internal/commit"
	"github.com/phil616/aicmsg/internal/config"
	"github.com/phil616/aicmsg/internal/diagnostics"
	"github.com/phil616/aicmsg/pkg/version"
	"github.com/spf13/cobra"
)

func Execute() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	if err := newRootCommand().ExecuteContext(ctx); err != nil {
		diagnostics.Report(os.Stderr, err, os.Getenv("AICMSG_API_KEY"))
		os.Exit(1)
	}
}
func newRootCommand() *cobra.Command {
	opts := commit.Options{}
	var assignments []string
	root := &cobra.Command{Use: "aicmsg", Short: "Generate and review AI commit messages", Args: cobra.NoArgs, SilenceErrors: true, SilenceUsage: true}
	root.RunE = func(cmd *cobra.Command, args []string) error {
		showVersion, _ := cmd.Flags().GetBool("version")
		if showVersion {
			return printVersion(cmd)
		}
		if len(assignments) > 0 {
			for _, name := range []string{"all", "yolo", "no-verify", "short", "extra", "dry-run", "yes"} {
				if cmd.Flags().Changed(name) {
					return fmt.Errorf("--config cannot be combined with --%s; use config set", name)
				}
			}
			for _, assignment := range assignments {
				if err := setConfig(cmd, assignment); err != nil {
					return err
				}
			}
			return nil
		}
		return runCommit(cmd, opts)
	}
	addCommitFlags(root, &opts)
	root.Flags().StringArrayVarP(&assignments, "config", "c", nil, "persist KEY=VALUE (deprecated: use config set)")
	root.Flags().BoolP("version", "v", false, "show version (prefer version or --version)")
	_ = root.Flags().MarkDeprecated("config", "use aicmsg config set KEY VALUE")
	_ = root.Flags().MarkShorthandDeprecated("version", "use aicmsg version or --version")
	for _, name := range []string{"generate", "commit"} {
		options := commit.Options{}
		child := &cobra.Command{Use: name, Args: cobra.NoArgs}
		if name == "generate" {
			child.Short = "Print a message without committing"
		} else {
			child.Short = "Generate, review and commit staged changes"
		}
		addCommitFlags(child, &options)
		child.RunE = func(cmd *cobra.Command, args []string) error {
			if cmd.Name() == "generate" {
				for _, name := range []string{"yes", "no-verify", "yolo"} {
					if cmd.Flags().Changed(name) {
						return fmt.Errorf("--%s only applies to commit", name)
					}
				}
				options.DryRun = true
			}
			return runCommit(cmd, options)
		}
		if name == "generate" {
			child.MarkFlagsMutuallyExclusive("yes", "dry-run")
		}
		root.AddCommand(child)
	}
	cfg := &cobra.Command{Use: "config", Short: "Manage persistent configuration", Args: cobra.NoArgs}
	cfg.AddCommand(&cobra.Command{Use: "set KEY VALUE", Short: "Set a value; accepts api-key, endpoint, model, language, max-tokens, max-context-tokens, timeout", Args: cobra.ExactArgs(2), RunE: func(cmd *cobra.Command, args []string) error {
		key := strings.ToUpper(strings.ReplaceAll(args[0], "-", "_"))
		if !strings.HasPrefix(key, "AICMSG_") {
			key = "AICMSG_" + key
		}
		return setConfig(cmd, key+"="+args[1])
	}})
	root.AddCommand(cfg, &cobra.Command{Use: "version", Short: "Show version", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error { return printVersion(cmd) }})
	return root
}
func addCommitFlags(cmd *cobra.Command, opts *commit.Options) {
	f := cmd.Flags()
	f.BoolVarP(&opts.All, "all", "a", false, "stage changes under the current directory (git add .)")
	f.BoolVar(&opts.Yolo, "no-verify", false, "skip Git pre-commit and commit-msg hooks")
	f.BoolVarP(&opts.Yolo, "yolo", "y", false, "legacy alias for --no-verify")
	_ = f.MarkDeprecated("yolo", "use --no-verify; --yes separately controls confirmation")
	f.BoolVarP(&opts.Short, "short", "s", false, "generate a single-line message")
	f.StringVarP(&opts.Extra, "extra", "e", "", "additional instructions for the model")
	f.BoolVarP(&opts.DryRun, "dry-run", "d", false, "print the message without committing")
	f.BoolVar(&opts.Yes, "yes", false, "commit without interactive confirmation")
	cmd.MarkFlagsMutuallyExclusive("yes", "dry-run")
	cmd.MarkFlagsMutuallyExclusive("yolo", "no-verify")
}
func runCommit(cmd *cobra.Command, opts commit.Options) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	opts.NonTTY = !(isTerminal(os.Stdin) && isTerminal(os.Stdout))
	if opts.NonTTY && !opts.DryRun && !opts.Yes {
		return fmt.Errorf("interactive terminal unavailable; use aicmsg generate or commit --yes")
	}
	if err = commit.RunContext(cmd.Context(), cfg, opts); err != nil {
		return fmt.Errorf("%s", diagnostics.Redact(err.Error(), cfg.APIKey))
	}
	return nil
}
func isTerminal(f *os.File) bool { return isatty.IsTerminal(f.Fd()) || isatty.IsCygwinTerminal(f.Fd()) }
func setConfig(cmd *cobra.Command, assignment string) error {
	path, err := config.SetPersistent(assignment)
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), "Updated", path)
	return nil
}
func printVersion(cmd *cobra.Command) error {
	fmt.Fprintf(cmd.OutOrStdout(), "aicmsg %s (%s, %s)\n", version.Version, version.Commit, version.Date)
	return nil
}
