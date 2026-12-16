package main

import "errors"

// twoSum finds the indices of two numbers that add up to a target, using a hash map in one pass.
func twoSum(arr []int, target int) ([]int, error) {
	seen := make(map[int]int)
	for i, val := range arr {
		if b, ok := seen[target-val]; ok {
			return []int{b, i}, nil
		}
		seen[val] = i
	}

	return nil, errors.New("not found")
}
