package main

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input string
		expected []string
    }{
		{
			input: "  hello  worlds  ",
			expected: []string{"hello", "worlds"},
		},
		{
			input: "",
			expected: []string{},
		},
		{
			input: "GREETINGS human",
			expected: []string{"greetings", "human"},
		},
		//
	}

	for _, c := range cases {
		actual := CleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("Length mismatch: len(c.input) == %d, len(c.expected) == %d", len(c.input), len(c.expected))
		}
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("Word mismatch. Index %d word = %s expectedWord = %s", i, word, expectedWord)
			}
		}
	}
}