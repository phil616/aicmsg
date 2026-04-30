package git

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

const charsPerTokenEstimate = 4

func IsGitRepo() bool {
	err := run("rev-parse", "--is-inside-work-tree")
	return err == nil
}

func AddAll() error {
	return run("add", ".")
}

func GetStagedDiff(maxContextTokens int) (string, error) {
	out, err := output("diff", "--cached")
	if err != nil {
		return "", err
	}
	return TruncateDiff(out, maxContextTokens), nil
}

func GetCurrentBranch() (string, error) {
	out, err := output("branch", "--show-current")
	if err != nil {
		return "", err
	}
	branch := strings.TrimSpace(out)
	if branch == "" {
		return "HEAD", nil
	}
	return branch, nil
}

func GetLastCommitMessage() (string, error) {
	out, err := output("log", "-1", "--pretty=%B")
	if err != nil {
		return "", nil
	}
	return strings.TrimSpace(out), nil
}

func Commit(message string, noVerify bool) error {
	args := []string{"commit", "-m", message}
	if noVerify {
		args = append(args, "--no-verify")
	}
	return run(args...)
}

func TruncateDiff(diff string, maxContextTokens int) string {
	maxDiffChars := maxContextTokens * charsPerTokenEstimate
	if len(diff) <= maxDiffChars {
		return diff
	}

	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("[Diff truncated because it exceeded %d estimated context tokens]\n\n", maxContextTokens))

	if stat, err := output("diff", "--cached", "--stat"); err == nil && strings.TrimSpace(stat) != "" {
		builder.WriteString("[File statistics]\n")
		builder.WriteString(stat)
		builder.WriteString("\n")
	}

	builder.WriteString("[Partial diff: first 200 diff lines per file]\n")
	files := strings.Split(diff, "\ndiff --git ")
	for i, file := range files {
		if file == "" {
			continue
		}
		if i > 0 {
			file = "diff --git " + file
		}
		lines := strings.Split(file, "\n")
		limit := 200
		if len(lines) < limit {
			limit = len(lines)
		}
		builder.WriteString(strings.Join(lines[:limit], "\n"))
		builder.WriteString("\n\n")
	}

	return builder.String()
}

func run(args ...string) error {
	_, err := output(args...)
	return err
}

func output(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, msg)
	}
	return stdout.String(), nil
}

func HasStagedChanges(diff string) bool {
	return strings.TrimSpace(diff) != ""
}

func ErrNoStagedChanges(all bool) error {
	if all {
		return errors.New("no changes to commit")
	}
	return errors.New("no staged changes; run git add first or use --all")
}
