package main

type ListNode struct {
	val  int
	next *ListNode
}

// reverseList reverses a singly linked list by flipping each node's next pointer.
func reverseList(head *ListNode) *ListNode {
	var prev *ListNode
	curr := head

	for curr != nil {
		next := curr.next
		curr.next = prev
		prev = curr
		curr = next
	}
	return prev
}
