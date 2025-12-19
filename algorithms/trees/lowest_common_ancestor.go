package trees

/*
Lowest Common Ancestor of a Binary Tree

问题描述：
给定一个二叉树，找到该树中两个指定节点的最近公共祖先。
根据百度百科中最近公共祖先的定义："对于有根树 T 的两个节点 p、q，最近公共祖先表示为一个节点 x，
满足 x 是 p、q 的祖先且 x 的深度尽可能大。"

算法思路：
DFS（深度优先搜索）：
1. 从根节点开始深度优先搜索
2. 如果当前节点为空或等于p或q，则返回当前节点
3. 递归搜索左子树和右子树
4. 如果左子树和右子树都找到了节点，则当前节点就是最近公共祖先
5. 如果只有左子树找到了节点，则返回左子树的结果
6. 如果只有右子树找到了节点，则返回右子树的结果

时间复杂度：
O(n)，其中n是二叉树的节点数，最坏情况下需要遍历所有节点。

空间复杂度：
O(h)，其中h是二叉树的高度，递归调用栈的深度。
*/

// LowestCommonAncestor 寻找二叉树的最近公共祖先
func LowestCommonAncestor(root, p, q *TreeNode) *TreeNode {
	// 基本情况：如果当前节点为空，或者当前节点就是p或q，则返回当前节点
	if root == nil || root == p || root == q {
		return root
	}
	
	// 递归搜索左子树
	left := LowestCommonAncestor(root.Left, p, q)
	
	// 递归搜索右子树
	right := LowestCommonAncestor(root.Right, p, q)
	
	// 如果左子树和右子树都找到了节点，说明当前节点就是最近公共祖先
	if left != nil && right != nil {
		return root
	}
	
	// 如果只有左子树找到了节点，返回左子树的结果
	if left != nil {
		return left
	}
	
	// 如果只有右子树找到了节点，返回右子树的结果
	if right != nil {
		return right
	}
	
	// 如果左右子树都没有找到节点，返回空
	return nil
}

// LowestCommonAncestorVerbose 带有详细注释的版本
func LowestCommonAncestorVerbose(root, p, q *TreeNode) *TreeNode {
	// 基本情况检查
	// 如果当前节点为空，说明到达了叶子节点的子节点，返回空
	// 如果当前节点就是p或q，说明找到了目标节点，返回当前节点
	if root == nil || root == p || root == q {
		return root
	}
	
	// 递归搜索左子树，寻找p或q
	// left表示在左子树中找到的p或q，或者它们的最近公共祖先
	left := LowestCommonAncestorVerbose(root.Left, p, q)
	
	// 递归搜索右子树，寻找p或q
	// right表示在右子树中找到的p或q，或者它们的最近公共祖先
	right := LowestCommonAncestorVerbose(root.Right, p, q)
	
	// 根据左右子树的搜索结果判断最近公共祖先
	
	// 情况1：左子树和右子树都找到了节点
	// 这意味着p和q分别在左右子树中，当前节点就是最近公共祖先
	if left != nil && right != nil {
		return root
	}
	
	// 情况2：只有左子树找到了节点
	// 这意味着p和q都在左子树中，最近公共祖先在左子树中
	if left != nil {
		return left
	}
	
	// 情况3：只有右子树找到了节点
	// 这意味着p和q都在右子树中，最近公共祖先在右子树中
	if right != nil {
		return right
	}
	
	// 情况4：左右子树都没有找到节点
	// 这意味着p和q都不在以当前节点为根的子树中
	return nil
}

// 示例说明：
// 二叉树：
//       3
//      / \
//     5   1
//    / \ / \
//   6  2 0  8
//     / \
//    7   4
//
// 寻找节点5和节点1的最近公共祖先：
// 1. 从根节点3开始搜索
// 2. 在左子树中寻找，找到节点5
// 3. 在右子树中寻找，找到节点1
// 4. 左右子树都找到了节点，所以节点3是最近公共祖先
//
// 寻找节点5和节点4的最近公共祖先：
// 1. 从根节点3开始搜索
// 2. 在左子树中递归搜索节点5和4
// 3. 在节点5的左子树中找不到节点4
// 4. 在节点5的右子树中找到节点4
// 5. 节点5是节点4的祖先，所以节点5是最近公共祖先