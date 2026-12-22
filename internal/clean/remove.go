package clean

import (
	"fmt"
	"os"

	"wtree/internal/git"
	"wtree/internal/junction"
)

// removeWorktree deletes only what printRemovalPlan showed to the user.
func removeWorktree(mainFolder string, worktree git.Worktree, junctions []junction.Link, untrackedFiles []string) error {
	// Junctions go first, so no later step can reach the real folder.
	// os.Remove deletes the link only. os.RemoveAll is not used on purpose,
	// because it would also delete a normal folder with all its files.
	for _, junction := range junctions {
		err := os.Remove(junction.LinkPath)
		if err != nil {
			return fmt.Errorf("gagal melepas junction: %w", err)
		}
	}

	for _, untrackedFile := range untrackedFiles {
		err := os.Remove(untrackedFile)
		if err != nil {
			return fmt.Errorf("gagal menghapus file untracked: %w", err)
		}
	}

	// Without "--force", git refuses when a new change appeared after the checks.
	_, err := git.Run(mainFolder, "worktree", "remove", worktree.Folder)
	if err != nil {
		// Git can remove its own record and still leave the folder behind
		// when another program is using it.
		return fmt.Errorf("%w\nTutup terminal atau editor yang memakai folder ini. "+
			"Kalau worktree sudah hilang dari \"git worktree list\", hapus sisa foldernya secara manual: %s",
			err, worktree.Folder)
	}

	return nil
}
