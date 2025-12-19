package two_pointers

/*
Remove Nth Node From End of List

问题描述：
给你一个链表，删除链表的倒数第 n 个结点，并且返回链表的头结点。

算法思路：
使用快慢指针（双指针）技术：
1. 初始化两个指针fast和slow都指向链表头部
2. 先让fast指针向前移动n步
3. 然后同时移动fast和slow指针，直到fast到达链表末尾
4. 此时slow指针正好指向倒数第n个节点
5. 删除该节点

为了方便处理删除头节点的情况，使用虚拟头节点技巧：
1. 创建一个虚拟头节点，指向原链表头节点
2. 快慢指针都从虚拟头节点开始
3. 最后返回虚拟头节点的下一个节点

时间复杂度：
O(L)，其中L是链表的长度，只需要遍历链表一次。

空间复杂度：
O(1)，只使用了常数额外空间。
*/

// ListNode 链表节点定义
type ListNode struct {
	Val  int
	Next *ListNode
}

// RemoveNthFromEnd 删除链表的倒数第n个节点
func RemoveNthFromEnd(head *ListNode, n int) *ListNode {
	// 创建虚拟头节点，简化删除头节点的处理
	dummy := &ListNode{Next: head}

	// 初始化快慢指针
	fast := dummy
	slow := dummy

	// 快指针先向前移动n步
	for i := 0; i < n; i++ {
		fast = fast.Next
	}

	// 同时移动快慢指针，直到快指针到达链表末尾
	for fast.Next != nil {
		fast = fast.Next
		slow = slow.Next
	}

	// 此时slow指向倒数第n+1个节点，删除其下一个节点（倒数第n个节点）
	slow.Next = slow.Next.Next

	// 返回原链表的头节点
	return dummy.Next
}

// RemoveNthFromEndVerbose 带有详细注释的版本
func RemoveNthFromEndVerbose(head *ListNode, n int) *ListNode {
	// 创建虚拟头节点，这是一个常用的链表处理技巧
	// 可以统一处理删除头节点和其他节点的情况
	dummy := &ListNode{Next: head}

	// 初始化快慢指针，都指向虚拟头节点
	fast := dummy
	slow := dummy

	// 第一步：快指针先向前移动n步
	// 这样快慢指针之间就相差n个节点
	for i := 0; i < n; i++ {
		// 如果n大于链表长度，这里会返回nil，但在题目约束下不会发生
		if fast.Next == nil {
			return head // 或者返回错误
		}
		fast = fast.Next
	}

	// 第二步：同时移动快慢指针，直到快指针到达链表末尾
	// 循环结束后，slow指针将指向倒数第n+1个节点
	for fast.Next != nil {
		fast = fast.Next
		slow = slow.Next
	}

	// 第三步：删除倒数第n个节点
	// slow.Next就是倒数第n个节点，将其从链表中移除
	slow.Next = slow.Next.Next

	// 返回原链表的头节点（虚拟头节点的下一个节点）
	return dummy.Next
}

// 示例说明：
// 链表: 1->2->3->4->5, n=2
// 初始: fast->1->2->3->4->5, slow->1->2->3->4->5
// 快指针先走2步: fast->3->4->5, slow->1->2->3->4->5
// 同时移动直到fast到达末尾:
//   第1次: fast->4->5, slow->2->3->4->5
//   第2次: fast->5, slow->3->4->5
//   第3次: fast->nil, slow->4->5 (此时slow指向倒数第3个节点)
// 删除slow.Next(倒数第2个节点): 1->2->3->5
