package binarysearch

import "testing"

func TestFindMin(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		expected int
	}{
		{
			name:     "Example 1",
			nums:     []int{3, 4, 5, 1, 2},
			expected: 1,
		},
		{
			name:     "Example 2",
			nums:     []int{4, 5, 6, 7, 0, 1, 2},
			expected: 0,
		},
		{
			name:     "Example 3",
			nums:     []int{11, 13, 15, 17},
			expected: 11,
		},
		{
			name:     "Single element",
			nums:     []int{5},
			expected: 5,
		},
		{
			name:     "Two elements - rotated",
			nums:     []int{2, 1},
			expected: 1,
		},
		{
			name:     "Two elements - not rotated",
			nums:     []int{1, 2},
			expected: 1,
		},
		{
			name:     "Duplicate elements",
			nums:     []int{2, 2, 2, 0, 1},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FindMin(tt.nums)
			if result != tt.expected {
				t.Errorf("FindMin(%v) = %d, expected %d", tt.nums, result, tt.expected)
			}
		})
	}
}

func TestFindMinVerbose(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		expected int
	}{
		{
			name:     "Example 1",
			nums:     []int{3, 4, 5, 1, 2},
			expected: 1,
		},
		{
			name:     "Single element",
			nums:     []int{5},
			expected: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FindMinVerbose(tt.nums)
			if result != tt.expected {
				t.Errorf("FindMinVerbose(%v) = %d, expected %d", tt.nums, result, tt.expected)
			}
		})
	}
}
