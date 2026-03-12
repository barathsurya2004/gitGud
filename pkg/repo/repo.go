package repo

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type Repository struct {
	GitDir  string
	WorkDir string
}

func NewRepo(root string) *Repository {
	return &Repository{
		filepath.Join(root, ".gg"),
		root,
	}
}

func (repo *Repository) Init() error {
	_, err := os.Stat(repo.GitDir)
	if err == nil {
		return errors.New("Repository already initialised")
	}

	dirs := []string{
		filepath.Join(repo.GitDir, "objects"),
		filepath.Join(repo.GitDir, "refs", "heads"),
	}

	for _, dir := range dirs {
		err = os.MkdirAll(dir, 0o777)
		if err != nil {
			return fmt.Errorf("Failed to create directory %s %w", dir, err)
		}

	}

	headPath := filepath.Join(repo.GitDir, "HEAD")
	err = os.WriteFile(headPath, []byte("ref: refs/heads/main\n"), 0o644)
	if err != nil {
		return fmt.Errorf("Failed to create HEAD: %w", err)
	}

	return nil
}
