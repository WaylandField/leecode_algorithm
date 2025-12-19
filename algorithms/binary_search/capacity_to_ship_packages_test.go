package binarysearch
package binarysearch

import "testing"

func TestShipWithinDays(t *testing.T) {
	tests := []struct {
		name     string
		weights  []int
		days     int
		expected int
	}{
		{
			name:     "Example 1",
			weights:  []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
			days:     5,
			expected: 15,
		},
		{
			name:     "Example 2",
			weights:  []int{3, 2, 2, 4, 1, 4},
			days:     3,
			expected: 6,
		},
		{
			name:     "Example 3",
			weights:  []int{1, 2, 3, 1, 1},
			days:     4,
			expected: 3,
		},
		{
			name:     "Single weight",
			weights:  []int{5},
			days:     1,
			expected: 5,
		},
		{
			name:     "Many days",
			weights:  []int{1, 2, 3, 4, 5},
			days:     10,
			expected: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ShipWithinDays(tt.weights, tt.days)
			if result != tt.expected {
				t.Errorf("ShipWithinDays(%v, %d) = %d, expected %d", tt.weights, tt.days, result, tt.expected)
			}
		})
	}
}

func TestShipWithinDaysVerbose(t *testing.T) {
	tests := []struct {
		name     string
		weights  []int
		days     int
		expected int
	}{
		{
			name:     "Example 1",
			weights:  []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
			days:     5,
			expected: 15,
		},
		{
			name:     "Single weight",
			weights:  []int{5},
			days:     1,
			expected: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ShipWithinDaysVerbose(tt.weights, tt.days)
			if result != tt.expected {
				t.Errorf("ShipWithinDaysVerbose(%v, %d) = %d, expected %d", tt.weights, tt.days, result, tt.expected)
			}
		})
	}
}