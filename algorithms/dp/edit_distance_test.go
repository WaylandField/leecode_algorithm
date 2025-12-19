package dp

import (
	"testing"
)

func TestMinDistance(t *testing.T) {
	tests := []struct {
		name     string
		word1    string
		word2    string
		expected int
	}{
		{
			name:     "Example 1",
			word1:    "horse",
			word2:    "ros",
			expected: 3,
		},
		{
			name:     "Example 2",
			word1:    "intention",
			word2:    "execution",
			expected: 5,
		},
		{
			name:     "Empty first word",
			word1:    "",
			word2:    "abc",
			expected: 3,
		},
		{
			name:     "Empty second word",
			word1:    "abc",
			word2:    "",
			expected: 3,
		},
		{
			name:     "Both empty",
			word1:    "",
			word2:    "",
			expected: 0,
		},
		{
			name:     "Same words",
			word1:    "same",
			word2:    "same",
			expected: 0,
		},
		{
			name:     "One character difference",
			word1:    "a",
			word2:    "b",
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MinDistance(tt.word1, tt.word2)
			if result != tt.expected {
				t.Errorf("MinDistance(%q, %q) = %d, expected %d", tt.word1, tt.word2, result, tt.expected)
			}
		})
	}
}
