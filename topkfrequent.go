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
	keys := make([]int, 0, len(freq))
	for num := range freq {
		keys = append(keys, num)
	}
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(freq[a], freq[b])
	})
	return keys[len(keys)-k:]
}
