package main

import "testing"

func TestReverseWords(t *testing.T) {
	tests := []struct {
		name    string
		s       string
		want    string
		wantErr bool
	}{
		{"empty string", "", "", true},
		{"single word", "hello", "hello", false},
		{"two words", "hello world", "world hello", false},
		{"three words", "the sky is blue", "blue is sky the", false},
		{"leading spaces", "  hello world", "world hello", false},
		{"trailing spaces", "hello world  ", "world hello", false},
		{"multiple spaces between", "a   good   example", "example good a", false},
		{"only spaces", "   ", "", true},
		{"single character words", "a b c", "c b a", false},
		{"unicode words", "héllo wörld", "wörld héllo", false},
		{"tabs and newlines", "hello\tworld\nfoo", "foo world hello", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := reverseWords(tc.s)
			if (err != nil) != tc.wantErr {
				t.Fatalf("reverseWords(%s) error = %v, wantErr %v", tc.s, err, tc.wantErr)
			}

			if tc.want != got {
				t.Errorf("reverseWords(%s) = %v, want %v", tc.s, got, tc.want)
			}
		})
	}
}
