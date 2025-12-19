package stack

import (
	"testing"
)

func TestEvalRPN(t *testing.T) {
	tests := []struct {
		name     string
		tokens   []string
		expected int
	}{
		{
			name:     "Example 1",
			tokens:   []string{"2", "1", "+", "3", "*"},
			expected: 9,
		},
		{
			name:     "Example 2",
			tokens:   []string{"4", "13", "5", "/", "+"},
			expected: 6,
		},
		{
			name:     "Example 3",
			tokens:   []string{"10", "6", "9", "3", "+", "-11", "*", "/", "*", "17", "+", "5", "+"},
			expected: 22,
		},
		{
			name:     "Single number",
			tokens:   []string{"42"},
			expected: 42,
		},
		{
			name:     "Negative result",
			tokens:   []string{"4", "3", "-"},
			expected: 1,
		},
		{
			name:     "Division with truncation",
			tokens:   []string{"7", "3", "/"},
			expected: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := EvalRPN(tt.tokens)
			if result != tt.expected {
				t.Errorf("EvalRPN(%v) = %d, expected %d", tt.tokens, result, tt.expected)
			}
		})
	}
}

func TestEvalRPNVerbose(t *testing.T) {
	tests := []struct {
		name     string
		tokens   []string
		expected int
	}{
		{
			name:     "Example 1",
			tokens:   []string{"2", "1", "+", "3", "*"},
			expected: 9,
		},
		{
			name:     "Single number",
			tokens:   []string{"42"},
			expected: 42,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := EvalRPNVerbose(tt.tokens)
			if result != tt.expected {
				t.Errorf("EvalRPNVerbose(%v) = %d, expected %d", tt.tokens, result, tt.expected)
			}
		})
	}
}
