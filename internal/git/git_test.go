package git

import (
	"strings"
	"testing"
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
