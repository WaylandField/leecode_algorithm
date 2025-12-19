package heap_priority_queue

import "container/heap"

/*
Find Median from Data Stream

问题描述：
随机产生数字并传递给一个方法。你能否完成这个方法，在每次产生新值时，寻找当前所有值的中位数。
中位数是有序列表中间的数。如果列表长度是偶数，中位数则是中间两个数的平均值。

算法思路：
双堆：
1. 使用两个堆：大顶堆存储较小的一半元素，小顶堆存储较大的一半元素
2. 保持两个堆的大小平衡：相差不超过1
3. 添加元素时，根据元素大小决定放入哪个堆，并调整堆大小平衡
4. 查找中位数时：
   - 如果两个堆大小相等，返回两个堆顶元素的平均值
   - 如果两个堆大小不等，返回较大堆的堆顶元素

时间复杂度：
- 添加元素：O(log n)
- 查找中位数：O(1)

空间复杂度：
O(n)，两个堆的空间。
*/

// MedianFinder 中位数查找器
type MedianFinder struct {
	// maxHeap 存储较小的一半元素（大顶堆）
	maxHeap *IntMaxHeap

	// minHeap 存储较大的一半元素（小顶堆）
	minHeap *IntMinHeap
}

// IntMaxHeap 实现大顶堆
type IntMaxHeap []int

func (h IntMaxHeap) Len() int           { return len(h) }
func (h IntMaxHeap) Less(i, j int) bool { return h[i] > h[j] } // 大顶堆
func (h IntMaxHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *IntMaxHeap) Push(x interface{}) {
	*h = append(*h, x.(int))
}

func (h *IntMaxHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

// IntMinHeap 实现小顶堆
type IntMinHeap []int

func (h IntMinHeap) Len() int           { return len(h) }
func (h IntMinHeap) Less(i, j int) bool { return h[i] < h[j] } // 小顶堆
func (h IntMinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *IntMinHeap) Push(x interface{}) {
	*h = append(*h, x.(int))
}

func (h *IntMinHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

// Constructor 初始化中位数查找器
func ConstructorMF() MedianFinder {
	return MedianFinder{
		maxHeap: &IntMaxHeap{},
		minHeap: &IntMinHeap{},
	}
}

// AddNum 添加数字到数据流中
func (this *MedianFinder) AddNum(num int) {
	// 如果大顶堆为空或num小于等于大顶堆堆顶，放入大顶堆
	if this.maxHeap.Len() == 0 || num <= (*this.maxHeap)[0] {
		heap.Push(this.maxHeap, num)
	} else {
		// 否则放入小顶堆
		heap.Push(this.minHeap, num)
	}

	// 平衡两个堆的大小
	// 如果大顶堆比小顶堆多2个元素，移动一个元素到小顶堆
	if this.maxHeap.Len() > this.minHeap.Len()+1 {
		heap.Push(this.minHeap, heap.Pop(this.maxHeap))
	}

	// 如果小顶堆比大顶堆多2个元素，移动一个元素到大顶堆
	if this.minHeap.Len() > this.maxHeap.Len()+1 {
		heap.Push(this.maxHeap, heap.Pop(this.minHeap))
	}
}

// FindMedian 查找当前所有元素的中位数
func (this *MedianFinder) FindMedian() float64 {
	// 如果两个堆大小相等，返回两个堆顶元素的平均值
	if this.maxHeap.Len() == this.minHeap.Len() {
		return float64((*this.maxHeap)[0]+(*this.minHeap)[0]) / 2.0
	}

	// 如果大顶堆更大，返回大顶堆堆顶元素
	if this.maxHeap.Len() > this.minHeap.Len() {
		return float64((*this.maxHeap)[0])
	}

	// 如果小顶堆更大，返回小顶堆堆顶元素
	return float64((*this.minHeap)[0])
}

// ConstructorMFVerbose 带有详细注释的版本
func ConstructorMFVerbose() MedianFinder {
	// 初始化中位数查找器
	return MedianFinder{
		// 创建大顶堆，存储较小的一半元素
		maxHeap: &IntMaxHeap{},
		// 创建小顶堆，存储较大的一半元素
		minHeap: &IntMinHeap{},
	}
}

// AddNumVerbose 带有详细注释的版本
func (this *MedianFinder) AddNumVerbose(num int) {
	// 决定将新元素放入哪个堆
	// 如果大顶堆为空或者新元素小于等于大顶堆堆顶元素，放入大顶堆
	if this.maxHeap.Len() == 0 || num <= (*this.maxHeap)[0] {
		heap.Push(this.maxHeap, num)
	} else {
		// 否则放入小顶堆
		heap.Push(this.minHeap, num)
	}

	// 平衡两个堆的大小，确保它们的大小差不超过1
	// 如果大顶堆比小顶堆多2个元素，需要移动一个元素到小顶堆
	if this.maxHeap.Len() > this.minHeap.Len()+1 {
		// 从大顶堆弹出最大元素，推入小顶堆
		heap.Push(this.minHeap, heap.Pop(this.maxHeap))
	}

	// 如果小顶堆比大顶堆多2个元素，需要移动一个元素到大顶堆
	if this.minHeap.Len() > this.maxHeap.Len()+1 {
		// 从小顶堆弹出最小元素，推入大顶堆
		heap.Push(this.maxHeap, heap.Pop(this.minHeap))
	}
}

// FindMedianVerbose 带有详细注释的版本
func (this *MedianFinder) FindMedianVerbose() float64 {
	// 根据两个堆的大小关系计算中位数

	// 如果两个堆大小相等，说明总元素个数为偶数
	// 中位数是两个堆顶元素的平均值
	if this.maxHeap.Len() == this.minHeap.Len() {
		return float64((*this.maxHeap)[0]+(*this.minHeap)[0]) / 2.0
	}

	// 如果大顶堆更大，说明总元素个数为奇数，且中位数在大顶堆中
	// 返回大顶堆堆顶元素
	if this.maxHeap.Len() > this.minHeap.Len() {
		return float64((*this.maxHeap)[0])
	}

	// 如果小顶堆更大，说明总元素个数为奇数，且中位数在小顶堆中
	// 返回小顶堆堆顶元素
	return float64((*this.minHeap)[0])
}

// 示例说明：
// 添加元素过程：
//
// 添加元素1：
// 大顶堆：[1]，小顶堆：[]
//
// 添加元素2：
// 大顶堆：[1]，小顶堆：[2]
// 查找中位数：(1+2)/2 = 1.5
//
// 添加元素3：
// 大顶堆：[1]，小顶堆：[2,3]
// 小顶堆比大顶堆多2个元素，平衡堆大小
// 大顶堆：[1,2]，小顶堆：[3]
// 查找中位数：2
//
// 添加元素4：
// 大顶堆：[2,1]，小顶堆：[3,4]
// 查找中位数：(2+3)/2 = 2.5
