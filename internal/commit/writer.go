package commit

import (
	"fmt"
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
}

func Run(cfg config.Config, opts Options) error {
	if !gitx.IsGitRepo() {
		return fmt.Errorf("not a git repository")
	}

	if opts.All {
		color.Cyan("Running git add .")
		if err := gitx.AddAll(); err != nil {
			return err
		}
	}

	diff, err := gitx.GetStagedDiff(cfg.MaxContextTokens)
	if err != nil {
		return err
	}
	if !gitx.HasStagedChanges(diff) {
		return gitx.ErrNoStagedChanges(opts.All)
	}

	branch, _ := gitx.GetCurrentBranch()
	lastCommit, _ := gitx.GetLastCommitMessage()

	client := llm.Client{
		APIKey:   cfg.APIKey,
		Endpoint: cfg.Endpoint,
		Model:    cfg.Model,
		Timeout:  time.Duration(cfg.Timeout) * time.Second,
	}

	color.Cyan("Generating commit message with %s", cfg.Model)
	message, err := client.Complete(prompt.Build(prompt.Input{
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

	color.Green("\nGenerated commit message:\n")
	fmt.Println(message)

	if opts.DryRun {
		return nil
	}

	finalMessage := message
	if !opts.NonTTY {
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

	return gitx.Commit(finalMessage, opts.Yolo)
}
