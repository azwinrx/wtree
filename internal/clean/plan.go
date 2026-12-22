package clean

import (
	"fmt"

	"wtree/internal/git"
	"wtree/internal/junction"
)

// printRemovalPlan shows everything that a "y" answer will remove.
func printRemovalPlan(worktree git.Worktree, junctions []junction.Link, untrackedFiles []string) {
	fmt.Println()
	fmt.Println("Worktree :", worktree.Folder)
	fmt.Println("Branch   :", worktree.Branch, "(tidak dihapus)")

	if len(junctions) > 0 {
		fmt.Println("Junction yang dilepas (isi folder asli tidak dihapus):")
		for _, junction := range junctions {
			fmt.Printf("  - %s -> %s\n", junction.LinkPath, junction.TargetFolder)
		}
	}

	if len(untrackedFiles) > 0 {
		fmt.Println("File untracked yang ikut DIHAPUS PERMANEN:")
		for _, untrackedFile := range untrackedFiles {
			fmt.Println("  -", untrackedFile)
		}
	}

	fmt.Println("File yang di-ignore git (misalnya .env dan vendor) juga ikut terhapus.")
}
