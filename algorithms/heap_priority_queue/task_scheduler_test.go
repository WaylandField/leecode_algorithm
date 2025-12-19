package heap_priority_queue

import (
	"testing"
)

func TestLeastInterval(t *testing.T) {
	tests := []struct {
		name     string
		tasks    []byte
		n        int
		expected int
	}{
		{
			name:     "Example 1",
			tasks:    []byte{'A', 'A', 'A', 'B', 'B', 'B'},
			n:        2,
			expected: 8,
		},
		{
			name:     "Example 2",
			tasks:    []byte{'A', 'A', 'A', 'B', 'B', 'B'},
			n:        0,
			expected: 6,
		},
		{
			name:     "Example 3",
			tasks:    []byte{'A', 'A', 'A', 'A', 'A', 'A', 'B', 'C', 'D', 'E', 'F', 'G'},
			n:        2,
			expected: 16,
		},
		{
			name:     "Single task",
			tasks:    []byte{'A'},
			n:        2,
			expected: 1,
		},
		{
			name:     "All different tasks",
			tasks:    []byte{'A', 'B', 'C', 'D'},
			n:        2,
			expected: 4,
		},
		{
			name:     "No cooldown needed",
			tasks:    []byte{'A', 'A', 'B', 'B'},
			n:        1,
			expected: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := LeastInterval(tt.tasks, tt.n)
			if result != tt.expected {
				t.Errorf("LeastInterval(%v, %d) = %d, expected %d", tt.tasks, tt.n, result, tt.expected)
			}
		})
	}
}

func TestLeastIntervalVerbose(t *testing.T) {
	t.Run("Simple case", func(t *testing.T) {
		tasks := []byte{'A', 'A', 'A', 'B', 'B', 'B'}
		n := 2
		result := LeastIntervalVerbose(tasks, n)
		expected := 8
		if result != expected {
			t.Errorf("LeastIntervalVerbose() = %d, expected %d", result, expected)
		}
	})
}

func TestLeastIntervalMath(t *testing.T) {
	t.Run("Simple case", func(t *testing.T) {
		tasks := []byte{'A', 'A', 'A', 'B', 'B', 'B'}
		n := 2
		result := LeastIntervalMath(tasks, n)
		expected := 8
		if result != expected {
			t.Errorf("LeastIntervalMath() = %d, expected %d", result, expected)
		}
	})
}
