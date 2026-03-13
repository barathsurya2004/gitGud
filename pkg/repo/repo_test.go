package repo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewRepo(t *testing.T) {
	tmpDir := t.TempDir()
	repo := NewRepo(tmpDir)
	t.Run("testing if the filepath is correctly", func(t *testing.T) {
		if repo.GitDir != filepath.Join(tmpDir, ".gg") {
			t.Error("File not created in correct place")
		}
	})
}

func TestInit(t *testing.T) {
	tmpDir := t.TempDir()
	r := NewRepo(tmpDir)

	t.Run("Testing if initialising properly", func(t *testing.T) {
		err := r.Init()
		if err != nil {
			t.Fatalf("Init Failed :%v", err)
		}
	})

	expectedPaths := []string{
		filepath.Join(r.GitDir, "objects"),
		filepath.Join(r.GitDir, "refs", "heads"),
	}

	for _, path := range expectedPaths {
		t.Run("Testing for directory:"+path, func(t *testing.T) {
			if _, err := os.Stat(path); os.IsNotExist(err) {
				t.Errorf("Directories are not created: %v", err)
			}
		})
	}

	headPath := filepath.Join(r.GitDir, "HEAD")
	t.Run("Testing for creation of Head file", func(t *testing.T) {
		if _, err := os.Stat(headPath); os.IsNotExist(err) {
			t.Errorf("Head file not created :%v", err)
		}
	})

	t.Run("Testing for contents of Head file", func(t *testing.T) {
		fileContent, err := os.ReadFile(headPath)
		if err != nil {
			t.Errorf("Head if is corrupted :%v", err)
		}
		stringVerFile := string(fileContent)
		if stringVerFile != "ref: refs/heads/main\n" {
			t.Errorf(stringVerFile+": %v", err)
			t.Errorf("The Head file is not correctly written")
		}
	})

	t.Run("Already init case", func(t *testing.T) {
		tmpDir := t.TempDir()
		repo := NewRepo(tmpDir)

		err := repo.Init()
		if err != nil {
			t.Errorf("not initialise properly : %v", err)
		}

		err = repo.Init()
		if err == nil {
			t.Errorf("re-init allowed: %v ", err)
		}
	})
}

func TestFindRootRepo(t *testing.T) {
	// 1. Setup a fake project structure
	tmpDir := t.TempDir()
	repoRoot := filepath.Join(tmpDir, "my-project")
	deepDir := filepath.Join(repoRoot, "src", "components", "ui")

	// Create the deep directory structure
	err := os.MkdirAll(deepDir, 0o755)
	if err != nil {
		t.Fatalf("failed to create deep directory: %v", err)
	}

	// 2. Initialize the .gg folder at the root level
	err = os.Mkdir(filepath.Join(repoRoot, ".gg"), 0o755)
	if err != nil {
		t.Fatalf("failed to create .gg folder: %v", err)
	}

	// 3. Save current WD and move into the deep directory
	oldWd, _ := os.Getwd()
	t.Cleanup(func() { os.Chdir(oldWd) })
	os.Chdir(deepDir)

	// 4. Act
	foundRoot, err := FindRootRepo()
	// 5. Assert
	if err != nil {
		t.Fatalf("FindRootRepo returned error: %v", err)
	}

	// Resolve both to absolute paths to be sure they match exactly
	absExpected, _ := filepath.Abs(repoRoot)
	absFound, _ := filepath.Abs(foundRoot)

	if absFound != absExpected {
		t.Errorf("FindRootRepo() = %v, want %v", absFound, absExpected)
	}
}
