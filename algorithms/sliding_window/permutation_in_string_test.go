package sliding_window

import "testing"

// TestCheckInclusion 测试CheckInclusion函数
func TestCheckInclusion(t *testing.T) {
	tests := []struct {
		name     string
		s1       string
		s2       string
		expected bool
	}{
		{
			name:     "Example: ab, eidbaooo",
			s1:       "ab",
			s2:       "eidbaooo",
			expected: true,
		},
		{
			name:     "Example: ab, eidboaoo",
			s1:       "ab",
			s2:       "eidboaoo",
			expected: false,
		},
		{
			name:     "Example: a, ab",
			s1:       "a",
			s2:       "ab",
			expected: true,
		},
		{
			name:     "s1 longer than s2",
			s1:       "abc",
			s2:       "ab",
			expected: false,
		},
		{
			name:     "s1 equals s2",
			s1:       "abc",
			s2:       "abc",
			expected: true,
		},
		{
			name:     "s1 is permutation of s2",
			s1:       "abc",
			s2:       "bca",
			expected: true,
		},
		{
			name:     "empty s1",
			s1:       "",
			s2:       "abc",
			expected: true,
		},
		{
			name:     "empty s2",
			s1:       "abc",
			s2:       "",
			expected: false,
		},
		{
			name:     "both empty",
			s1:       "",
			s2:       "",
			expected: true,
		},
		{
			name:     "s2 contains s1 permutation at the beginning",
			s1:       "abc",
			s2:       "abcdef",
			expected: true,
		},
		{
			name:     "s2 contains s1 permutation at the end",
			s1:       "abc",
			s2:       "defabc",
			expected: true,
		},
		{
			name:     "s2 contains s1 permutation in the middle",
			s1:       "abc",
			s2:       "defabcghi",
			expected: true,
		},
		{
			name:     "s1 has duplicate characters",
			s1:       "aab",
			s2:       "eidbaaooo",
			expected: true,
		},
		{
			name:     "no permutation",
			s1:       "abc",
			s2:       "defgh",
			expected: false,
		},
		{
			name:     "complex case: abcd, ocdab",
			s1:       "abcd",
			s2:       "ocdab",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckInclusion(tt.s1, tt.s2)
			if result != tt.expected {
				t.Errorf("CheckInclusion(%q, %q) = %v, expected %v", tt.s1, tt.s2, result, tt.expected)
			}
		})
	}
}

// TestCheckInclusionVerbose 测试CheckInclusionVerbose函数
func TestCheckInclusionVerbose(t *testing.T) {
	tests := []struct {
		name     string
		s1       string
		s2       string
		expected bool
	}{
		{
			name:     "Example: ab, eidbaooo",
			s1:       "ab",
			s2:       "eidbaooo",
			expected: true,
		},
		{
			name:     "Example: ab, eidboaoo",
			s1:       "ab",
			s2:       "eidboaoo",
			expected: false,
		},
		{
			name:     "Example: a, ab",
			s1:       "a",
			s2:       "ab",
			expected: true,
		},
		{
			name:     "s1 longer than s2",
			s1:       "abc",
			s2:       "ab",
			expected: false,
		},
		{
			name:     "s1 equals s2",
			s1:       "abc",
			s2:       "abc",
			expected: true,
		},
		{
			name:     "s1 has duplicate characters",
			s1:       "aab",
			s2:       "eidbaaooo",
			expected: true,
		},
		{
			name:     "no permutation",
			s1:       "abc",
			s2:       "defgh",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckInclusionVerbose(tt.s1, tt.s2)
			if result != tt.expected {
				t.Errorf("CheckInclusionVerbose(%q, %q) = %v, expected %v", tt.s1, tt.s2, result, tt.expected)
			}
		})
	}
}