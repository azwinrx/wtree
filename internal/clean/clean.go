// Package clean implements the "clean" command.
package clean

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"wtree/internal/folder"
	"wtree/internal/git"
	"wtree/internal/issue"
	"wtree/internal/junction"
	"wtree/internal/prompt"
	"wtree/internal/safety"
)

// Worktrees removes the worktree of each issue number.
// A number that fails does not stop the numbers after it.
// Branches and Docker containers are never touched.
func Worktrees(currentFolder string, issueNumbers []string, userInput io.Reader) error {
	worktrees, err := git.ListWorktrees(currentFolder)
	if err != nil {
		return fmt.Errorf("gagal membaca repo di %s: %w", currentFolder, err)
	}

	mainFolder := worktrees[0].Folder
	// The main folder is left out, so it can never be chosen for removal.
	removableWorktrees := worktrees[1:]
	fmt.Println("Repo:", mainFolder)

	// One reader for all questions, because a buffered reader may already
	// hold the answer to the next question.
	answerReader := bufio.NewReader(userInput)

	failedCount := 0
	for _, issueNumber := range issueNumbers {
		message, err := cleanWorktree(mainFolder, removableWorktrees, currentFolder, issueNumber, answerReader)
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

// cleanWorktree checks one worktree, asks the user, and then removes it.
// It returns a message that tells the user what happened.
func cleanWorktree(
	mainFolder string,
	removableWorktrees []git.Worktree,
	currentFolder string,
	issueNumber string,
	answerReader *bufio.Reader,
) (string, error) {
	worktree, err := findWorktreeByIssueNumber(removableWorktrees, issueNumber)
	if err != nil {
		return "", err
	}

	// Windows cannot delete a folder that a terminal is using.
	if folder.IsInside(currentFolder, worktree.Folder) {
		return "", errors.New("terminal ini sedang berada di dalam worktree tersebut, pindah folder dulu")
	}

	err = safety.CheckWorkIsSaved(worktree)
	if err != nil {
		return "", err
	}

	junctions, err := junction.Find(worktree.Folder)
	if err != nil {
		return "", err
	}

	untrackedFiles, err := listUntrackedFiles(worktree.Folder, junctions)
	if err != nil {
		return "", err
	}

	printRemovalPlan(worktree, junctions, untrackedFiles)
	isConfirmed, err := prompt.Confirm(answerReader, "Hapus worktree ini?")
	if err != nil {
		return "", err
	}
	if !isConfirmed {
		return "Dibatalkan, tidak ada yang dihapus", nil
	}

	err = removeWorktree(mainFolder, worktree, junctions, untrackedFiles)
	if err != nil {
		return "", err
	}

	return "Dihapus: " + worktree.Folder, nil
}

// findWorktreeByIssueNumber returns the only worktree that belongs to an issue.
func findWorktreeByIssueNumber(worktrees []git.Worktree, issueNumber string) (git.Worktree, error) {
	var branches []string
	for _, worktree := range worktrees {
		branches = append(branches, worktree.Branch)
	}

	matchingBranches := issue.FindBranches(branches, issueNumber)
	if len(matchingBranches) == 0 {
		return git.Worktree{}, errors.New("worktree tidak ditemukan")
	}

	// Never guess: the wrong choice deletes the wrong folder.
	if len(matchingBranches) > 1 {
		branchList := strings.Join(matchingBranches, "\n  - ")
		return git.Worktree{}, fmt.Errorf("ada lebih dari satu worktree yang cocok:\n  - %s", branchList)
	}

	for _, worktree := range worktrees {
		if worktree.Branch == matchingBranches[0] {
			return worktree, nil
		}
	}

	return git.Worktree{}, errors.New("worktree tidak ditemukan")
}
