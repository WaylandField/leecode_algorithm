package linked_list

/*
Reverse Linked List II

问题描述：
给你单链表的头指针 head 和两个整数 left 和 right，其中 left <= right。
请你反转从位置 left 到位置 right 的链表节点，返回反转后的链表。

算法思路：
局部反转链表：
1. 找到需要反转部分的前一个节点
2. 使用头插法反转指定范围内的节点
3. 重新连接反转后的链表与原链表的其他部分

时间复杂度：
O(n)，其中n是链表的长度，需要遍历一次链表。

空间复杂度：
O(1)，只使用了常数额外空间。
*/

// ReverseBetween 反转链表的一部分
func ReverseBetween(head *ListNode, left int, right int) *ListNode {
	// 创建虚拟头节点，简化边界处理
	dummy := &ListNode{Next: head}

	// 找到需要反转部分的前一个节点
	prev := dummy
	for i := 0; i < left-1; i++ {
		prev = prev.Next
	}

	// current指向需要反转部分的第一个节点
	current := prev.Next

	// 头插法反转指定范围内的节点
	for i := 0; i < right-left; i++ {
		next := current.Next
		current.Next = next.Next
		next.Next = prev.Next
		prev.Next = next
	}

	return dummy.Next
}

// ReverseBetweenVerbose 带有详细注释的版本
func ReverseBetweenVerbose(head *ListNode, left int, right int) *ListNode {
	// 创建虚拟头节点，简化对头节点的处理
	// 这样即使left=1，也不需要特殊处理
	dummy := &ListNode{Next: head}

	// 找到需要反转部分的前一个节点
	// prev最终指向第left-1个节点
	prev := dummy
	for i := 0; i < left-1; i++ {
		prev = prev.Next
	}

	// current指向需要反转部分的第一个节点（第left个节点）
	current := prev.Next

	// 使用头插法反转从第left个节点到第right个节点
	// 需要进行right-left次头插操作
	for i := 0; i < right-left; i++ {
		// next指向current的下一个节点（即将要被头插的节点）
		next := current.Next

		// 将current的next指针指向next的下一个节点
		// 这样就断开了next节点
		current.Next = next.Next

		// 将next节点插入到prev节点之后
		next.Next = prev.Next
		prev.Next = next
	}

	// 返回结果链表的头节点（跳过虚拟头节点）
	return dummy.Next
}

// 示例说明：
// head: 1 -> 2 -> 3 -> 4 -> 5, left = 2, right = 4
// dummy: 0 -> 1 -> 2 -> 3 -> 4 -> 5
//
// 第1步：找到prev节点（第1个节点）
// prev = 1, current = 2
//
// 第2步：开始头插法反转
// i=0: next=3, current.Next=4, next.Next=2, prev.Next=3
// 链表变为：0 -> 1 -> 3 -> 2 -> 4 -> 5
//
// i=1: next=4, current.Next=5, next.Next=3, prev.Next=4
// 链表变为：0 -> 1 -> 4 -> 3 -> 2 -> 5
//
// 反转完成，返回：1 -> 4 -> 3 -> 2 -> 5
