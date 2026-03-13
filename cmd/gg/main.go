package main

import (
	"errors"
	"fmt"
	"os"

	"barathsurya2004/gitgud/internal/core"
	"barathsurya2004/gitgud/pkg/repo"
)

func main() {
	cmd := os.Args

	err := Run(cmd)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func Run(cmd []string) error {
	if len(cmd) < 2 {
		err := errors.New("usage : gg <command> [<args>]")
		return err
	}

	// 0th element is the program name that is called and then the rest are the args
	method := cmd[1]

	repoRoot, _ := os.Getwd()

	switch method {
	case "init":
		err := HandleInit(repoRoot)
		if err != nil {
			return err
		}
	case "add":
		err := HandleAdd(repoRoot, cmd[2:])
		if err != nil {
			return err
		}
	default:
		err := fmt.Errorf("unknown Command : %s", method)
		return err
	}
	return nil
}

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
