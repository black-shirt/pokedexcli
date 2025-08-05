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
			input:    "   ",
			expected: []string{},
		},
		{
			input:    "\t\tHello\tWorld\t",
			expected: []string{"hello", "world"},
		},
		{
			input:    "  mixed\t whitespace \n input ",
			expected: []string{"mixed", "whitespace", "input"},
		},
		{
			input:    "ONE",
			expected: []string{"one"},
		},
		{
			input:    " first second  THIRD  ",
			expected: []string{"first", "second", "third"},
		},
		{
			input:    "",
			expected: []string{},
		}}

	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("len of actual slice: %d and len of expected slice: %d don't match", len(actual), len(c.expected))
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("actual word: %s and expected word: %s don't match", word, expectedWord)
			}
		}
	}
}
