package main

import (
	"cmp"
	"container/heap"
	"slices"
)

// topKFrequent returns the k most frequent numbers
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

type item struct{ num, freq int }
type FreqHeap []item

func (h FreqHeap) Len() int           { return len(h) }
func (h FreqHeap) Less(i, j int) bool { return h[i].freq < h[j].freq }
func (h FreqHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *FreqHeap) Push(x any)        { *h = append(*h, x.(item)) }
func (h *FreqHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

// topKFrequentHeap returns the k most frequent numbers, using a min-heap of size k.
func topKFrequentHeap(arr []int, k int) []int {
	freq := map[int]int{}
	for _, num := range arr {
		freq[num]++
	}
	h := &FreqHeap{}
	for num := range freq {
		heap.Push(h, item{
			num,
			freq[num],
		})
		if h.Len() > k {
			heap.Pop(h)
		}
	}

	result := []int{}
	for k > 0 {
		result = append(result, heap.Pop(h).(item).num)
		k--
	}
	return result
}
