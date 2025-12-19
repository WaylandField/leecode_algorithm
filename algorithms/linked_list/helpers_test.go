package linked_list
package linked_list

import (
	"reflect"
	"testing"
)

// Helper function to create a linked list from a slice
func createLinkedList(vals []int) *ListNode {
	if len(vals) == 0 {
		return nil
	}
	
	head := &ListNode{Val: vals[0]}
	current := head
	
	for i := 1; i < len(vals); i++ {
		current.Next = &ListNode{Val: vals[i]}
		current = current.Next
	}
	
	return head
}

// Helper function to convert linked list to slice for easy comparison
func linkedListToSlice(head *ListNode) []int {
	var result []int
	current := head
	
	for current != nil {
		result = append(result, current.Val)
		current = current.Next
	}
	
	return result
}

// Helper function to create a linked list with a cycle
// pos is the index where the tail connects to (0-indexed)
// If pos is -1, no cycle is created
func createLinkedListWithCycle(vals []int, pos int) *ListNode {
	if len(vals) == 0 {
		return nil
	}
	
	head := &ListNode{Val: vals[0]}
	current := head
	var cycleNode *ListNode
	
	// Create the list
	for i := 1; i < len(vals); i++ {
		current.Next = &ListNode{Val: vals[i]}
		current = current.Next
		
		// Mark the cycle node if this is the position
		if i == pos {
			cycleNode = current
		}
	}
	
	// Create the cycle if pos is valid
	if pos >= 0 && pos < len(vals) {
		current.Next = cycleNode
	}
	
	return head
}