package arrays_hashing

import (
	"reflect"
	"testing"
)

func TestProductExceptSelf(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "Example 1",
			input:    []int{1, 2, 3, 4},
			expected: []int{24, 12, 8, 6},
		},
		{
			name:     "Example 2",
			input:    []int{-1, 1, 0, -3, 3},
			expected: []int{0, 0, 9, 0, 0},
		},
		{
			name:     "Two elements",
			input:    []int{2, 3},
			expected: []int{3, 2},
		},
		{
			name:     "Single element",
			input:    []int{5},
			expected: []int{1},
		},
		{
			name:     "All ones",
			input:    []int{1, 1, 1, 1},
			expected: []int{1, 1, 1, 1},
		},
		{
			name:     "With zeros",
			input:    []int{0, 1, 2, 3},
			expected: []int{6, 0, 0, 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProductExceptSelf(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("ProductExceptSelf(%v) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestProductExceptSelfVerbose(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected []int
	}{
		{
			name:     "Example 1",
			input:    []int{1, 2, 3, 4},
			expected: []int{24, 12, 8, 6},
		},
		{
			name:     "Single element",
			input:    []int{5},
			expected: []int{1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProductExceptSelfVerbose(tt.input)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("ProductExceptSelfVerbose(%v) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}
