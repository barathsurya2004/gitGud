package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCLIFlow(t *testing.T) {
	oldWd, _ := os.Getwd()
	tmpDir := t.TempDir()

	t.Cleanup(func() {
		os.Chdir(oldWd)
	})

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("could not change dir: %v", err)
	}

	t.Run("Command: init", func(t *testing.T) {
		err := Run([]string{"gg", "init"})
		if err != nil {
			t.Fatalf("Run(init) failed: %v", err)
		}

		objPath := filepath.Join(tmpDir, ".gg", "objects")
		if _, err := os.Stat(objPath); os.IsNotExist(err) {
			t.Error(".gg/objects directory was not created")
		}
	})

	t.Run("Command: add", func(t *testing.T) {
		fileName := "hello.txt"
		content := []byte("hello world")
		os.WriteFile(fileName, content, 0o644)

		// Note: We pass the .gg path because our current implementation needs it
		err := Run([]string{"gg", "add", fileName})
		if err != nil {
			t.Fatalf("Run(add) failed: %v", err)
		}
	})
}
