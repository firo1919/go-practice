package main

import (
	"cmp"
	"slices"
)

// topKFrequent returns the k most frequent numbers, using a min-heap of size k.
func topKFrequent(arr []int, k int) []int {
	freq := map[int]int{}
	for _, num := range arr {
		freq[num]++
	}

	slices.SortFunc(arr, func(a, b int) int {
		return cmp.Or(
			cmp.Compare(freq[a], freq[b]),
			cmp.Compare(a, b),
		)
	})
	result := []int{}
	j := 0
	for k > 0 && j < len(arr) {
		result = append(result, arr[len(arr)-j-1])
		j += freq[arr[len(arr)-j-1]]
		k--
	}
	return result
}
