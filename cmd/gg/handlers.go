package main

import (
	"fmt"
	"os"
	"path/filepath"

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
