package commit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/phil616/aicmsg/internal/config"
)

func TestNonTTYRequiresYes(t *testing.T) {
	if err := Run(config.Config{}, Options{NonTTY: true}); err == nil || !strings.Contains(err.Error(), "--yes") {
		t.Fatalf("%v", err)
	}
}
func TestGenerateAndCommit(t *testing.T) {
	for _, mode := range []string{"generate", "commit", "changed-index"} {
		t.Run(mode, func(t *testing.T) {
			t.Chdir(t.TempDir())
			git := func(args ...string) string {
				t.Helper()
				out, err := exec.Command("git", args...).CombinedOutput()
				if err != nil {
					t.Fatalf("git %v: %s %v", args, out, err)
				}
				return string(out)
			}
			git("init")
			git("config", "user.name", "Test")
			git("config", "user.email", "test@example.com")
			git("config", "commit.gpgsign", "false")
			git("config", "core.hooksPath", "disabled-hooks")
			if err := os.WriteFile("test.txt", []byte("initial"), 0600); err != nil {
				t.Fatal(err)
			}
			git("add", ".")
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if mode == "changed-index" {
					if err := os.WriteFile("test.txt", []byte("changed"), 0600); err != nil {
						t.Error(err)
					}
					if out, err := exec.Command("git", "add", ".").CombinedOutput(); err != nil {
						t.Errorf("%s %v", out, err)
					}
				}
				w.Write([]byte(`{"type":"message","content":[{"type":"text","text":"feat: initial"}],"stop_reason":"end_turn"}`))
			}))
			defer server.Close()
			cfg := config.Config{APIKey: "secret", Endpoint: server.URL, Model: "test", Language: "english", Timeout: 1, MaxTokens: 128, MaxContextTokens: 1024}
			err := RunContext(context.Background(), cfg, Options{NonTTY: true, Yes: mode != "generate", DryRun: mode == "generate"})
			if mode == "changed-index" {
				if err == nil || !strings.Contains(err.Error(), "changed during") {
					t.Fatalf("%v", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			_, headErr := exec.Command("git", "rev-parse", "--verify", "HEAD").Output()
			if (mode == "commit") != (headErr == nil) {
				t.Fatalf("unexpected HEAD for %s: %v", mode, headErr)
			}
		})
	}
}
