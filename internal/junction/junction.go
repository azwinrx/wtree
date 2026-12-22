// Package junction finds Windows junctions, which are links to other folders.
package junction

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"wtree/internal/folder"
)

// Link is a junction: a Windows link to another folder, for example a docs folder
// that is shared by every worktree.
type Link struct {
	LinkPath     string
	TargetFolder string
}

// Find returns every junction inside a worktree.
func Find(worktreeFolder string) ([]Link, error) {
	var junctions []Link

	// WalkDir does not enter a junction, so the real folder is never read.
	err := filepath.WalkDir(worktreeFolder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// Go reports a Windows junction as an "irregular" file.
		isIrregular := entry.Type()&fs.ModeIrregular != 0
		if !isIrregular {
			return nil
		}

		targetFolder, err := os.Readlink(path)
		if err != nil {
			return fmt.Errorf("jenis file tidak dikenal: %w", err)
		}

		junctions = append(junctions, Link{LinkPath: path, TargetFolder: targetFolder})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("gagal mencari junction di %s: %w", worktreeFolder, err)
	}

	return junctions, nil
}

// ContainsPath reports whether path is one of the junctions or is below one.
func ContainsPath(path string, junctions []Link) bool {
	for _, junction := range junctions {
		if folder.IsInside(path, junction.LinkPath) {
			return true
		}
	}
	return false
}
