package graphs

import (
	"testing"
)

func TestOrangesRotting(t *testing.T) {
	tests := []struct {
		name     string
		grid     [][]int
		expected int
	}{
		{
			name: "Example 1",
			grid: [][]int{
				{2, 1, 1},
				{1, 1, 0},
				{0, 1, 1},
			},
			expected: 4,
		},
		{
			name: "Example 2",
			grid: [][]int{
				{2, 1, 1},
				{0, 1, 1},
				{1, 0, 1},
			},
			expected: -1,
		},
		{
			name: "Example 3",
			grid: [][]int{
				{0, 2},
			},
			expected: 0,
		},
		{
			name: "All fresh oranges",
			grid: [][]int{
				{1, 1, 1},
				{1, 1, 1},
				{1, 1, 1},
			},
			expected: -1,
		},
		{
			name: "All empty cells",
			grid: [][]int{
				{0, 0, 0},
				{0, 0, 0},
				{0, 0, 0},
			},
			expected: 0,
		},
		{
			name: "Single rotten orange",
			grid: [][]int{
				{2},
			},
			expected: 0,
		},
		{
			name: "Single fresh orange",
			grid: [][]int{
				{1},
			},
			expected: -1,
		},
		{
			name: "Single empty cell",
			grid: [][]int{
				{0},
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := OrangesRotting(tt.grid)
			if result != tt.expected {
				t.Errorf("OrangesRotting(%v) = %d, expected %d", tt.grid, result, tt.expected)
			}
		})
	}
}

func TestOrangesRottingVerbose(t *testing.T) {
	t.Run("Simple case", func(t *testing.T) {
		grid := [][]int{
			{2, 1, 1},
			{1, 1, 0},
			{0, 1, 1},
		}
		result := OrangesRottingVerbose(grid)
		expected := 4
		if result != expected {
			t.Errorf("OrangesRottingVerbose() = %d, expected %d", result, expected)
		}
	})
}
