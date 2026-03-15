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
