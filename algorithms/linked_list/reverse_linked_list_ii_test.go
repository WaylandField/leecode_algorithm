package linked_list

import (
	"reflect"
	"testing"
)

func TestReverseBetween(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		left     int
		right    int
		expected []int
	}{
		{
			name:     "Example 1",
			input:    []int{1, 2, 3, 4, 5},
			left:     2,
			right:    4,
			expected: []int{1, 4, 3, 2, 5},
		},
		{
			name:     "Reverse entire list",
			input:    []int{5},
			left:     1,
			right:    1,
			expected: []int{5},
		},
		{
			name:     "Reverse first two elements",
			input:    []int{1, 2, 3, 4},
			left:     1,
			right:    2,
			expected: []int{2, 1, 3, 4},
		},
		{
			name:     "Reverse last two elements",
			input:    []int{1, 2, 3, 4},
			left:     3,
			right:    4,
			expected: []int{1, 2, 4, 3},
		},
		{
			name:     "Single element list",
			input:    []int{1},
			left:     1,
			right:    1,
			expected: []int{1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			head := createLinkedList(tt.input)
			result := ReverseBetween(head, tt.left, tt.right)
			actual := linkedListToSlice(result)

			if !reflect.DeepEqual(actual, tt.expected) {
				t.Errorf("ReverseBetween(%v, %d, %d) = %v, expected %v", tt.input, tt.left, tt.right, actual, tt.expected)
			}
		})
	}
}

func TestReverseBetweenVerbose(t *testing.T) {
	t.Run("Simple case", func(t *testing.T) {
		head := createLinkedList([]int{1, 2, 3, 4, 5})
		result := ReverseBetweenVerbose(head, 2, 4)
		expected := []int{1, 4, 3, 2, 5}
		actual := linkedListToSlice(result)

		if !reflect.DeepEqual(actual, expected) {
			t.Errorf("ReverseBetweenVerbose() = %v, expected %v", actual, expected)
		}
	})
}
