// Package git runs git commands and reads their output.
package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// Run runs one git command in the given folder and returns its output.
func Run(folder string, arguments ...string) (string, error) {
	// Arguments go to git as a list, not through a shell, so special
	// characters in a branch name can never run another command.
	command := exec.Command("git", arguments...)
	command.Dir = folder

	var output bytes.Buffer
	var errorOutput bytes.Buffer
	command.Stdout = &output
	command.Stderr = &errorOutput

	err := command.Run()
	if err != nil {
		commandText := strings.Join(arguments, " ")
		errorText := strings.TrimSpace(errorOutput.String())
		return "", fmt.Errorf("git %s gagal: %w\n%s", commandText, err, errorText)
	}

	return output.String(), nil
}
