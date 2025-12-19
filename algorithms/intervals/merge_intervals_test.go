package intervals

import (
	"reflect"
	"testing"
)

func TestMerge(t *testing.T) {
	tests := []struct {
		name      string
		intervals [][]int
		expected  [][]int
	}{
		{
			name: "Example 1",
			intervals: [][]int{
				{1, 3}, {2, 6}, {8, 10}, {15, 18},
			},
			expected: [][]int{
				{1, 6}, {8, 10}, {15, 18},
			},
		},
		{
			name: "Example 2",
			intervals: [][]int{
				{1, 4}, {4, 5},
			},
			expected: [][]int{
				{1, 5},
			},
		},
		{
			name: "No overlap",
			intervals: [][]int{
				{1, 2}, {3, 4}, {5, 6},
			},
			expected: [][]int{
				{1, 2}, {3, 4}, {5, 6},
			},
		},
		{
			name: "All overlap",
			intervals: [][]int{
				{1, 10}, {2, 3}, {4, 5}, {6, 7},
			},
			expected: [][]int{
				{1, 10},
			},
		},
		{
			name: "Single interval",
			intervals: [][]int{
				{1, 3},
			},
			expected: [][]int{
				{1, 3},
			},
		},
		{
			name:      "Empty intervals",
			intervals: [][]int{},
			expected:  [][]int{},
		},
		{
			name: "Unsorted intervals",
			intervals: [][]int{
				{8, 10}, {1, 3}, {2, 6}, {15, 18},
			},
			expected: [][]int{
				{1, 6}, {8, 10}, {15, 18},
			},
		},
		{
			name: "Nested intervals",
			intervals: [][]int{
				{1, 10}, {2, 6}, {3, 5},
			},
			expected: [][]int{
				{1, 10},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Merge(tt.intervals)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Merge(%v) = %v, expected %v", tt.intervals, result, tt.expected)
			}
		})
	}
}
