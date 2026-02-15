package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestCleanInput(t *testing.T) {
	cases := map[string]struct {
		input string
		expected []string
	}{
		"Leading and trailing white space": { input: "  hello world  ", expected: []string{"hello", "world"} },
		"Leading white space": { input: "  hello world", expected: []string{"hello", "world"} },
		"Trailing white space": { input: "hello world ", expected: []string{"hello", "world"} },
		"Multiple white space": { input: "hello   world", expected: []string{"hello", "world"} },
		"Tabs and newlines": { input: "hello\tworld\n", expected: []string{"hello", "world"} },
		"Different white space": { input: " hello  world from  \tgo \n", expected: []string{"hello", "world", "from", "go"} },
		"To lower case": { input: "HeLLo WoRLD", expected: []string{"hello", "world"} },
		"Empty input": { input: "", expected: []string{} },
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			actual := cleanInput(c.input)
			diff := cmp.Diff(c.expected, actual)

			if diff != "" {
				t.Fatal(diff)
			}

			for i := range actual {
				word := actual[i]
				expectedWord := c.expected[i]
				diff := cmp.Diff(expectedWord, word)

				if diff != "" {
					t.Fatal(diff)
				}
			}
		})
	}
}
