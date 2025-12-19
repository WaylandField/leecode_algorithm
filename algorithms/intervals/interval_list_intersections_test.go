package intervals

import (
	"reflect"
	"testing"
)

func TestIntervalIntersection(t *testing.T) {
	tests := []struct {
		name       string
		firstList  [][]int
		secondList [][]int
		expected   [][]int
	}{
		{
			name: "Example 1",
			firstList: [][]int{
				{0, 2}, {5, 10}, {13, 23}, {24, 25},
			},
			secondList: [][]int{
				{1, 5}, {8, 12}, {15, 24}, {25, 26},
			},
			expected: [][]int{
				{1, 2}, {5, 5}, {8, 10}, {15, 23}, {24, 24}, {25, 25},
			},
		},
		{
			name: "Example 2",
			firstList: [][]int{
				{1, 3}, {5, 9},
			},
			secondList: [][]int{},
			expected:   [][]int{},
		},
		{
			name:       "Empty first list",
			firstList:  [][]int{},
			secondList: [][]int{{1, 3}},
			expected:   [][]int{},
		},
		{
			name: "No intersection",
			firstList: [][]int{
				{1, 2}, {3, 4},
			},
			secondList: [][]int{
				{5, 6}, {7, 8},
			},
			expected: [][]int{},
		},
		{
			name: "Complete overlap",
			firstList: [][]int{
				{1, 10},
			},
			secondList: [][]int{
				{2, 3}, {4, 5}, {6, 7},
			},
			expected: [][]int{
				{2, 3}, {4, 5}, {6, 7},
			},
		},
		{
			name: "Partial overlaps",
			firstList: [][]int{
				{1, 3}, {5, 9},
			},
			secondList: [][]int{
				{2, 4}, {6, 8}, {10, 12},
			},
			expected: [][]int{
				{2, 3}, {6, 8},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IntervalIntersection(tt.firstList, tt.secondList)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("IntervalIntersection(%v, %v) = %v, expected %v", tt.firstList, tt.secondList, result, tt.expected)
			}
		})
	}
}
