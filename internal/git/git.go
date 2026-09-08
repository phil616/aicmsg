package git

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"unicode/utf8"
)

const charsPerTokenEstimate = 4

func IsGitRepo() bool { return CheckRepo() == nil }
func CheckRepo() error {
	out, err := output("rev-parse", "--is-inside-work-tree")
	if err != nil {
		return err
	}
	if strings.TrimSpace(out) != "true" {
		return errors.New("not inside a Git working tree")
	}
	return nil
}

func AddAll() error {
	return run("add", ".")
}

func GetStagedDiff(maxContextTokens int) (string, error) {
	out, err := output("diff", "--cached", "--no-ext-diff", "--no-textconv", "--no-color")
	if err != nil {
		return "", err
	}
	return TruncateDiff(out, maxContextTokens), nil
}

func GetCurrentBranch() (string, error) {
	out, err := output("symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			return "HEAD", nil
		}
		return "", err
	}
	return strings.TrimSpace(out), nil
}
func GetLastCommitMessage() (string, error) {
	if _, err := output("rev-parse", "--verify", "--quiet", "HEAD"); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			return "", nil
		}
		return "", err
	}
	out, err := output("log", "-1", "--pretty=%B")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// StagedTree detects unresolved conflicts and changes to the index during review.
func StagedTree() (string, error) {
	out, err := output("write-tree")
	return strings.TrimSpace(out), err
}

func Commit(message string, noVerify bool) error {
	if strings.TrimSpace(message) == "" || strings.ContainsRune(message, 0) {
		return errors.New("commit message is empty or contains NUL")
	}
	args := []string{"-c", "i18n.commitEncoding=UTF-8", "commit", "--file=-"}
	if noVerify {
		args = append(args, "--no-verify")
	}
	cmd := exec.Command("git", args...)
	cmd.Stdin = strings.NewReader(message)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git commit: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// This is a byte budget estimate, not a model-specific tokenizer.
func TruncateDiff(diff string, maxContextTokens int) string {
	if maxContextTokens <= 0 {
		return ""
	}
	if maxContextTokens > 256000 {
		maxContextTokens = 256000
	}
	budget := maxContextTokens * charsPerTokenEstimate
	diff = strings.ToValidUTF8(diff, "�")
	if len(diff) <= budget {
		return diff
	}
	marker := "\n[Diff truncated]\n"
	if budget < len(marker) {
		marker = marker[:budget]
	}
	end := budget - len(marker)
	for end > 0 && !utf8.RuneStart(diff[end]) {
		end--
	}
	return diff[:end] + marker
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
