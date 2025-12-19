package sliding_window

import "testing"

// TestMinWindow 测试MinWindow函数
func TestMinWindow(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		t        string
		expected string
	}{
		{
			name:     "Example: ADOBECODEBANC, ABC",
			s:        "ADOBECODEBANC",
			t:        "ABC",
			expected: "BANC",
		},
		{
			name:     "Example: a, a",
			s:        "a",
			t:        "a",
			expected: "a",
		},
		{
			name:     "Example: a, aa",
			s:        "a",
			t:        "aa",
			expected: "",
		},
		{
			name:     "s equals t",
			s:        "abc",
			t:        "abc",
			expected: "abc",
		},
		{
			name:     "t has duplicate characters",
			s:        "ABBBBC",
			t:        "BB",
			expected: "BB",
		},
		{
			name:     "No valid window",
			s:        "ABC",
			t:        "DEF",
			expected: "",
		},
		{
			name:     "Empty s",
			s:        "",
			t:        "abc",
			expected: "",
		},
		{
			name:     "Empty t",
			s:        "abc",
			t:        "",
			expected: "",
		},
		{
			name:     "Window at the beginning",
			s:        "ABCDEF",
			t:        "ABC",
			expected: "ABC",
		},
		{
			name:     "Window at the end",
			s:        "ABCDEF",
			t:        "DEF",
			expected: "DEF",
		},
		{
			name:     "Complex example: aaflslflsldkalskaaa, aaaa",
			s:        "aaflslflsldkalskaaa",
			t:        "aaaa",
			expected: "alskaaa",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MinWindow(tt.s, tt.t)
			if result != tt.expected {
				t.Errorf("MinWindow(%q, %q) = %q, expected %q", tt.s, tt.t, result, tt.expected)
			}
		})
	}
}

// TestMinWindowVerbose 测试MinWindowVerbose函数
func TestMinWindowVerbose(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		t        string
		expected string
	}{
		{
			name:     "Example: ADOBECODEBANC, ABC",
			s:        "ADOBECODEBANC",
			t:        "ABC",
			expected: "BANC",
		},
		{
			name:     "Example: a, a",
			s:        "a",
			t:        "a",
			expected: "a",
		},
		{
			name:     "Example: a, aa",
			s:        "a",
			t:        "aa",
			expected: "",
		},
		{
			name:     "s equals t",
			s:        "abc",
			t:        "abc",
			expected: "abc",
		},
		{
			name:     "t has duplicate characters",
			s:        "ABBBBC",
			t:        "BB",
			expected: "BB",
		},
		{
			name:     "No valid window",
			s:        "ABC",
			t:        "DEF",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MinWindowVerbose(tt.s, tt.t)
			if result != tt.expected {
				t.Errorf("MinWindowVerbose(%q, %q) = %q, expected %q", tt.s, tt.t, result, tt.expected)
			}
		})
	}
}
