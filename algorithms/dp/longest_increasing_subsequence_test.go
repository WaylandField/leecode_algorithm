package dp

import (
	"testing"
)

func TestLengthOfLIS(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		expected int
	}{
		{
			name:     "Example 1",
			nums:     []int{10, 9, 2, 5, 3, 7, 101, 18},
			expected: 4, // [2, 3, 7, 18]
		},
		{
			name:     "Example 2",
			nums:     []int{0, 1, 0, 3, 2, 3},
			expected: 4, // [0, 1, 2, 3]
		},
		{
			name:     "Example 3",
			nums:     []int{7, 7, 7, 7, 7, 7, 7},
			expected: 1, // Any single element
		},
		{
			name:     "Empty array",
			nums:     []int{},
			expected: 0,
		},
		{
			name:     "Single element",
			nums:     []int{5},
			expected: 1,
		},
		{
			name:     "Strictly increasing",
			nums:     []int{1, 2, 3, 4, 5},
			expected: 5,
		},
		{
			name:     "Strictly decreasing",
			nums:     []int{5, 4, 3, 2, 1},
			expected: 1,
		},
		{
			name:     "Mixed sequence",
			nums:     []int{1, 3, 6, 7, 9, 4, 10, 5, 6},
			expected: 6, // [1, 3, 6, 7, 9, 10]
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := LengthOfLIS(tt.nums)
			if result != tt.expected {
				t.Errorf("LengthOfLIS(%v) = %d, expected %d", tt.nums, result, tt.expected)
			}
		})
	}
}
