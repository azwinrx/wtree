// Package prompt asks the user questions in the terminal.
package prompt

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Confirm asks a question and returns true only for "y". An empty answer means no.
func Confirm(answerReader *bufio.Reader, question string) (bool, error) {
	fmt.Printf("%s [y/N] ", question)

	answer, err := answerReader.ReadString('\n')
	// EOF means that the input ended without Enter. The text is still usable.
	if err != nil && !errors.Is(err, io.EOF) {
		return false, fmt.Errorf("gagal membaca jawaban: %w", err)
	}

	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y", nil
}
