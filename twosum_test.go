package main

import (
	"slices"
	"testing"
)

func TestTwoSum(t *testing.T) {
	tests := []struct {
		name    string
		arr     []int
		target  int
		want    []int
		wantErr bool
	}{
		{"basic match", []int{2, 7, 11, 15}, 9, []int{0, 1}, false},
		{"match at end", []int{3, 2, 4}, 6, []int{1, 2}, false},
		{"duplicate values", []int{3, 3}, 6, []int{0, 1}, false},
		{"negative numbers", []int{-3, 4, 3, 90}, 0, []int{0, 2}, false},
		{"with zero", []int{0, 4, 3, 0}, 0, []int{0, 3}, false},
		{"no match", []int{1, 2, 3}, 7, nil, true},
		{"empty slice", []int{}, 5, nil, true},
		{"single element", []int{5}, 5, nil, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := twoSum(tc.arr, tc.target)
			if (err != nil) != tc.wantErr {
				t.Fatalf("twoSum(%v, %d) error = %v, wantErr %v", tc.arr, tc.target, err, tc.wantErr)
			}

			if !slices.Equal(got, tc.want) {
				t.Errorf("twoSum(%v, %d) = %v, want %v", tc.arr, tc.target, got, tc.want)
			}
		})
	}
}
