package core

import (
	"compress/zlib"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func HashAndStoreFile(GitDir, filePath string) (string, error) {
	repoRoot := filepath.Join(GitDir, ".gg")

	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open source: %w", err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", fmt.Errorf("failed to stat file: %w", err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("added file is a directory :%v", err)
	}

	tmp, err := os.CreateTemp(filepath.Join(repoRoot, "objects"), "temp_")
	if err != nil {
		fmt.Println(err)
		return "", fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tmp.Name())

	hWriter := sha1.New()
	zWriter := zlib.NewWriter(tmp)
	mw := io.MultiWriter(zWriter, hWriter)

	header := fmt.Sprintf("blob %d\x00", info.Size())
	if _, err := mw.Write([]byte(header)); err != nil {
		return "", fmt.Errorf("failed to write header: %w", err)
	}

	if _, err := io.Copy(mw, file); err != nil {
		return "", fmt.Errorf("failed to copy data: %w", err)
	}

	zWriter.Close()
	tmp.Close()

	hash := hex.EncodeToString(hWriter.Sum(nil))

	prefix := hash[:2]
	remainder := hash[2:]
	objDir := filepath.Join(repoRoot, "objects", prefix)

	if err := os.MkdirAll(objDir, 0o755); err != nil {
		return "", fmt.Errorf("failed to create object dir: %w", err)
	}

	finalPath := filepath.Join(objDir, remainder)

	if err := os.Rename(tmp.Name(), finalPath); err != nil {
		return "", fmt.Errorf("failed to rename object: %w", err)
	}

	return hash, nil
}

// --------------
//
// func HashFile(path string) (string, error) {
// 	file, err := os.Open(path)
// 	if err != nil {
// 		return "", fmt.Errorf("error opening the file : %w", err)
// 	}
// 	defer file.Close()
//
// 	fileInfo, err := file.Stat()
// 	if err != nil {
// 		return "", err
// 	}
//
// 	hasher := sha1.New()
//
// 	Header := fmt.Sprintf("blob %d\x00", fileInfo.Size())
//
// 	hasher.Write([]byte(Header))
//
// 	var buf bytes.Buffer
// 	zWriter := zlib.NewWriter(&buf)
//
// 	io.MultiWriter(zWriter, hasher)
// 	checkSum := hasher.Sum(nil)
//
// 	finalHash := hex.EncodeToString(checkSum)
//
// 	return finalHash, nil
// }
