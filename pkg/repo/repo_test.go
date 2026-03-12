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
