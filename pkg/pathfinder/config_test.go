package pathfinder

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigPrepareReadsBodyFile(t *testing.T) {
	dir := t.TempDir()
	bodyPath := filepath.Join(dir, "body.txt")
	if err := os.WriteFile(bodyPath, []byte("hello world"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	config := NewConfig()
	config.Body = "@" + bodyPath

	if err := config.Prepare(); err != nil {
		t.Fatalf("Prepare() error = %v", err)
	}

	if config.Body != "hello world" {
		t.Fatalf("expected body to be loaded from file")
	}
}
