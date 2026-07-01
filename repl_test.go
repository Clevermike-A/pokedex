package main

import (
	"testing"
)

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
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		// 1. Check if the length of the slices match
		if len(actual) != len(c.expected) {
			t.Errorf("Length mismatch: got %d, want %d", len(actual), len(c.expected))
			continue // Skip word check if lengths don't match to avoid out-of-bounds errors
		}

		// 2. Check each word
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Word mismatch at index %d: got %q, want %q", i, word, expectedWord)
			}
		}
	}
}
