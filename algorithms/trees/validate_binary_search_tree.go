package trees

/*
Validate Binary Search Tree

问题描述：
给你一个二叉树的根节点 root，判断其是否是一个有效的二叉搜索树。
有效二叉搜索树定义如下：
- 节点的左子树只包含小于当前节点的数。
- 节点的右子树只包含大于当前节点的数。
- 所有左子树和右子树自身必须也是二叉搜索树。

算法思路：
中序遍历：
1. 二叉搜索树的中序遍历结果是严格递增的序列
2. 对二叉树进行中序遍历
3. 检查遍历结果是否为严格递增序列

另一种思路是递归验证：
1. 对每个节点，检查其值是否在合法范围内
2. 左子树的合法范围是(min, node.Val)
3. 右子树的合法范围是(node.Val, max)

时间复杂度：
O(n)，其中n是二叉树的节点数，每个节点都要被访问一次。

空间复杂度：
O(n)，递归调用栈的深度最多为n（最坏情况下二叉树退化为链表）。
*/

// isValidBST 递归验证二叉搜索树
func IsValidBST(root *TreeNode) bool {
	return validate(root, nil, nil)
}

// validate 递归验证节点是否在合法范围内
func validate(node *TreeNode, min, max *int) bool {
	// 空节点是有效的二叉搜索树
	if node == nil {
		return true
	}
	
	// 检查当前节点是否违反了最小值约束
	if min != nil && node.Val <= *min {
		return false
	}
	
	// 检查当前节点是否违反了最大值约束
	if max != nil && node.Val >= *max {
		return false
	}
	
	// 递归验证左子树和右子树
	// 左子树的上界是当前节点的值
	// 右子树的下界是当前节点的值
	return validate(node.Left, min, &node.Val) && validate(node.Right, &node.Val, max)
}

// IsValidBSTVerbose 带有详细注释的版本
func IsValidBSTVerbose(root *TreeNode) bool {
	// 调用辅助函数进行验证，初始时没有最小值和最大值约束
	return validateVerbose(root, nil, nil)
}

// validateVerbose 递归验证节点是否在合法范围内
func validateVerbose(node *TreeNode, min, max *int) bool {
	// 空节点被认为是有效的二叉搜索树
	// 这是递归的基本情况
	if node == nil {
		return true
	}
	
	// 检查当前节点是否违反了最小值约束
	// 如果存在最小值限制，当前节点的值必须大于最小值
	if min != nil && node.Val <= *min {
		return false
	}
	
	// 检查当前节点是否违反了最大值约束
	// 如果存在最大值限制，当前节点的值必须小于最大值
	if max != nil && node.Val >= *max {
		return false
	}
	
	// 递归验证左子树和右子树
	
	// 验证左子树：
	// 1. 下界保持不变（min）
	// 2. 上界更新为当前节点的值（左子树的所有节点都必须小于当前节点）
	
	// 验证右子树：
	// 1. 下界更新为当前节点的值（右子树的所有节点都必须大于当前节点）
	// 2. 上界保持不变（max）
	
	return validateVerbose(node.Left, min, &node.Val) && validateVerbose(node.Right, &node.Val, max)
}

// 中序遍历方法实现
func IsValidBSTInOrder(root *TreeNode) bool {
	// 用于存储中序遍历的结果
	values := []int{}
	
	// 中序遍历二叉树
	inOrderTraversal(root, &values)
	
	// 检查遍历结果是否为严格递增序列
	for i := 1; i < len(values); i++ {
		if values[i] <= values[i-1] {
			return false
		}
	}
	
	return true
}

// inOrderTraversal 中序遍历二叉树
func inOrderTraversal(node *TreeNode, values *[]int) {
	if node == nil {
		return
	}
	
	// 遍历左子树
	inOrderTraversal(node.Left, values)
	
	// 访问当前节点
	*values = append(*values, node.Val)
	
	// 遍历右子树
	inOrderTraversal(node.Right, values)
}

// 示例说明：
// 二叉树：
//     5
//    / \
//   1   4
//      / \
//     3   6
//
// 验证根节点5：
// min=nil, max=nil，满足约束
//
// 验证左子树节点1：
// min=nil, max=5，1<5，满足约束
//
// 验证右子树节点4：
// min=5, max=nil，4<5，不满足约束
//
// 返回false