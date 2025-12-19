package intervals

import (
	"testing"
)

func TestMinMeetingRooms(t *testing.T) {
	tests := []struct {
		name      string
		intervals [][]int
		expected  int
	}{
		{
			name: "Example 1",
			intervals: [][]int{
				{0, 30}, {5, 10}, {15, 20},
			},
			expected: 2,
		},
		{
			name: "Example 2",
			intervals: [][]int{
				{7, 10}, {2, 4},
			},
			expected: 1,
		},
		{
			name: "Overlapping meetings",
			intervals: [][]int{
				{9, 10}, {4, 9}, {4, 17},
			},
			expected: 2,
		},
		{
			name: "Many overlapping meetings",
			intervals: [][]int{
				{1, 5}, {8, 9}, {8, 9},
			},
			expected: 2,
		},
		{
			name: "Single meeting",
			intervals: [][]int{
				{1, 2},
			},
			expected: 1,
		},
		{
			name:      "No meetings",
			intervals: [][]int{},
			expected:  0,
		},
		{
			name: "Back-to-back meetings",
			intervals: [][]int{
				{1, 2}, {2, 3}, {3, 4},
			},
			expected: 1,
		},
		{
			name: "All same time",
			intervals: [][]int{
				{1, 3}, {1, 3}, {1, 3},
			},
			expected: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MinMeetingRooms(tt.intervals)
			if result != tt.expected {
				t.Errorf("MinMeetingRooms(%v) = %d, expected %d", tt.intervals, result, tt.expected)
			}
		})
	}
}
