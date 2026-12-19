package main

import "testing"

func TestBinarySearch(t *testing.T) {
	tests := []struct {
		name   string
		arr    []int
		target int
		want   int
	}{
		{"empty slice", []int{}, 5, -1},
		{"single element found", []int{5}, 5, 0},
		{"single element not found", []int{5}, 3, -1},
		{"target at start", []int{1, 3, 5, 7, 9}, 1, 0},
		{"target at end", []int{1, 3, 5, 7, 9}, 9, 4},
		{"target in middle", []int{1, 3, 5, 7, 9}, 5, 2},
		{"even length left half", []int{2, 4, 6, 8}, 4, 1},
		{"even length right half", []int{2, 4, 6, 8}, 6, 2},
		{"not found smaller than all", []int{2, 4, 6, 8}, 1, -1},
		{"not found larger than all", []int{2, 4, 6, 8}, 10, -1},
		{"not found in between", []int{2, 4, 6, 8}, 5, -1},
		{"negative numbers", []int{-10, -5, 0, 5, 10}, -5, 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := binarySearch(tc.arr, tc.target)

			if tc.want != got {
				t.Errorf("binarySearch(%v, %v) = %v, want %v", tc.arr, tc.target, got, tc.want)
			}
		})
	}
}
