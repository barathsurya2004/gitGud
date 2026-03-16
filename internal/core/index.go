package core

import (
	"bufio"
	"fmt"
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
