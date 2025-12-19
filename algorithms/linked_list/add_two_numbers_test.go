package linked_list

import (
	"reflect"
	"testing"
)

func TestAddTwoNumbers(t *testing.T) {
	tests := []struct {
		name     string
		l1       []int
		l2       []int
		expected []int
	}{
		{
			name:     "Example 1",
			l1:       []int{2, 4, 3},
			l2:       []int{5, 6, 4},
			expected: []int{7, 0, 8},
		},
		{
			name:     "Example 2",
			l1:       []int{0},
			l2:       []int{0},
			expected: []int{0},
		},
		{
			name:     "Example 3",
			l1:       []int{9, 9, 9, 9, 9, 9, 9},
			l2:       []int{9, 9, 9, 9},
			expected: []int{8, 9, 9, 9, 0, 0, 0, 1},
		},
		{
			name:     "Different lengths",
			l1:       []int{1, 8},
			l2:       []int{0},
			expected: []int{1, 8},
		},
		{
			name:     "Carry propagation",
			l1:       []int{9, 9},
			l2:       []int{1},
			expected: []int{0, 0, 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list1 := createLinkedList(tt.l1)
			list2 := createLinkedList(tt.l2)
			result := AddTwoNumbers(list1, list2)
			actual := linkedListToSlice(result)

			if !reflect.DeepEqual(actual, tt.expected) {
				t.Errorf("AddTwoNumbers(%v, %v) = %v, expected %v", tt.l1, tt.l2, actual, tt.expected)
			}
		})
	}
}

func TestAddTwoNumbersVerbose(t *testing.T) {
	t.Run("Simple case", func(t *testing.T) {
		l1 := createLinkedList([]int{2, 4, 3})
		l2 := createLinkedList([]int{5, 6, 4})
		result := AddTwoNumbersVerbose(l1, l2)
		expected := []int{7, 0, 8}
		actual := linkedListToSlice(result)

		if !reflect.DeepEqual(actual, expected) {
			t.Errorf("AddTwoNumbersVerbose() = %v, expected %v", actual, expected)
		}
	})
}
