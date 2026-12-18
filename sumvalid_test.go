package main

import "testing"

func TestSumValid(t *testing.T) {
	tests := []struct {
		name  string
		items []string
		want  int
	}{
		{"empty slice", []string{}, 0},
		{"nil slice", nil, 0},
		{"single valid", []string{"5"}, 5},
		{"all valid", []string{"1", "2", "3"}, 6},
		{"negative numbers", []string{"-1", "-2", "3"}, 0},
		{"zero", []string{"0", "0"}, 0},
		{"all invalid", []string{"a", "b", "c"}, 0},
		{"mixed valid and invalid", []string{"1", "abc", "2"}, 3},
		{"empty string item", []string{"", "4"}, 4},
		{"decimal is invalid", []string{"1.5", "2"}, 2},
		{"spaces around number", []string{" 7 ", "3"}, 10},
		{"plus sign", []string{"+5", "5"}, 10},
		{"large values", []string{"1000000", "2000000"}, 3000000},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := sumValid(tc.items)

			if tc.want != got {
				t.Errorf("sumValid(%q) = %v, want %v", tc.items, got, tc.want)
			}
		})
	}
}
