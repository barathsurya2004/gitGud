package core

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

type Node struct {
	Name     string
	Children map[string]*Node
	Hash     string
	IsFile   bool
}

func WriteTree(repoRoot string, index map[string]string) *Node {
	root := &Node{
		Name:     "root",
		Children: make(map[string]*Node),
		IsFile:   false,
	}

	for filePath, hash := range index {

		current := root
		parts := strings.Split(filePath, "/")

		for i, part := range parts {
			isLast := i == len(parts)-1

			if _, ok := current.Children[part]; !ok {
				node := &Node{
					Name:     part,
					Children: make(map[string]*Node),
					IsFile:   isLast,
					Hash:     "",
				}
				current.Children[part] = node
			}
			current = current.Children[part]
			if isLast {
				current.Hash = hash
			}
		}
	}

	return root
}

func ReadTree(repoRoot, location, treeHash string, headIndex *map[string]string) error {
	if treeHash == "" {
		return nil
	}
	_, _, content, err := ParseObject(repoRoot, treeHash)
	if err != nil {
		return err
	}

	for _, line := range strings.Split(content, "\n") {
		parts := strings.Split(line, " ")
		if len(parts) < 4 {
			continue
		}
		nextPath := ""
		if location != "" {
			nextPath = filepath.ToSlash(filepath.Join(location, parts[3]))
		} else {
			nextPath = parts[3]
		}
		if parts[1] == "blob" {
			(*headIndex)[nextPath] = parts[2]
		} else {
			err := ReadTree(repoRoot, nextPath, parts[2], headIndex)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func LoadCommitMap(repoRoot, commitHash string) (map[string]string, error) {
	headIndex := make(map[string]string)

	if commitHash == "" {
		return headIndex, nil
	}
	_, _, content, err := ParseObject(repoRoot, commitHash)
	if err != nil {
		return nil, err
	}

	treeHash := ""
	for _, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(line, "tree") {
			treeHash = strings.TrimPrefix(line, "tree ")
		}
	}
	err = ReadTree(repoRoot, "", treeHash, &headIndex)

	return headIndex, err
}

func LoadHeadMap(repoRoot string) (map[string]string, error) {
	headIndex := make(map[string]string)
	current, _, err := GetCurrentCommit(repoRoot)
	if err != nil {
		return nil, err
	}

	if current == "" {
		return headIndex, nil
	}

	return LoadCommitMap(repoRoot, current)
}

func (root *Node) HashTreeAndStore(repoRoot string) (string, error) {
	if root.IsFile {
		return root.Hash, nil
	}

	var buff bytes.Buffer
	var names []string

	for name := range root.Children {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		node := root.Children[name]
		hash, err := node.HashTreeAndStore(repoRoot)
		if err != nil {
			return "", err
		}
		mode := "100644"
		objType := "blob"
		if !node.IsFile {
			mode = "040000"
			objType = "tree"
		}

		entry := fmt.Sprintf("%s %s %s %s\n", mode, objType, hash, name)
		buff.WriteString(entry)
	}

	finalHash, err := StoreRawObject(repoRoot, buff.Bytes(), "tree")

	return finalHash, err
}

func ExpandTree(repoRoot, location, treeHash string) error {
	_, _, content, err := ParseObject(repoRoot, treeHash)
	if err != nil {
		return err
	}

	for _, line := range strings.Split(content, "\n") {
		parts := strings.Split(line, " ")
		if len(parts) < 4 {
			continue
		}
		objType := parts[1]
		objHash := parts[2]
		objName := parts[3]
		nextFileLoc := filepath.Join(location, objName)
		if objType == "tree" {
			err = os.MkdirAll(nextFileLoc, 0o755)
			if err != nil {
				return err
			}
			err = ExpandTree(repoRoot, nextFileLoc, objHash)
			if err != nil {
				return err
			}
		} else {
			err = ExpandFile(repoRoot, nextFileLoc, objHash)
			if err != nil {
				return err
			}
		}

	}

	return nil
}

func ClearTree(repoRoot string, prev, curr map[string]string) error {
	for file := range prev {
		if _, ok := curr[file]; !ok {
			fmt.Printf("removing %s\n", file)
			err := os.Remove(filepath.Join(repoRoot, file))
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func CheckUnstagedChanges(dir, index map[string]string) []string {
	changes := make([]string, 0)

	for file := range index {
		if _, ok := dir[file]; ok {
			if dir[file] != index[file] {
				changes = append(changes, file)
			}
		}
	}

	return changes
}

func GetLineChanges(new, old []string) ([]string, []string) {
	deleted := make([]string, 0)
	added := make([]string, 0)

	i, j := 0, 0
	m, n := len(new), len(old)
	for i < m && j < n {
		if new[i] == old[j] {
			i++
			j++
		} else {
			if slices.Contains(new, old[j]) {
				added = append(added, new[i])
				i++
			} else {
				deleted = append(deleted, old[j])
				j++
			}
		}
	}
	for i < m {
		added = append(added, new[i])
		i++
	}
	for j < n {
		deleted = append(deleted, old[j])
		j++
	}

	return deleted, added
}
