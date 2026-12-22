package clean

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"wtree/internal/create"
	"wtree/internal/testrepo"
)

// createTestWorktree returns the main folder and a worktree for issue 62.
func createTestWorktree(t *testing.T) (string, string) {
	t.Helper()

	mainFolder := testrepo.Create(t)
	err := create.Worktrees(mainFolder, []string{"62"})
	if err != nil {
		t.Fatal(err)
	}

	worktreeFolder := filepath.Join(filepath.Dir(mainFolder), "feat-62-login")
	return mainFolder, worktreeFolder
}

func writeTestFile(t *testing.T, path string) {
	t.Helper()
	err := os.WriteFile(path, []byte("test"), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}

func commitAll(t *testing.T, folder string) {
	t.Helper()
	testrepo.MustRunGit(t, folder, "add", ".")
	testrepo.MustRunGit(t, folder,
		"-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false",
		"commit", "-m", "test commit")
}

func TestCleanRemovesWorktreeAndKeepsBranch(t *testing.T) {
	mainFolder, worktreeFolder := createTestWorktree(t)
	writeTestFile(t, filepath.Join(worktreeFolder, "pr notes.md"))

	err := Worktrees(mainFolder, []string{"62"}, strings.NewReader("y\n"))
	if err != nil {
		t.Fatal(err)
	}

	testrepo.AssertRemoved(t, worktreeFolder)
	testrepo.MustRunGit(t, mainFolder, "rev-parse", "--verify", "refs/heads/"+testrepo.Branch)
	testrepo.MustRunGit(t, mainFolder, "rev-parse", "--verify", "refs/remotes/origin/"+testrepo.Branch)
}

func TestCleanKeepsEverythingWithoutConfirmation(t *testing.T) {
	mainFolder, worktreeFolder := createTestWorktree(t)
	untrackedFile := filepath.Join(worktreeFolder, "pr.md")
	writeTestFile(t, untrackedFile)

	// Enter, "n", and closed input must all mean no.
	answers := []string{"\n", "n\n", ""}
	for _, answer := range answers {
		err := Worktrees(mainFolder, []string{"62"}, strings.NewReader(answer))
		if err != nil {
			t.Fatal(err)
		}
		testrepo.AssertExists(t, untrackedFile)
	}
}

func TestCleanRefusesUnsavedWork(t *testing.T) {
	testCases := []struct {
		name    string
		prepare func(t *testing.T, worktreeFolder string)
	}{
		{"change that is not committed", func(t *testing.T, worktreeFolder string) {
			writeTestFile(t, filepath.Join(worktreeFolder, "code.go"))
			testrepo.MustRunGit(t, worktreeFolder, "add", "code.go")
		}},
		{"commit that is not pushed", func(t *testing.T, worktreeFolder string) {
			writeTestFile(t, filepath.Join(worktreeFolder, "code.go"))
			commitAll(t, worktreeFolder)
		}},
		{"branch without a pair on GitHub", func(t *testing.T, worktreeFolder string) {
			testrepo.MustRunGit(t, worktreeFolder, "branch", "--unset-upstream")
		}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			mainFolder, worktreeFolder := createTestWorktree(t)
			testCase.prepare(t, worktreeFolder)

			err := Worktrees(mainFolder, []string{"62"}, strings.NewReader("y\n"))
			if err == nil {
				t.Error("unsaved work should return an error")
			}
			testrepo.AssertExists(t, worktreeFolder)
		})
	}
}

func TestCleanRefusesFromInsideWorktree(t *testing.T) {
	_, worktreeFolder := createTestWorktree(t)

	err := Worktrees(worktreeFolder, []string{"62"}, strings.NewReader("y\n"))
	if err == nil {
		t.Error("cleaning the current folder should return an error")
	}
	testrepo.AssertExists(t, worktreeFolder)
}

func TestCleanNeverSelectsMainFolder(t *testing.T) {
	mainFolder := testrepo.Create(t)
	testrepo.MustRunGit(t, mainFolder, "fetch", "origin")
	testrepo.MustRunGit(t, mainFolder, "switch", testrepo.Branch)

	err := Worktrees(filepath.Dir(mainFolder), []string{"62"}, strings.NewReader("y\n"))
	if err == nil {
		t.Error("a folder outside the repository should return an error")
	}

	err = Worktrees(mainFolder, []string{"62"}, strings.NewReader("y\n"))
	if err == nil || !strings.Contains(err.Error(), "1 dari 1") {
		t.Errorf("the main folder should not be found as a worktree, got: %v", err)
	}
	testrepo.AssertExists(t, mainFolder)
}

func TestCleanKeepsFilesBehindJunction(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("junctions exist only on Windows")
	}

	testCases := []struct {
		name      string
		isIgnored bool
	}{
		{"ignored junction", true},
		{"junction that is not ignored", false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			mainFolder, worktreeFolder := createTestWorktree(t)

			sharedFolder := filepath.Join(filepath.Dir(mainFolder), "shared")
			err := os.Mkdir(sharedFolder, 0o755)
			if err != nil {
				t.Fatal(err)
			}
			sharedFile := filepath.Join(sharedFolder, "important.md")
			writeTestFile(t, sharedFile)

			if testCase.isIgnored {
				excludeFile := filepath.Join(mainFolder, ".git", "info", "exclude")
				err = os.WriteFile(excludeFile, []byte("private\n"), 0o600)
				if err != nil {
					t.Fatal(err)
				}
			}

			linkPath := filepath.Join(worktreeFolder, "private")
			output, err := exec.Command("cmd", "/c", "mklink", "/J", linkPath, sharedFolder).CombinedOutput()
			if err != nil {
				t.Fatalf("mklink failed: %v\n%s", err, output)
			}

			err = Worktrees(mainFolder, []string{"62"}, strings.NewReader("y\n"))
			if err != nil {
				t.Fatal(err)
			}

			testrepo.AssertRemoved(t, worktreeFolder)
			testrepo.AssertExists(t, sharedFile)
		})
	}
}
