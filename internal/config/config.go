package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

const (
	defaultLanguage         = "english"
	defaultMaxTokens        = 1024
	defaultMaxContextTokens = 256000
	maxContextTokens        = 256000
	defaultTimeout          = 30
)

var (
	userHomeDir    = os.UserHomeDir
	executablePath = os.Executable
)

type Config struct {
	APIKey           string
	Endpoint         string
	Model            string
	Language         string
	MaxTokens        int
	MaxContextTokens int
	Timeout          int
}

func Load() (Config, error) {
	values := map[string]string{}

	if path, err := homeEnvPath(); err == nil {
		loadFile(values, path)
	}
	if path, err := binaryEnvPath(); err == nil {
		loadFile(values, path)
	}

	for _, key := range allowedKeys() {
		if value, ok := os.LookupEnv(key); ok {
			values[key] = value
		}
	}

	cfg := Config{
		APIKey:           values["AICMSG_API_KEY"],
		Endpoint:         values["AICMSG_ENDPOINT"],
		Model:            values["AICMSG_MODEL"],
		Language:         valueOrDefault(values["AICMSG_LANGUAGE"], defaultLanguage),
		MaxTokens:        parseInt(values["AICMSG_MAX_TOKENS"], defaultMaxTokens),
		MaxContextTokens: parseInt(values["AICMSG_MAX_CONTEXT_TOKENS"], defaultMaxContextTokens),
		Timeout:          parseInt(values["AICMSG_TIMEOUT"], defaultTimeout),
	}

	if cfg.Language != "english" && cfg.Language != "chinese" {
		return Config{}, fmt.Errorf("AICMSG_LANGUAGE must be english or chinese, got %q", cfg.Language)
	}
	if cfg.MaxTokens <= 0 {
		return Config{}, errors.New("AICMSG_MAX_TOKENS must be greater than 0")
	}
	if cfg.MaxContextTokens <= 0 {
		return Config{}, errors.New("AICMSG_MAX_CONTEXT_TOKENS must be greater than 0")
	}
	if cfg.MaxContextTokens > maxContextTokens {
		return Config{}, fmt.Errorf("AICMSG_MAX_CONTEXT_TOKENS must be less than or equal to %d", maxContextTokens)
	}
	if cfg.Timeout <= 0 {
		return Config{}, errors.New("AICMSG_TIMEOUT must be greater than 0")
	}
	if cfg.APIKey == "" {
		return Config{}, errors.New("AICMSG_API_KEY is required")
	}
	if cfg.Endpoint == "" {
		return Config{}, errors.New("AICMSG_ENDPOINT is required")
	}
	if cfg.Model == "" {
		return Config{}, errors.New("AICMSG_MODEL is required")
	}

	return cfg, nil
}

func SetPersistent(assignment string) (string, error) {
	key, value, err := parseAssignment(assignment)
	if err != nil {
		return "", err
	}
	if !isAllowedKey(key) {
		return "", fmt.Errorf("unsupported config key %q", key)
	}
	if _, ok := os.LookupEnv(key); ok {
		return "", fmt.Errorf("%s is set by system environment; unset the environment variable before using --config for a permanent override", key)
	}

	homePath, err := homeEnvPath()
	if err != nil {
		return "", err
	}
	binPath, err := binaryEnvPath()
	if err != nil {
		return "", err
	}

	if fileHasKey(binPath, key) {
		if err := writeEnvValue(binPath, key, value); err != nil {
			return "", err
		}
		return binPath, nil
	}

	if fileHasKey(homePath, key) {
		if err := writeEnvValue(homePath, key, value); err != nil {
			return "", err
		}
		return homePath, nil
	}

	if err := writeEnvValue(homePath, key, value); err != nil {
		return "", err
	}
	return homePath, nil
}

func loadFile(values map[string]string, path string) {
	env, err := godotenv.Read(path)
	if err != nil {
		return
	}
	for key, value := range env {
		values[key] = value
	}
}

func valueOrDefault(value string, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func parseInt(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func allowedKeys() []string {
	return []string{
		"AICMSG_API_KEY",
		"AICMSG_ENDPOINT",
		"AICMSG_MODEL",
		"AICMSG_LANGUAGE",
		"AICMSG_MAX_TOKENS",
		"AICMSG_MAX_CONTEXT_TOKENS",
		"AICMSG_TIMEOUT",
	}
}

func isAllowedKey(key string) bool {
	for _, allowed := range allowedKeys() {
		if key == allowed {
			return true
		}
	}
	return false
}

func parseAssignment(assignment string) (string, string, error) {
	key, value, ok := strings.Cut(assignment, "=")
	key = strings.TrimSpace(key)
	if !ok || key == "" {
		return "", "", errors.New("config must use KEY=VALUE format")
	}
	return key, strings.TrimSpace(value), nil
}

func homeEnvPath() (string, error) {
	home, err := userHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".aicmsg", ".env"), nil
}

func binaryEnvPath() (string, error) {
	exe, err := executablePath()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(exe), ".env"), nil
}

func fileHasKey(path string, key string) bool {
	values, err := godotenv.Read(path)
	if err != nil {
		return false
	}
	_, ok := values[key]
	return ok
}

func writeEnvValue(path string, key string, value string) error {
	values, err := godotenv.Read(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		if !os.IsNotExist(err) {
			return err
		}
	}
	if values == nil {
		values = map[string]string{}
	}
	values[key] = value

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return godotenv.Write(values, path)
}
