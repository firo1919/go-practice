package main

import (
	"strconv"
	"strings"
)

// sumValid given a list of strings, sums the ones that parse as integers and skips the rest.
func sumValid(items []string) int {
	sum := 0
	for _, s := range items {
		val, err := strconv.Atoi(strings.TrimSpace(s))
		if err == nil {
			sum += val
		}
	}

	return sum
}
