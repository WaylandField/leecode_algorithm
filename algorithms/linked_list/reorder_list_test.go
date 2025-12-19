package linked_list

import (
	"reflect"
	"testing"
)

func TestReorderList(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "Example 1",
			input:    []int{1, 2, 3, 4},
			expected: []int{1, 4, 2, 3},
		},
		{
			name:     "Example 2",
			input:    []int{1, 2, 3, 4, 5},
			expected: []int{1, 5, 2, 4, 3},
		},
		{
			name:     "Single element",
			input:    []int{1},
			expected: []int{1},
		},
		{
			name:     "Two elements",
			input:    []int{1, 2},
			expected: []int{1, 2},
		},
		{
			name:     "Three elements",
			input:    []int{1, 2, 3},
			expected: []int{1, 3, 2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			head := createLinkedList(tt.input)
			ReorderList(head)
			actual := linkedListToSlice(head)

			if !reflect.DeepEqual(actual, tt.expected) {
				t.Errorf("ReorderList(%v) = %v, expected %v", tt.input, actual, tt.expected)
			}
		})
	}
}

func TestReorderListVerbose(t *testing.T) {
	t.Run("Simple case", func(t *testing.T) {
		head := createLinkedList([]int{1, 2, 3, 4})
		ReorderListVerbose(head)
		expected := []int{1, 4, 2, 3}
		actual := linkedListToSlice(head)

		if !reflect.DeepEqual(actual, expected) {
			t.Errorf("ReorderListVerbose() = %v, expected %v", actual, expected)
		}
	})
}
