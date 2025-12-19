package greedy

import (
	"testing"
)

func TestCanJump(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		expected bool
	}{
		{
			name:     "Example 1",
			nums:     []int{2, 3, 1, 1, 4},
			expected: true,
		},
		{
			name:     "Example 2",
			nums:     []int{3, 2, 1, 0, 4},
			expected: false,
		},
		{
			name:     "Single element - reachable",
			nums:     []int{0},
			expected: true,
		},
		{
			name:     "Single element - unreachable",
			nums:     []int{1},
			expected: true,
		},
		{
			name:     "All zeros except last",
			nums:     []int{0, 0, 0, 0, 1},
			expected: false,
		},
		{
			name:     "All ones",
			nums:     []int{1, 1, 1, 1},
			expected: true,
		},
		{
			name:     "Large first jump",
			nums:     []int{10, 1, 1, 1, 1},
			expected: true,
		},
		{
			name:     "Empty array",
			nums:     []int{},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CanJump(tt.nums)
			if result != tt.expected {
				t.Errorf("CanJump(%v) = %v, expected %v", tt.nums, result, tt.expected)
			}
		})
	}
}

func TestCanJumpVerbose(t *testing.T) {
	t.Run("Simple case", func(t *testing.T) {
		nums := []int{2, 3, 1, 1, 4}
		result := CanJumpVerbose(nums)
		expected := true
		if result != expected {
			t.Errorf("CanJumpVerbose() = %v, expected %v", result, expected)
		}
	})
}
