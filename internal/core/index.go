package core

import (
	"bufio"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func LoadIndex(repoRoot string) (map[string]string, error) {
	name := filepath.Join(repoRoot, ".gg", "index")
	index := make(map[string]string)

	if _, err := os.Stat(name); os.IsNotExist(err) {
		return index, nil
	}

	indexFile, err := os.OpenFile(name, os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	defer indexFile.Close()

	scanner := bufio.NewScanner(indexFile)

	for scanner.Scan() {
		line := scanner.Text()
		tmpArray := strings.Fields(line)
		if len(tmpArray) != 2 {
			return nil, fmt.Errorf("index file corrupted")
		}
		index[tmpArray[1]] = tmpArray[0]
	}

	return index, nil
}

func SaveIndex(repoRoot string, index map[string]string) error {
	name := filepath.Join(repoRoot, ".gg", "index")
	indexFile, err := os.Create(name)
	if err != nil {
		return err
	}
	defer indexFile.Close()

	writer := bufio.NewWriter(indexFile)

	for fileName, hash := range index {
		txtformat := fmt.Sprintf("%s %s\n", hash, fileName)

		_, err := writer.WriteString(txtformat)
		if err != nil {
			return err
		}
	}

	return writer.Flush()
}

func LoadDirMap(repoRoot string) (map[string]string, error) {
	diskState := make(map[string]string)

	err := filepath.WalkDir(repoRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		temp, err := filepath.Rel(repoRoot, path)
		if err != nil {
			return err
		}
		relPath := filepath.ToSlash(temp)
		if !d.IsDir() {
			fileInfo, err := os.Open(path)
			if err != nil {
				return fmt.Errorf("cant read file %s :%v", d.Name(), err)
			}
			hasher := sha1.New()
			_, err = io.Copy(hasher, fileInfo)
			if err != nil {
				return err
			}
			hash := hex.EncodeToString(hasher.Sum(nil))
			diskState[relPath] = hash

		} else {
			if d.Name() == ".gg" || d.Name() == ".git" {
				return filepath.SkipDir
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("cannot read the directory entry %v", err)
	}
	return diskState, nil
}
