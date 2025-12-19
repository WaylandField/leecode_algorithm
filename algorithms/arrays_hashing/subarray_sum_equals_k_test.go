package arrays_hashing

import "testing"

func TestSubarraySum(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		k        int
		expected int
	}{
		{
			name:     "Example 1",
			nums:     []int{1, 1, 1},
			k:        2,
			expected: 2,
		},
		{
			name:     "Example 2",
			nums:     []int{1, 2, 3},
			k:        3,
			expected: 2,
		},
		{
			name:     "With negative numbers",
			nums:     []int{1, -1, 0},
			k:        0,
			expected: 3,
		},
		{
			name:     "All zeros",
			nums:     []int{0, 0, 0},
			k:        0,
			expected: 6,
		},
		{
			name:     "Empty array",
			nums:     []int{},
			k:        0,
			expected: 0,
		},
		{
			name:     "Single element match",
			nums:     []int{5},
			k:        5,
			expected: 1,
		},
		{
			name:     "Single element no match",
			nums:     []int{5},
			k:        3,
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SubarraySum(tt.nums, tt.k)
			if result != tt.expected {
				t.Errorf("SubarraySum(%v, %d) = %d, expected %d", tt.nums, tt.k, result, tt.expected)
			}
		})
	}
}

func TestSubarraySumVerbose(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		k        int
		expected int
	}{
		{
			name:     "Example 1",
			nums:     []int{1, 1, 1},
			k:        2,
			expected: 2,
		},
		{
			name:     "With negative numbers",
			nums:     []int{1, -1, 0},
			k:        0,
			expected: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := SubarraySumVerbose(tt.nums, tt.k)
			if result != tt.expected {
				t.Errorf("SubarraySumVerbose(%v, %d) = %d, expected %d", tt.nums, tt.k, result, tt.expected)
			}
		})
	}
}
