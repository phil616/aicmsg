package diagnostics

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var secretPattern = regexp.MustCompile(`(?i)(sk-[a-z0-9_-]+|(?:api[_-]?key|authorization|token|password)\s*[=:]\s*[^\s,;]+)`)

func Redact(message string, secrets ...string) string {
	for _, secret := range secrets {
		if secret != "" {
			message = strings.ReplaceAll(message, secret, "[REDACTED]")
		}
	}
	message = secretPattern.ReplaceAllString(message, "[REDACTED]")
	return strings.Map(func(r rune) rune {
		if r < 32 && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, message)
}

// Report always displays the error, even when the log cannot be saved.
func Report(w io.Writer, err error, secrets ...string) {
	entry := fmt.Sprintf("%s ERROR %s\n", time.Now().UTC().Format(time.RFC3339), Redact(err.Error(), secrets...))
	fmt.Fprint(w, entry)
	path, saveErr := save(entry)
	if saveErr != nil {
		fmt.Fprintf(w, "Could not save error log: %s\n", Redact(saveErr.Error(), secrets...))
		return
	}
	fmt.Fprintf(w, "Error log: %s\n", path)
}
func save(entry string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, ".aicmsg", "logs")
	if err = os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	// Separate files avoid cross-process races and Windows rename/locking conflicts.
	f, err := os.CreateTemp(dir, "error-"+time.Now().UTC().Format("20060102T150405")+"-*.log")
	if err != nil {
		return "", err
	}
	_, writeErr := f.WriteString(entry)
	closeErr := f.Close()
	if writeErr != nil {
		return "", writeErr
	}
	if closeErr != nil {
		return "", closeErr
	}
	return f.Name(), nil
}
