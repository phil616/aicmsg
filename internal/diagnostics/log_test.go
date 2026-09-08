package diagnostics

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReport(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	var out bytes.Buffer
	Report(&out, errors.New("HTTP 401 request-id=req-1 secret-value sk-ant-example\x1b"), "secret-value")
	if strings.Contains(out.String(), "secret-value") || strings.Contains(out.String(), "sk-ant-example") || !strings.Contains(out.String(), "HTTP 401") {
		t.Fatal(out.String())
	}
	files, err := filepath.Glob(filepath.Join(home, ".aicmsg", "logs", "*.log"))
	if err != nil || len(files) != 1 {
		t.Fatalf("%v %v", files, err)
	}
	data, err := os.ReadFile(files[0])
	if err != nil || !strings.Contains(string(data), "request-id=req-1") || strings.Contains(string(data), "secret-value") {
		t.Fatalf("%s %v", data, err)
	}
}
func TestReportUnwritableHome(t *testing.T) {
	home := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(home, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	var out bytes.Buffer
	Report(&out, errors.New("original failure"))
	if !strings.Contains(out.String(), "original failure") || !strings.Contains(out.String(), "Could not save") {
		t.Fatal(out.String())
	}
}
