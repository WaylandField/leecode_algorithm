package heap_priority_queue

import (
	"container/heap"
	"sort"
)

/*
Task Scheduler

问题描述：
给你一个用字符数组 tasks 表示的 CPU 需要执行的任务列表，用字母 A 到 Z 表示，以及一个冷却时间 n。
每个周期或时间间隔允许完成一项任务。任务可以按任何顺序完成，但有一个限制：
两个相同种类的任务之间必须有长度为 n 的冷却时间。
返回完成所有任务所需要的最短时间间隔。

算法思路：
贪心 + 堆：
1. 统计每种任务的出现次数
2. 使用最大堆存储任务的出现次数
3. 每个时间单位内，选择出现次数最多的任务执行
4. 如果堆为空，说明没有可执行的任务，需要等待冷却时间
5. 执行任务后，将未完成的任务暂存，等待下次处理

时间复杂度：
O(N + M log M)，其中N是任务总数，M是任务种类数。

空间复杂度：
O(M)，堆和暂存数组的空间。
*/

// TaskHeap 实现最大堆
type TaskHeap []int

func (h TaskHeap) Len() int           { return len(h) }
func (h TaskHeap) Less(i, j int) bool { return h[i] > h[j] } // 最大堆
func (h TaskHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *TaskHeap) Push(x interface{}) {
	*h = append(*h, x.(int))
}

func (h *TaskHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

// leastInterval 计算完成所有任务所需的最短时间间隔
func LeastInterval(tasks []byte, n int) int {
	// 统计每种任务的出现次数
	taskCount := make(map[byte]int)
	for _, task := range tasks {
		taskCount[task]++
	}

	// 创建最大堆存储任务的出现次数
	h := &TaskHeap{}
	heap.Init(h)

	// 将所有任务的出现次数加入堆中
	for _, count := range taskCount {
		heap.Push(h, count)
	}

	// 总时间间隔
	time := 0

	// 暂存数组，存储本轮未完成的任务
	temp := []int{}

	// 当堆不为空时继续处理
	for h.Len() > 0 {
		// 清空暂存数组
		temp = temp[:0]

		// 在一个冷却周期内处理任务
		for i := 0; i <= n; i++ {
			if h.Len() > 0 {
				// 从堆中取出出现次数最多的任务
				count := heap.Pop(h).(int)
				// 如果任务未完成，暂存起来
				if count > 1 {
					temp = append(temp, count-1)
				}
			}

			// 增加时间间隔
			time++

			// 如果堆为空且暂存数组也为空，说明所有任务都已完成
			if h.Len() == 0 && len(temp) == 0 {
				break
			}
		}

		// 将暂存的任务重新加入堆中
		for _, count := range temp {
			heap.Push(h, count)
		}
	}

	return time
}

// LeastIntervalVerbose 带有详细注释的版本
func LeastIntervalVerbose(tasks []byte, n int) int {
	// 第一步：统计每种任务的出现次数
	// 使用HashMap记录每种任务的出现次数
	taskCount := make(map[byte]int)
	for _, task := range tasks {
		// 统计每种任务的出现次数
		taskCount[task]++
	}

	// 第二步：创建最大堆存储任务的出现次数
	// 堆中存储的是任务的剩余次数
	h := &TaskHeap{}
	heap.Init(h)

	// 将所有任务的出现次数加入堆中
	for _, count := range taskCount {
		heap.Push(h, count)
	}

	// 第三步：模拟任务执行过程
	// 总时间间隔计数器
	time := 0

	// 暂存数组，存储本轮未完成的任务
	// 在一个冷却周期内，可能会有一些任务未完成，需要暂存起来
	temp := []int{}

	// 当堆不为空时继续处理（还有任务未完成）
	for h.Len() > 0 {
		// 清空暂存数组，准备新一轮的任务处理
		temp = temp[:0]

		// 在一个冷却周期内处理任务
		// 冷却周期为n+1（包括执行任务的时间）
		for i := 0; i <= n; i++ {
			// 如果堆不为空，说明还有任务可以执行
			if h.Len() > 0 {
				// 从堆中取出出现次数最多的任务（贪心策略）
				count := heap.Pop(h).(int)

				// 执行该任务，剩余次数减1
				// 如果任务未完成，暂存起来等待下次处理
				if count > 1 {
					temp = append(temp, count-1)
				}
			}

			// 增加时间间隔
			time++

			// 如果堆为空且暂存数组也为空，说明所有任务都已完成
			if h.Len() == 0 && len(temp) == 0 {
				break
			}
		}

		// 将暂存的任务重新加入堆中，等待下次调度
		for _, count := range temp {
			heap.Push(h, count)
		}
	}

	// 返回完成所有任务所需的最短时间间隔
	return time
}

// 另一种数学方法实现
func LeastIntervalMath(tasks []byte, n int) int {
	// 统计每种任务的出现次数
	taskCount := make([]int, 26)
	for _, task := range tasks {
		taskCount[task-'A']++
	}

	// 按出现次数降序排序
	sort.Ints(taskCount)

	// 计算出现次数最多的任务的出现次数
	maxCount := taskCount[25]

	// 计算有多少种任务的出现次数等于最大出现次数
	maxCountTasks := 0
	for i := 25; i >= 0 && taskCount[i] == maxCount; i-- {
		maxCountTasks++
	}

	// 计算最短时间间隔
	// (maxCount-1)*(n+1) + maxCountTasks
	part1 := (maxCount - 1) * (n + 1)
	part2 := maxCountTasks

	// 返回计算结果和任务总数的最大值
	// 因为当n很小时，可能不需要等待冷却时间
	if part1+part2 > len(tasks) {
		return part1 + part2
	}
	return len(tasks)
}

// 示例说明：
// tasks = ["A","A","A","B","B","B"], n = 2
//
// 统计任务出现次数：
// A: 3次, B: 3次
//
// 创建最大堆：[3, 3]
//
// 时间0：执行任务A，堆变为[2, 3]，暂存[2]
// 时间1：执行任务B，堆变为[2]，暂存[2, 2]
// 时间2：等待冷却，堆不变，暂存[2, 2]
//
// 将暂存任务重新加入堆：[2, 2]
//
// 时间3：执行任务A，堆变为[1, 2]，暂存[1]
// 时间4：执行任务B，堆变为[1]，暂存[1, 1]
// 时间5：等待冷却，堆不变，暂存[1, 1]
//
// 将暂存任务重新加入堆：[1, 1]
//
// 时间6：执行任务A，堆变为[1]，暂存[]
// 时间7：执行任务B，堆变为[]，暂存[]
//
// 结果：8个时间间隔
