package two_pointers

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

// Helper function to convert linked list to slice for comparison
func linkedListToSlice(head *ListNode) []int {
	var result []int
	current := head
	for current != nil {
		result = append(result, current.Val)
		current = current.Next
	}
	return result
}

func TestRemoveNthFromEnd(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		n        int
		expected []int
	}{
		{
			name:     "Remove last node",
			input:    []int{1, 2, 3, 4, 5},
			n:        2,
			expected: []int{1, 2, 3, 5},
		},
		{
			name:     "Remove only node",
			input:    []int{1},
			n:        1,
			expected: linkedListToSlice(nil),
		},
		{
			name:     "Remove first node",
			input:    []int{1, 2, 3, 4, 5},
			n:        5,
			expected: []int{2, 3, 4, 5},
		},
		{
			name:     "Remove middle node",
			input:    []int{1, 2, 3},
			n:        2,
			expected: []int{1, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			head := createLinkedList(tt.input)
			result := RemoveNthFromEnd(head, tt.n)
			resultSlice := linkedListToSlice(result)

			if !reflect.DeepEqual(resultSlice, tt.expected) {
				t.Errorf("RemoveNthFromEnd(%v, %d) = %v, expected %v", tt.input, tt.n, resultSlice, tt.expected)
			}
		})
	}
}

func TestRemoveNthFromEndVerbose(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		n        int
		expected []int
	}{
		{
			name:     "Example case",
			input:    []int{1, 2, 3, 4, 5},
			n:        2,
			expected: []int{1, 2, 3, 5},
		},
		{
			name:     "Remove only node",
			input:    []int{1},
			n:        1,
			expected: linkedListToSlice(nil),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			head := createLinkedList(tt.input)
			result := RemoveNthFromEndVerbose(head, tt.n)
			resultSlice := linkedListToSlice(result)

			if !reflect.DeepEqual(resultSlice, tt.expected) {
				t.Errorf("RemoveNthFromEndVerbose(%v, %d) = %v, expected %v", tt.input, tt.n, resultSlice, tt.expected)
			}
		})
	}
}
