package main

// binarySearch finds a target in a sorted array in O(log n).
func binarySearch(arr []int, target int) int {
	i, j := 0, len(arr)-1

	for i <= j {
		mid := (i + j) / 2
		if target == arr[mid] {
			return mid
		} else if target > arr[mid] {
			i = mid + 1
		} else {
			j = mid - 1
		}
	}
	return -1
}
