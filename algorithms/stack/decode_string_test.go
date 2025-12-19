package stack

import (
	"testing"
)

func TestDecodeString(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		expected string
	}{
		{
			name:     "Example 1",
			s:        "3[a]2[bc]",
			expected: "aaabcbc",
		},
		{
			name:     "Example 2",
			s:        "3[a2[c]]",
			expected: "accaccacc",
		},
		{
			name:     "Example 3",
			s:        "2[abc]3[cd]ef",
			expected: "abcabccdcdcdef",
		},
		{
			name:     "Nested encoding",
			s:        "3[z]2[2[y]pq4[2[jk]e1[f]]]ef",
			expected: "zzzyypqjkjkefjkjkefjkjkefjkjkefyypqjkjkefjkjkefjkjkefjkjkefef",
		},
		{
			name:     "Simple case",
			s:        "abc",
			expected: "abc",
		},
		{
			name:     "Single repetition",
			s:        "2[a]",
			expected: "aa",
		},
		{
			name:     "Empty string",
			s:        "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DecodeString(tt.s)
			if result != tt.expected {
				t.Errorf("DecodeString(%q) = %q, expected %q", tt.s, result, tt.expected)
			}
		})
	}
}

func TestDecodeStringVerbose(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		expected string
	}{
		{
			name:     "Example 1",
			s:        "3[a]2[bc]",
			expected: "aaabcbc",
		},
		{
			name:     "Simple case",
			s:        "abc",
			expected: "abc",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DecodeStringVerbose(tt.s)
			if result != tt.expected {
				t.Errorf("DecodeStringVerbose(%q) = %q, expected %q", tt.s, result, tt.expected)
			}
		})
	}
}
