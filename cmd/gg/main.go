package main

import (
	"errors"
	"fmt"
	"os"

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

	repoRoot, err := repo.FindRootRepo()
	if err != nil && method != "init" {
		return err
	}

	switch method {
	case "init":
		cwd, _ := os.Getwd()
		err := HandleInit(cwd)
		if err != nil {
			return err
		}
	case "add":
		err := HandleAdd(repoRoot, cmd[2:])
		if err != nil {
			return err
		}
	case "rm":
		err := HandleRemove(repoRoot, cmd[2:])
		if err != nil {
			return err
		}
	case "commit":
		err := HandleCommit(repoRoot, cmd[2])
		if err != nil {
			return err
		}
	default:
		err := fmt.Errorf("unknown Command : %s", method)
		return err
	}
	return nil
}
