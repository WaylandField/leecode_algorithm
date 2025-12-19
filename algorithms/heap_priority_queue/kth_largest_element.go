package heap_priority_queue

import "container/heap"

/*
Kth Largest Element in an Array

问题描述：
给定整数数组 nums 和整数 k，请返回数组中第 k 个最大的元素。
请注意，你需要找的是数组排序后的第 k 个最大的元素，而不是第 k 个不同的元素。
你必须设计并实现时间复杂度为 O(n) 的算法解决此问题。

算法思路：
小顶堆：
1. 使用大小为k的小顶堆
2. 遍历数组，将元素加入堆中
3. 如果堆大小超过k，弹出堆顶元素
4. 最终堆顶元素就是第k大的元素

时间复杂度：
O(n log k)，其中n是数组长度，k是堆的大小。

空间复杂度：
O(k)，堆的空间。
*/

// IntHeap 实现小顶堆
type IntHeap []int

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] } // 小顶堆
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *IntHeap) Push(x interface{}) {
	*h = append(*h, x.(int))
}

func (h *IntHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

// findKthLargest 使用小顶堆查找第k大的元素
func FindKthLargest(nums []int, k int) int {
	// 创建大小为k的小顶堆
	h := &IntHeap{}
	heap.Init(h)

	// 遍历数组元素
	for _, num := range nums {
		// 将元素加入堆中
		heap.Push(h, num)

		// 如果堆大小超过k，弹出堆顶元素
		if h.Len() > k {
			heap.Pop(h)
		}
	}

	// 堆顶元素就是第k大的元素
	return (*h)[0]
}

// FindKthLargestVerbose 带有详细注释的版本
func FindKthLargestVerbose(nums []int, k int) int {
	// 创建一个整数切片作为堆的底层数据结构
	h := &IntHeap{}

	// 初始化堆，使其满足堆的性质
	heap.Init(h)

	// 遍历输入数组中的每个元素
	for _, num := range nums {
		// 将当前元素推入堆中
		// heap.Push会自动维护堆的性质
		heap.Push(h, num)

		// 检查堆的大小是否超过了k
		if h.Len() > k {
			// 如果超过了k，弹出堆顶元素（最小元素）
			// 这样可以保证堆中始终保持k个最大的元素
			heap.Pop(h)
		}
	}

	// 经过上述操作，堆中包含数组中最大的k个元素
	// 由于是小顶堆，堆顶元素就是这k个元素中的最小值
	// 也就是数组中第k大的元素
	return (*h)[0]
}

// 示例说明：
// nums = [3,2,1,5,6,4], k = 2
//
// 创建空堆：[]
//
// 处理元素3：
// 堆：[3]
// 大小1 <= k=2，不弹出元素
//
// 处理元素2：
// 堆：[2,3]
// 大小2 <= k=2，不弹出元素
//
// 处理元素1：
// 堆：[1,2,3]
// 大小3 > k=2，弹出堆顶元素1
// 堆：[2,3]
//
// 处理元素5：
// 堆：[2,3,5]
// 大小3 > k=2，弹出堆顶元素2
// 堆：[3,5]
//
// 处理元素6：
// 堆：[3,5,6]
// 大小3 > k=2，弹出堆顶元素3
// 堆：[5,6]
//
// 处理元素4：
// 堆：[4,5,6]
// 大小3 > k=2，弹出堆顶元素4
// 堆：[5,6]
//
// 结果：堆顶元素5就是第2大的元素
