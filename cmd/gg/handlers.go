package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"barathsurya2004/gitgud/internal/core"
	"barathsurya2004/gitgud/pkg/repo"
)

func HandleInit(repoRoot string) error {
	repo := repo.NewRepo(repoRoot)
	err := repo.Init()
	if err != nil {
		return fmt.Errorf("could not run init command : %v", err)
	}
	return nil
}

func HandleAdd(repoRoot string, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("nothing as been added TT")
	}

	index, err := core.LoadIndex(repoRoot)
	if err != nil {
		return fmt.Errorf("error while opening index file :%v", err)
	}

	absRepoRoot, _ := filepath.Abs(repoRoot)

	for _, file := range args {

		_, err := os.Stat(file)
		if err != nil {
			fmt.Printf("File does not exists TT: %s \n", file)
			continue
		}
		absFile, _ := filepath.Abs(file)

		hash, err := core.HashAndStoreFile(absRepoRoot, absFile)
		if err != nil {
			return fmt.Errorf("error occured in program : %v", err)
		}

		relFile, err := filepath.Rel(absRepoRoot, absFile)
		if err != nil {
			return err
		}

		index[relFile] = hash

	}

	err = core.SaveIndex(repoRoot, index)
	if err != nil {
		return fmt.Errorf("failed to finalise the index file :%v", err)
	}
	return nil
}

func HandleRemove(repoRoot string, files []string) error {
	absRoot, _ := filepath.Abs(repoRoot)
	if len(files) == 0 {
		return fmt.Errorf("nothing to remove in gg TT")
	}

	index, err := core.LoadIndex(repoRoot)
	if err != nil {
		return err
	}
	for _, filePath := range files {
		absFile, err := filepath.Abs(filePath)
		if err != nil {
			fmt.Printf("No files with name : %s", filePath)
		}

		fileRel, _ := filepath.Rel(absRoot, absFile)
		if _, ok := index[fileRel]; !ok {
			fmt.Printf("fatal: path %s did not match any file\n", filePath)
			continue
		}

		delete(index, fileRel)
	}

	err = core.SaveIndex(repoRoot, index)

	return err
}

func HandleCommit(repoRoot, message string) error {
	index, err := core.LoadIndex(repoRoot)
	if err != nil {
		return err
	}

	if len(index) == 0 {
		return fmt.Errorf("there is nothing to commit (stage files/folders to commit)")
	}

	root := core.WriteTree(repoRoot, index)

	rootHashed, err := root.HashTreeAndStore(repoRoot)
	if err != nil {
		return err
	}

	fmt.Printf("Created tree with Hash :%s\n", rootHashed)

	parentHash, ref, err := core.GetCurrentCommit(repoRoot)
	if err != nil {
		return err
	}

	commitHash, err := core.CreateCommit(repoRoot, rootHashed, parentHash, message)
	if err != nil {
		return err
	}

	err = core.SetCurrentCommit(repoRoot, commitHash, ref)
	if err != nil {
		return err
	}

	fmt.Printf("Created commit with hash :%s\n", commitHash)
	err = core.SaveIndex(repoRoot, make(map[string]string))

	return err
}

func HandleLog(repoRoot, current string) error {
	if current == "" {
		cur, _, err := core.GetCurrentCommit(repoRoot)
		if err != nil || cur == "" {
			return fmt.Errorf("didnt find currnet commit :%v", err)
		}
		current = cur
	}
	parent := ""
	msg := ""
	foundAuthor := ""

	for current != "" {
		content, err := core.CatFile(repoRoot, current)
		if err != nil {
			return nil
		}

		linesList := strings.Split(content, "\n")

		for _, line := range linesList {
			if strings.HasPrefix(line, "parent") {
				parent = strings.TrimPrefix(line, "parent ")
			}
			if strings.HasPrefix(line, "message") {
				msg = strings.TrimPrefix(line, "message ")
			}
			if strings.HasPrefix(line, "author") {
				foundAuthor = strings.TrimPrefix(line, "author ")
			}
		}

		fmt.Println("commit :", current, "\nparent: ", parent, "\nmessage : ", msg, "\nauthor: ", foundAuthor)
		fmt.Println("")

		current = parent
		parent = ""

	}
	return nil
}

func HandleCheckout(repoRoot, commitHash string) error {
	_, _, commitDetes, err := core.ParseObject(repoRoot, commitHash)
	if err != nil {
		return err
	}

	treeHash := ""
	for _, line := range strings.Split(commitDetes, "\n") {
		if strings.HasPrefix(line, "tree") {
			treeHash = strings.TrimPrefix(line, "tree ")
		}
	}

	return core.ExpandTree(repoRoot, repoRoot, treeHash)
}
