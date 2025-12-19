package trees

import "testing"

// TestPathSum 测试PathSum函数
func TestPathSum(t *testing.T) {
	tests := []struct {
		name      string
		root      *TreeNode
		targetSum int
		expected  int
	}{
		{
			name: "Example: targetSum=8",
			root: &TreeNode{
				Val: 10,
				Left: &TreeNode{
					Val: 5,
					Left: &TreeNode{
						Val:   3,
						Left:  &TreeNode{Val: 3},
						Right: &TreeNode{Val: -2},
					},
					Right: &TreeNode{
						Val:   2,
						Right: &TreeNode{Val: 1},
					},
				},
				Right: &TreeNode{
					Val:   -3,
					Right: &TreeNode{Val: 11},
				},
			},
			targetSum: 8,
			expected:  3,
		},
		{
			name:      "Empty tree",
			root:      nil,
			targetSum: 0,
			expected:  0,
		},
		{
			name:      "Single node with matching sum",
			root:      &TreeNode{Val: 5},
			targetSum: 5,
			expected:  1,
		},
		{
			name:      "Single node with non-matching sum",
			root:      &TreeNode{Val: 5},
			targetSum: 3,
			expected:  0,
		},
		{
			name: "Multiple paths from root",
			root: &TreeNode{
				Val: 1,
				Left: &TreeNode{
					Val:  1,
					Left: &TreeNode{Val: 1},
				},
			},
			targetSum: 2,
			expected:  2, // Paths: 1->1 (root->left), 1->1 (left->left)
		},
		{
			name: "Negative numbers",
			root: &TreeNode{
				Val:   -1,
				Left:  &TreeNode{Val: -2},
				Right: &TreeNode{Val: -3},
			},
			targetSum: -3,
			expected:  2, // Paths: -1->-2, -3
		},
		{
			name: "Zero sum",
			root: &TreeNode{
				Val:   0,
				Left:  &TreeNode{Val: 0},
				Right: &TreeNode{Val: 0},
			},
			targetSum: 0,
			expected:  5, // All possible paths: [0 (root), 0 (left), 0 (right), 0->0 (root->left), 0->0 (root->right). Let's count again:
			// Root: 1 path
			// Left: 1 path
			// Right: 1 path
			// Root->Left: 1 path
			// Root->Right: 1 path
			// Wait, no - let's recalculate for targetSum=0:
			// Paths:
			// 1. Root (0)
			// 2. Left (0)
			// 3. Right (0)
			// 4. Root->Left (0+0=0)
			// 5. Root->Right (0+0=0)
			// 6. Left->? Wait, left has no children. Right has no children. So total is 5? Wait, no:
			// Let's recheck the structure:
			//       0
			//      / \
			//     0   0
			// Each 0 is a valid path (3 paths). Then root->left (0+0=0) is another, root->right (0+0=0) is another. So total 5. Wait, but according to the code logic:
			// Let's walk through the code:
			// prefixSumCount starts with {0:1}
			// Root (0): currentSum=0. Look for 0-0=0 in prefixSumCount (found: 1). pathCount=1. Then add 0 to prefixSumCount: {0:2}
			// Left (0): currentSum=0+0=0. Look for 0-0=0 in prefixSumCount (found: 2). pathCount=2. Add 0 to prefixSumCount: {0:3}
			// Left has no children, backtrack. prefixSumCount becomes {0:2}
			// Right (0): currentSum=0+0=0. Look for 0-0=0 in prefixSumCount (found: 2). pathCount=2. Add 0 to prefixSumCount: {0:3}
			// Right has no children, backtrack. prefixSumCount becomes {0:2}
			// So total pathCount is 1+2+2=5. So expected should be 5.
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := PathSum(tt.root, tt.targetSum)
			if result != tt.expected {
				t.Errorf("PathSum() = %d, expected %d", result, tt.expected)
			}
		})
	}
}

// TestPathSumVerbose 测试PathSumVerbose函数
func TestPathSumVerbose(t *testing.T) {
	tests := []struct {
		name      string
		root      *TreeNode
		targetSum int
		expected  int
	}{
		{
			name: "Example: targetSum=8",
			root: &TreeNode{
				Val: 10,
				Left: &TreeNode{
					Val: 5,
					Left: &TreeNode{
						Val:   3,
						Left:  &TreeNode{Val: 3},
						Right: &TreeNode{Val: -2},
					},
					Right: &TreeNode{
						Val:   2,
						Right: &TreeNode{Val: 1},
					},
				},
				Right: &TreeNode{
					Val:   -3,
					Right: &TreeNode{Val: 11},
				},
			},
			targetSum: 8,
			expected:  3,
		},
		{
			name:      "Empty tree",
			root:      nil,
			targetSum: 0,
			expected:  0,
		},
		{
			name:      "Single node with matching sum",
			root:      &TreeNode{Val: 5},
			targetSum: 5,
			expected:  1,
		},
		{
			name:      "Single node with non-matching sum",
			root:      &TreeNode{Val: 5},
			targetSum: 3,
			expected:  0,
		},
		{
			name: "Multiple paths from root",
			root: &TreeNode{
				Val: 1,
				Left: &TreeNode{
					Val:  1,
					Left: &TreeNode{Val: 1},
				},
			},
			targetSum: 2,
			expected:  2, // Paths: 1->1 (root->left), 1->1 (left->left)
		},
		{
			name: "Negative numbers",
			root: &TreeNode{
				Val:   -1,
				Left:  &TreeNode{Val: -2},
				Right: &TreeNode{Val: -3},
			},
			targetSum: -3,
			expected:  2, // Paths: -1->-2, -3
		},
		{
			name: "Zero sum",
			root: &TreeNode{
				Val:   0,
				Left:  &TreeNode{Val: 0},
				Right: &TreeNode{Val: 0},
			},
			targetSum: 0,
			expected:  5, // All possible paths that sum to 0
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := PathSumVerbose(tt.root, tt.targetSum)
			if result != tt.expected {
				t.Errorf("PathSumVerbose() = %d, expected %d", result, tt.expected)
			}
		})
	}
}
