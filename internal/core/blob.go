package core

import (
	"fmt"
	"os"
)

func HashAndStoreFile(repoRoot, filePath string) (string, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to stat file: %w", err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("added file is a directory :%v", err)
	}

	file, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read file: %w", err)
	}

	finalhash, err := StoreRawObject(repoRoot, file, "blob")

	return finalhash, err
}

func ExpandFile(repoRoot, filePath, fileHash string) error {
	_, _, data, err := ParseObject(repoRoot, fileHash)
	if err != nil {
		return err
	}
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("error expanding file :%v", err)
	}
	defer file.Close()
	_, err = file.WriteString(data)
	if err != nil {
		return fmt.Errorf("error writing it into file :%v", err)
	}
	return nil
}
