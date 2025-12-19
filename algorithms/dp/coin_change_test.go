package dp
package dp

import (
	"testing"
)

func TestCoinChange(t *testing.T) {
	tests := []struct {
		name     string
		coins    []int
		amount   int
		expected int
	}{
		{
			name:     "Example 1",
			coins:    []int{1, 3, 4},
			amount:   6,
			expected: 2, // 3 + 3
		},
		{
			name:     "Example 2",
			coins:    []int{2},
			amount:   3,
			expected: -1, // impossible
		},
		{
			name:     "Example 3",
			coins:    []int{1},
			amount:   0,
			expected: 0, // no coins needed
		},
		{
			name:     "Single coin match",
			coins:    []int{5},
			amount:   5,
			expected: 1,
		},
		{
			name:     "Multiple coins",
			coins:    []int{1, 2, 5},
			amount:   11,
			expected: 3, // 5 + 5 + 1
		},
		{
			name:     "Impossible amount",
			coins:    []int{2, 5},
			amount:   3,
			expected: -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CoinChange(tt.coins, tt.amount)
			if result != tt.expected {
				t.Errorf("CoinChange(%v, %d) = %d, expected %d", tt.coins, tt.amount, result, tt.expected)
			}
		})
	}
}