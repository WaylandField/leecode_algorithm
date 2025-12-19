package intervals
package intervals

import (
	"reflect"
	"testing"
)

func TestInsert(t *testing.T) {
	tests := []struct {
		name       string
		intervals  [][]int
		newInterval []int
		expected   [][]int
	}{
		{
			name: "Example 1",
			intervals: [][]int{
				{1, 3}, {6, 9},
			},
			newInterval: []int{2, 5},
			expected: [][]int{
				{1, 5}, {6, 9},
			},
		},
		{
			name: "Example 2",
			intervals: [][]int{
				{1, 2}, {3, 5}, {6, 7}, {8, 10}, {12, 16},
			},
			newInterval: []int{4, 8},
			expected: [][]int{
				{1, 2}, {3, 10}, {12, 16},
			},
		},
		{
			name: "Insert at beginning",
			intervals: [][]int{
				{3, 5}, {7, 9},
			},
			newInterval: []int{1, 2},
			expected: [][]int{
				{1, 2}, {3, 5}, {7, 9},
			},
		},
		{
			name: "Insert at end",
			intervals: [][]int{
				{1, 2}, {3, 4},
			},
			newInterval: []int{5, 6},
			expected: [][]int{
				{1, 2}, {3, 4}, {5, 6},
			},
		},
		{
			name: "Merge with multiple intervals",
			intervals: [][]int{
				{1, 2}, {3, 4}, {5, 6}, {7, 8},
			},
			newInterval: []int{2, 7},
			expected: [][]int{
				{1, 8},
			},
		},
		{
			name:       "Empty intervals",
			intervals:  [][]int{},
			newInterval: []int{5, 7},
			expected: [][]int{
				{5, 7},
			},
		},
		{
			name: "No overlap - middle",
			intervals: [][]int{
				{1, 2}, {5, 6},
			},
			newInterval: []int{3, 4},
			expected: [][]int{
				{1, 2}, {3, 4}, {5, 6},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Insert(tt.intervals, tt.newInterval)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Insert(%v, %v) = %v, expected %v", tt.intervals, tt.newInterval, result, tt.expected)
			}
		})
	}
}