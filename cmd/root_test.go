package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestCommandParsing(t *testing.T) {
	for _, args := range [][]string{{"version"}, {"--version"}, {"-v"}, {"generate", "--help"}, {"commit", "--help"}, {"config", "--help"}} {
		c := newRootCommand()
		var out bytes.Buffer
		c.SetOut(&out)
		c.SetErr(&out)
		c.SetArgs(args)
		if err := c.Execute(); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if out.Len() == 0 {
			t.Fatalf("no output for %v", args)
		}
	}
	for _, args := range [][]string{{"typo"}, {"generate", "surprise"}, {"config", "set", "model"}, {"commit", "--yes", "--dry-run"}, {"--config", "AICMSG_MODEL=test", "--all"}} {
		c := newRootCommand()
		c.SetArgs(args)
		if err := c.Execute(); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
}
func TestLegacyYoloDoesNotConfirm(t *testing.T) {
	c := newRootCommand()
	if err := c.ParseFlags([]string{"-y"}); err != nil {
		t.Fatal(err)
	}
	yes, _ := c.Flags().GetBool("yes")
	if yes {
		t.Fatal("legacy -y must not confirm a commit")
	}
	if !strings.Contains(c.UsageString(), "--yes") {
		t.Fatal("missing --yes help")
	}
}
