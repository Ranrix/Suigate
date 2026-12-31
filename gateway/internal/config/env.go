// This file keeps plaintext secrets out of the configuration file by adding
// environment variable interpolation to the YAML:
//
//	redis:
//	  addr: ${REDIS_ADDR:-localhost:6379}
//	  password: ${REDIS_PASSWORD:-}
//
// Expansion rules:
//  1. ${VAR}          - value of the environment variable, or empty string if unset
//  2. ${VAR:-default} - value of the environment variable, or default if unset
//
// Variables come from two sources, highest priority first:
//  1. Process environment (k8s Secret / docker -e / manual export)
//  2. .env file (local development only, not committed; see the repository .gitignore)
package config

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// EnvFileVarName specifies the location of the .env file, allowing a different path in containers.
// Example: GATEWAY_ENV_FILE=/etc/gateway/env go run main.go
const EnvFileVarName = "GATEWAY_ENV_FILE"

// defaultEnvFile is the default dotenv file name, relative to the process working directory.
const defaultEnvFile = ".env"

// envRefPattern matches ${VAR} and ${VAR:-default}.
// The standard library's os.Expand only supports ${VAR} without defaults,
// but the config needs "fall back to a local default when unset", hence a custom implementation.
var envRefPattern = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)(:-([^}]*))?\}`)

// LoadDotEnv reads a dotenv file and sets its key/value pairs in the process environment.
//
// Two deliberate design choices:
//   - A missing file is not an error: production usually has no .env and secrets
//     are injected directly into the environment.
//   - Existing environment variables win: k8s Secrets always override the local
//     file, so a .env baked into an image can never shadow an updated Secret.
func LoadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("failed to read env file %s: %w", path, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		line := strings.TrimSpace(scanner.Text())
		// Skip blank lines and comments.
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")

		key, value, found := strings.Cut(line, "=")
		if !found {
			return fmt.Errorf("%s line %d is malformed, expected KEY=VALUE", path, lineNo)
		}
		key = strings.TrimSpace(key)
		// Strip common surrounding quotes: KEY="value" and KEY='value'.
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key == "" {
			return fmt.Errorf("%s line %d is missing a variable name", path, lineNo)
		}

		if _, exists := os.LookupEnv(key); exists {
			continue // Environment takes precedence; do not override.
		}
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("failed to set environment variable %s: %w", key, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("failed to read env file %s: %w", path, err)
	}
	return nil
}

// EnvFilePath returns the path of the dotenv file to load.
func EnvFilePath() string {
	if p := os.Getenv(EnvFileVarName); p != "" {
		return p
	}
	return defaultEnvFile
}

// expandEnvRefs replaces ${VAR} / ${VAR:-default} references in text with their values.
func expandEnvRefs(text string) string {
	return envRefPattern.ReplaceAllStringFunc(text, func(ref string) string {
		// The regex is guaranteed to match here, so no ok check is needed.
		m := envRefPattern.FindStringSubmatch(ref)
		name, fallback := m[1], m[3]
		if v, exists := os.LookupEnv(name); exists {
			return v
		}
		return fallback // Empty string when ${VAR} is unset and has no default.
	})
}
