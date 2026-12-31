package dotenv

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func unsetForTest(t *testing.T, key string) {
	t.Helper()
	value, existed := os.LookupEnv(key)
	if err := os.Unsetenv(key); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if existed {
			_ = os.Setenv(key, value)
		} else {
			_ = os.Unsetenv(key)
		}
	})
}

func TestLoadFileReadsValues(t *testing.T) {
	fileKey := "SUIGATE_DOTENV_FILE_ONLY"
	unsetForTest(t, fileKey)
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("# local\nexport "+fileKey+"=\"from-file\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := LoadFile(path); err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}
	if got := os.Getenv(fileKey); got != "from-file" {
		t.Fatalf("loaded value = %q, want from-file", got)
	}
}

func TestLoadFileKeepsExistingEnvironment(t *testing.T) {
	key := "SUIGATE_DOTENV_EXISTING"
	t.Setenv(key, "from-process")
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte(key+"=from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := LoadFile(path); err != nil {
		t.Fatalf("LoadFile() error = %v", err)
	}
	if got := os.Getenv(key); got != "from-process" {
		t.Fatalf("existing environment was overwritten: %q", got)
	}
}

func TestLoadFileAllowsMissingForProduction(t *testing.T) {
	if err := LoadFile(filepath.Join(t.TempDir(), "missing.env")); err != nil {
		t.Fatalf("missing file should be allowed, got %v", err)
	}
}

func TestLoadFileRejectsMalformedLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("NOT_A_PAIR\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := LoadFile(path); err == nil || !strings.Contains(err.Error(), "expected KEY=VALUE") {
		t.Fatalf("malformed file error = %v", err)
	}
}
