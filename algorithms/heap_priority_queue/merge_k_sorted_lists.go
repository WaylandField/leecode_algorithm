package heap_priority_queue

import "container/heap"

/*
Merge k Sorted Lists

问题描述：
给你一个链表数组，每个链表都已经按升序排列。
请你将所有链表合并到一个升序链表中，返回合并后的链表。

算法思路：
堆：
1. 使用最小堆存储所有链表的头节点
2. 初始化堆，将所有非空链表的头节点加入堆中
3. 重复以下步骤直到堆为空：
   - 从堆中弹出最小节点
   - 将该节点加入结果链表
   - 如果该节点有下一个节点，将下一个节点加入堆中

时间复杂度：
O(N log k)，其中N是所有节点的总数，k是链表的数量。

空间复杂度：
O(k)，堆的空间。
*/

// ListNode 链表节点定义
type ListNode struct {
	Val  int
	Next *ListNode
}

// NodeHeap 实现最小堆
type NodeHeap []*ListNode

func (h NodeHeap) Len() int           { return len(h) }
func (h NodeHeap) Less(i, j int) bool { return h[i].Val < h[j].Val } // 按节点值比较
func (h NodeHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *NodeHeap) Push(x interface{}) {
	*h = append(*h, x.(*ListNode))
}

func (h *NodeHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

// mergeKLists 合并k个有序链表
func MergeKLists(lists []*ListNode) *ListNode {
	// 创建虚拟头节点，简化边界处理
	dummy := &ListNode{}
	current := dummy

	// 创建最小堆
	h := &NodeHeap{}
	heap.Init(h)

	// 将所有非空链表的头节点加入堆中
	for _, list := range lists {
		if list != nil {
			heap.Push(h, list)
		}
	}

	// 重复从堆中弹出最小节点并加入结果链表
	for h.Len() > 0 {
		// 从堆中弹出最小节点
		node := heap.Pop(h).(*ListNode)

		// 将该节点加入结果链表
		current.Next = node
		current = current.Next

		// 如果该节点有下一个节点，将下一个节点加入堆中
		if node.Next != nil {
			heap.Push(h, node.Next)
		}
	}

	return dummy.Next
}

// MergeKListsVerbose 带有详细注释的版本
func MergeKListsVerbose(lists []*ListNode) *ListNode {
	// 创建虚拟头节点，简化对头节点的处理
	// 这样就不需要特殊处理结果链表为空的情况
	dummy := &ListNode{}

	// current指向结果链表的当前节点
	current := dummy

	// 创建最小堆，用于存储链表节点
	// 堆中存储的是各个链表的头节点
	h := &NodeHeap{}

	// 初始化堆，使其满足堆的性质
	heap.Init(h)

	// 初始化堆：将所有非空链表的头节点加入堆中
	// 遍历链表数组
	for _, list := range lists {
		// 如果链表非空，将其头节点加入堆中
		if list != nil {
			heap.Push(h, list)
		}
	}

	// 重复以下步骤直到堆为空
	for h.Len() > 0 {
		// 从堆中弹出值最小的节点
		// 由于是小顶堆，堆顶元素就是所有链表头节点中的最小值
		node := heap.Pop(h).(*ListNode)

		// 将该节点连接到结果链表中
		current.Next = node
		current = current.Next

		// 如果该节点有下一个节点，将下一个节点加入堆中
		// 这样可以保证该链表的后续节点也能参与比较
		if node.Next != nil {
			heap.Push(h, node.Next)
		}
	}

	// 返回结果链表的头节点（跳过虚拟头节点）
	return dummy.Next
}

// 示例说明：
// lists = [[1,4,5],[1,3,4],[2,6]]
//
// 初始状态：
// 堆中元素：[1->4->5, 1->3->4, 2->6]
//
// 第1次迭代：
// 弹出节点1（来自第1个链表）
// 结果链表：dummy -> 1
// 将节点4加入堆
// 堆中元素：[1->3->4, 2->6, 4->5]
//
// 第2次迭代：
// 弹出节点1（来自第2个链表）
// 结果链表：dummy -> 1 -> 1
// 将节点3加入堆
// 堆中元素：[2->6, 3->4, 4->5]
//
// 第3次迭代：
// 弹出节点2（来自第3个链表）
// 结果链表：dummy -> 1 -> 1 -> 2
// 将节点6加入堆
// 堆中元素：[3->4, 4->5, 6]
//
// 第4次迭代：
// 弹出节点3（来自第2个链表）
// 结果链表：dummy -> 1 -> 1 -> 2 -> 3
// 将节点4加入堆
// 堆中元素：[4->5, 4, 6]
//
// 第5次迭代：
// 弹出节点4（来自第1个链表）
// 结果链表：dummy -> 1 -> 1 -> 2 -> 3 -> 4
// 将节点5加入堆
// 堆中元素：[4, 5, 6]
//
// 第6次迭代：
// 弹出节点4（来自第2个链表）
// 结果链表：dummy -> 1 -> 1 -> 2 -> 3 -> 4 -> 4
// 堆中元素：[5, 6]
//
// 第7次迭代：
// 弹出节点5（来自第1个链表）
// 结果链表：dummy -> 1 -> 1 -> 2 -> 3 -> 4 -> 4 -> 5
// 堆中元素：[6]
//
// 第8次迭代：
// 弹出节点6（来自第3个链表）
// 结果链表：dummy -> 1 -> 1 -> 2 -> 3 -> 4 -> 4 -> 5 -> 6
// 堆为空，结束循环
//
// 结果：1 -> 1 -> 2 -> 3 -> 4 -> 4 -> 5 -> 6
