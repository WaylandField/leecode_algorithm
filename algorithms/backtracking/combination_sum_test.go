package backtracking

import (
	"reflect"
	"sort"
	"testing"
)

func TestCombinationSum(t *testing.T) {
	tests := []struct {
		name       string
		candidates []int
		target     int
		expected   [][]int
	}{
		{
			name:       "Example 1",
			candidates: []int{2, 3, 6, 7},
			target:     7,
			expected: [][]int{
				{2, 2, 3}, {7},
			},
		},
		{
			name:       "Example 2",
			candidates: []int{2, 3, 5},
			target:     8,
			expected: [][]int{
				{2, 2, 2, 2}, {2, 3, 3}, {3, 5},
			},
		},
		{
			name:       "Example 3",
			candidates: []int{2},
			target:     1,
			expected:   [][]int{},
		},
		{
			name:       "Single candidate",
			candidates: []int{1},
			target:     3,
			expected: [][]int{
				{1, 1, 1},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CombinationSum(tt.candidates, tt.target)

			// Sort both expected and result for comparison
			sortSliceOfSlices(result)
			sortSliceOfSlices(tt.expected)

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("CombinationSum(%v, %d) = %v, expected %v", tt.candidates, tt.target, result, tt.expected)
			}
		})
	}
}

func TestCombinationSumVerbose(t *testing.T) {
	tests := []struct {
		name       string
		candidates []int
		target     int
		expected   [][]int
	}{
		{
			name:       "Example 1",
			candidates: []int{2, 3, 6, 7},
			target:     7,
			expected: [][]int{
				{2, 2, 3}, {7},
			},
		},
		{
			name:       "Single candidate",
			candidates: []int{1},
			target:     2,
			expected: [][]int{
				{1, 1},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CombinationSumVerbose(tt.candidates, tt.target)

			// Sort both expected and result for comparison
			sortSliceOfSlices(result)
			sortSliceOfSlices(tt.expected)

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("CombinationSumVerbose(%v, %d) = %v, expected %v", tt.candidates, tt.target, result, tt.expected)
			}
		})
	}
}

// Helper function to sort slices for comparison (same as in subsets_test.go)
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
