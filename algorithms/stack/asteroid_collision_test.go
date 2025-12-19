package stack

import (
	"reflect"
	"testing"
)

func TestAsteroidCollision(t *testing.T) {
	tests := []struct {
		name      string
		asteroids []int
		expected  []int
	}{
		{
			name:      "Example 1",
			asteroids: []int{5, 10, -5},
			expected:  []int{5, 10},
		},
		{
			name:      "Example 2",
			asteroids: []int{8, -8},
			expected:  []int{},
		},
		{
			name:      "Example 3",
			asteroids: []int{10, 2, -5},
			expected:  []int{10},
		},
		{
			name:      "All moving right",
			asteroids: []int{1, 2, 3},
			expected:  []int{1, 2, 3},
		},
		{
			name:      "All moving left",
			asteroids: []int{-1, -2, -3},
			expected:  []int{-1, -2, -3},
		},
		{
			name:      "No collision",
			asteroids: []int{-1, 1},
			expected:  []int{-1, 1},
		},
		{
			name:      "Complex case",
			asteroids: []int{-2, -1, 1, 2},
			expected:  []int{-2, -1, 1, 2},
		},
		{
			name:      "Empty array",
			asteroids: []int{},
			expected:  []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := AsteroidCollision(tt.asteroids)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("AsteroidCollision(%v) = %v, expected %v", tt.asteroids, result, tt.expected)
			}
		})
	}
}

func TestAsteroidCollisionVerbose(t *testing.T) {
	tests := []struct {
		name      string
		asteroids []int
		expected  []int
	}{
		{
			name:      "Example 1",
			asteroids: []int{5, 10, -5},
			expected:  []int{5, 10},
		},
		{
			name:      "Example 2",
			asteroids: []int{8, -8},
			expected:  []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := AsteroidCollisionVerbose(tt.asteroids)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("AsteroidCollisionVerbose(%v) = %v, expected %v", tt.asteroids, result, tt.expected)
			}
		})
	}
}
