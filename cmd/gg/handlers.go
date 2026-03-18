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
		err = os.Remove(absFile)
		if err != nil {
			fmt.Printf("fatal: path %s did not match any file\n", filePath)
			continue
		}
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

	fmt.Printf("Created commit with hash :%s\n", commitHash)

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

	cur, err := core.LoadIndex(repoRoot)
	if err != nil {
		return err
	}
	next, err := core.LoadCommitMap(repoRoot, commitHash)
	if err != nil {
		return err
	}

	err = core.ClearTree(repoRoot, cur, next)
	if err != nil {
		return err
	}
	err = core.SaveIndex(repoRoot, next)
	if err != nil {
		return err
	}

	return core.ExpandTree(repoRoot, repoRoot, treeHash)
}

func HandleStatus(repoRoot string) error {
	index, err := core.LoadIndex(repoRoot)
	if err != nil {
		return err
	}
	_, ref, err := core.GetCurrentCommit(repoRoot)
	if err != nil {
		return err
	}
	head, err := core.LoadHeadMap(repoRoot)
	if err != nil {
		return err
	}
	dir, err := core.LoadDirMap(repoRoot)
	if err != nil {
		return err
	}
	filesAddedStage := make([]string, 0)
	filesChangedStage := make([]string, 0)
	filesDeletedStage := make([]string, 0)

	filesChangedUnStage := make([]string, 0)
	filesDeletedUnStage := make([]string, 0)
	filesUntracked := make([]string, 0)
	// changes to committed (index vs HEAD)
	for file := range index {
		if _, ok := head[file]; !ok {
			filesAddedStage = append(filesAddedStage, file)
		} else {
			if head[file] != index[file] {
				filesChangedStage = append(filesChangedStage, file)
			}
		}
	}

	for file := range head {
		if _, ok := index[file]; !ok {
			filesDeletedStage = append(filesDeletedStage, file)
		}
	}

	// changes not staged (index vs dir)
	for file := range index {
		if _, ok := dir[file]; !ok {
			filesDeletedUnStage = append(filesDeletedUnStage, file)
		} else {
			if dir[file] != index[file] {
				filesChangedUnStage = append(filesChangedUnStage, file)
			}
		}
	}
	// untracked files (dir vs index)
	for file := range dir {
		if _, ok := index[file]; !ok {
			filesUntracked = append(filesUntracked, file)
		}
	}

	PrintStatus(filesAddedStage, filesChangedStage, filesDeletedStage, filesChangedUnStage, filesDeletedUnStage, filesUntracked, ref)

	return nil
}

func PrintStatus(stagedAdded, stagedChanged, stagedDeleted, unstagedChanged, unstagedDeleted, untracked []string, ref string) {
	fmt.Printf("On %s%s%s Branch\n\n", core.ColorGreen, ref, core.ColorReset)

	if len(stagedAdded) > 0 || len(stagedChanged) > 0 || len(stagedDeleted) > 0 {
		fmt.Println("Changes to be committed:")
		fmt.Println("  (use \"gg restore --staged <file>...\" to unstage)")
		for _, f := range stagedAdded {
			fmt.Printf("\t%snew file:   %s%s\n", core.ColorGreen, f, core.ColorReset)
		}
		for _, f := range stagedChanged {
			fmt.Printf("\t%smodified:   %s%s\n", core.ColorGreen, f, core.ColorReset)
		}
		for _, f := range stagedDeleted {
			fmt.Printf("\t%sdeleted:    %s%s\n", core.ColorGreen, f, core.ColorReset)
		}
		fmt.Println("")
	}

	if len(unstagedChanged) > 0 || len(unstagedDeleted) > 0 {
		fmt.Println("Changes not staged for commit:")
		fmt.Println("  (use \"gg add <file>...\" to update what will be committed)")
		for _, f := range unstagedChanged {
			fmt.Printf("\t%smodified:   %s%s\n", core.ColorRed, f, core.ColorReset)
		}
		for _, f := range unstagedDeleted {
			fmt.Printf("\t%sdeleted:    %s%s\n", core.ColorRed, f, core.ColorReset)
		}
		fmt.Println("")
	}

	// No need to print out the untracked files
	// if len(untracked) > 0 {
	// 	fmt.Println("Untracked files:")
	// 	fmt.Println("  (use \"gg add <file>...\" to include in what will be committed)")
	// 	for _, f := range untracked {
	// 		fmt.Printf("\t%s%s%s\n", core.ColorRed, f, core.ColorReset)
	// 	}
	// 	fmt.Println("")
	// }

	if len(stagedAdded)+len(stagedChanged)+len(stagedDeleted)+len(unstagedChanged)+len(unstagedDeleted)+len(untracked) == 0 {
		fmt.Println("nothing to commit, working tree clean")
	}
}

