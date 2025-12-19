package linked_list

/*
Add Two Numbers

问题描述：
给你两个非空的链表，表示两个非负的整数。它们每位数字都是按照逆序的方式存储的，
并且每个节点只能存储一位数字。请你将两个数相加，并以相同形式返回一个表示和的链表。

算法思路：
链表模拟加法：
1. 同时遍历两个链表
2. 对应位置的数字相加，再加上进位
3. 计算当前位的和以及新的进位
4. 创建新节点存储当前位的和
5. 继续处理直到两个链表都遍历完且进位为0

时间复杂度：
O(max(m,n))，其中m和n分别是两个链表的长度。

空间复杂度：
O(max(m,n))，结果链表的长度最多为max(m,n)+1。
*/

// ListNode 链表节点定义
type ListNode struct {
	Val  int
	Next *ListNode
}

// AddTwoNumbers 两数相加
func AddTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	// 虚拟头节点，简化边界处理
	dummy := &ListNode{}
	current := dummy
	carry := 0 // 进位

	// 循环直到两个链表都遍历完且进位为0
	for l1 != nil || l2 != nil || carry > 0 {
		sum := carry // 当前位的和初始化为进位

		// 如果l1还没遍历完，加上l1当前节点的值
		if l1 != nil {
			sum += l1.Val
			l1 = l1.Next
		}

		// 如果l2还没遍历完，加上l2当前节点的值
		if l2 != nil {
			sum += l2.Val
			l2 = l2.Next
		}

		// 计算当前位的值和新的进位
		carry = sum / 10
		current.Next = &ListNode{Val: sum % 10}
		current = current.Next
	}

	return dummy.Next
}

// AddTwoNumbersVerbose 带有详细注释的版本
func AddTwoNumbersVerbose(l1 *ListNode, l2 *ListNode) *ListNode {
	// 创建虚拟头节点，简化对头节点的处理
	dummy := &ListNode{}
	// current指向当前正在处理的节点
	current := dummy
	// carry表示进位
	carry := 0

	// 循环条件：只要有一个链表没遍历完或者还有进位就要继续
	for l1 != nil || l2 != nil || carry > 0 {
		// 当前位的和初始化为进位值
		sum := carry

		// 如果链表l1还有节点未处理，将该节点的值加到sum中
		if l1 != nil {
			sum += l1.Val
			// 移动到l1的下一个节点
			l1 = l1.Next
		}

		// 如果链表l2还有节点未处理，将该节点的值加到sum中
		if l2 != nil {
			sum += l2.Val
			// 移动到l2的下一个节点
			l2 = l2.Next
		}

		// 计算新的进位：sum除以10的商
		carry = sum / 10
		// 计算当前位的值：sum除以10的余数
		digit := sum % 10

		// 创建新节点存储当前位的值，并连接到结果链表中
		current.Next = &ListNode{Val: digit}
		// 移动current指针到新创建的节点
		current = current.Next
	}

	// 返回结果链表的头节点（跳过虚拟头节点）
	return dummy.Next
}

// 示例说明：
// l1: 2 -> 4 -> 3 (表示342)
// l2: 5 -> 6 -> 4 (表示465)
// 342 + 465 = 807
//
// 第1步：sum = 0 + 2 + 5 = 7, carry = 0, digit = 7
// 结果链表：dummy -> 7
//
// 第2步：sum = 0 + 4 + 6 = 10, carry = 1, digit = 0
// 结果链表：dummy -> 7 -> 0
//
// 第3步：sum = 1 + 3 + 4 = 8, carry = 0, digit = 8
// 结果链表：dummy -> 7 -> 0 -> 8
//
// 返回：7 -> 0 -> 8 (表示807)
