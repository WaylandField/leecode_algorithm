package binarysearch

import "testing"

func TestSearch(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		target   int
		expected int
	}{
		{
			name:     "Example 1",
			nums:     []int{4, 5, 6, 7, 0, 1, 2},
			target:   0,
			expected: 4,
		},
		{
			name:     "Example 2",
			nums:     []int{4, 5, 6, 7, 0, 1, 2},
			target:   3,
			expected: -1,
		},
		{
			name:     "Example 3",
			nums:     []int{1},
			target:   0,
			expected: -1,
		},
		{
			name:     "Target at beginning",
			nums:     []int{4, 5, 6, 7, 0, 1, 2},
			target:   4,
			expected: 0,
		},
		{
			name:     "Target at end",
			nums:     []int{4, 5, 6, 7, 0, 1, 2},
			target:   2,
			expected: 6,
		},
		{
			name:     "Not rotated - target exists",
			nums:     []int{1, 2, 3, 4, 5},
			target:   3,
			expected: 2,
		},
		{
			name:     "Not rotated - target doesn't exist",
			nums:     []int{1, 2, 3, 4, 5},
			target:   6,
			expected: -1,
		},
		{
			name:     "Single element - match",
			nums:     []int{5},
			target:   5,
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Search(tt.nums, tt.target)
			if result != tt.expected {
				t.Errorf("Search(%v, %d) = %d, expected %d", tt.nums, tt.target, result, tt.expected)
			}
		})
	}
}

func TestSearchVerbose(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		target   int
		expected int
	}{
		{
			name:     "Example 1",
			nums:     []int{4, 5, 6, 7, 0, 1, 2},
			target:   0,
			expected: 4,
		},
		{
			name:     "Single element - match",
			nums:     []int{5},
			target:   5,
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SearchVerbose(tt.nums, tt.target)
			if result != tt.expected {
				t.Errorf("SearchVerbose(%v, %d) = %d, expected %d", tt.nums, tt.target, result, tt.expected)
			}
		})
	}
}
