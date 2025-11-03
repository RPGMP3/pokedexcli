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
			input:    "\t  mix\tOf   \nWhiteSpace \tHere \n",
			expected: []string{"mix", "of", "whitespace", "here"},
		},
		{
			input:    "",
			expected: []string{},
		},
		{
			input:    "   ",
			expected: []string{},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		// length check
		if len(actual) != len(c.expected) {
			t.Errorf("cleanInput(%q) length = %d, want %d; got %#v",
				c.input, len(actual), len(c.expected), actual)
			continue
		}

		// per-word check
		for i := range actual {
			if actual[i] != c.expected[i] {
				t.Errorf("cleanInput(%q)[%d] = %q, want %q",
					c.input, i, actual[i], c.expected[i])
			}
		}
	}
}
