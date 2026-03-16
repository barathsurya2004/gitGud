package core

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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

func CatFile(repoRoot string, hash string) (string, error) {
	prefix := hash[:2]
	remainder := hash[2:]
	path := filepath.Join(repoRoot, ".gg", "objects", prefix, remainder)

	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("object not found: %w", err)
	}
	defer file.Close()

	// 1. Wrap the file reader in a zlib reader
	zr, err := zlib.NewReader(file)
	if err != nil {
		return "", fmt.Errorf("failed to decompress: %w", err)
	}
	defer zr.Close()

	// 2. Read everything into a buffer
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, zr); err != nil {
		return "", err
	}

	return buf.String(), nil
}

func ParseObject(repoRoot, hash string) (string, int, string, error) {
	content, err := CatFile(repoRoot, hash)
	if err != nil {
		return "", 0, "", err
	}
	null := strings.Index(content, "\x00")
	if null == -1 {
		return "", 0, "", fmt.Errorf("invalid object format")
	}
	header := content[:null]
	oj := strings.Split(header, " ")

	actualContent := content[null+1:]

	size, err := strconv.Atoi(oj[1])
	if err != nil {
		return "", 0, actualContent, fmt.Errorf("error parsing the object")
	}
	objType := oj[0]

	return objType, size, actualContent, nil
}
