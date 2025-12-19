package greedy
package greedy

import (
	"testing"
)

func TestCanCompleteCircuit(t *testing.T) {
	tests := []struct {
		name     string
		gas      []int
		cost     []int
		expected int
	}{
		{
			name:     "Example 1",
			gas:      []int{1, 2, 3, 4, 5},
			cost:     []int{3, 4, 5, 1, 2},
			expected: 3,
		},
		{
			name:     "Example 2",
			gas:      []int{2, 3, 4},
			cost:     []int{3, 4, 3},
			expected: -1,
		},
		{
			name:     "Single station - possible",
			gas:      []int{5},
			cost:     []int{3},
			expected: 0,
		},
		{
			name:     "Single station - impossible",
			gas:      []int{2},
			cost:     []int{3},
			expected: -1,
		},
		{
			name:     "Equal gas and cost",
			gas:      []int{3, 3, 3},
			cost:     []int{3, 3, 3},
			expected: 0,
		},
		{
			name:     "Large difference",
			gas:      []int{10, 1, 1, 1, 1},
			cost:     []int{1, 1, 1, 1, 1},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CanCompleteCircuit(tt.gas, tt.cost)
			if result != tt.expected {
				t.Errorf("CanCompleteCircuit(%v, %v) = %d, expected %d", tt.gas, tt.cost, result, tt.expected)
			}
		})
	}
}

func TestCanCompleteCircuitVerbose(t *testing.T) {
	t.Run("Simple case", func(t *testing.T) {
		gas := []int{1, 2, 3, 4, 5}
		cost := []int{3, 4, 5, 1, 2}
		result := CanCompleteCircuitVerbose(gas, cost)
		expected := 3
		if result != expected {
			t.Errorf("CanCompleteCircuitVerbose() = %d, expected %d", result, expected)
		}
	})
}

func TestCanCompleteCircuitBruteForce(t *testing.T) {
	t.Run("Simple case", func(t *testing.T) {
		gas := []int{1, 2, 3, 4, 5}
		cost := []int{3, 4, 5, 1, 2}
		result := CanCompleteCircuitBruteForce(gas, cost)
		expected := 3
		if result != expected {
			t.Errorf("CanCompleteCircuitBruteForce() = %d, expected %d", result, expected)
		}
	})
}