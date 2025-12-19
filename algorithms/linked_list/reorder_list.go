package linked_list

/*
Reorder List

问题描述：
给定一个单链表 L 的头节点 head，单链表 L 表示为：
L0 → L1 → … → Ln-1 → Ln
请将其重新排列后变为：
L0 → Ln → L1 → Ln-1 → L2 → Ln-2 → …
不能只是单纯的改变节点内部的值，而是需要实际的进行节点交换。

算法思路：
快慢指针 + 反转链表：
1. 使用快慢指针找到链表的中点
2. 将链表从中点分成两部分
3. 反转后半部分链表
4. 将前半部分和反转后的后半部分交替合并

时间复杂度：
O(n)，其中n是链表的长度，需要遍历链表三次（找中点、反转、合并）。

空间复杂度：
O(1)，只使用了常数额外空间。
*/

// ReorderList 重排链表
func ReorderList(head *ListNode) {
	if head == nil || head.Next == nil {
		return
	}

	// 1. 使用快慢指针找到链表中点
	slow, fast := head, head
	for fast.Next != nil && fast.Next.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}

	// 2. 将链表分成两部分
	secondHalf := slow.Next
	slow.Next = nil

	// 3. 反转后半部分链表
	secondHalf = reverseList(secondHalf)

	// 4. 交替合并两个链表
	firstHalf := head
	for firstHalf != nil && secondHalf != nil {
		temp1 := firstHalf.Next
		temp2 := secondHalf.Next

		firstHalf.Next = secondHalf
		secondHalf.Next = temp1

		firstHalf = temp1
		secondHalf = temp2
	}
}

// reverseList 反转链表
func reverseList(head *ListNode) *ListNode {
	var prev *ListNode
	current := head

	for current != nil {
		next := current.Next
		current.Next = prev
		prev = current
		current = next
	}

	return prev
}

// ReorderListVerbose 带有详细注释的版本
func ReorderListVerbose(head *ListNode) {
	// 边界条件检查
	if head == nil || head.Next == nil {
		return
	}

	// 步骤1：使用快慢指针找到链表中点
	// slow最终指向中点，fast最终指向链表末尾
	slow, fast := head, head
	for fast.Next != nil && fast.Next.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}

	// 步骤2：将链表分成两部分
	// secondHalf指向后半部分的头节点
	secondHalf := slow.Next
	// 断开前后两部分的连接
	slow.Next = nil

	// 步骤3：反转后半部分链表
	secondHalf = reverseList(secondHalf)

	// 步骤4：交替合并两个链表
	// firstHalf指向前半部分的头节点
	firstHalf := head
	// 交替连接两个链表的节点
	for firstHalf != nil && secondHalf != nil {
		// 保存两个链表的下一个节点
		temp1 := firstHalf.Next
		temp2 := secondHalf.Next

		// 将firstHalf的下一个节点指向secondHalf
		firstHalf.Next = secondHalf
		// 将secondHalf的下一个节点指向原来的firstHalf.Next
		secondHalf.Next = temp1

		// 移动指针到下一个节点
		firstHalf = temp1
		secondHalf = temp2
	}
}

// 示例说明：
// 原链表：1 -> 2 -> 3 -> 4 -> 5
//
// 步骤1：找到中点
// slow = 3, fast = 5
//
// 步骤2：分割链表
// firstHalf: 1 -> 2 -> 3
// secondHalf: 4 -> 5
//
// 步骤3：反转后半部分
// firstHalf: 1 -> 2 -> 3
// secondHalf: 5 -> 4
//
// 步骤4：交替合并
// 1 -> 5 -> 2 -> 4 -> 3
// 结果：1 -> 5 -> 2 -> 4 -> 3
