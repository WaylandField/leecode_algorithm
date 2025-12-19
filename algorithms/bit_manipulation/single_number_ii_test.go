package bitmanipulation

import (
	"testing"
)

func TestSingleNumberII(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		expected int
	}{
		{
			name:     "Example 1",
			nums:     []int{2, 2, 3, 2},
			expected: 3,
		},
		{
			name:     "Example 2",
			nums:     []int{0, 1, 0, 1, 0, 1, 99},
			expected: 99,
		},
		{
			name:     "Single element",
			nums:     []int{42},
			expected: 42,
		},
		{
			name:     "Negative number",
			nums:     []int{-2, -2, -3, -2},
			expected: -3,
		},
		{
			name:     "Mixed positive and negative",
			nums:     []int{1, 1, 1, -2, -2, -2, 3},
			expected: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SingleNumberII(tt.nums)
			if result != tt.expected {
				t.Errorf("SingleNumberII(%v) = %d, expected %d", tt.nums, result, tt.expected)
			}
		})
	}
}
