package core

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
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
