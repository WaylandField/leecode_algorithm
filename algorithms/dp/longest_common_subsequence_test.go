package dp

import (
	"testing"
)

func TestLongestCommonSubsequence(t *testing.T) {
	tests := []struct {
		name     string
		text1    string
		text2    string
		expected int
	}{
		{
			name:     "Example 1",
			text1:    "abcde",
			text2:    "ace",
			expected: 3, // "ace"
		},
		{
			name:     "Example 2",
			text1:    "abc",
			text2:    "abc",
			expected: 3, // "abc"
		},
		{
			name:     "Example 3",
			text1:    "abc",
			text2:    "def",
			expected: 0, // no common subsequence
		},
		{
			name:     "Empty first string",
			text1:    "",
			text2:    "abc",
			expected: 0,
		},
		{
			name:     "Empty second string",
			text1:    "abc",
			text2:    "",
			expected: 0,
		},
		{
			name:     "Both empty",
			text1:    "",
			text2:    "",
			expected: 0,
		},
		{
			name:     "Repeated characters",
			text1:    "aab",
			text2:    "azb",
			expected: 2, // "ab"
		},
		{
			name:     "Long strings",
			text1:    "bl",
			text2:    "yby",
			expected: 1, // "b"
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := LongestCommonSubsequence(tt.text1, tt.text2)
			if result != tt.expected {
				t.Errorf("LongestCommonSubsequence(%q, %q) = %d, expected %d", tt.text1, tt.text2, result, tt.expected)
			}
		})
	}
}
