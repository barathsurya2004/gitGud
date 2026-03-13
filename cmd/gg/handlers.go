package main

import (
	"fmt"
	"os"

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

	for _, file := range args {

		_, err := os.Stat(file)
		if err != nil {
			fmt.Printf("File does not exists TT: %s \n", file)
			continue

		}

		_, err = core.HashAndStoreFile(repoRoot, file)
		if err != nil {
			return fmt.Errorf("error occured in program : %v", err)
		}

	}
	return nil
}
