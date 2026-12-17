package main

import (
	"errors"
	"strings"
)

// reverseWords reverses the order of words and collapses extra spaces.
func reverseWords(s string) (string, error) {
	words := strings.Fields(s)
	if len(words) == 0 {
		return "", errors.New("string must not be empty")
	}
	i, j := 0, len(words)-1

	for i < j {
		words[i], words[j] = words[j], words[i]
		i++
		j--
	}

	return strings.Join(words, " "), nil
}
