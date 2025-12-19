package intervals

import (
	"testing"
)

func TestEraseOverlapIntervals(t *testing.T) {
	tests := []struct {
		name      string
		intervals [][]int
		expected  int
	}{
		{
			name: "Example 1",
			intervals: [][]int{
				{1, 2}, {2, 3}, {3, 4}, {1, 3},
			},
			expected: 1,
		},
		{
			name: "Example 2",
			intervals: [][]int{
				{1, 2}, {1, 2}, {1, 2},
			},
			expected: 2,
		},
		{
			name: "Example 3",
			intervals: [][]int{
				{1, 2}, {2, 3},
			},
			expected: 0,
		},
		{
			name:      "No intervals",
			intervals: [][]int{},
			expected:  0,
		},
		{
			name: "Single interval",
			intervals: [][]int{
				{1, 2},
			},
			expected: 0,
		},
		{
			name: "All intervals overlap",
			intervals: [][]int{
				{1, 10}, {2, 3}, {4, 5}, {6, 7},
			},
			expected: 3,
		},
		{
			name: "Some intervals overlap",
			intervals: [][]int{
				{1, 2}, {2, 3}, {3, 4}, {1, 3},
			},
			expected: 1,
		},
		{
			name: "Unsorted intervals",
			intervals: [][]int{
				{3, 4}, {1, 2}, {2, 3}, {1, 3},
			},
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := EraseOverlapIntervals(tt.intervals)
			if result != tt.expected {
				t.Errorf("EraseOverlapIntervals(%v) = %d, expected %d", tt.intervals, result, tt.expected)
			}
		})
	}
}
