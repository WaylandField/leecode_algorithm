package binarysearch

import "testing"

func TestMinEatingSpeed(t *testing.T) {
	tests := []struct {
		name     string
		piles    []int
		h        int
		expected int
	}{
		{
			name:     "Example 1",
			piles:    []int{3, 6, 7, 11},
			h:        8,
			expected: 4,
		},
		{
			name:     "Example 2",
			piles:    []int{30, 11, 23, 4, 20},
			h:        5,
			expected: 30,
		},
		{
			name:     "Example 3",
			piles:    []int{30, 11, 23, 4, 20},
			h:        6,
			expected: 23,
		},
		{
			name:     "Single pile",
			piles:    []int{100},
			h:        1,
			expected: 100,
		},
		{
			name:     "Many hours",
			piles:    []int{1, 1, 1, 1},
			h:        10,
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MinEatingSpeed(tt.piles, tt.h)
			if result != tt.expected {
				t.Errorf("MinEatingSpeed(%v, %d) = %d, expected %d", tt.piles, tt.h, result, tt.expected)
			}
		})
	}
}

func TestMinEatingSpeedVerbose(t *testing.T) {
	tests := []struct {
		name     string
		piles    []int
		h        int
		expected int
	}{
		{
			name:     "Example 1",
			piles:    []int{3, 6, 7, 11},
			h:        8,
			expected: 4,
		},
		{
			name:     "Single pile",
			piles:    []int{100},
			h:        1,
			expected: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MinEatingSpeedVerbose(tt.piles, tt.h)
			if result != tt.expected {
				t.Errorf("MinEatingSpeedVerbose(%v, %d) = %d, expected %d", tt.piles, tt.h, result, tt.expected)
			}
		})
	}
}
