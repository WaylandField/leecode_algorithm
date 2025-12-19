package linked_list

/*
Remove Zero Sum Sublists

问题描述：
给你一个链表的头节点 head，请你编写一个函数，将其移除所有和为 0 的连续节点序列，
直到不存在这样的序列。返回修改后的链表的头节点。

算法思路：
前缀和 + HashMap：
1. 使用前缀和的思想，遍历链表计算每个节点的前缀和
2. 使用HashMap存储前缀和及其对应的节点
3. 如果相同的前缀和出现了两次，说明这两个节点之间的序列和为0
4. 删除这两个节点之间的所有节点
5. 重复此过程直到没有和为0的连续序列

时间复杂度：
O(n)，其中n是链表的长度，需要遍历链表两次。

空间复杂度：
O(n)，HashMap的空间。
*/

// RemoveZeroSumSublists 移除和为0的连续节点序列
func RemoveZeroSumSublists(head *ListNode) *ListNode {
	// 创建虚拟头节点，简化边界处理
	dummy := &ListNode{Val: 0, Next: head}

	// 第一次遍历：计算前缀和并存储到HashMap中
	prefixSum := 0
	sumMap := make(map[int]*ListNode)
	current := dummy

	for current != nil {
		prefixSum += current.Val
		sumMap[prefixSum] = current
		current = current.Next
	}

	// 第二次遍历：移除和为0的连续序列
	prefixSum = 0
	current = dummy

	for current != nil {
		prefixSum += current.Val
		// 如果当前前缀和在HashMap中存在，说明找到了和为0的连续序列
		if node, exists := sumMap[prefixSum]; exists {
			current.Next = node.Next
		}
		current = current.Next
	}

	return dummy.Next
}

// RemoveZeroSumSublistsVerbose 带有详细注释的版本
func RemoveZeroSumSublistsVerbose(head *ListNode) *ListNode {
	// 创建虚拟头节点，简化对头节点的处理
	dummy := &ListNode{Val: 0, Next: head}

	// 第一次遍历：计算每个节点的前缀和，并将前缀和与对应节点存储到HashMap中
	prefixSum := 0
	// HashMap存储前缀和到节点的映射
	// key: 前缀和, value: 对应的节点
	sumMap := make(map[int]*ListNode)
	current := dummy

	// 遍历链表计算前缀和
	for current != nil {
		// 累加当前节点的值到前缀和
		prefixSum += current.Val
		// 将当前前缀和与节点的映射关系存储到HashMap中
		// 如果相同的前缀和之前出现过，这里会覆盖之前的节点
		sumMap[prefixSum] = current
		current = current.Next
	}

	// 第二次遍历：利用前缀和的性质移除和为0的连续序列
	prefixSum = 0
	current = dummy

	// 再次遍历链表
	for current != nil {
		// 累加当前节点的值到前缀和
		prefixSum += current.Val

		// 核心思想：
		// 如果当前前缀和在HashMap中存在，说明从该前缀和对应节点的下一个节点
		// 到当前节点之间的序列和为0
		// 这是因为：如果prefixSum[x] == prefixSum[y]，那么sum(x+1, y) = 0
		if node, exists := sumMap[prefixSum]; exists {
			// 将当前节点的next指针指向HashMap中存储的节点的下一个节点
			// 这样就跳过了中间和为0的连续序列
			current.Next = node.Next
		}

		current = current.Next
	}

	// 返回结果链表的头节点（跳过虚拟头节点）
	return dummy.Next
}

// 示例说明：
// 原链表：1 -> 2 -> -3 -> 3 -> 1
//
// 第一次遍历计算前缀和：
// 节点0(dummy): prefixSum = 0
// 节点1: prefixSum = 1, sumMap[1] = 节点1
// 节点2: prefixSum = 3, sumMap[3] = 节点2
// 节点-3: prefixSum = 0, sumMap[0] = 节点-3
// 节点3: prefixSum = 3, sumMap[3] = 节点3 (覆盖节点2)
// 节点1: prefixSum = 4, sumMap[4] = 节点1
//
// 第二次遍历移除和为0的序列：
// 节点0(dummy): prefixSum = 0, sumMap[0]存在，current.Next = 节点-3.Next = 节点3
// 链表变为：0 -> 3 -> 1
//
// 节点3: prefixSum = 3, sumMap[3]存在，current.Next = 节点3.Next = 节点1
// 链表变为：0 -> 3 -> 1
//
// 最终结果：3 -> 1
