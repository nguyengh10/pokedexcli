package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := map[string]struct {
		input	 string
		expected []string
	}{
        "simple": {
            input:    "  hello  world  ",
            expected: []string{"hello", "world"},
        },
        "no whitespace": {
            input:    "hello/world!",
            expected: []string{"hello/world!"},
        },
        "leading whitespace": {
            input:    "     hello world",
            expected: []string{"hello", "world"},
        },
        "trailing whitespace": {
            input:    "hello world       ",
            expected: []string{"hello", "world"},
        },
        "multiple whitespace": {
            input:    "hello     world",
            expected: []string{"hello", "world"},
        },
        "tabs and newlines": {
            input:    "hello\tworld\nfoo",
            expected: []string{"hello", "world", "foo"},
        },
        "only whitespace": {
            input:    "   \t\n  ",
            expected:  []string{},
        },
        "empty": {
            input:    "",
            expected: []string{},
        },
        "single word": {
            input:    "   hello   ",
            expected: []string{"hello"},
        },
    }

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			actual := cleanInput(c.input)

			// length mismatch
			if len(actual) != len(c.expected) {
				t.Errorf("expected length: %v, got length: %v", len(c.expected), len(actual))
			}

			// check each word
			for i := range actual {
				word := actual[i]
				expectedWord := c.expected[i]
				if word != expectedWord {
					t.Errorf("expected string: %s, got string: %s", expectedWord, word)
				}
			}
		})
	}
}
