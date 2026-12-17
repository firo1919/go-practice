package main

import (
	"errors"
)

// isValidAnagram checks whether two strings contain exactly the same letters with the same counts.
func isValidAnagram(s1, s2 string) (bool, error) {
	var counts [26]int

	for _, char := range s1 {
		if char < 'a' || char > 'z' {
			return false, errors.New("must be lowercase a-z")
		}
		counts[char-'a']++
	}

	for _, char := range s2 {
		if char < 'a' || char > 'z' {
			return false, errors.New("must be lowercase a-z")
		}
		counts[char-'a']--
	}

	return counts == [26]int{}, nil
}
