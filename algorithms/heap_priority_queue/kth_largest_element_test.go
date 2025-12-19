package heap_priority_queue

import (
	"testing"
)

func TestFindKthLargest(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		k        int
		expected int
	}{
		{
			name:     "Example 1",
			nums:     []int{3, 2, 1, 5, 6, 4},
			k:        2,
			expected: 5,
		},
		{
			name:     "Example 2",
			nums:     []int{3, 2, 3, 1, 2, 4, 5, 5, 6},
			k:        4,
			expected: 4,
		},
		{
			name:     "Single element",
			nums:     []int{1},
			k:        1,
			expected: 1,
		},
		{
			name:     "Two elements - k=1",
			nums:     []int{2, 1},
			k:        1,
			expected: 2,
		},
		{
			name:     "Two elements - k=2",
			nums:     []int{2, 1},
			k:        2,
			expected: 1,
		},
		{
			name:     "All same elements",
			nums:     []int{2, 2, 2, 2},
			k:        2,
			expected: 2,
		},
		{
			name:     "Descending order",
			nums:     []int{6, 5, 4, 3, 2, 1},
			k:        3,
			expected: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FindKthLargest(tt.nums, tt.k)
			if result != tt.expected {
				t.Errorf("FindKthLargest(%v, %d) = %d, expected %d", tt.nums, tt.k, result, tt.expected)
			}
		})
	}
}

func TestFindKthLargestVerbose(t *testing.T) {
	t.Run("Simple case", func(t *testing.T) {
		nums := []int{3, 2, 1, 5, 6, 4}
		k := 2
		result := FindKthLargestVerbose(nums, k)
		expected := 5
		if result != expected {
			t.Errorf("FindKthLargestVerbose() = %d, expected %d", result, expected)
		}
	})
}
