package main

import (
	"slices"
	"testing"
)

func TestTopKFrequent(t *testing.T) {
	tests := []struct {
		name string
		arr  []int
		k    int
		want []int
	}{
		{"classic example", []int{1, 1, 1, 2, 2, 3}, 2, []int{1, 2}},
		{"single element", []int{1}, 1, []int{1}},
		{"all unique k equals len", []int{1, 2, 3}, 3, []int{1, 2, 3}},
		{"all same elements", []int{4, 4, 4, 4}, 1, []int{4}},
		{"negative numbers", []int{-1, -1, -2, -2, -2, 3}, 2, []int{-2, -1}},
		{"k is zero", []int{1, 2, 3}, 0, []int{}},
		{"empty slice", []int{}, 0, []int{}},
		{"top 1 among many", []int{5, 3, 1, 1, 1, 3, 73, 1}, 1, []int{1}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := slices.Clone(topKFrequent(tc.arr, tc.k))
			want := slices.Clone(tc.want)
			slices.Sort(got)
			slices.Sort(want)

			if !slices.Equal(got, want) {
				t.Errorf("topKFrequent(%v, %d) = %v, want %v", tc.arr, tc.k, got, want)
			}

			got2 := slices.Clone(topKFrequentHeap(tc.arr, tc.k))
			slices.Sort(got2)

			if !slices.Equal(got2, want) {
				t.Errorf("topKFrequentHeap(%v, %d) = %v, want %v", tc.arr, tc.k, got2, want)
			}
		})
	}
}
