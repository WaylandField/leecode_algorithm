package arrays_hashing

import "testing"

func TestLongestConsecutive(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{
			name:     "Example 1",
			input:    []int{100, 4, 200, 1, 3, 2},
			expected: 4,
		},
		{
			name:     "Example 2",
			input:    []int{0, 3, 7, 2, 5, 8, 4, 6, 0, 1},
			expected: 9,
		},
		{
			name:     "Empty array",
			input:    []int{},
			expected: 0,
		},
		{
			name:     "Single element",
			input:    []int{5},
			expected: 1,
		},
		{
			name:     "No consecutive elements",
			input:    []int{1, 3, 5, 7, 9},
			expected: 1,
		},
		{
			name:     "All same elements",
			input:    []int{2, 2, 2, 2},
			expected: 1,
		},
		{
			name:     "Negative numbers",
			input:    []int{-1, 0, 1, 2, -2},
			expected: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := LongestConsecutive(tt.input)
			if result != tt.expected {
				t.Errorf("LongestConsecutive(%v) = %d, expected %d", tt.input, result, tt.expected)
			}
		})
	}
}

func TestLongestConsecutiveVerbose(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{
			name:     "Example 1",
			input:    []int{100, 4, 200, 1, 3, 2},
			expected: 4,
		},
		{
			name:     "Empty array",
			input:    []int{},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := LongestConsecutiveVerbose(tt.input)
			if result != tt.expected {
				t.Errorf("LongestConsecutiveVerbose(%v) = %d, expected %d", tt.input, result, tt.expected)
			}
		})
	}
}
