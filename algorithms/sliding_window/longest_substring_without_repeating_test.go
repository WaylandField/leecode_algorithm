package sliding_window

import "testing"

// TestLengthOfLongestSubstring 测试LengthOfLongestSubstring函数
func TestLengthOfLongestSubstring(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		expected int
	}{
		{
			name:     "Example: abcabcbb",
			s:        "abcabcbb",
			expected: 3,
		},
		{
			name:     "Example: bbbbb",
			s:        "bbbbb",
			expected: 1,
		},
		{
			name:     "Example: pwwkew",
			s:        "pwwkew",
			expected: 3,
		},
		{
			name:     "Empty string",
			s:        "",
			expected: 0,
		},
		{
			name:     "Single character",
			s:        "a",
			expected: 1,
		},
		{
			name:     "All unique characters",
			s:        "abcdef",
			expected: 6,
		},
		{
			name:     "Two same characters",
			s:        "aa",
			expected: 1,
		},
		{
			name:     "Two different characters",
			s:        "ab",
			expected: 2,
		},
		{
			name:     "String with spaces",
			s:        "a b c",
			expected: 5,
		},
		{
			name:     "Complex example: dvdf",
			s:        "dvdf",
			expected: 3,
		},
		{
			name:     "Example: anviaj",
			s:        "anviaj",
			expected: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := LengthOfLongestSubstring(tt.s)
			if result != tt.expected {
				t.Errorf("LengthOfLongestSubstring(%q) = %d, expected %d", tt.s, result, tt.expected)
			}
		})
	}
}

// TestLengthOfLongestSubstringVerbose 测试LengthOfLongestSubstringVerbose函数
func TestLengthOfLongestSubstringVerbose(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		expected int
	}{
		{
			name:     "Example: abcabcbb",
			s:        "abcabcbb",
			expected: 3,
		},
		{
			name:     "Example: bbbbb",
			s:        "bbbbb",
			expected: 1,
		},
		{
			name:     "Example: pwwkew",
			s:        "pwwkew",
			expected: 3,
		},
		{
			name:     "Empty string",
			s:        "",
			expected: 0,
		},
		{
			name:     "Single character",
			s:        "a",
			expected: 1,
		},
		{
			name:     "All unique characters",
			s:        "abcdef",
			expected: 6,
		},
		{
			name:     "Complex example: dvdf",
			s:        "dvdf",
			expected: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := LengthOfLongestSubstringVerbose(tt.s)
			if result != tt.expected {
				t.Errorf("LengthOfLongestSubstringVerbose(%q) = %d, expected %d", tt.s, result, tt.expected)
			}
		})
	}
}
