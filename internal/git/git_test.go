package git

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTruncateDiffKeepsSmallDiff(t *testing.T) {
	diff := "diff --git a/a.go b/a.go\n+package main\n"
	if got := TruncateDiff(diff, 256000); got != diff {
		t.Fatalf("small diff should be unchanged")
	}
}

func TestTruncateDiffMarksLargeDiff(t *testing.T) {
	var builder strings.Builder
	builder.WriteString("diff --git a/a.go b/a.go\n")
	for i := 0; i < 4000; i++ {
		builder.WriteString("+this is a long generated diff line for truncation tests\n")
	}

	got := TruncateDiff(builder.String(), 1000)
	if !strings.Contains(got, "Diff truncated") {
		t.Fatalf("expected truncation marker")
	}
	if len(got) >= len(builder.String()) {
		t.Fatalf("expected truncated diff to be smaller")
	}
}

func TestTruncateDiffHardLimit(t *testing.T) {
	for _, n := range []int{-1, 0, 1, 4, 20, 100} {
		got := TruncateDiff(strings.Repeat("+中文😀"+strings.Repeat("x", 20000)+"\n", 5), n)
		budget := n * 4
		if budget < 0 {
			budget = 0
		}
		if len(got) > budget || !utf8.ValidString(got) {
			t.Fatalf("budget %d length %d valid %v", budget, len(got), utf8.ValidString(got))
		}
	}
}

func TestRepositoryWorkflow(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{"init"}, {"config", "user.name", "Test"}, {"config", "user.email", "test@example.com"}, {"config", "commit.gpgsign", "false"}, {"config", "core.hooksPath", "disabled-hooks"}, {"config", "color.ui", "always"}} {
		if err := run(args...); err != nil {
			t.Fatal(err)
		}
	}
	if err := CheckRepo(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("中文 file.txt", []byte("hello\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := AddAll(); err != nil {
		t.Fatal(err)
	}
	diff, err := GetStagedDiff(1024)
	if err != nil || !strings.Contains(diff, "+hello") || strings.Contains(diff, "\x1b") {
		t.Fatalf("%q %v", diff, err)
	}
	message := "fix: 中文 initial\n\n" + strings.Repeat("long message line\n", 3000)
	if err := Commit(message, false); err != nil {
		t.Fatal(err)
	}
	got, err := GetLastCommitMessage()
	if err != nil || got != strings.TrimSpace(message) {
		t.Fatalf("commit roundtrip failed: %v", err)
	}
	if err := os.WriteFile("中文 file.txt", []byte("changed\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := AddAll(); err != nil {
		t.Fatal(err)
	}
	if err := run("config", "core.hooksPath", "hooks"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir("hooks", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("hooks", "pre-commit"), []byte("#!/bin/sh\necho hook-failed >&2\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := Commit("fix: rejected", false); err == nil || !strings.Contains(err.Error(), "hook-failed") {
		t.Fatalf("lost hook error: %v", err)
	}
	if err := Commit("fix: bypass", true); err != nil {
		t.Fatal(err)
	}
}
