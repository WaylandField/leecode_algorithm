package trees

import "testing"

func TestLowestCommonAncestor(t *testing.T) {
	tests := []struct {
		name     string
		root     *TreeNode
		p        *TreeNode
		q        *TreeNode
		expected *TreeNode
	}{
		{
			name: "Example 1: Nodes 5 and 1",
			root: &TreeNode{
				Val: 3,
				Left: &TreeNode{
					Val: 5,
					Left: &TreeNode{Val: 6},
					Right: &TreeNode{
						Val: 2,
						Left: &TreeNode{Val: 7},
						Right: &TreeNode{Val: 4},
					},
				},
				Right: &TreeNode{
					Val: 1,
					Left: &TreeNode{Val: 0},
					Right: &TreeNode{Val: 8},
				},
			},
		expected: &TreeNode{Val: 3},
		},
		{
			name: "Example 2: Nodes 5 and 4",
			root: &TreeNode{
				Val: 3,
				Left: &TreeNode{
					Val: 5,
					Left: &TreeNode{Val: 6},
					Right: &TreeNode{
						Val: 2,
						Left: &TreeNode{Val: 7},
						Right: &TreeNode{Val: 4},
					},
				},
				Right: &TreeNode{
					Val: 1,
					Left: &TreeNode{Val: 0},
					Right: &TreeNode{Val: 8},
				},
			},
		expected: &TreeNode{Val: 5},
		},
		{
			name: "One node is root",
			root: &TreeNode{
				Val: 3,
				Left: &TreeNode{
					Val: 5,
					Left: &TreeNode{Val: 6},
					Right: &TreeNode{Val: 2},
				},
				Right: &TreeNode{Val: 1},
			},
		expected: &TreeNode{Val: 3},
		},
		{
			name: "One node is ancestor of the other",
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
		expected: &TreeNode{Val: 3},
		},
		{
			name: "Single node tree",
			root:     &TreeNode{Val: 1},
		expected: &TreeNode{Val: 1},
		},
		{
			name: "Complete binary tree",
			root: &TreeNode{
				Val: 1,
				Left: &TreeNode{
					Val: 2,
					Left: &TreeNode{Val: 4},
					Right: &TreeNode{Val: 5},
				},
				Right: &TreeNode{
					Val: 3,
					Left: &TreeNode{Val: 6},
					Right: &TreeNode{Val: 7},
				},
			},
		expected: &TreeNode{Val: 2},
		},
	}

	// Since the test cases use separate TreeNode instances, we need to modify them to use the actual nodes
	// For the first example (nodes 5 and 1)
	tests[0].p = tests[0].root.Left
	tests[0].q = tests[0].root.Right

	// For the second example (nodes 5 and 4)
	tests[1].p = tests[1].root.Left
	tests[1].q = tests[1].root.Left.Right.Right

	// For "One node is root"
	tests[2].p = tests[2].root
	tests[2].q = tests[2].root.Left

	// For "One node is ancestor of the other"
	tests[3].p = tests[3].root.Left.Left
	tests[3].q = tests[3].root.Left.Left.Left.Left

	// For "Single node tree"
	tests[4].p = tests[4].root
	tests[4].q = tests[4].root

	// For "Complete binary tree"
	tests[5].p = tests[5].root.Left.Left
	tests[5].q = tests[5].root.Left.Right

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := LowestCommonAncestor(tt.root, tt.p, tt.q)
			if result == nil {
				t.Errorf("LowestCommonAncestor() returned nil, expected non-nil node with value %d", tt.expected.Val)
				return
			}
			if result.Val != tt.expected.Val {
				t.Errorf("LowestCommonAncestor() = %v, want %v", result.Val, tt.expected.Val)
			}
		})
	}
}

func TestLowestCommonAncestorVerbose(t *testing.T) {
	// Test with the example from the file description
	root := &TreeNode{
		Val: 3,
		Left: &TreeNode{
			Val: 5,
			Left: &TreeNode{Val: 6},
			Right: &TreeNode{
				Val: 2,
				Left: &TreeNode{Val: 7},
				Right: &TreeNode{Val: 4},
			},
		},
		Right: &TreeNode{
			Val: 1,
			Left: &TreeNode{Val: 0},
			Right: &TreeNode{Val: 8},
		},
	}

	p := root.Left      // Node 5
	q := root.Right     // Node 1
	expectedVal := 3

	result := LowestCommonAncestorVerbose(root, p, q)
	if result == nil {
		t.Errorf("LowestCommonAncestorVerbose() returned nil, expected non-nil node with value %d", expectedVal)
		return
	}
	if result.Val != expectedVal {
		t.Errorf("LowestCommonAncestorVerbose() = %v, want %v", result.Val, expectedVal)
	}

	// Test another case where one node is ancestor of the other
	p = root.Left      // Node 5
	q = root.Left.Right.Right // Node 4
	expectedVal = 5

	result = LowestCommonAncestorVerbose(root, p, q)
	if result == nil {
		t.Errorf("LowestCommonAncestorVerbose() returned nil, expected non-nil node with value %d", expectedVal)
		return
	}
	if result.Val != expectedVal {
		t.Errorf("LowestCommonAncestorVerbose() = %v, want %v", result.Val, expectedVal)
	}
}