package core

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func CreateCommit(repoRoot, treeHash, parentHash, message string) (string, error) {
	author := "Barath <barathsurya2004@gmail.com>"
	commiter := "Barath <barathsurya2004@gmail.com>"
	time := time.Now().Unix()

	var buff bytes.Buffer

	fmt.Println(parentHash)

	fmt.Fprintf(&buff, "tree %s\n", treeHash)
	if parentHash != "" {
		fmt.Fprintf(&buff, "parent %s\n", parentHash)
	}
	fmt.Fprintf(&buff, "author %s %d\n", author, time)
	fmt.Fprintf(&buff, "commiter %s %d\n\n", commiter, time)
	fmt.Fprintf(&buff, "message %s\n", message)

	return StoreRawObject(repoRoot, buff.Bytes(), "commit")
}

func GetCurrentCommit(repoRoot string) (string, string, error) {
	headFile := filepath.Join(repoRoot, ".gg", "HEAD")

	file, err := os.ReadFile(headFile)
	if err != nil {
		// todo: change this
		file = []byte("ref: refs/heads/main")
	}

	var commitHash string
	ref := ""

	content := string(file)

	if parts := strings.Split(content, ":"); parts[0] == "ref" {
		refFile, err := os.ReadFile(filepath.Join(repoRoot, ".gg", strings.TrimSpace(parts[1])))
		commitHash = strings.TrimSpace(string(refFile))
		splitParts := strings.Split(strings.TrimSpace(parts[1]), "/")
		ref = splitParts[len(splitParts)-1]
		if err != nil {
			return "", splitParts[2], nil
		}
	} else {
		commitHash = content
	}

	return commitHash, ref, nil
}

func SetCurrentCommit(repoRoot, commitHash, ref string) error {
	file, err := os.Create(filepath.Join(repoRoot, ".gg", "HEAD"))
	if err != nil {
		return fmt.Errorf("error reading the Head file :%v", err)
	}
	defer file.Close()

	fmt.Println(ref)
	if ref == "" {
		_, err := file.WriteString(commitHash)
		if err != nil {
			return fmt.Errorf("error writing detached head :%v", err)
		}
	} else {
		dir := filepath.Join(repoRoot, ".gg", "refs", "heads")
		os.MkdirAll(dir, 0o755)
		// _, err := os.Stat(filepath.Join(repoRoot, ".gg", "refs", "heads", ref))
		// if err != nil {
		// 	return fmt.Errorf("error writing the ref objects: %v", err)
		// }
		refFile, err := os.Create(filepath.Join(repoRoot, ".gg", "refs", "heads", ref))
		if err != nil {
			return fmt.Errorf("error writing the ref objects: %v", err)
		}
		defer refFile.Close()
		_, err = refFile.WriteString(commitHash)
		if err != nil {
			return fmt.Errorf("error writing ref file:%v", err)
		}
		_, err = file.WriteString("ref: refs/heads" + "/" + ref)
		if err != nil {
			return fmt.Errorf("error writing ref HEAD file:%v", err)
		}
	}
	return nil
}
