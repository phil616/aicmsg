package commit

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/AlecAivazis/survey/v2"
	"github.com/fatih/color"
	"github.com/phil616/aicmsg/internal/config"
	gitx "github.com/phil616/aicmsg/internal/git"
	"github.com/phil616/aicmsg/internal/llm"
	"github.com/phil616/aicmsg/internal/prompt"
)

type Options struct {
	All    bool
	Yolo   bool
	Short  bool
	Extra  string
	DryRun bool
	NonTTY bool
	Yes    bool
}

func Run(cfg config.Config, opts Options) error { return RunContext(context.Background(), cfg, opts) }
func RunContext(ctx context.Context, cfg config.Config, opts Options) error {
	if opts.NonTTY && !opts.DryRun && !opts.Yes {
		return fmt.Errorf("non-interactive commit requires --yes; use generate to preview")
	}
	if err := gitx.CheckRepo(); err != nil {
		return err
	}

	if opts.All {
		fmt.Fprintln(os.Stderr, "Running git add .")
		if err := gitx.AddAll(); err != nil {
			return err
		}
	}

	tree, err := gitx.StagedTree()
	if err != nil {
		return err
	}
	diff, err := gitx.GetStagedDiff(cfg.MaxContextTokens)
	if err != nil {
		return err
	}
	if !gitx.HasStagedChanges(diff) {
		return gitx.ErrNoStagedChanges(opts.All)
	}

	if strings.HasSuffix(diff, "[Diff truncated]\n") {
		fmt.Fprintln(os.Stderr, "Warning: staged diff was truncated to the configured estimated input budget")
	}
	branch, err := gitx.GetCurrentBranch()
	if err != nil {
		return err
	}
	lastCommit, err := gitx.GetLastCommitMessage()
	if err != nil {
		return err
	}

	client := llm.Client{
		APIKey:   cfg.APIKey,
		Endpoint: cfg.Endpoint,
		Model:    cfg.Model,
		Timeout:  time.Duration(cfg.Timeout) * time.Second,
	}

	fmt.Fprintf(os.Stderr, "Generating commit message with %s\n", cfg.Model)
	message, err := client.CompleteContext(ctx, prompt.Build(prompt.Input{
		Branch:     branch,
		LastCommit: lastCommit,
		Diff:       diff,
		Extra:      opts.Extra,
		Language:   cfg.Language,
		Short:      opts.Short,
	}), cfg.MaxTokens)
	if err != nil {
		return err
	}
	if message == "" {
		return fmt.Errorf("generated commit message is empty")
	}

	if !opts.DryRun {
		fmt.Fprintln(os.Stderr, "\nGenerated commit message:")
	}
	fmt.Println(message)

	if opts.DryRun {
		return nil
	}

	finalMessage := message
	if !opts.NonTTY && !opts.Yes {
		action := ""
		prompt := &survey.Select{
			Message: "Use this commit message?",
			Options: []string{
				"yes, commit",
				"edit before commit",
				"no, cancel",
			},
			Default: "yes, commit",
		}
		if err := survey.AskOne(prompt, &action); err != nil {
			return err
		}

		switch action {
		case "edit before commit":
			edited := finalMessage
			if err := survey.AskOne(&survey.Editor{
				Message:       "Edit commit message",
				Default:       finalMessage,
				FileName:      "*.gitcommit",
				HideDefault:   true,
				AppendDefault: true,
			}, &edited); err != nil {
				return err
			}
			finalMessage = strings.TrimSpace(edited)
		case "no, cancel":
			color.Yellow("Commit cancelled")
			return nil
		}
	}

	if strings.TrimSpace(finalMessage) == "" {
		return fmt.Errorf("commit message cannot be empty")
	}

	if err := ctx.Err(); err != nil {
		return err
	}
	currentTree, err := gitx.StagedTree()
	if err != nil {
		return err
	}
	if currentTree != tree {
		return fmt.Errorf("staged changes changed during generation/review; rerun aicmsg to generate a matching message")
	}
	return gitx.Commit(finalMessage, opts.Yolo)
}
