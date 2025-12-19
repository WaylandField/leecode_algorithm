package trees

/*
Binary Tree Level Order Traversal

问题描述：
给你二叉树的根节点 root，返回其节点值的层序遍历。（即逐层地，从左到右访问所有节点）

算法思路：
BFS（广度优先搜索）：
1. 使用队列存储待访问的节点
2. 每次处理队列中当前层的所有节点
3. 将当前层节点的值存储到结果中
4. 将当前层所有节点的子节点加入队列
5. 重复此过程直到队列为空

时间复杂度：
O(n)，其中n是二叉树的节点数，每个节点都要被访问一次。

空间复杂度：
O(w)，其中w是二叉树的最大宽度，队列中最多存储一层的节点。
*/

// TreeNode 二叉树节点定义
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// LevelOrder 二叉树层序遍历
func LevelOrder(root *TreeNode) [][]int {
	if root == nil {
		return [][]int{}
	}
	
	// 结果数组，存储每一层的节点值
	result := [][]int{}
	
	// 队列，存储待访问的节点
	queue := []*TreeNode{root}
	
	// 当队列不为空时继续遍历
	for len(queue) > 0 {
		// 当前层的节点数
		levelSize := len(queue)
		// 当前层的节点值
		currentLevel := []int{}
		
		// 处理当前层的所有节点
		for i := 0; i < levelSize; i++ {
			// 取出队列头部节点
			node := queue[0]
			queue = queue[1:]
			
			// 将节点值加入当前层结果
			currentLevel = append(currentLevel, node.Val)
			
			// 将节点的子节点加入队列
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
		
		// 将当前层结果加入最终结果
		result = append(result, currentLevel)
	}
	
	return result
}

// LevelOrderVerbose 带有详细注释的版本
func LevelOrderVerbose(root *TreeNode) [][]int {
	// 边界条件检查
	if root == nil {
		return [][]int{}
	}
	
	// 结果数组，存储每一层的节点值
	// 每个子数组代表一层的节点值
	result := [][]int{}
	
	// 队列，用于BFS遍历
	// 存储待访问的节点，使用切片模拟队列
	queue := []*TreeNode{root}
	
	// 当队列不为空时继续遍历
	// 每一轮循环处理二叉树的一层
	for len(queue) > 0 {
		// 当前层的节点数
		// 在处理当前层节点时，队列中只包含当前层的节点
		levelSize := len(queue)
		
		// 存储当前层所有节点的值
		currentLevel := []int{}
		
		// 处理当前层的所有节点
		// 循环levelSize次，确保只处理当前层的节点
		for i := 0; i < levelSize; i++ {
			// 从队列头部取出一个节点（先进先出）
			node := queue[0]
			queue = queue[1:]
			
			// 将当前节点的值加入当前层结果
			currentLevel = append(currentLevel, node.Val)
			
			// 将当前节点的子节点加入队列尾部
			// 这些节点将在下一轮循环中被处理
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
		
		// 将当前层的结果加入最终结果
		result = append(result, currentLevel)
	}
	
	return result
}

// 示例说明：
// 二叉树：
//     3
//    / \
//   9  20
//     /  \
//    15   7
//
// 第1层：queue=[3], levelSize=1
// 处理节点3，currentLevel=[3]
// 将节点9和20加入队列
// queue=[9,20], result=[[3]]
//
// 第2层：queue=[9,20], levelSize=2
// 处理节点9，currentLevel=[9]
// 节点9没有子节点
// 处理节点20，currentLevel=[9,20]
// 将节点15和7加入队列
// queue=[15,7], result=[[3],[9,20]]
//
// 第3层：queue=[15,7], levelSize=2
// 处理节点15，currentLevel=[15]
// 节点15没有子节点
// 处理节点7，currentLevel=[15,7]
// 节点7没有子节点
// queue=[], result=[[3],[9,20],[15,7]]
//
// 最终结果：[[3],[9,20],[15,7]]