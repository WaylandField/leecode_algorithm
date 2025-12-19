package two_pointers

import "testing"

func TestMaxArea(t *testing.T) {
	tests := []struct {
		name     string
		height   []int
		expected int
	}{
		{
			name:     "Example 1",
			height:   []int{1, 8, 6, 2, 5, 4, 8, 3, 7},
			expected: 49,
		},
		{
			name:     "Example 2",
			height:   []int{1, 1},
			expected: 1,
		},
		{
			name:     "Increasing heights",
			height:   []int{1, 2, 3, 4, 5},
			expected: 6,
		},
		{
			name:     "Decreasing heights",
			height:   []int{5, 4, 3, 2, 1},
			expected: 6,
		},
		{
			name:     "Single element",
			height:   []int{5},
			expected: 0,
		},
		{
			name:     "Two elements",
			height:   []int{1, 2},
			expected: 1,
		},
		{
			name:     "Large gap with high walls",
			height:   []int{10, 0, 0, 0, 0, 0, 0, 0, 0, 10},
			expected: 90,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MaxArea(tt.height)
			if result != tt.expected {
				t.Errorf("MaxArea(%v) = %d, expected %d", tt.height, result, tt.expected)
			}
		})
	}
}
