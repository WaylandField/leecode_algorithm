package binarysearch

import "testing"

func TestFindPeakElement(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		expected int
	}{
		{
			name:     "Example 1",
			nums:     []int{1, 2, 3, 1},
			expected: 2,
		},
		{
			name:     "Example 2",
			nums:     []int{1, 2, 1, 3, 5, 6, 4},
			expected: 5, // Could also be 1 or 6
		},
		{
			name:     "Single element",
			nums:     []int{5},
			expected: 0,
		},
		{
			name:     "Two elements - first is peak",
			nums:     []int{3, 1},
			expected: 0,
		},
		{
			name:     "Two elements - second is peak",
			nums:     []int{1, 3},
			expected: 1,
		},
		{
			name:     "Ascending order",
			nums:     []int{1, 2, 3, 4, 5},
			expected: 4,
		},
		{
			name:     "Descending order",
			nums:     []int{5, 4, 3, 2, 1},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FindPeakElement(tt.nums)
			// Validate that the result is indeed a peak
			if result < 0 || result >= len(tt.nums) {
				t.Errorf("FindPeakElement(%v) = %d, invalid index", tt.nums, result)
				return
			}

			// Check if it's a peak
			isPeak := true
			if result > 0 && tt.nums[result-1] > tt.nums[result] {
				isPeak = false
			}
			if result < len(tt.nums)-1 && tt.nums[result+1] > tt.nums[result] {
				isPeak = false
			}

			if !isPeak {
				t.Errorf("FindPeakElement(%v) = %d, but it's not a peak", tt.nums, result)
			}
		})
	}
}

func TestFindPeakElementVerbose(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		expected int
	}{
		{
			name:     "Example 1",
			nums:     []int{1, 2, 3, 1},
			expected: 2,
		},
		{
			name:     "Single element",
			nums:     []int{5},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FindPeakElementVerbose(tt.nums)
			// Validate that the result is indeed a peak
			if result < 0 || result >= len(tt.nums) {
				t.Errorf("FindPeakElementVerbose(%v) = %d, invalid index", tt.nums, result)
				return
			}

			// Check if it's a peak
			isPeak := true
			if result > 0 && tt.nums[result-1] > tt.nums[result] {
				isPeak = false
			}
			if result < len(tt.nums)-1 && tt.nums[result+1] > tt.nums[result] {
				isPeak = false
			}

			if !isPeak {
				t.Errorf("FindPeakElementVerbose(%v) = %d, but it's not a peak", tt.nums, result)
			}
		})
	}
}
