package graphs

import (
	"testing"
)

func TestCanFinish(t *testing.T) {
	tests := []struct {
		name          string
		numCourses    int
		prerequisites [][]int
		expected      bool
	}{
		{
			name:       "Example 1 - Possible schedule",
			numCourses: 2,
			prerequisites: [][]int{
				{1, 0},
			},
			expected: true,
		},
		{
			name:       "Example 2 - Impossible schedule",
			numCourses: 2,
			prerequisites: [][]int{
				{1, 0},
				{0, 1},
			},
			expected: false,
		},
		{
			name:       "Three courses - Possible",
			numCourses: 3,
			prerequisites: [][]int{
				{1, 0},
				{2, 1},
			},
			expected: true,
		},
		{
			name:          "No prerequisites",
			numCourses:    3,
			prerequisites: [][]int{},
			expected:      true,
		},
		{
			name:          "Single course",
			numCourses:    1,
			prerequisites: [][]int{},
			expected:      true,
		},
		{
			name:       "Complex cycle",
			numCourses: 4,
			prerequisites: [][]int{
				{1, 0},
				{2, 1},
				{3, 2},
				{0, 3},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CanFinish(tt.numCourses, tt.prerequisites)
			if result != tt.expected {
				t.Errorf("CanFinish(%d, %v) = %v, expected %v", tt.numCourses, tt.prerequisites, result, tt.expected)
			}
		})
	}
}

func TestCanFinishVerbose(t *testing.T) {
	t.Run("Simple case", func(t *testing.T) {
		result := CanFinishVerbose(2, [][]int{{1, 0}})
		if !result {
			t.Errorf("CanFinishVerbose(2, [[1,0]]) = false, expected true")
		}
	})
}

func TestCanFinishDFS(t *testing.T) {
	t.Run("Simple case", func(t *testing.T) {
		result := CanFinishDFS(2, [][]int{{1, 0}})
		if !result {
			t.Errorf("CanFinishDFS(2, [[1,0]]) = false, expected true")
		}
	})
}
