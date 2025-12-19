package sliding_window

import "testing"

// TestCharacterReplacement 测试CharacterReplacement函数
func TestCharacterReplacement(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		k        int
		expected int
	}{
		{
			name:     "Example: ABAB, k=2",
			s:        "ABAB",
			k:        2,
			expected: 4,
		},
		{
			name:     "Example: AABABBA, k=1",
			s:        "AABABBA",
			k:        1,
			expected: 4,
		},
		{
			name:     "Empty string",
			s:        "",
			k:        0,
			expected: 0,
		},
		{
			name:     "Single character",
			s:        "A",
			k:        0,
			expected: 1,
		},
		{
			name:     "All same characters",
			s:        "AAAA",
			k:        0,
			expected: 4,
		},
		{
			name:     "Need to replace all characters",
			s:        "ABCD",
			k:        3,
			expected: 4,
		},
		{
			name:     "Longest substring at beginning",
			s:        "AAABC",
			k:        1,
			expected: 5,
		},
		{
			name:     "Longest substring at end",
			s:        "ABCAAA",
			k:        1,
			expected: 5,
		},
		{
			name:     "Longest substring in middle",
			s:        "ABAAABBC",
			k:        2,
			expected: 7,
		},
		{
			name:     "k equals string length",
			s:        "ABCD",
			k:        4,
			expected: 4,
		},
		{
			name:     "k is zero",
			s:        "ABABAB",
			k:        0,
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CharacterReplacement(tt.s, tt.k)
			if result != tt.expected {
				t.Errorf("CharacterReplacement(%q, %d) = %d, expected %d", tt.s, tt.k, result, tt.expected)
			}
		})
	}
}

// TestCharacterReplacementOptimized 测试CharacterReplacementOptimized函数
func TestCharacterReplacementOptimized(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		k        int
		expected int
	}{
		{
			name:     "Example: ABAB, k=2",
			s:        "ABAB",
			k:        2,
			expected: 4,
		},
		{
			name:     "Example: AABABBA, k=1",
			s:        "AABABBA",
			k:        1,
			expected: 4,
		},
		{
			name:     "Empty string",
			s:        "",
			k:        0,
			expected: 0,
		},
		{
			name:     "Single character",
			s:        "A",
			k:        0,
			expected: 1,
		},
		{
			name:     "All same characters",
			s:        "AAAA",
			k:        0,
			expected: 4,
		},
		{
			name:     "Need to replace all characters",
			s:        "ABCD",
			k:        3,
			expected: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CharacterReplacementOptimized(tt.s, tt.k)
			if result != tt.expected {
				t.Errorf("CharacterReplacementOptimized(%q, %d) = %d, expected %d", tt.s, tt.k, result, tt.expected)
			}
		})
	}
}

// TestCharacterReplacementVerbose 测试CharacterReplacementVerbose函数
func TestCharacterReplacementVerbose(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		k        int
		expected int
	}{
		{
			name:     "Example: ABAB, k=2",
			s:        "ABAB",
			k:        2,
			expected: 4,
		},
		{
			name:     "Example: AABABBA, k=1",
			s:        "AABABBA",
			k:        1,
			expected: 4,
		},
		{
			name:     "Empty string",
			s:        "",
			k:        0,
			expected: 0,
		},
		{
			name:     "Single character",
			s:        "A",
			k:        0,
			expected: 1,
		},
		{
			name:     "All same characters",
			s:        "AAAA",
			k:        0,
			expected: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CharacterReplacementVerbose(tt.s, tt.k)
			if result != tt.expected {
				t.Errorf("CharacterReplacementVerbose(%q, %d) = %d, expected %d", tt.s, tt.k, result, tt.expected)
			}
		})
	}
}
