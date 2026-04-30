package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/joho/godotenv"
)

func TestLoadPrecedence(t *testing.T) {
	clearAICMSGEnv(t)
	_, binDir := setConfigPaths(t)
	t.Setenv("AICMSG_API_KEY", "env-key")
	t.Setenv("AICMSG_MODEL", "env-model")
	t.Chdir(t.TempDir())

	if err := os.WriteFile(filepath.Join(binDir, ".env"), []byte("AICMSG_API_KEY=file-key\nAICMSG_ENDPOINT=https://example.com/v1\nAICMSG_MODEL=file-model\nAICMSG_LANGUAGE=chinese\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKey != "env-key" {
		t.Fatalf("expected env API key, got %q", cfg.APIKey)
	}
	if cfg.Endpoint != "https://example.com/v1" {
		t.Fatalf("expected endpoint from .env, got %q", cfg.Endpoint)
	}
	if cfg.Model != "env-model" {
		t.Fatalf("expected env model, got %q", cfg.Model)
	}
	if cfg.Language != "chinese" {
		t.Fatalf("expected language from .env, got %q", cfg.Language)
	}
}

func TestLoadHomeEnv(t *testing.T) {
	clearAICMSGEnv(t)
	home, _ := setConfigPaths(t)
	t.Chdir(t.TempDir())
	dir := filepath.Join(home, ".aicmsg")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("AICMSG_API_KEY=home-key\nAICMSG_ENDPOINT=https://example.com/v1\nAICMSG_MODEL=home-model\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKey != "home-key" || cfg.Model != "home-model" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if cfg.Language != defaultLanguage ||
		cfg.MaxTokens != defaultMaxTokens ||
		cfg.MaxContextTokens != defaultMaxContextTokens ||
		cfg.Timeout != defaultTimeout {
		t.Fatalf("defaults were not applied: %+v", cfg)
	}
}

func TestLoadRejectsTooLargeContext(t *testing.T) {
	clearAICMSGEnv(t)
	setConfigPaths(t)
	t.Setenv("AICMSG_API_KEY", "key")
	t.Setenv("AICMSG_ENDPOINT", "https://example.com/v1")
	t.Setenv("AICMSG_MODEL", "model")
	t.Setenv("AICMSG_MAX_CONTEXT_TOKENS", "256001")
	t.Chdir(t.TempDir())

	if _, err := Load(); err == nil {
		t.Fatal("expected context token limit error")
	}
}

func TestSetPersistentCreatesHomeEnv(t *testing.T) {
	clearAICMSGEnv(t)
	home, _ := setConfigPaths(t)

	path, err := SetPersistent("AICMSG_ENDPOINT=https://api.example.com/v1")
	if err != nil {
		t.Fatal(err)
	}
	expectedPath := filepath.Join(home, ".aicmsg", ".env")
	if path != expectedPath {
		t.Fatalf("expected %s, got %s", expectedPath, path)
	}

	values, err := godotenv.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if values["AICMSG_ENDPOINT"] != "https://api.example.com/v1" {
		t.Fatalf("unexpected endpoint: %q", values["AICMSG_ENDPOINT"])
	}
}

func TestSetPersistentUpdatesBinaryEnvWhenKeyExists(t *testing.T) {
	clearAICMSGEnv(t)
	_, binDir := setConfigPaths(t)
	binPath := filepath.Join(binDir, ".env")
	if err := os.WriteFile(binPath, []byte("AICMSG_MODEL=old-model\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	path, err := SetPersistent("AICMSG_MODEL=new-model")
	if err != nil {
		t.Fatal(err)
	}
	if path != binPath {
		t.Fatalf("expected %s, got %s", binPath, path)
	}

	values, err := godotenv.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if values["AICMSG_MODEL"] != "new-model" {
		t.Fatalf("unexpected model: %q", values["AICMSG_MODEL"])
	}
}

func TestSetPersistentRejectsEnvironmentOverride(t *testing.T) {
	clearAICMSGEnv(t)
	setConfigPaths(t)
	t.Setenv("AICMSG_MODEL", "env-model")

	if _, err := SetPersistent("AICMSG_MODEL=file-model"); err == nil {
		t.Fatal("expected environment override error")
	}
}

func clearAICMSGEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"AICMSG_API_KEY",
		"AICMSG_ENDPOINT",
		"AICMSG_MODEL",
		"AICMSG_LANGUAGE",
		"AICMSG_MAX_TOKENS",
		"AICMSG_MAX_CONTEXT_TOKENS",
		"AICMSG_TIMEOUT",
	} {
		key := key
		original, existed := os.LookupEnv(key)
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if existed {
				_ = os.Setenv(key, original)
			} else {
				_ = os.Unsetenv(key)
			}
		})
	}
}

func setConfigPaths(t *testing.T) (string, string) {
	t.Helper()
	home := t.TempDir()
	binDir := t.TempDir()
	oldHome := userHomeDir
	oldExe := executablePath
	userHomeDir = func() (string, error) {
		return home, nil
	}
	executablePath = func() (string, error) {
		return filepath.Join(binDir, "aicmsg"), nil
	}
	t.Cleanup(func() {
		userHomeDir = oldHome
		executablePath = oldExe
	})
	return home, binDir
}
