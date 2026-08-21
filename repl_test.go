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
			input:    "",
			expected: []string{},
		},
		{
			input:    " \t \n",
			expected: []string{},
		},
		{
			input:    " hello world ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "hello\tworld",
			expected: []string{"hello", "world"},
		},
		{
			input:    "hello   world",
			expected: []string{"hello", "world"},
		},
		{
			input:    "Charmander Bulbasaur PIKACHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			input:    "ChArMaNDer BUlBaSaUr PikacHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			input:    "ChArMaNDer\nBUlBaSaUr\tPikacHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
		{
			input:    "ChArMaNDer BUlBaSaUr\tPikacHU",
			expected: []string{"charmander", "bulbasaur", "pikachu"},
		},
	}

	for tNo, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Test %d: '%v' length: %d does not match '%v' length: %d\n", tNo, actual, len(actual), c.expected, len(c.expected))
			continue
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Test %d: Actual word: %s does not match expected word: %s\n", tNo, word, expectedWord)
			}
		}

	}
}
