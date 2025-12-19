package heap_priority_queue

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

func TestMergeKLists(t *testing.T) {
	t.Run("Example 1", func(t *testing.T) {
		// Create lists: [1,4,5], [1,3,4], [2,6]
		list1 := createLinkedList([]int{1, 4, 5})
		list2 := createLinkedList([]int{1, 3, 4})
		list3 := createLinkedList([]int{2, 6})

		lists := []*ListNode{list1, list2, list3}
		result := MergeKLists(lists)

		expected := []int{1, 1, 2, 3, 4, 4, 5, 6}
		actual := linkedListToSlice(result)

		if !reflect.DeepEqual(actual, expected) {
			t.Errorf("MergeKLists() = %v, expected %v", actual, expected)
		}
	})

	t.Run("Empty lists", func(t *testing.T) {
		lists := []*ListNode{}
		result := MergeKLists(lists)

		if result != nil {
			t.Errorf("MergeKLists() = %v, expected nil", result)
		}
	})

	t.Run("Single list", func(t *testing.T) {
		list1 := createLinkedList([]int{1, 2, 3})
		lists := []*ListNode{list1}
		result := MergeKLists(lists)

		expected := []int{1, 2, 3}
		actual := linkedListToSlice(result)

		if !reflect.DeepEqual(actual, expected) {
			t.Errorf("MergeKLists() = %v, expected %v", actual, expected)
		}
	})

	t.Run("All empty lists", func(t *testing.T) {
		list1 := createLinkedList([]int{})
		list2 := createLinkedList([]int{})
		lists := []*ListNode{list1, list2}
		result := MergeKLists(lists)

		if result != nil {
			t.Errorf("MergeKLists() = %v, expected nil", result)
		}
	})

	t.Run("Lists with one element each", func(t *testing.T) {
		list1 := createLinkedList([]int{1})
		list2 := createLinkedList([]int{2})
		list3 := createLinkedList([]int{3})

		lists := []*ListNode{list1, list2, list3}
		result := MergeKLists(lists)

		expected := []int{1, 2, 3}
		actual := linkedListToSlice(result)

		if !reflect.DeepEqual(actual, expected) {
			t.Errorf("MergeKLists() = %v, expected %v", actual, expected)
		}
	})
}

func TestMergeKListsVerbose(t *testing.T) {
	t.Run("Simple case", func(t *testing.T) {
		list1 := createLinkedList([]int{1, 4, 5})
		list2 := createLinkedList([]int{1, 3, 4})

		lists := []*ListNode{list1, list2}
		result := MergeKListsVerbose(lists)

		// Just check that it returns a result without panicking
		if result == nil {
			t.Errorf("MergeKListsVerbose returned nil")
		}
	})
}
