// Package safety protects work that exists only on this computer.
package safety

import (
	"fmt"

	"wtree/internal/git"
)

// CheckWorkIsSaved returns an error when removal would lose code that exists
// only on this computer. The user cannot skip this check.
func CheckWorkIsSaved(worktree git.Worktree) error {
	changedFiles, err := git.Run(worktree.Folder, "status", "--porcelain", "--untracked-files=no")
	if err != nil {
		return err
	}
	if changedFiles != "" {
		return fmt.Errorf("ada perubahan yang belum di-commit:\n%s", changedFiles)
	}

	// "@{upstream}" is the branch on GitHub that is paired with the local branch.
	_, err = git.Run(worktree.Folder, "rev-parse", "--verify", "@{upstream}")
	if err != nil {
		return fmt.Errorf("branch %s tidak punya pasangan di GitHub: %w", worktree.Branch, err)
	}

	// Leave out commits that are on any GitHub branch. After a merge of main,
	// the list would otherwise be full of commits that are already safe there.
	unpushedCommits, err := git.Run(worktree.Folder,
		"log", "--oneline", "HEAD", "--not", "--remotes="+git.RemoteName)
	if err != nil {
		return err
	}
	if unpushedCommits != "" {
		return fmt.Errorf("ada commit yang belum di-push:\n%s", unpushedCommits)
	}

	return nil
}
