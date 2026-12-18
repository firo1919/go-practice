package main

func mergeSortedArrays(a []int, m int, b []int, n int) {
	i, j, k := m-1, n-1, m+n-1

	for j >= 0 {
		if (i >= 0) && (a[i] > b[j]) {
			a[k] = a[i]
			k--
			i--
		} else {
			a[k] = b[j]
			k--
			j--
		}
	}
}
