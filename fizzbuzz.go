package main

import (
	"errors"
	"strconv"
)

// Builds a list of strings from 1 to n, replacing multiples of 3, 5, or both with words.
func fizzbuzz(n int) ([]string, error) {
	var arr []string
	if n <= 0 {
		return nil, errors.New("Only positive numbers")
	}
	for i := 1; i <= n; i += 1 {
		if i%3 == 0 {
			arr = append(arr, "Fizz")
		} else if i%5 == 0 {
			arr = append(arr, "Buzz")
		} else {
			arr = append(arr, strconv.Itoa(i))
		}
	}
	return arr, nil
}
