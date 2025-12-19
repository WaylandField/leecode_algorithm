package graphs

import (
	"testing"
)

func TestNumIslands(t *testing.T) {
	tests := []struct {
		name     string
		grid     [][]byte
		expected int
	}{
		{
			name: "Example 1",
			grid: [][]byte{
				{'1', '1', '1', '1', '0'},
				{'1', '1', '0', '1', '0'},
				{'1', '1', '0', '0', '0'},
				{'0', '0', '0', '0', '0'},
			},
			expected: 1,
		},
		{
			name: "Example 2",
			grid: [][]byte{
				{'1', '1', '0', '0', '0'},
				{'1', '1', '0', '0', '0'},
				{'0', '0', '1', '0', '0'},
				{'0', '0', '0', '1', '1'},
			},
			expected: 3,
		},
		{
			name: "All water",
			grid: [][]byte{
				{'0', '0', '0'},
				{'0', '0', '0'},
				{'0', '0', '0'},
			},
			expected: 0,
		},
		{
			name: "All land",
			grid: [][]byte{
				{'1', '1', '1'},
				{'1', '1', '1'},
				{'1', '1', '1'},
			},
			expected: 1,
		},
		{
			name:     "Empty grid",
			grid:     [][]byte{},
			expected: 0,
		},
		{
			name: "Single cell land",
			grid: [][]byte{
				{'1'},
			},
			expected: 1,
		},
		{
			name: "Single cell water",
			grid: [][]byte{
				{'0'},
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NumIslands(tt.grid)
			if result != tt.expected {
				t.Errorf("NumIslands(%v) = %d, expected %d", tt.grid, result, tt.expected)
			}
		})
	}
}

func TestNumIslandsVerbose(t *testing.T) {
	t.Run("Simple case", func(t *testing.T) {
		grid := [][]byte{
			{'1', '1', '0'},
			{'1', '1', '0'},
			{'0', '0', '1'},
		}
		result := NumIslandsVerbose(grid)
		expected := 2
		if result != expected {
			t.Errorf("NumIslandsVerbose() = %d, expected %d", result, expected)
		}
	})
}

func TestNumIslandsBFS(t *testing.T) {
	t.Run("Simple case", func(t *testing.T) {
		grid := [][]byte{
			{'1', '0', '1'},
			{'0', '0', '0'},
			{'1', '0', '1'},
		}
		result := NumIslandsBFS(grid)
		expected := 4
		if result != expected {
			t.Errorf("NumIslandsBFS() = %d, expected %d", result, expected)
		}
	})
}
