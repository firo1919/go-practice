package main

import (
	"slices"
)

// groupAnagrams groups words that are anagrams of each other, using the sorted letters as the key.
func groupAnagrams(strs []string) [][]string {
	anagrams := map[string][]string{}

	for _, word := range strs {
		r := []rune(word)
		slices.Sort(r)
		wordKey := string(r)
		anagrams[wordKey] = append(anagrams[wordKey], word)
	}

	result := make([][]string, 0, len(anagrams))
	for _, values := range anagrams {
		result = append(result, values)
	}
	return result
}
