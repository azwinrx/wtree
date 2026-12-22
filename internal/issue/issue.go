// Package issue connects issue numbers to branch names.
package issue

import (
	"regexp"
)

// issueNumberPattern accepts digits only and no leading zero.
var issueNumberPattern = regexp.MustCompile(`^[1-9][0-9]*$`)

// firstNumberPattern finds a full group of digits, so "162" is never read as "62".
var firstNumberPattern = regexp.MustCompile(`[0-9]+`)

// IsNumber reports whether text is a valid issue number.
func IsNumber(text string) bool {
	return issueNumberPattern.MatchString(text)
}

// FindBranches returns the branches that belong to an issue.
// Only the first number in the name counts, because the team puts the issue
// number first. In "feat/62-support-tls-13" the issue is 62, not 13.
func FindBranches(branches []string, issueNumber string) []string {
	var matchingBranches []string

	for _, branch := range branches {
		firstNumber := firstNumberPattern.FindString(branch)
		if firstNumber == issueNumber {
			matchingBranches = append(matchingBranches, branch)
		}
	}

	return matchingBranches
}
