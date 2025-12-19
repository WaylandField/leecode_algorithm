package arrays_hashing

import (
	"container/heap"
)

/*
Top K Frequent Elements

问题描述：
给定一个整数数组 nums 和一个整数 k，请返回其中出现频率前 k 高的元素。可以按任意顺序返回答案。

算法思路：
方法1：HashMap + 最小堆
- 首先使用HashMap统计每个元素的出现频率
- 然后维护一个大小为k的最小堆，堆顶元素是当前堆中频率最小的元素
- 遍历HashMap中的所有元素，如果堆未满则直接入堆
- 如果堆已满且当前元素频率大于堆顶元素频率，则弹出堆顶并将当前元素入堆
- 最终堆中的k个元素就是频率前k高的元素

方法2：桶排序（Bucket Sort）
- 首先使用HashMap统计每个元素的出现频率
- 创建一个长度为n+1的桶数组，索引表示频率，值为具有该频率的元素列表
- 将元素按照频率放入对应的桶中
- 从高频率到低频率遍历桶，收集元素直到达到k个

时间复杂度：
- 方法1：O(N log K)，其中N是数组长度，K是参数k
- 方法2：O(N)，只需要遍历常数次

空间复杂度：
- 方法1：O(N + K)，HashMap占用O(N)空间，堆占用O(K)空间
- 方法2：O(N)，HashMap和桶数组总共占用O(N)空间
*/

// Item 定义优先队列中的元素
type Item struct {
	value int // 元素值
	count int // 出现次数
	index int // 在堆中的索引
}

// PriorityQueue 实现最小堆的优先队列
type PriorityQueue []*Item

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	// 最小堆：频率小的在前面
	return pq[i].count < pq[j].count
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueue) Push(x interface{}) {
	n := len(*pq)
	item := x.(*Item)
	item.index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil  // 避免内存泄漏
	item.index = -1 // 为了安全
	*pq = old[0 : n-1]
	return item
}

// TopKFrequent 使用最小堆方法找出前K个高频元素
func TopKFrequent(nums []int, k int) []int {
	// 统计每个元素的出现频率
	freqMap := make(map[int]int)
	for _, num := range nums {
		freqMap[num]++
	}

	// 初始化优先队列
	pq := make(PriorityQueue, 0, k)
	heap.Init(&pq)

	// 遍历频率映射，维护大小为k的最小堆
	for value, count := range freqMap {
		if pq.Len() < k {
			// 堆未满，直接加入
			heap.Push(&pq, &Item{
				value: value,
				count: count,
			})
		} else if count > pq[0].count {
			// 堆已满，且当前元素频率高于堆顶元素频率
			// 弹出堆顶并加入当前元素
			heap.Pop(&pq)
			heap.Push(&pq, &Item{
				value: value,
				count: count,
			})
		}
	}

	// 提取结果
	result := make([]int, k)
	for i := 0; i < k; i++ {
		item := heap.Pop(&pq).(*Item)
		result[k-i-1] = item.value
	}

	return result
}

// TopKFrequentBucket 使用桶排序方法找出前K个高频元素
func TopKFrequentBucket(nums []int, k int) []int {
	// 统计每个元素的出现频率
	freqMap := make(map[int]int)
	for _, num := range nums {
		freqMap[num]++
	}

	// 创建桶数组，索引表示频率
	buckets := make([][]int, len(nums)+1)
	for value, count := range freqMap {
		buckets[count] = append(buckets[count], value)
	}

	// 从高频率到低频率收集结果
	result := make([]int, 0, k)
	for i := len(buckets) - 1; i >= 0 && len(result) < k; i-- {
		if buckets[i] != nil {
			result = append(result, buckets[i]...)
		}
	}

	// 如果结果超过k个，截取前k个
	if len(result) > k {
		result = result[:k]
	}

	return result
}
