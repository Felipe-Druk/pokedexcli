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
			input:    "foo\tbar baz",
			expected: []string{"foo", "bar", "baz"},
		},
		{
			input:    "singleword",
			expected: []string{"singleword"},
		},
		{
			input:    "   ",
			expected: []string{},
		},
		{
			input:    "Pikachu is electric type",
			expected: []string{"Pikachu", "is", "electric", "type"},
		},
		{
			input:    "help\nexit\n",
			expected: []string{"help", "exit"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)
		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("cleanInput(%q)[%d] == %q, expected %q", c.input, i, word, expectedWord)
			}
		}

	}
}
