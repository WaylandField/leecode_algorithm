package linked_list

/*
Linked List Cycle II

问题描述：
给定一个链表，返回链表开始入环的第一个节点。如果链表无环，则返回 null。
为了表示给定链表中的环，我们使用整数 pos 来表示链表尾连接到链表中的位置（索引从 0 开始）。
如果 pos 是 -1，则在该链表中没有环。注意，pos 仅仅是用于标识环的情况，并不会作为参数传递到函数中。

算法思路：
Floyd算法（快慢指针）：
1. 使用快慢指针检测链表是否有环
2. 如果有环，将其中一个指针重新指向头节点，两个指针都以相同速度移动
3. 两个指针相遇的位置就是环的起始节点
4. 数学原理：当快慢指针第一次相遇时，慢指针走过的距离等于环的长度的整数倍

时间复杂度：
O(n)，其中n是链表的长度。

空间复杂度：
O(1)，只使用了常数额外空间。
*/

// DetectCycle 检测链表环的起始节点
func DetectCycle(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return nil
	}

	// 第一阶段：使用快慢指针检测是否有环
	slow, fast := head, head
	hasCycle := false

	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next

		// 如果快慢指针相遇，说明有环
		if slow == fast {
			hasCycle = true
			break
		}
	}

	// 如果没有环，返回null
	if !hasCycle {
		return nil
	}

	// 第二阶段：找到环的起始节点
	// 将其中一个指针重新指向头节点，两个指针都以相同速度移动
	slow = head
	for slow != fast {
		slow = slow.Next
		fast = fast.Next
	}

	// 两个指针相遇的位置就是环的起始节点
	return slow
}

// DetectCycleVerbose 带有详细注释的版本
func DetectCycleVerbose(head *ListNode) *ListNode {
	// 边界条件检查
	if head == nil || head.Next == nil {
		return nil
	}

	// 第一阶段：使用快慢指针检测链表是否有环
	// slow每次移动一步，fast每次移动两步
	slow, fast := head, head
	hasCycle := false

	// 继续移动直到快指针到达链表末尾或快慢指针相遇
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next

		// 如果快慢指针相遇，说明链表有环
		if slow == fast {
			hasCycle = true
			break
		}
	}

	// 如果没有环，直接返回nil
	if !hasCycle {
		return nil
	}

	// 第二阶段：找到环的起始节点
	// 数学原理：
	// 假设链表头到环起始点的距离为a，
	// 环起始点到快慢指针相遇点的距离为b，
	// 相遇点到环起始点的距离为c，
	// 那么有：slow走过的距离 = a + b，
	// fast走过的距离 = a + b + c + b = a + 2b + c，
	// 又因为fast速度是slow的两倍，
	// 所以：2(a + b) = a + 2b + c，
	// 化简得：a = c
	// 因此，将slow重新指向head，fast保持在相遇点，
	// 两个指针都每次移动一步，相遇点就是环的起始节点

	// 将慢指针重新指向链表头节点
	slow = head
	// 快指针保持在相遇点不变
	// 两个指针都每次移动一步
	for slow != fast {
		slow = slow.Next
		fast = fast.Next
	}

	// 当两个指针相遇时，就是环的起始节点
	return slow
}

// 示例说明：
// 链表：3 -> 2 -> 0 -> -4 -> 2 (环从索引1开始)
//
// 第一阶段：快慢指针检测环
// 初始：slow=3, fast=3
// 第1步：slow=2, fast=0
// 第2步：slow=0, fast=2
// 第3步：slow=-4, fast=-4 (相遇)
//
// 第二阶段：找到环起始节点
// slow=3, fast=-4
// 第1步：slow=2, fast=2 (相遇)
// 返回节点2，它是环的起始节点
