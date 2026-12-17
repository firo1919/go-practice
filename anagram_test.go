package main

import (
	"testing"
)

func TestIsValidAnagram(t *testing.T) {
	tests := []struct {
		name    string
		s1      string
		s2      string
		want    bool
		wantErr bool
	}{
		{"match", "anagram", "nagaram", true, false},
		{"mismatch", "rat", "car", false, false},
		{"identical strings", "abc", "abc", true, false},
		{"Same length, different letters", "abc", "abd", false, false},
		{"Same letters but different counts", "aab", "abb", false, false},
		{"Same set of letters, different counts with equal length", "aabb", "abbb", false, false},
		{"contains a digit", "abc1", "cba1", false, true},
		{"uppercase", "Abc", "cba", false, true},
		{"non-ASCII", "é", "é", false, true},
		{"different lengths", "abc", "abcd", false, false},
		{"both empty", "", "", true, false},
		{"invalid in second string", "abc", "ab1", false, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := isValidAnagram(tc.s1, tc.s2)
			if (err != nil) != tc.wantErr {
				t.Fatalf("isValidAnagram(%s, %s) error = %v, wantErr %v", tc.s1, tc.s2, err, tc.wantErr)
			}

			if tc.want != got {
				t.Errorf("isValidAnagram(%s, %s) = %v, want %v", tc.s1, tc.s2, got, tc.want)
			}
		})
	}
}
