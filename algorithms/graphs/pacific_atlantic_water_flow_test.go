package graphs

import (
	"reflect"
	"sort"
	"testing"
)

func TestPacificAtlantic(t *testing.T) {
	tests := []struct {
		name     string
		heights  [][]int
		expected [][]int
	}{
		{
			name: "Example 1",
			heights: [][]int{
				{1, 2, 2, 3, 5},
				{3, 2, 3, 4, 4},
				{2, 4, 5, 3, 1},
				{6, 7, 1, 4, 5},
				{5, 1, 1, 2, 4},
			},
			expected: [][]int{
				{0, 4}, {1, 3}, {1, 4}, {2, 2}, {3, 0}, {3, 1}, {4, 0},
			},
		},
		{
			name: "Single cell",
			heights: [][]int{
				{1},
			},
			expected: [][]int{
				{0, 0},
			},
		},
		{
			name: "All same heights",
			heights: [][]int{
				{2, 2, 2},
				{2, 2, 2},
				{2, 2, 2},
			},
			expected: [][]int{
				{0, 0}, {0, 1}, {0, 2},
				{1, 0}, {1, 1}, {1, 2},
				{2, 0}, {2, 1}, {2, 2},
			},
		},
		{
			name:     "Empty grid",
			heights:  [][]int{},
			expected: [][]int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := PacificAtlantic(tt.heights)

			// Sort both expected and result for comparison
			sortCoordinates(tt.expected)
			sortCoordinates(result)

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("PacificAtlantic(%v) = %v, expected %v", tt.heights, result, tt.expected)
			}
		})
	}
}

func TestPacificAtlanticVerbose(t *testing.T) {
	t.Run("Simple case", func(t *testing.T) {
		heights := [][]int{
			{1, 2, 3},
			{8, 9, 4},
			{7, 6, 5},
		}
		result := PacificAtlanticVerbose(heights)

		// Just check that it returns a result without panicking
		if result == nil {
			t.Errorf("PacificAtlanticVerbose returned nil")
		}
	})
}

func TestPacificAtlanticBFS(t *testing.T) {
	t.Run("Simple case", func(t *testing.T) {
		heights := [][]int{
			{1, 2},
			{2, 1},
		}
		result := PacificAtlanticBFS(heights)

		// Just check that it returns a result without panicking
		if result == nil {
			t.Errorf("PacificAtlanticBFS returned nil")
		}
	})
}

// Helper function to sort coordinates for comparison
func sortCoordinates(coords [][]int) {
	sort.Slice(coords, func(i, j int) bool {
		if coords[i][0] != coords[j][0] {
			return coords[i][0] < coords[j][0]
		}
		return coords[i][1] < coords[j][1]
	})
}
