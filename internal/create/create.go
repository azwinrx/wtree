// Package create implements the "create" command.
package create

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"wtree/internal/git"
	"wtree/internal/issue"
)

// Worktrees creates one worktree for each issue number.
// A number that fails does not stop the numbers after it.
func Worktrees(currentFolder string, issueNumbers []string) error {
	worktrees, err := git.ListWorktrees(currentFolder)
	if err != nil {
		return fmt.Errorf("gagal membaca repo di %s: %w", currentFolder, err)
	}

	// Use the main folder even when wtree runs inside another worktree,
	// so that new worktrees always end up next to the main folder.
	mainFolder := worktrees[0].Folder
	fmt.Println("Repo:", mainFolder)

	// Without a fetch, git cannot make a worktree for a branch that was just
	// made on GitHub, because its commits are not on this computer yet.
	fmt.Println("Mengambil daftar branch terbaru dari GitHub...")
	_, err = git.Run(mainFolder, "fetch", git.RemoteName)
	if err != nil {
		return err
	}

	branches, err := git.ListRemoteBranches(mainFolder)
	if err != nil {
		return err
	}

	failedCount := 0
	for _, issueNumber := range issueNumbers {
		message, err := createWorktree(mainFolder, branches, issueNumber)
		if err != nil {
			failedCount++
			fmt.Printf("[%s] GAGAL: %v\n", issueNumber, err)
			continue
		}
		fmt.Printf("[%s] %s\n", issueNumber, message)
	}

	if failedCount > 0 {
		return fmt.Errorf("%d dari %d nomor gagal", failedCount, len(issueNumbers))
	}

	return nil
}

// createWorktree creates the worktree for one issue number.
// It returns a message that tells the user what happened.
func createWorktree(mainFolder string, branches []string, issueNumber string) (string, error) {
	matchingBranches := issue.FindBranches(branches, issueNumber)

	if len(matchingBranches) == 0 {
		return "", errors.New("branch tidak ditemukan di GitHub")
	}

	// Never guess between branches: the wrong one means work on the wrong task.
	if len(matchingBranches) > 1 {
		branchList := strings.Join(matchingBranches, "\n  - ")
		return "", fmt.Errorf("ada lebih dari satu branch yang cocok:\n  - %s", branchList)
	}

	branch := matchingBranches[0]

	// Read the list again for each number, because an earlier number in the
	// same command may have created this worktree.
	worktrees, err := git.ListWorktrees(mainFolder)
	if err != nil {
		return "", err
	}
	for _, worktree := range worktrees {
		if worktree.Branch == branch {
			return "Dilewati, worktree sudah ada: " + worktree.Folder, nil
		}
	}

	worktreeFolder := worktreeFolderForBranch(mainFolder, branch)

	_, err = os.Stat(worktreeFolder)
	if err == nil {
		return "", fmt.Errorf("folder sudah ada tapi bukan worktree branch ini: %s", worktreeFolder)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("gagal memeriksa folder %s: %w", worktreeFolder, err)
	}

	// The branch already exists on GitHub, so "-b" (make a new branch) is not used.
	// Git makes the local branch from origin when it does not exist yet.
	_, err = git.Run(mainFolder, "worktree", "add", worktreeFolder, branch)
	if err != nil {
		return "", err
	}

	return "Dibuat: " + worktreeFolder, nil
}

// worktreeFolderForBranch returns a folder next to the main folder.
// "feat/62-login" becomes "feat-62-login", because "/" would create a subfolder.
func worktreeFolderForBranch(mainFolder string, branch string) string {
	parentFolder := filepath.Dir(mainFolder)
	folderName := strings.ReplaceAll(branch, "/", "-")
	return filepath.Join(parentFolder, folderName)
}
