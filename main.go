// Command wtree creates and removes git worktrees for issue numbers.
// It works on the repository of the folder where it is run.
package main

import (
	"fmt"
	"os"

	"wtree/internal/clean"
	"wtree/internal/create"
	"wtree/internal/issue"
)

const usageText = `Cara pakai:
  wtree create <nomor> [nomor...]
  wtree clean <nomor> [nomor...]

Contoh:
  wtree create 62 63
  wtree clean 62`

func main() {
	err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

// run reads the command name and passes the issue numbers to that command.
func run(arguments []string) error {
	// A command name and at least one issue number are required.
	if len(arguments) < 2 {
		return fmt.Errorf("perintah atau nomor belum diisi\n\n%s", usageText)
	}

	commandName := arguments[0]
	issueNumbers := arguments[1:]

	for _, issueNumber := range issueNumbers {
		if !issue.IsNumber(issueNumber) {
			return fmt.Errorf("%q bukan nomor issue yang valid", issueNumber)
		}
	}

	currentFolder, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("gagal membaca folder saat ini: %w", err)
	}

	switch commandName {
	case "create":
		return create.Worktrees(currentFolder, issueNumbers)
	case "clean":
		return clean.Worktrees(currentFolder, issueNumbers, os.Stdin)
	default:
		return fmt.Errorf("perintah %q tidak dikenal\n\n%s", commandName, usageText)
	}
}