func HandleBranch(repoRoot, branchName string) error {
	current, _, err := core.GetCurrentCommit(repoRoot)
	if err != nil {
		return err
	}

	if current == "" {
		return fmt.Errorf("no commit to branch from")
	}

	_, err = os.Stat(filepath.Join(repoRoot, ".gg", "refs", "heads", branchName))
	if err == nil {
		return fmt.Errorf("%s branch already exists", branchName)
	}

	file, err := os.Create(filepath.Join(repoRoot, ".gg", "refs", "heads", branchName))
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.WriteString(current)
	if err != nil {
		return fmt.Errorf("cant branch <cant create commit branch>")
	}

	return nil
}

func HandleReset(repoRoot string) error {
	current, _, err := core.GetCurrentCommit(repoRoot)
	if err != nil {
		return err
	}
	return HandleCheckout(repoRoot, current)
}

func HandleSwitch(repoRoot, branchName string) error {
	_, ref, err := core.GetCurrentCommit(repoRoot)
	if err != nil {
		return err
	}
	if ref == branchName {
		return fmt.Errorf("already in the branch %s", ref)
	}

	branchPath := filepath.Join(repoRoot, ".gg", "refs", "heads", branchName)

	_, err = os.Stat(branchPath)
	if err != nil {
		return fmt.Errorf("there is no branch %s", branchName)
	}
	fileContent, err := os.ReadFile(branchPath)
	if err != nil {
		return fmt.Errorf("branch file corrupted")
	}

	cur, err := core.LoadIndex(repoRoot)
	if err != nil {
		return err
	}

	dir, err := core.LoadDirMap(repoRoot)
	if err != nil {
		return err
	}

	changes := core.CheckUnstagedChanges(dir, cur)
	if len(changes) > 0 {
		fmt.Println("There are unstaged changes in your files")
		for _, file := range changes {
			fmt.Printf("\t\t%s%s%s\n", core.ColorRed, file, core.ColorReset)
		}
		return nil
	}

	switchingBranch := string(fileContent)
	err = core.SetCurrentCommit(repoRoot, switchingBranch, branchName)
	if err != nil {
		return err
	}

	return HandleCheckout(repoRoot, switchingBranch)
}

func HandleDiff(repoRoot string) error {
	dir, err := core.LoadDirMap(repoRoot)
	if err != nil {
		return err
	}

	index, err := core.LoadIndex(repoRoot)
	if err != nil {
		return err
	}

	filesChanged := make([]string, 0)

	for file := range index {
		if _, ok := dir[file]; !ok {
			filesChanged = append(filesChanged, file)
		} else {
			if dir[file] != index[file] {
				filesChanged = append(filesChanged, file)
			}
		}
	}

	for _, filePath := range filesChanged {

		newFile, err := os.ReadFile(filepath.Join(repoRoot, filePath))
		if err != nil {
			newFile = []byte("")
		}
		_, _, oldContent, err := core.ParseObject(repoRoot, index[filePath])
		if err != nil {
			oldContent = ""
		}

		deleted, added := HelperDiff(oldContent, string(newFile))
		fmt.Printf("%s\n", filePath)
		for _, line := range deleted {
			fmt.Printf("\t\t%s- %s%s\n", core.ColorRed, line, core.ColorReset)
		}
		for _, line := range added {
			fmt.Printf("\t\t%s+ %s%s\n", core.ColorGreen, line, core.ColorReset)
		}

	}

	return nil
}

func HelperDiff(oldContent, newContent string) ([]string, []string) {
	old := strings.Split(oldContent, "\n")
	new1 := strings.Split(newContent, "\n")

	return core.GetLineChanges(new1, old)
}
