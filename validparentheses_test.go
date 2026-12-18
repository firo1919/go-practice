package main

import "testing"

func TestIsValidParentheses(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{"empty string", "", true},
		{"single pair", "()", true},
		{"all three types", "()[]{}", true},
		{"nested", "{[()]}", true},
		{"nested same type", "((()))", true},
		{"mixed nesting", "([{}])", true},
		{"sequential and nested", "(){[]}", true},
		{"single open", "(", false},
		{"single close", ")", false},
		{"close before open", ")(", false},
		{"mismatched types", "(]", false},
		{"wrong close order", "([)]", false},
		{"unclosed after valid", "()(", false},
		{"extra close", "())", false},
		{"only opens", "(((", false},
		{"only closes", ")))", false},
		{"open then wrong close", "{[}", false},
		{"non-bracket character", "(a)", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := isValidParentheses(tc.s)

			if tc.want != got {
				t.Errorf("isValidParenthesis(%q) = %v, want %v", tc.s, got, tc.want)
			}
		})
	}
}
