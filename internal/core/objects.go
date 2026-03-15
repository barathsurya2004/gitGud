package core

import (
	"compress/zlib"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

func StoreRawObject(repoRoot string, data []byte, objType string) (string, error) {
	objDir := filepath.Join(repoRoot, ".gg", "objects")
	header := fmt.Sprintf("%s %d\x00", objType, len(data))
	hWriter := sha1.New()
	hWriter.Write(data)
	ContentSum := hWriter.Sum(nil)

	finalHash := hex.EncodeToString(ContentSum)

	prefix := finalHash[:2]
	remainder := finalHash[2:]
	finalPath := filepath.Join(objDir, prefix, remainder)

	_, err := os.Stat(filepath.Join(objDir, prefix, remainder))
	if err == nil {
		return finalHash, err
	}
	if err := os.MkdirAll(filepath.Join(objDir, prefix), 0o755); err != nil {
		return "", fmt.Errorf("failed to create object dir: %w", err)
	}

	tmp, err := os.CreateTemp(filepath.Join(objDir, prefix), "temp_")
	if err != nil {
		return "", fmt.Errorf("cannot create temp file for storeing Obj: %v", err)
	}
	defer os.Remove(tmp.Name())

	zWriter := zlib.NewWriter(tmp)
	if _, err := zWriter.Write([]byte(header)); err != nil {
		return "", fmt.Errorf("cannot write header content :%v", err)
	}
	if _, err := zWriter.Write(data); err != nil {
		return "", fmt.Errorf("cannot write data into content :%v", err)
	}
	zWriter.Close()
	tmp.Close()

	if err := os.Rename(tmp.Name(), finalPath); err != nil {
		return "", fmt.Errorf("failed to rename object: %w", err)
	}
	return finalHash, nil
}
