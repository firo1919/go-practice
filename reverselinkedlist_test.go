package main

import (
	"slices"
	"testing"
)

func buildList(vals []int) *ListNode {
	if len(vals) == 0 {
		return nil
	}
	head := &ListNode{val: vals[0]}
	curr := head
	for _, v := range vals[1:] {
		curr.next = &ListNode{val: v}
		curr = curr.next
	}
	return head
}

func listToSlice(head *ListNode) []int {
	var res []int
	for curr := head; curr != nil; curr = curr.next {
		res = append(res, curr.val)
	}
	return res
}

func TestReverseList(t *testing.T) {
	tests := []struct {
		name string
		vals []int
		want []int
	}{
		{"empty list", []int{}, nil},
		{"single node", []int{1}, []int{1}},
		{"two nodes", []int{1, 2}, []int{2, 1}},
		{"multiple nodes", []int{1, 2, 3, 4, 5}, []int{5, 4, 3, 2, 1}},
		{"negative values", []int{-3, 0, 3}, []int{3, 0, -3}},
		{"duplicate values", []int{1, 2, 2, 1}, []int{1, 2, 2, 1}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			head := buildList(tc.vals)
			got := listToSlice(reverseList(head))

			if !slices.Equal(got, tc.want) {
				t.Errorf("reverseList(%v) = %v, want %v", tc.vals, got, tc.want)
			}
		})
	}
}
