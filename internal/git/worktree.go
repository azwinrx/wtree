package git

import (
	"errors"
	"path/filepath"
	"strings"
)

// Worktree is one entry of "git worktree list".
type Worktree struct {
	Folder string
	// Branch is empty when the worktree is not on a branch (detached HEAD).
	Branch string
}

// ListWorktrees returns every worktree of the repository that contains folder.
// Git always lists the main folder first.
func ListWorktrees(folder string) ([]Worktree, error) {
	// "--porcelain" is the output format that git keeps stable for programs.
	output, err := Run(folder, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}

	worktrees := parseWorktrees(output)
	if len(worktrees) == 0 {
		return nil, errors.New("git tidak mengembalikan satu pun worktree")
	}

	return worktrees, nil
}

// parseWorktrees reads the output of "git worktree list --porcelain".
// Each worktree starts with a "worktree <folder>" line, and a
// "branch refs/heads/<name>" line follows when it is on a branch.
func parseWorktrees(output string) []Worktree {
	const folderPrefix = "worktree "
	const branchPrefix = "branch refs/heads/"

	var worktrees []Worktree

	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, folderPrefix) {
			gitFolder := strings.TrimPrefix(line, folderPrefix)
			// Git prints "/" on Windows, so convert it to the system separator.
			systemFolder := filepath.FromSlash(gitFolder)
			worktrees = append(worktrees, Worktree{Folder: systemFolder})
			continue
		}

		if strings.HasPrefix(line, branchPrefix) && len(worktrees) > 0 {
			lastIndex := len(worktrees) - 1
			worktrees[lastIndex].Branch = strings.TrimPrefix(line, branchPrefix)
		}
	}

	return worktrees
}
