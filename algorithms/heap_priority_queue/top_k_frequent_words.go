package heap_priority_queue

import (
	"container/heap"
)

/*
Top K Frequent Words

问题描述：
给定一个单词数组 words 和一个整数 k，返回前 k 个出现次数最多的单词。
返回的答案应该按单词出现频率由高到低排序。如果不同的单词有相同出现频率，按字典顺序排序。

算法思路：
Heap + Hash：
1. 使用HashMap统计每个单词的出现频率
2. 使用大小为k的大顶堆存储单词和频率
3. 遍历HashMap，将单词和频率加入堆中
4. 如果堆大小超过k，弹出堆顶元素
5. 从堆中取出元素并按要求排序

时间复杂度：
O(N + M log k + k log k)，其中N是单词总数，M是不同单词数。

空间复杂度：
O(M + k)，HashMap和堆的空间。
*/

// WordFreq 存储单词和频率的结构体
type WordFreq struct {
	word  string
	count int
}

// WordHeap 实现大顶堆
type WordHeap []*WordFreq

func (h WordHeap) Len() int { return len(h) }

// Less 定义堆的排序规则
// 频率大的在前面，频率相同时字典序小的在前面
func (h WordHeap) Less(i, j int) bool {
	if h[i].count == h[j].count {
		return h[i].word < h[j].word // 字典序小的在前面
	}
	return h[i].count > h[j].count // 频率大的在前面
}

func (h WordHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *WordHeap) Push(x interface{}) {
	*h = append(*h, x.(*WordFreq))
}

func (h *WordHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

// topKFrequent 查找前k个出现频率最高的单词
func TopKFrequent(words []string, k int) []string {
	// 使用HashMap统计每个单词的出现频率
	freqMap := make(map[string]int)
	for _, word := range words {
		freqMap[word]++
	}

	// 创建大顶堆
	h := &WordHeap{}
	heap.Init(h)

	// 将单词和频率加入堆中
	for word, count := range freqMap {
		heap.Push(h, &WordFreq{word: word, count: count})
	}

	// 从堆中取出前k个元素
	result := make([]string, k)
	for i := 0; i < k; i++ {
		wordFreq := heap.Pop(h).(*WordFreq)
		result[i] = wordFreq.word
	}

	return result
}

// TopKFrequentVerbose 带有详细注释的版本
func TopKFrequentVerbose(words []string, k int) []string {
	// 第一步：使用HashMap统计每个单词的出现频率
	// key: 单词, value: 出现次数
	freqMap := make(map[string]int)

	// 遍历单词数组，统计每个单词的出现频率
	for _, word := range words {
		// 如果单词已存在，频率加1；否则初始化为1
		freqMap[word]++
	}

	// 第二步：创建大顶堆
	// 堆中存储WordFreq结构体，包含单词和频率
	h := &WordHeap{}

	// 初始化堆，使其满足堆的性质
	heap.Init(h)

	// 第三步：将单词和频率加入堆中
	// 遍历HashMap中的每个单词和频率
	for word, count := range freqMap {
		// 创建WordFreq结构体并推入堆中
		// heap.Push会自动维护堆的性质
		heap.Push(h, &WordFreq{word: word, count: count})
	}

	// 第四步：从堆中取出前k个元素
	// 结果数组，存储前k个出现频率最高的单词
	result := make([]string, k)

	// 依次从堆中弹出k个元素
	for i := 0; i < k; i++ {
		// 从堆中弹出堆顶元素（频率最高或字典序最小）
		wordFreq := heap.Pop(h).(*WordFreq)
		// 将单词存入结果数组
		result[i] = wordFreq.word
	}

	// 返回结果数组
	return result
}

// 示例说明：
// words = ["i","love","leetcode","i","love","coding"], k = 2
//
// 统计频率：
// "i": 2次
// "love": 2次
// "leetcode": 1次
// "coding": 1次
//
// 构建堆：
// 堆中元素：[{word:"i", count:2}, {word:"love", count:2},
//           {word:"coding", count:1}, {word:"leetcode", count:1}]
//
// 堆的排序规则：
// 1. 首先按频率降序排列
// 2. 频率相同时按字典序升序排列
//
// 弹出元素：
// 第1次：弹出{word:"i", count:2}
// 第2次：弹出{word:"love", count:2}
//
// 结果：["i", "love"]
