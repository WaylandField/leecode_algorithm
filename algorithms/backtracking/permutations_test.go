package backtracking

import (
	"reflect"
	"sort"
	"testing"
)

func TestPermute(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected [][]int
	}{
		{
			name:  "Example 1",
			input: []int{1, 2, 3},
			expected: [][]int{
				{1, 2, 3}, {1, 3, 2}, {2, 1, 3}, {2, 3, 1}, {3, 1, 2}, {3, 2, 1},
			},
		},
		{
			name:  "Two elements",
			input: []int{0, 1},
			expected: [][]int{
				{0, 1}, {1, 0},
			},
		},
		{
			name:  "Single element",
			input: []int{1},
			expected: [][]int{
				{1},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Permute(tt.input)

			// Sort both expected and result for comparison
			sortSliceOfSlices(result)
			sortSliceOfSlices(tt.expected)

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Permute(%v) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestPermuteVerbose(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected [][]int
	}{
		{
			name:  "Example 1",
			input: []int{1, 2, 3},
			expected: [][]int{
				{1, 2, 3}, {1, 3, 2}, {2, 1, 3}, {2, 3, 1}, {3, 1, 2}, {3, 2, 1},
			},
		},
		{
			name:  "Two elements",
			input: []int{0, 1},
			expected: [][]int{
				{0, 1}, {1, 0},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := PermuteVerbose(tt.input)

			// Sort both expected and result for comparison
			sortSliceOfSlices(result)
			sortSliceOfSlices(tt.expected)

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("PermuteVerbose(%v) = %v, expected %v", tt.input, result, tt.expected)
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
