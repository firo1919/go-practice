package main

import "testing"

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{"empty string", "", true},
		{"single character", "a", true},
		{"only punctuation", ".,!?", true},
		{"classic phrase", "A man, a plan, a canal: Panama", true},
		{"not a palindrome", "race a car", false},
		{"alphanumeric palindrome", "0P", false},
		{"numeric palindrome", "12321", true},
		{"mixed case", "AbBa", true},
		{"unicode letters", "És sÉ", true},
		{"spaces and symbols", "No 'x' in Nixon", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := isPalindrome(tc.s)

			if tc.want != got {
				t.Errorf("isPalindrome(%q) = %v, want %v", tc.s, got, tc.want)
			}
		})
	}
}
