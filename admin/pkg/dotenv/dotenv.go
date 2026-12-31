// Package dotenv loads local KEY=VALUE files without overriding process environment variables.
package dotenv

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const (
	FileVarName = "ADMIN_ENV_FILE"
	defaultFile = ".env"
)

// FilePath returns the configured dotenv path or the current directory's .env.
func FilePath() string {
	if path := strings.TrimSpace(os.Getenv(FileVarName)); path != "" {
		return path
	}
	return defaultFile
}

// LoadFile loads a dotenv file. A missing file is allowed for production secret injection.
// Variables already present in the process environment always take precedence.
func LoadFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("failed to read Admin env file %s: %w", path, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, found := strings.Cut(line, "=")
		if !found {
			return fmt.Errorf("%s line %d is malformed, expected KEY=VALUE", path, lineNo)
		}
		key = strings.TrimSpace(key)
		if key == "" {
			return fmt.Errorf("%s line %d is missing a variable name", path, lineNo)
		}
		value = strings.Trim(strings.TrimSpace(value), `"'`)

		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("failed to set environment variable %s from %s: %w", key, path, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("failed to read Admin env file %s: %w", path, err)
	}
	return nil
}
