package clean

import (
	"path/filepath"
	"strings"

	"wtree/internal/git"
	"wtree/internal/junction"
)

// listUntrackedFiles returns the full paths of files that git does not track.
// Ignored files are not included.
func listUntrackedFiles(worktreeFolder string, junctions []junction.Link) ([]string, error) {
	// "-z" separates names with a zero byte, so names with spaces or
	// special characters stay exactly as they are on disk.
	output, err := git.Run(worktreeFolder, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}

	var untrackedFiles []string
	for _, relativePath := range strings.Split(output, "\x00") {
		if relativePath == "" {
			continue
		}

		fullPath := filepath.Join(worktreeFolder, filepath.FromSlash(relativePath))

		// Git can look through a junction. Those files belong to the real
		// folder, so they must never be on the list of files to delete.
		if junction.ContainsPath(fullPath, junctions) {
			continue
		}

		untrackedFiles = append(untrackedFiles, fullPath)
	}

	return untrackedFiles, nil
}
