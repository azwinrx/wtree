package create

import (
	"os"
	"path/filepath"
	"testing"

	"wtree/internal/git"
	"wtree/internal/testrepo"
)

func assertWorktreeOnTestBranch(t *testing.T, worktreeFolder string) {
	t.Helper()

	output, err := git.Run(worktreeFolder, "branch", "--show-current")
	if err != nil {
		t.Fatal(err)
	}
	if output != testrepo.Branch+"\n" {
		t.Errorf("worktree is on branch %q, expected %q", output, testrepo.Branch)
	}
}

func TestCreateWorktreesNextToMainFolder(t *testing.T) {
	mainFolder := testrepo.Create(t)
	subfolder := filepath.Join(mainFolder, "api")
	err := os.Mkdir(subfolder, 0o755)
	if err != nil {
		t.Fatal(err)
	}

	err = Worktrees(subfolder, []string{"62"})
	if err != nil {
		t.Fatal(err)
	}

	worktreeFolder := filepath.Join(filepath.Dir(mainFolder), "feat-62-login")
	assertWorktreeOnTestBranch(t, worktreeFolder)

	// Running it again from inside the new worktree must skip, not fail.
	err = Worktrees(worktreeFolder, []string{"62"})
	if err != nil {
		t.Errorf("second run should skip the existing worktree: %v", err)
	}
}

func TestCreateWorktreesContinuesAfterFailure(t *testing.T) {
	mainFolder := testrepo.Create(t)

	err := Worktrees(mainFolder, []string{"999", "62"})
	if err == nil {
		t.Error("an unknown issue number should return an error")
	}

	worktreeFolder := filepath.Join(filepath.Dir(mainFolder), "feat-62-login")
	assertWorktreeOnTestBranch(t, worktreeFolder)
}

func TestCreateWorktreesKeepsExistingFolder(t *testing.T) {
	mainFolder := testrepo.Create(t)
	existingFolder := filepath.Join(filepath.Dir(mainFolder), "feat-62-login")
	err := os.Mkdir(existingFolder, 0o755)
	if err != nil {
		t.Fatal(err)
	}

	err = Worktrees(mainFolder, []string{"62"})
	if err == nil {
		t.Error("an existing folder should return an error")
	}
}

func TestCreateWorktreesOutsideRepo(t *testing.T) {
	err := Worktrees(t.TempDir(), []string{"62"})
	if err == nil {
		t.Error("a folder outside a git repository should return an error")
	}
}

func TestCreateWorktreesRefusesBranchDeletedOnGitHub(t *testing.T) {
	// The branch was fetched and used before, so git still has a local branch
	// and an old "origin/..." record of it after the removal on the remote.
	mainFolder := testrepo.Create(t)
	err := Worktrees(mainFolder, []string{"62"})
	if err != nil {
		t.Fatal(err)
	}

	worktreeFolder := filepath.Join(filepath.Dir(mainFolder), "feat-62-login")
	testrepo.MustRunGit(t, mainFolder, "worktree", "remove", worktreeFolder)

	remoteFolder := filepath.Join(filepath.Dir(mainFolder), "remote")
	testrepo.MustRunGit(t, remoteFolder, "branch", "-D", testrepo.Branch)

	err = Worktrees(mainFolder, []string{"62"})
	if err == nil {
		t.Error("a branch that was deleted on GitHub should return an error")
	}
	testrepo.AssertRemoved(t, worktreeFolder)
}
