package trees

/*
Path Sum III

问题描述：
给定一个二叉树的根节点 root 和一个整数 targetSum，求该二叉树里节点值之和等于 targetSum 的路径数目。
路径不需要从根节点开始，也不需要在叶子节点结束，但是路径方向必须是向下的（只能从父节点到子节点）。

算法思路：
前缀和：
1. 使用DFS遍历二叉树
2. 维护从根节点到当前节点路径上的前缀和
3. 使用HashMap记录每种前缀和出现的次数
4. 对于当前节点，计算当前前缀和
5. 查找是否存在前缀和为(当前前缀和-targetSum)的历史记录
6. 如果存在，说明存在路径和等于targetSum
7. 更新HashMap并继续递归遍历子树
8. 回溯时恢复HashMap状态

时间复杂度：
O(n)，其中n是二叉树的节点数，每个节点都要被访问一次。

空间复杂度：
O(h)，其中h是二叉树的高度，递归调用栈的深度和HashMap的空间。
*/

// PathSum 计算路径和等于目标值的路径数目
func PathSum(root *TreeNode, targetSum int) int {
	// HashMap存储前缀和及其出现次数
	// 初始化前缀和为0出现1次（表示空路径）
	prefixSumCount := map[int]int{0: 1}
	
	// DFS遍历二叉树并计算路径数目
	return dfs(root, 0, targetSum, prefixSumCount)
}

// dfs 深度优先遍历二叉树并计算路径数目
func dfs(node *TreeNode, currentSum, targetSum int, prefixSumCount map[int]int) int {
	// 基本情况：如果当前节点为空，返回0
	if node == nil {
		return 0
	}
	
	// 计算从根节点到当前节点的路径和
	currentSum += node.Val
	
	// 计算满足条件的路径数目
	// 查找是否存在前缀和为(currentSum - targetSum)的历史记录
	pathCount := prefixSumCount[currentSum-targetSum]
	
	// 更新当前前缀和的出现次数
	prefixSumCount[currentSum]++
	
	// 递归计算左右子树中的路径数目
	pathCount += dfs(node.Left, currentSum, targetSum, prefixSumCount)
	pathCount += dfs(node.Right, currentSum, targetSum, prefixSumCount)
	
	// 回溯：恢复当前前缀和的出现次数
	prefixSumCount[currentSum]--
	
	return pathCount
}

// PathSumVerbose 带有详细注释的版本
func PathSumVerbose(root *TreeNode, targetSum int) int {
	// HashMap存储前缀和及其出现次数
	// key: 前缀和, value: 该前缀和出现的次数
	// 初始化前缀和为0出现1次，处理从根节点开始的路径
	prefixSumCount := map[int]int{0: 1}
	
	// 调用DFS函数遍历二叉树并计算路径数目
	return dfsVerbose(root, 0, targetSum, prefixSumCount)
}

// dfsVerbose 深度优先遍历二叉树并计算路径数目
func dfsVerbose(node *TreeNode, currentSum, targetSum int, prefixSumCount map[int]int) int {
	// 基本情况：如果当前节点为空，返回0
	// 这是递归的终止条件
	if node == nil {
		return 0
	}
	
	// 计算从根节点到当前节点的路径和
	// 累加当前节点的值到路径和中
	currentSum += node.Val
	
	// 核心思想：前缀和
	// 如果存在前缀和为(currentSum - targetSum)的历史记录，
	// 说明从该前缀和对应的节点到当前节点的路径和等于targetSum
	// pathCount表示以当前节点结尾且和为targetSum的路径数目
	pathCount := prefixSumCount[currentSum-targetSum]
	
	// 更新当前前缀和的出现次数
	// 将当前路径和加入HashMap中
	prefixSumCount[currentSum]++
	
	// 递归计算左右子树中的路径数目
	// 累加以左右子节点为结尾且和为targetSum的路径数目
	pathCount += dfsVerbose(node.Left, currentSum, targetSum, prefixSumCount)
	pathCount += dfsVerbose(node.Right, currentSum, targetSum, prefixSumCount)
	
	// 回溯：恢复当前前缀和的出现次数
	// 在返回父节点之前，需要将当前路径和的出现次数减1
	// 这是为了确保其他分支的计算不受当前分支的影响
	prefixSumCount[currentSum]--
	
	return pathCount
}

// 示例说明：
// 二叉树：
//       10
//      /  \
//     5   -3
//    / \    \
//   3   2   11
//  / \   \
// 3  -2   1
//
// targetSum = 8
//
// 遍历过程：
// 节点10：currentSum=10, 查找前缀和2的记录，不存在，pathCount=0
//         prefixSumCount[10]++
//
// 节点5：currentSum=15, 查找前缀和7的记录，不存在，pathCount=0
//        prefixSumCount[15]++
//
// 节点3：currentSum=18, 查找前缀和10的记录，存在1次，pathCount=1
//        prefixSumCount[18]++
//        继续遍历子节点...
//
// 满足条件的路径：
// 1. 5 -> 3
// 2. 5 -> 2 -> 1
// 3. -3 -> 11
//
// 结果：3