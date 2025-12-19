package two_pointers

import (
	"reflect"
	"sort"
	"testing"
)

func TestThreeSum(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		expected [][]int
	}{
		{
			name: "Example 1",
			nums: []int{-1, 0, 1, 2, -1, -4},
			expected: [][]int{
				{-1, -1, 2},
				{-1, 0, 1},
			},
		},
		{
			name:     "Empty array",
			nums:     []int{},
			expected: [][]int{},
		},
		{
			name:     "Less than 3 elements",
			nums:     []int{1, 2},
			expected: [][]int{},
		},
		{
			name:     "All zeros",
			nums:     []int{0, 0, 0},
			expected: [][]int{{0, 0, 0}},
		},
		{
			name:     "No triplets",
			nums:     []int{1, 2, 3},
			expected: [][]int{},
		},
		{
			name: "Multiple duplicates",
			nums: []int{-2, 0, 1, 1, 2},
			expected: [][]int{
				{-2, 0, 2},
				{-2, 1, 1},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ThreeSum(tt.nums)

			// Sort each triplet for comparison
			for i := range result {
				sort.Ints(result[i])
			}
			for i := range tt.expected {
				sort.Ints(tt.expected[i])
			}

			// Sort the arrays of triplets for comparison
			sort.Slice(result, func(i, j int) bool {
				for k := 0; k < 3; k++ {
					if result[i][k] != result[j][k] {
						return result[i][k] < result[j][k]
					}
				}
				return false
			})

			sort.Slice(tt.expected, func(i, j int) bool {
				for k := 0; k < 3; k++ {
					if tt.expected[i][k] != tt.expected[j][k] {
						return tt.expected[i][k] < tt.expected[j][k]
					}
				}
				return false
			})

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("ThreeSum(%v) = %v, expected %v", tt.nums, result, tt.expected)
			}
		})
	}
}

func TestThreeSumVerbose(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		expected [][]int
	}{
		{
			name: "Example 1",
			nums: []int{-1, 0, 1, 2, -1, -4},
			expected: [][]int{
				{-1, -1, 2},
				{-1, 0, 1},
			},
		},
		{
			name:     "Empty array",
			nums:     []int{},
			expected: [][]int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ThreeSumVerbose(tt.nums)

			// Sort each triplet for comparison
			for i := range result {
				sort.Ints(result[i])
			}
			for i := range tt.expected {
				sort.Ints(tt.expected[i])
			}

			// Sort the arrays of triplets for comparison
			sort.Slice(result, func(i, j int) bool {
				for k := 0; k < 3; k++ {
					if result[i][k] != result[j][k] {
						return result[i][k] < result[j][k]
					}
				}
				return false
			})

			sort.Slice(tt.expected, func(i, j int) bool {
				for k := 0; k < 3; k++ {
					if tt.expected[i][k] != tt.expected[j][k] {
						return tt.expected[i][k] < tt.expected[j][k]
					}
				}
				return false
			})

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("ThreeSumVerbose(%v) = %v, expected %v", tt.nums, result, tt.expected)
			}
		})
	}
}
