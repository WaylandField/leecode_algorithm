package trees

import "testing"

// TestIsValidBST 测试IsValidBST函数
func TestIsValidBST(t *testing.T) {
	tests := []struct {
		name     string
		root     *TreeNode
		expected bool
	}{
		{
			name: "Valid BST",
			root: &TreeNode{
				Val: 2,
				Left: &TreeNode{Val: 1},
				Right: &TreeNode{Val: 3},
			},
			expected: true,
		},
		{
			name: "Invalid BST - Right child violates",
			root: &TreeNode{
				Val: 5,
				Left: &TreeNode{Val: 1},
				Right: &TreeNode{
					Val: 4,
					Left: &TreeNode{Val: 3},
					Right: &TreeNode{Val: 6},
				},
			},
			expected: false,
		},
		{
			name: "Invalid BST - Left child violates",
			root: &TreeNode{
				Val: 5,
				Left: &TreeNode{
					Val: 6,
					Left: &TreeNode{Val: 3},
					Right: &TreeNode{Val: 7},
				},
				Right: &TreeNode{Val: 8},
			},
			expected: false,
		},
		{
			name:      "Empty tree",
			root:      nil,
			expected: true,
		},
		{
			name:      "Single node",
			root:      &TreeNode{Val: 5},
			expected: true,
		},
		{
			name: "Left skewed tree",
			root: &TreeNode{
				Val: 3,
				Left: &TreeNode{
					Val: 2,
					Left: &TreeNode{Val: 1},
				},
			},
			expected: true,
		},
		{
			name: "Right skewed tree",
			root: &TreeNode{
				Val: 1,
				Right: &TreeNode{
					Val: 2,
					Right: &TreeNode{Val: 3},
				},
			},
			expected: true,
		},
		{
			name: "Invalid BST - Equal values",
			root: &TreeNode{
				Val: 2,
				Left: &TreeNode{Val: 2},
				Right: &TreeNode{Val: 3},
			},
			expected: false,
		},
		{
			name: "Valid BST with negative numbers",
			root: &TreeNode{
				Val: -2,
				Left: &TreeNode{Val: -3},
				Right: &TreeNode{Val: -1},
			},
			expected: true,
		},
		{
			name: "Invalid BST with deep violation",
			root: &TreeNode{
				Val: 10,
				Left: &TreeNode{Val: 5},
				Right: &TreeNode{
					Val: 15,
					Left: &TreeNode{Val: 6},  // 6 < 10, violates BST property
					Right: &TreeNode{Val: 20},
				},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidBST(tt.root)
			if result != tt.expected {
				t.Errorf("IsValidBST() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

// TestIsValidBSTVerbose 测试IsValidBSTVerbose函数
func TestIsValidBSTVerbose(t *testing.T) {
	tests := []struct {
		name     string
		root     *TreeNode
		expected bool
	}{
		{
			name: "Valid BST",
			root: &TreeNode{
				Val: 2,
				Left: &TreeNode{Val: 1},
				Right: &TreeNode{Val: 3},
			},
			expected: true,
		},
		{
			name: "Invalid BST - Right child violates",
			root: &TreeNode{
				Val: 5,
				Left: &TreeNode{Val: 1},
				Right: &TreeNode{
					Val: 4,
					Left: &TreeNode{Val: 3},
					Right: &TreeNode{Val: 6},
				},
			},
			expected: false,
		},
		{
			name:      "Empty tree",
			root:      nil,
			expected: true,
		},
		{
			name:      "Single node",
			root:      &TreeNode{Val: 5},
			expected: true,
		},
		{
			name: "Left skewed tree",
			root: &TreeNode{
				Val: 3,
				Left: &TreeNode{
					Val: 2,
					Left: &TreeNode{Val: 1},
				},
			},
			expected: true,
		},
		{
			name: "Right skewed tree",
			root: &TreeNode{
				Val: 1,
				Right: &TreeNode{
					Val: 2,
					Right: &TreeNode{Val: 3},
				},
			},
			expected: true,
		},
		{
			name: "Invalid BST - Equal values",
			root: &TreeNode{
				Val: 2,
				Left: &TreeNode{Val: 2},
				Right: &TreeNode{Val: 3},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidBSTVerbose(tt.root)
			if result != tt.expected {
				t.Errorf("IsValidBSTVerbose() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

// TestIsValidBSTInOrder 测试IsValidBSTInOrder函数
func TestIsValidBSTInOrder(t *testing.T) {
	tests := []struct {
		name     string
		root     *TreeNode
		expected bool
	}{
		{
			name: "Valid BST",
			root: &TreeNode{
				Val: 2,
				Left: &TreeNode{Val: 1},
				Right: &TreeNode{Val: 3},
			},
			expected: true,
		},
		{
			name: "Invalid BST - Right child violates",
			root: &TreeNode{
				Val: 5,
				Left: &TreeNode{Val: 1},
				Right: &TreeNode{
					Val: 4,
					Left: &TreeNode{Val: 3},
					Right: &TreeNode{Val: 6},
				},
			},
			expected: false,
		},
		{
			name:      "Empty tree",
			root:      nil,
			expected: true,
		},
		{
			name:      "Single node",
			root:      &TreeNode{Val: 5},
			expected: true,
		},
		{
			name: "Left skewed tree",
			root: &TreeNode{
				Val: 3,
				Left: &TreeNode{
					Val: 2,
					Left: &TreeNode{Val: 1},
				},
			},
			expected: true,
		},
		{
			name: "Right skewed tree",
			root: &TreeNode{
				Val: 1,
				Right: &TreeNode{
					Val: 2,
					Right: &TreeNode{Val: 3},
				},
			},
			expected: true,
		},
		{
			name: "Invalid BST - Equal values",
			root: &TreeNode{
				Val: 2,
				Left: &TreeNode{Val: 2},
				Right: &TreeNode{Val: 3},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidBSTInOrder(tt.root)
			if result != tt.expected {
				t.Errorf("IsValidBSTInOrder() = %v, expected %v", result, tt.expected)
			}
		})
	}
}
