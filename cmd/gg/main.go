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
	case "cat-file":
		if len(os.Args) < 3 {
			return fmt.Errorf("provide a hash")
		}
		content, err := core.CatFile(repoRoot, cmd[2])
		if err != nil {
			return err
		}
		fmt.Println(content)
	case "log":
		err := HandleLog(repoRoot, "")
		if err != nil {
			return err
		}

	case "checkout":
		err := HandleCheckout(repoRoot, cmd[2])
		if err != nil {
			return err
		}
	case "status":
		err := HandleStatus(repoRoot)
		if err != nil {
			return err
		}
	case "branch":
		if len(cmd) < 3 {
			return fmt.Errorf("provide <args for branch name>")
		}
		err := HandleBranch(repoRoot, cmd[2])
		if err != nil {
			return err
		}
	case "reset":
		err := HandleReset(repoRoot)
		if err != nil {
			return err
		}
	case "switch":
		if len(cmd) < 3 {
			return fmt.Errorf("provide <args for branch name>")
		}
		err := HandleSwitch(repoRoot, cmd[2])
		if err != nil {
			return err
		}

	case "diff":
		HandleDiff(repoRoot)

	default:
		err := fmt.Errorf("unknown Command : %s", method)
		return err
	}
	return nil
}
