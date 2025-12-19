package linked_list

import (
	"testing"
)

func TestDetectCycle(t *testing.T) {
	t.Run("Cycle at index 1", func(t *testing.T) {
		// Create list: 3 -> 2 -> 0 -> -4 -> 2 (cycle back to index 1)
		head := createLinkedListWithCycle([]int{3, 2, 0, -4}, 1)
		result := DetectCycle(head)

		if result == nil {
			t.Errorf("DetectCycle() = nil, expected node with value 2")
			return
		}

		expectedValue := 2
		if result.Val != expectedValue {
			t.Errorf("DetectCycle() returned node with value %d, expected %d", result.Val, expectedValue)
		}
	})

	t.Run("Cycle at index 0", func(t *testing.T) {
		// Create list: 1 -> 2 -> 1 (cycle back to index 0)
		head := createLinkedListWithCycle([]int{1, 2}, 0)
		result := DetectCycle(head)

		if result == nil {
			t.Errorf("DetectCycle() = nil, expected node with value 1")
			return
		}

		expectedValue := 1
		if result.Val != expectedValue {
			t.Errorf("DetectCycle() returned node with value %d, expected %d", result.Val, expectedValue)
		}
	})

	t.Run("No cycle", func(t *testing.T) {
		// Create list: 1 -> 2
		head := createLinkedListWithCycle([]int{1, 2}, -1)
		result := DetectCycle(head)

		if result != nil {
			t.Errorf("DetectCycle() = %v, expected nil", result)
		}
	})

	t.Run("Single node with cycle", func(t *testing.T) {
		// Create list: 1 -> 1 (cycle to itself)
		head := createLinkedListWithCycle([]int{1}, 0)
		result := DetectCycle(head)

		if result == nil {
			t.Errorf("DetectCycle() = nil, expected node with value 1")
			return
		}

		expectedValue := 1
		if result.Val != expectedValue {
			t.Errorf("DetectCycle() returned node with value %d, expected %d", result.Val, expectedValue)
		}
	})

	t.Run("Empty list", func(t *testing.T) {
		var head *ListNode
		result := DetectCycle(head)

		if result != nil {
			t.Errorf("DetectCycle() = %v, expected nil", result)
		}
	})
}

func TestDetectCycleVerbose(t *testing.T) {
	t.Run("Simple case", func(t *testing.T) {
		head := createLinkedListWithCycle([]int{3, 2, 0, -4}, 1)
		result := DetectCycleVerbose(head)

		// Just check that it returns a result without panicking
		if result == nil {
			t.Errorf("DetectCycleVerbose returned nil")
		}
	})
}
