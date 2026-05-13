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
			input:    " The Making of the Atomic Bomb    ",
			expected: []string{"the", "making", "of", "the", "atomic", "bomb"},
		},
		{
			input:    "             ",
			expected: []string{},
		},
		{
			input:    "  a AAAAAAA",
			expected: []string{"a", "aaaaaaa"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("Output length and expected length don't match")
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf(
					"Actual word doesn't match the expected word at index %d. The word should be: %s, got %s instead",
					i,
					expectedWord,
					word,
				)
			}
		}
	}
}
