package main

import "testing"

func TestMaxDepth(t *testing.T) {
	tests := []struct {
		name string
		root *TreeNode
		want int
	}{
		{
			"empty tree",
			nil,
			0,
		},
		{
			"single node",
			&TreeNode{val: 1},
			1,
		},
		{
			"balanced tree",
			&TreeNode{
				val:  3,
				left: &TreeNode{val: 9},
				right: &TreeNode{
					val:   20,
					left:  &TreeNode{val: 15},
					right: &TreeNode{val: 7},
				},
			},
			3,
		},
		{
			"left skewed",
			&TreeNode{
				val: 1,
				left: &TreeNode{
					val:  2,
					left: &TreeNode{val: 3},
				},
			},
			3,
		},
		{
			"right skewed",
			&TreeNode{
				val: 1,
				right: &TreeNode{
					val:   2,
					right: &TreeNode{val: 3},
				},
			},
			3,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := maxDepth(tc.root)

			if tc.want != got {
				t.Errorf("maxDepth() = %v, want %v", got, tc.want)
			}
		})
	}
}
