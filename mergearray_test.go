package main

import (
	"slices"
	"testing"
)

func TestMergeSortedArrays(t *testing.T) {
	tests := []struct {
		name string
		a    []int
		b    []int
		m    int
		n    int
		want []int
	}{
		{"basic", []int{1, 3, 5, 0, 0, 0}, []int{2, 4, 6}, 3, 3, []int{1, 2, 3, 4, 5, 6}},
		{"b empty", []int{1, 2, 3}, []int{}, 3, 0, []int{1, 2, 3}},
		{"a has no real elements", []int{0, 0, 0}, []int{1, 2, 3}, 0, 3, []int{1, 2, 3}},
		{"both empty", []int{}, []int{}, 0, 0, []int{}},
		{"b all smaller", []int{4, 5, 6, 0, 0, 0}, []int{1, 2, 3}, 3, 3, []int{1, 2, 3, 4, 5, 6}},
		{"b all larger", []int{1, 2, 3, 0, 0, 0}, []int{4, 5, 6}, 3, 3, []int{1, 2, 3, 4, 5, 6}},
		{"interleaved", []int{1, 4, 7, 0, 0, 0}, []int{2, 5, 8}, 3, 3, []int{1, 2, 4, 5, 7, 8}},
		{"duplicates", []int{1, 2, 2, 0, 0}, []int{2, 2}, 3, 2, []int{1, 2, 2, 2, 2}},
		{"all equal", []int{2, 2, 0, 0}, []int{2, 2}, 2, 2, []int{2, 2, 2, 2}},
		{"negatives", []int{-3, -1, 0, 0}, []int{-2, 2}, 2, 2, []int{-3, -2, -1, 2}},
		{"single element each", []int{2, 0}, []int{1}, 1, 1, []int{1, 2}},
		{"b longer than a's real part", []int{1, 0, 0, 0}, []int{2, 3, 4}, 1, 3, []int{1, 2, 3, 4}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			original := slices.Clone(tc.a)
			mergeSortedArrays(tc.a, tc.m, tc.b, tc.n)

			if !slices.Equal(tc.a, tc.want) {
				t.Errorf("mergeSortedArrays(%v, %v, %v, %v) = %v, want %v", original, tc.m, tc.b, tc.n, tc.a, tc.want)
			}
		})
	}
}
