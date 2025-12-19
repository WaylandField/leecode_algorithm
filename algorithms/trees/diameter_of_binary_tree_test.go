package trees

import "testing"

func TestDiameterOfBinaryTree(t *testing.T) {
	tests := []struct {
		name     string
		root     *TreeNode
		expected int
	}{
		{
			name: "Example 1",
			root: &TreeNode{
				Val: 1,
				Left: &TreeNode{
					Val: 2,
					Left: &TreeNode{Val: 4},
					Right: &TreeNode{Val: 5},
				},
				Right: &TreeNode{Val: 3},
			},
			expected: 3,
		},
		{
			name:     "Empty tree",
			root:     nil,
			expected: 0,
		},
		{
			name:     "Single node",
			root:     &TreeNode{Val: 1},
			expected: 0,
		},
		{
			name: "Left skewed tree",
			root: &TreeNode{
				Val: 1,
				Left: &TreeNode{
					Val: 2,
					Left: &TreeNode{
						Val: 3,
						Left: &TreeNode{
							Val: 4,
							Left: &TreeNode{Val: 5},
						},
					},
				},
			},
			expected: 4,
		},
		{
			name: "Right skewed tree",
			root: &TreeNode{
				Val: 1,
				Right: &TreeNode{
					Val: 2,
					Right: &TreeNode{
						Val: 3,
						Right: &TreeNode{
							Val: 4,
							Right: &TreeNode{Val: 5},
						},
					},
				},
			},
			expected: 4,
		},
		{
			name: "Diameter through root",
			root: &TreeNode{
				Val: 1,
				Left: &TreeNode{
					Val: 2,
					Left: &TreeNode{
						Val: 3,
						Left: &TreeNode{Val: 4},
					},
				},
				Right: &TreeNode{
					Val: 5,
					Right: &TreeNode{
						Val: 6,
						Right: &TreeNode{
							Val: 7,
							Right: &TreeNode{Val: 8},
						},
					},
				},
			},
			expected: 7, // Left depth: 3 (edges), Right depth: 4 (edges), diameter: 3+4=7
		},
		{
			name: "Diameter not through root",
			root: &TreeNode{
				Val: 1,
				Left: &TreeNode{
					Val: 2,
					Left: &TreeNode{
						Val: 3,
						Left: &TreeNode{Val: 4},
						Right: &TreeNode{Val: 5},
					},
					Right: &TreeNode{
						Val: 6,
						Left: &TreeNode{
							Val: 7,
							Right: &TreeNode{
								Val: 8,
								Right: &TreeNode{Val: 9},
							},
						},
					},
				},
				Right: &TreeNode{Val: 10},
			},
			expected: 6, // Path: 4 -> 3 -> 2 -> 6 -> 7 -> 8 -> 9, which has 6 edges
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DiameterOfBinaryTree(tt.root)
			if result != tt.expected {
				t.Errorf("DiameterOfBinaryTree() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestDiameterOfBinaryTreeVerbose(t *testing.T) {
	tests := []struct {
		name     string
		root     *TreeNode
		expected int
	}{
		{
			name: "Example 1",
			root: &TreeNode{
				Val: 1,
				Left: &TreeNode{
					Val: 2,
					Left: &TreeNode{Val: 4},
					Right: &TreeNode{Val: 5},
				},
				Right: &TreeNode{Val: 3},
			},
			expected: 3,
		},
		{
			name:     "Single node",
			root:     &TreeNode{Val: 1},
			expected: 0,
		},
		{
			name: "Left skewed tree",
			root: &TreeNode{
				Val: 1,
				Left: &TreeNode{
					Val: 2,
					Left: &TreeNode{
						Val: 3,
						Left: &TreeNode{Val: 4},
					},
				},
			},
			expected: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DiameterOfBinaryTreeVerbose(tt.root)
			if result != tt.expected {
				t.Errorf("DiameterOfBinaryTreeVerbose() = %v, want %v", result, tt.expected)
			}
		})
	}
}