package bitmanipulation
package bitmanipulation

import (
	"testing"
)

func TestGetSum(t *testing.T) {
	tests := []struct {
		name     string
		a        int
		b        int
		expected int
	}{
		{
			name:     "Positive numbers",
			a:        1,
			b:        2,
			expected: 3,
		},
		{
			name:     "Negative and positive",
			a:        -2,
			b:        3,
			expected: 1,
		},
		{
			name:     "Both negative",
			a:        -2,
			b:        -3,
			expected: -5,
		},
		{
			name:     "Zero and positive",
			a:        0,
			b:        5,
			expected: 5,
		},
		{
			name:     "Zero and negative",
			a:        0,
			b:        -5,
			expected: -5,
		},
		{
			name:     "Both zero",
			a:        0,
			b:        0,
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetSum(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("GetSum(%d, %d) = %d, expected %d", tt.a, tt.b, result, tt.expected)
			}
		})
	}
}