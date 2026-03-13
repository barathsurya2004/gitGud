package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHandleInit(t *testing.T) {
	// 1. Setup
	tmpDir := t.TempDir()

	// 2. Act
	err := HandleInit(tmpDir)
	if err != nil {
		t.Fatalf("HandleInit failed: %v", err)
	}

	// 3. Assert
	expectedPaths := []string{
		filepath.Join(tmpDir, ".gg"),
		filepath.Join(tmpDir, ".gg", "objects"),
		filepath.Join(tmpDir, ".gg", "refs"),
	}

	for _, path := range expectedPaths {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("Expected path %s was not created", path)
		}
	}
}

func TestHandleAdd(t *testing.T) {
	// 1. Setup Sandbox
	oldWd, _ := os.Getwd()
	tmpDir := t.TempDir()

	// Revert to original directory after test
	t.Cleanup(func() { os.Chdir(oldWd) })
	os.Chdir(tmpDir)

	// 2. Initialize .gg first
	if err := HandleInit(tmpDir); err != nil {
		t.Fatalf("Setup failed: could not init: %v", err)
	}

	// 3. Create dummy files
	files := map[string]string{
		"file1.txt": "hello world",
		"file2.txt": "gitgud is cool",
	}

	for name, content := range files {
		err := os.WriteFile(name, []byte(content), 0o644)
		if err != nil {
			t.Fatalf("Setup failed: could not write file %s: %v", name, err)
		}
	}

	// 4. Act: Add both files
	fileList := []string{"file1.txt", "file2.txt"}
	err := HandleAdd(tmpDir, fileList)
	if err != nil {
		t.Fatalf("HandleAdd failed: %v", err)
	}
}

func TestHandleAdd_MissingFile(t *testing.T) {
	tmpDir := t.TempDir()
	HandleInit(tmpDir)

	err := HandleAdd(tmpDir, []string{"ghost.txt"})
	if err != nil {
		t.Errorf("HandleAdd should continue on missing files, but returned err: %v", err)
	}
}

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
