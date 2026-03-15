package core

import (
	"bytes"
	"fmt"
	"time"
)

func CreateCommit(repoRoot, treeHash, message string) (string, error) {
	author := "Barath <barathsurya2004@gmail.com>"
	commiter := "Barath <barathsurya2004@gmail.com>"
	time := time.Now().Unix()

	var buff bytes.Buffer

	fmt.Fprintf(&buff, "tree %s\n", treeHash)
	fmt.Fprintf(&buff, "author %s %d\n", author, time)
	fmt.Fprintf(&buff, "commiter %s %d\n\n", commiter, time)
	fmt.Fprintf(&buff, "%s\n", message)

	return StoreRawObject(repoRoot, buff.Bytes(), "commit")
}
