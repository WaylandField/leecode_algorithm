package dp

import (
	"testing"
)

func TestRob(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		expected int
	}{
		{
			name:     "Example 1",
			nums:     []int{1, 2, 3, 1},
			expected: 4, // Rob house 1 (money = 1) and house 3 (money = 3)
		},
		{
			name:     "Example 2",
			nums:     []int{2, 7, 9, 3, 1},
			expected: 12, // Rob house 1 (2) + house 3 (9) + house 5 (1) = 12
		},
		{
			name:     "Single house",
			nums:     []int{5},
			expected: 5,
		},
		{
			name:     "Two houses",
			nums:     []int{2, 3},
			expected: 3, // Rob the house with more money
		},
		{
			name:     "Empty array",
			nums:     []int{},
			expected: 0,
		},
		{
			name:     "All same values",
			nums:     []int{2, 2, 2, 2},
			expected: 4, // Rob house 1 and 3 or house 2 and 4
		},
		{
			name:     "Decreasing values",
			nums:     []int{5, 3, 2, 1},
			expected: 7, // Rob house 1 (5) and house 3 (2)
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Rob(tt.nums)
			if result != tt.expected {
				t.Errorf("Rob(%v) = %d, expected %d", tt.nums, result, tt.expected)
			}
		})
	}
}
