package main

import (
	"fmt"
	"os"

	"barathsurya2004/gitgud/internal/core"
	"barathsurya2004/gitgud/pkg/repo"
)

func main() {
	cmd := os.Args
	// 0th element is the program name that is called and then the rest are the args
	method := cmd[1]

	repoRoot, _ := os.Getwd()

	switch method {
	case "init":
		HandleInit(repoRoot)
	case "add":
		HandleAdd(repoRoot, cmd[2:])
	default:
		fmt.Printf("Unknown command %s\n", method)
		os.Exit(1)
	}
}

func HandleInit(repoRoot string) {
	repo := repo.NewRepo(repoRoot)
	err := repo.Init()
	if err != nil {
		fmt.Printf("could not run init command : %v\n", err)
	}
}

func HandleAdd(repoRoot string, args []string) {
	for _, file := range args {
		_, err := core.HashAndStoreFile(repoRoot, file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error Occured %s\n", err)
		}

	}
}
