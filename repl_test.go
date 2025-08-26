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
			input:    "  HELLo  WOrld    ABC  ",
			expected: []string{"hello", "world", "abc"},
		},
		{
			input:    "  LOWERCASE STRING  ",
			expected: []string{"lowercase", "string"},
		},
		{
			input:    "   ANOTHER  HELLo  WOrld    ABC  ",
			expected: []string{"another", "hello", "world", "abc"},
		},
	}

	for _, c := range cases {
		actual := cleanInput(c.input)

		if len(actual) != len(c.expected) {
			t.Errorf("lengths don't match: '%v' vs '%v'", actual, c.expected)
			continue
		}

		for i := range actual {
			word := actual[i]
			expectedWord := c.expected[i]
			if word != expectedWord {
				t.Errorf("cleanInput(%v) == %v, expected %v", c.input, actual, c.expected)
			}
		}
	}

}
