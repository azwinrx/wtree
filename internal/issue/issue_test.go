package issue

import (
	"slices"
	"testing"
)

func TestFindBranches(t *testing.T) {
	branches := []string{
		"main",
		"feat/62-permission-endpoint",
		"feat/162-other-task",
		"feat/620-another-task",
		"fix/97-support-tls-13",
		"feat/45-first",
		"fix/45-second",
	}

	testCases := []struct {
		name        string
		issueNumber string
		expected    []string
	}{
		{"matches the whole number only", "62", []string{"feat/62-permission-endpoint"}},
		{"ignores a later number in the name", "13", nil},
		{"returns every branch of the same issue", "45", []string{"feat/45-first", "fix/45-second"}},
		{"returns nothing for an unknown issue", "999", nil},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			actual := FindBranches(branches, testCase.issueNumber)
			if !slices.Equal(actual, testCase.expected) {
				t.Errorf("got %v, expected %v", actual, testCase.expected)
			}
		})
	}
}

func TestIsNumber(t *testing.T) {
	validNumbers := []string{"1", "62"}
	for _, text := range validNumbers {
		if !IsNumber(text) {
			t.Errorf("%q should be valid", text)
		}
	}

	invalidNumbers := []string{"", "0", "062", "-1", "62a", "--force"}
	for _, text := range invalidNumbers {
		if IsNumber(text) {
			t.Errorf("%q should be invalid", text)
		}
	}
}
