package bitmanipulation

import (
	"testing"
)

func TestMaxProduct(t *testing.T) {
	tests := []struct {
		name     string
		words    []string
		expected int
	}{
		{
			name:     "Example 1",
			words:    []string{"abcw", "baz", "foo", "bar", "xtfn", "abcdef"},
			expected: 16, // "abcw" and "xtfn" => 4 * 4 = 16
		},
		{
			name:     "Example 2",
			words:    []string{"a", "ab", "abc", "d", "cd", "bcd", "abcd"},
			expected: 4, // "ab" and "cd" => 2 * 2 = 4
		},
		{
			name:     "Example 3",
			words:    []string{"a", "aa", "aaa", "aaaa"},
			expected: 0, // All words share the letter 'a'
		},
		{
			name:     "Single word",
			words:    []string{"hello"},
			expected: 0, // Need at least two words
		},
		{
			name:     "Two words with no common letters",
			words:    []string{"abc", "def"},
			expected: 9, // 3 * 3 = 9
		},
		{
			name:     "Two words with common letters",
			words:    []string{"abc", "bcd"},
			expected: 0, // Share 'b' and 'c'
		},
		{
			name:     "Empty array",
			words:    []string{},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MaxProduct(tt.words)
			if result != tt.expected {
				t.Errorf("MaxProduct(%v) = %d, expected %d", tt.words, result, tt.expected)
			}
		})
	}
}
