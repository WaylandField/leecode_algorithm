package bitmanipulation

import (
	"reflect"
	"testing"
)

func TestCountBits(t *testing.T) {
	tests := []struct {
		name     string
		n        int
		expected []int
	}{
		{
			name:     "Example 1",
			n:        2,
			expected: []int{0, 1, 1},
		},
		{
			name:     "Example 2",
			n:        5,
			expected: []int{0, 1, 1, 2, 1, 2},
		},
		{
			name:     "Zero",
			n:        0,
			expected: []int{0},
		},
		{
			name:     "One",
			n:        1,
			expected: []int{0, 1},
		},
		{
			name:     "Eight",
			n:        8,
			expected: []int{0, 1, 1, 2, 1, 2, 2, 3, 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CountBits(tt.n)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("CountBits(%d) = %v, expected %v", tt.n, result, tt.expected)
			}
		})
	}
}
