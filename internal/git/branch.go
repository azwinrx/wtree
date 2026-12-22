package git

import (
	"strings"
)

// RemoteName is the remote that holds the branches created on GitHub.
const RemoteName = "origin"

// ListRemoteBranches returns the branch names on origin, without "refs/heads/".
func ListRemoteBranches(repoFolder string) ([]string, error) {
	const branchPrefix = "refs/heads/"

	// Ask GitHub directly. The local "origin/..." records are not reliable here,
	// because "git fetch" keeps the record of a branch that was deleted on GitHub.
	output, err := Run(repoFolder, "ls-remote", "--heads", RemoteName)
	if err != nil {
		return nil, err
	}

	var branches []string
	for _, line := range strings.Split(output, "\n") {
		// Each line is "<commit id><tab>refs/heads/<branch name>".
		_, reference, hasReference := strings.Cut(line, "\t")
		if !hasReference {
			continue
		}

		reference = strings.TrimSpace(reference)
		branch := strings.TrimPrefix(reference, branchPrefix)
		branches = append(branches, branch)
	}

	return branches, nil
}
