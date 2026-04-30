package prompt

import (
	"strings"
	"testing"
)

func TestBuildStandardPrompt(t *testing.T) {
	messages := Build(Input{
		Branch:     "main",
		LastCommit: "docs: update readme",
		Diff:       "diff --git a/a.go b/a.go",
		Extra:      "Closes #1",
		Language:   "english",
	})

	if len(messages) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(messages))
	}
	if !strings.Contains(messages[0].Content, "Conventional Commits") {
		t.Fatalf("expected standard prompt")
	}
	if !strings.Contains(messages[1].Content, "Branch: main") {
		t.Fatalf("expected branch context")
	}
	if !strings.Contains(messages[1].Content, "Closes #1") {
		t.Fatalf("expected extra instructions")
	}
}

func TestBuildShortPrompt(t *testing.T) {
	messages := Build(Input{Language: "chinese", Short: true})
	if !strings.Contains(messages[0].Content, "single-line commit message") {
		t.Fatalf("expected short prompt")
	}
	if !strings.Contains(messages[0].Content, "Language: chinese") {
		t.Fatalf("expected language")
	}
}
