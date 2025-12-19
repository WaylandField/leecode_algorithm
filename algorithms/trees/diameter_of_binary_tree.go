package trees

/*
Diameter of Binary Tree

问题描述：
给定一棵二叉树，你需要计算它的直径长度。一棵二叉树的直径长度是任意两个结点路径长度中的最大值。
这条路径可能穿过也可能不穿过根结点。

算法思路：
后序DFS：
1. 二叉树的直径等于所有节点的左右子树深度之和的最大值
2. 使用后序遍历，先计算左右子树的深度
3. 对于每个节点，计算通过该节点的路径长度（左子树深度+右子树深度）
4. 更新全局最大直径
5. 返回当前节点为根的子树的最大深度

时间复杂度：
O(n)，其中n是二叉树的节点数，每个节点都要被访问一次。

空间复杂度：
O(h)，其中h是二叉树的高度，递归调用栈的深度。
*/

// DiameterOfBinaryTree 计算二叉树的直径
func DiameterOfBinaryTree(root *TreeNode) int {
	// 全局变量存储最大直径
	maxDiameter := 0
	
	// 计算二叉树的深度，并在过程中更新最大直径
	calculateDepth(root, &maxDiameter)
	
	return maxDiameter
}

// calculateDepth 计算二叉树的深度，并更新最大直径
func calculateDepth(node *TreeNode, maxDiameter *int) int {
	// 基本情况：空节点的深度为0
	if node == nil {
		return 0
	}
	
	// 递归计算左子树的深度
	leftDepth := calculateDepth(node.Left, maxDiameter)
	
	// 递归计算右子树的深度
	rightDepth := calculateDepth(node.Right, maxDiameter)
	
	// 计算通过当前节点的路径长度（左子树深度+右子树深度）
	currentDiameter := leftDepth + rightDepth
	
	// 更新全局最大直径
	if currentDiameter > *maxDiameter {
		*maxDiameter = currentDiameter
	}
	
	// 返回当前节点为根的子树的最大深度
	return max(leftDepth, rightDepth) + 1
}

// max 返回两个整数中的较大值
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// DiameterOfBinaryTreeVerbose 带有详细注释的版本
func DiameterOfBinaryTreeVerbose(root *TreeNode) int {
	// 使用一个整数变量存储最大直径
	// 在Go中，我们需要通过指针来修改这个变量的值
	maxDiameter := 0
	
	// 调用辅助函数计算二叉树的深度，并在过程中更新最大直径
	calculateDepthVerbose(root, &maxDiameter)
	
	// 返回计算得到的最大直径
	return maxDiameter
}

// calculateDepthVerbose 计算二叉树的深度，并更新最大直径
func calculateDepthVerbose(node *TreeNode, maxDiameter *int) int {
	// 基本情况：如果当前节点为空，深度为0
	if node == nil {
		return 0
	}
	
	// 后序遍历：先递归计算左子树的深度
	leftDepth := calculateDepthVerbose(node.Left, maxDiameter)
	
	// 后序遍历：再递归计算右子树的深度
	rightDepth := calculateDepthVerbose(node.Right, maxDiameter)
	
	// 计算通过当前节点的路径长度
	// 这条路径从左子树的最深节点经过当前节点到达右子树的最深节点
	currentDiameter := leftDepth + rightDepth
	
	// 更新全局最大直径
	// 如果通过当前节点的路径长度大于已知的最大直径，则更新最大直径
	if currentDiameter > *maxDiameter {
		*maxDiameter = currentDiameter
	}
	
	// 返回当前节点为根的子树的最大深度
	// 等于左右子树的最大深度加1（当前节点）
	return max(leftDepth, rightDepth) + 1
}

// 示例说明：
// 二叉树：
//       1
//      / \
//     2   3
//    / \
//   4   5
//
// 计算过程：
// 节点4：左深度=0，右深度=0，通过节点4的路径长度=0+0=0，返回深度=1
// 节点5：左深度=0，右深度=0，通过节点5的路径长度=0+0=0，返回深度=1
// 节点2：左深度=1，右深度=1，通过节点2的路径长度=1+1=2，maxDiameter=2，返回深度=2
// 节点3：左深度=0，右深度=0，通过节点3的路径长度=0+0=0，maxDiameter=2，返回深度=1
// 节点1：左深度=2，右深度=1，通过节点1的路径长度=2+1=3，maxDiameter=3，返回深度=3
//
// 最大直径为3，路径为4->2->1->3