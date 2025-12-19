package sliding_window

import "testing"

// TestLongestOnes 测试LongestOnes函数
func TestLongestOnes(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		k        int
		expected int
	}{
		{
			name:     "Example: [1,1,1,0,0,0,1,1,1,1,0], k=2",
			nums:     []int{1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 0},
			k:        2,
			expected: 6,
		},
		{
			name:     "Example: [0,0,1,1,0,0,1,1,1,0,1,1,0,0,0,1,1,1,1], k=3",
			nums:     []int{0, 0, 1, 1, 0, 0, 1, 1, 1, 0, 1, 1, 0, 0, 0, 1, 1, 1, 1},
			k:        3,
			expected: 10,
		},
		{
			name:     "Empty array",
			nums:     []int{},
			k:        0,
			expected: 0,
		},
		{
			name:     "All 1s",
			nums:     []int{1, 1, 1, 1},
			k:        0,
			expected: 4,
		},
		{
			name:     "All 0s, k=2",
			nums:     []int{0, 0, 0, 0},
			k:        2,
			expected: 2,
		},
		{
			name:     "All 0s, k equals array length",
			nums:     []int{0, 0, 0, 0},
			k:        4,
			expected: 4,
		},
		{
			name:     "Single 1",
			nums:     []int{1},
			k:        0,
			expected: 1,
		},
		{
			name:     "Single 0, k=1",
			nums:     []int{0},
			k:        1,
			expected: 1,
		},
		{
			name:     "Single 0, k=0",
			nums:     []int{0},
			k:        0,
			expected: 0,
		},
		{
			name:     "Alternating 0s and 1s, k=1",
			nums:     []int{0, 1, 0, 1, 0, 1},
			k:        1,
			expected: 3,
		},
		{
			name:     "k=0",
			nums:     []int{1, 0, 1, 1, 0, 1},
			k:        0,
			expected: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := LongestOnes(tt.nums, tt.k)
			if result != tt.expected {
				t.Errorf("LongestOnes(%v, %d) = %d, expected %d", tt.nums, tt.k, result, tt.expected)
			}
		})
	}
}

// TestLongestOnesVerbose 测试LongestOnesVerbose函数
func TestLongestOnesVerbose(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		k        int
		expected int
	}{
		{
			name:     "Example: [1,1,1,0,0,0,1,1,1,1,0], k=2",
			nums:     []int{1, 1, 1, 0, 0, 0, 1, 1, 1, 1, 0},
			k:        2,
			expected: 6,
		},
		{
			name:     "Example: [0,0,1,1,0,0,1,1,1,0,1,1,0,0,0,1,1,1,1], k=3",
			nums:     []int{0, 0, 1, 1, 0, 0, 1, 1, 1, 0, 1, 1, 0, 0, 0, 1, 1, 1, 1},
			k:        3,
			expected: 10,
		},
		{
			name:     "Empty array",
			nums:     []int{},
			k:        0,
			expected: 0,
		},
		{
			name:     "All 1s",
			nums:     []int{1, 1, 1, 1},
			k:        0,
			expected: 4,
		},
		{
			name:     "All 0s, k=2",
			nums:     []int{0, 0, 0, 0},
			k:        2,
			expected: 2,
		},
		{
			name:     "Single 1",
			nums:     []int{1},
			k:        0,
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := LongestOnesVerbose(tt.nums, tt.k)
			if result != tt.expected {
				t.Errorf("LongestOnesVerbose(%v, %d) = %d, expected %d", tt.nums, tt.k, result, tt.expected)
			}
		})
	}
}
