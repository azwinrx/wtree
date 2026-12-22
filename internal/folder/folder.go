// Package folder compares folder paths.
package folder

import (
	"path/filepath"
)

// IsInside reports whether path is the folder itself or is below it.
func IsInside(path string, folder string) bool {
	relativePath, err := filepath.Rel(folder, path)
	if err != nil {
		// Rel fails when the paths are on different drives.
		return false
	}

	// IsLocal is false when the relative path starts with "..",
	// which means that path is outside the folder.
	return filepath.IsLocal(relativePath)
}
