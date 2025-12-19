package two_pointers

import (
	"reflect"
	"testing"
)

func TestSortColors(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "Example 1",
			input:    []int{2, 0, 2, 1, 1, 0},
			expected: []int{0, 0, 1, 1, 2, 2},
		},
		{
			name:     "Example 2",
			input:    []int{2, 0, 1},
			expected: []int{0, 1, 2},
		},
		{
			name:     "All zeros",
			input:    []int{0, 0, 0},
			expected: []int{0, 0, 0},
		},
		{
			name:     "All ones",
			input:    []int{1, 1, 1},
			expected: []int{1, 1, 1},
		},
		{
			name:     "All twos",
			input:    []int{2, 2, 2},
			expected: []int{2, 2, 2},
		},
		{
			name:     "Mixed order",
			input:    []int{1, 2, 0, 1, 0, 2},
			expected: []int{0, 0, 1, 1, 2, 2},
		},
		{
			name:     "Single element",
			input:    []int{1},
			expected: []int{1},
		},
		{
			name:     "Empty array",
			input:    []int{},
			expected: []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inputCopy := make([]int, len(tt.input))
			copy(inputCopy, tt.input)

			SortColors(inputCopy)

			if !reflect.DeepEqual(inputCopy, tt.expected) {
				t.Errorf("SortColors(%v) = %v, expected %v", tt.input, inputCopy, tt.expected)
			}
		})
	}
}

func TestSortColorsVerbose(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "Example 1",
			input:    []int{2, 0, 2, 1, 1, 0},
			expected: []int{0, 0, 1, 1, 2, 2},
		},
		{
			name:     "Single element",
			input:    []int{1},
			expected: []int{1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inputCopy := make([]int, len(tt.input))
			copy(inputCopy, tt.input)

			SortColorsVerbose(inputCopy)

			if !reflect.DeepEqual(inputCopy, tt.expected) {
				t.Errorf("SortColorsVerbose(%v) = %v, expected %v", tt.input, inputCopy, tt.expected)
			}
		})
	}
}
