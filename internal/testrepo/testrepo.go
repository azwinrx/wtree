// Package testrepo makes temporary git repositories. Only tests use it.
package testrepo

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"wtree/internal/git"
)

// Branch is a branch for issue 62 that every test repository has.
const Branch = "feat/62-login"

// MustRunGit runs git and stops the test when the command fails.
func MustRunGit(t *testing.T, folder string, arguments ...string) {
	t.Helper()
	_, err := git.Run(folder, arguments...)
	if err != nil {
		t.Fatal(err)
	}
}

// Create makes a temporary "GitHub" repository and a clone of it.
// Branch exists only on the remote, like a branch just made on GitHub.
func Create(t *testing.T) string {
	t.Helper()

	rootFolder := t.TempDir()
	remoteFolder := filepath.Join(rootFolder, "remote")
	mainFolder := filepath.Join(rootFolder, "app")

	MustRunGit(t, rootFolder, "init", "-b", "main", remoteFolder)
	MustRunGit(t, remoteFolder,
		"-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false",
		"commit", "--allow-empty", "-m", "first commit")
	MustRunGit(t, rootFolder, "clone", remoteFolder, mainFolder)

	// Created after the clone, so the test also proves that wtree fetches.
	MustRunGit(t, remoteFolder, "branch", Branch)

	return mainFolder
}

// AssertExists reports a test error when path does not exist.
func AssertExists(t *testing.T, path string) {
	t.Helper()
	_, err := os.Stat(path)
	if err != nil {
		t.Errorf("%s should still exist: %v", path, err)
	}
}

// AssertRemoved reports a test error when path still exists.
func AssertRemoved(t *testing.T, path string) {
	t.Helper()
	_, err := os.Lstat(path)
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("%s should be removed, got error: %v", path, err)
	}
}
