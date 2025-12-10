// repl_test.go
package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    "   ",
			expected: []string{},
		},
		{
			input:    "   single   ",
			expected: []string{"single"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		// First, check length
		if len(actual) != len(c.expected) {
			t.Errorf("cleanInput(%q) length = %d, want %d (actual=%v, expected=%v)",
				c.input, len(actual), len(c.expected), actual, c.expected)
			continue
		}

		// Then, check each word
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]

			if word != expectedWord {
				t.Errorf("cleanInput(%q)[%d] = %q, want %q (full actual=%v, expected=%v)",
					c.input, i, word, expectedWord, actual, c.expected)
			}
		}
	}
}
