package bitmanipulation

import (
	"reflect"
	"sort"
	"testing"
)

func TestSubsets(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		expected [][]int
	}{
		{
			name: "Example 1",
			nums: []int{1, 2, 3},
			expected: [][]int{
				{}, {1}, {2}, {3}, {1, 2}, {1, 3}, {2, 3}, {1, 2, 3},
			},
		},
		{
			name: "Single element",
			nums: []int{0},
			expected: [][]int{
				{}, {0},
			},
		},
		{
			name:     "Empty array",
			nums:     []int{},
			expected: [][]int{{}},
		},
		{
			name: "Two elements",
			nums: []int{1, 2},
			expected: [][]int{
				{}, {1}, {2}, {1, 2},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Subsets(tt.nums)

			// Sort both expected and result for comparison
			sortSliceOfSlices(tt.expected)
			sortSliceOfSlices(result)

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Subsets(%v) = %v, expected %v", tt.nums, result, tt.expected)
			}
		})
	}
}

// Helper function to sort slices for comparison
func sortSliceOfSlices(slices [][]int) {
	// Sort each individual slice
	for _, slice := range slices {
		sort.Ints(slice)
	}

	// Sort the slice of slices by length and then lexicographically
	sort.Slice(slices, func(i, j int) bool {
		if len(slices[i]) != len(slices[j]) {
			return len(slices[i]) < len(slices[j])
		}
		for k := range slices[i] {
			if slices[i][k] != slices[j][k] {
				return slices[i][k] < slices[j][k]
			}
		}
		return false
	})
}
