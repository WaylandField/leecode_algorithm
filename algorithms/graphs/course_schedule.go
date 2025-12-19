package graphs

/*
Course Schedule

问题描述：
你这个学期必须选修 numCourses 门课程，记为 0 到 numCourses - 1。
在选修某些课程之前需要一些先修课程。先修课程按数组 prerequisites 给出，
其中 prerequisites[i] = [ai, bi]，表示如果要学习课程 ai 则必须先学习课程 bi。
请你判断是否可能完成所有课程的学习？如果可以，返回 true；否则，返回 false。

算法思路：
拓扑排序：
1. 将课程依赖关系构建成有向图
2. 计算每个课程的入度（有多少门前置课程）
3. 将入度为0的课程加入队列（没有前置课程的课程）
4. 重复以下步骤直到队列为空：
   - 从队列中取出一门课程
   - 将该课程的后续课程入度减1
   - 如果某门后续课程入度变为0，将其加入队列
5. 如果处理的课程数量等于总课程数，说明可以完成所有课程

时间复杂度：
O(V + E)，其中V是课程数，E是先修课程关系数。

空间复杂度：
O(V + E)，邻接表和入度数组的空间。
*/

// canFinish 判断是否可以完成所有课程
func CanFinish(numCourses int, prerequisites [][]int) bool {
	// 构建邻接表和入度数组
	graph := make([][]int, numCourses)
	inDegree := make([]int, numCourses)

	// 填充邻接表和入度数组
	for _, prereq := range prerequisites {
		// prereq[0]依赖prereq[1]，所以有一条从prereq[1]指向prereq[0]的边
		graph[prereq[1]] = append(graph[prereq[1]], prereq[0])
		// prereq[0]的入度加1
		inDegree[prereq[0]]++
	}

	// 创建队列，存储入度为0的课程
	queue := []int{}
	for i := 0; i < numCourses; i++ {
		if inDegree[i] == 0 {
			queue = append(queue, i)
		}
	}

	// 处理课程数量计数器
	processedCourses := 0

	// 拓扑排序
	for len(queue) > 0 {
		// 从队列中取出一门课程
		course := queue[0]
		queue = queue[1:]

		// 处理的课程数量加1
		processedCourses++

		// 遍历该课程的所有后续课程
		for _, nextCourse := range graph[course] {
			// 将后续课程的入度减1
			inDegree[nextCourse]--

			// 如果后续课程入度变为0，将其加入队列
			if inDegree[nextCourse] == 0 {
				queue = append(queue, nextCourse)
			}
		}
	}

	// 如果处理的课程数量等于总课程数，说明可以完成所有课程
	return processedCourses == numCourses
}

// CanFinishVerbose 带有详细注释的版本
func CanFinishVerbose(numCourses int, prerequisites [][]int) bool {
	// 构建邻接表和入度数组
	// graph[i]存储课程i的所有后续课程
	graph := make([][]int, numCourses)
	// inDegree[i]存储课程i的入度（前置课程数量）
	inDegree := make([]int, numCourses)

	// 填充邻接表和入度数组
	// 遍历所有先修课程关系
	for _, prereq := range prerequisites {
		// prereq[0]依赖prereq[1]，所以有一条从prereq[1]指向prereq[0]的边
		graph[prereq[1]] = append(graph[prereq[1]], prereq[0])
		// prereq[0]的入度加1（前置课程数量加1）
		inDegree[prereq[0]]++
	}

	// 创建队列，存储入度为0的课程（没有前置课程的课程）
	queue := []int{}
	for i := 0; i < numCourses; i++ {
		// 如果课程i的入度为0，说明没有前置课程，可以学习
		if inDegree[i] == 0 {
			queue = append(queue, i)
		}
	}

	// 处理课程数量计数器
	processedCourses := 0

	// 拓扑排序过程
	for len(queue) > 0 {
		// 从队列中取出一门课程（入度为0的课程）
		course := queue[0]
		queue = queue[1:]

		// 处理的课程数量加1
		processedCourses++

		// 遍历该课程的所有后续课程
		// 这些课程现在可能因为前置课程的学习而入度减少
		for _, nextCourse := range graph[course] {
			// 将后续课程的入度减1（因为前置课程已经学习）
			inDegree[nextCourse]--

			// 如果后续课程入度变为0，说明所有前置课程都已学习
			// 可以将该课程加入队列，等待学习
			if inDegree[nextCourse] == 0 {
				queue = append(queue, nextCourse)
			}
		}
	}

	// 如果处理的课程数量等于总课程数，说明可以完成所有课程
	// 否则说明存在循环依赖，无法完成所有课程
	return processedCourses == numCourses
}

// DFS实现版本（检测环）
func CanFinishDFS(numCourses int, prerequisites [][]int) bool {
	// 构建邻接表
	graph := make([][]int, numCourses)
	for _, prereq := range prerequisites {
		graph[prereq[1]] = append(graph[prereq[1]], prereq[0])
	}

	// 状态数组：0-未访问，1-正在访问，2-已完成访问
	state := make([]int, numCourses)

	// 对每个课程进行DFS
	for i := 0; i < numCourses; i++ {
		if !dfsDetectCycle(graph, i, state) {
			return false
		}
	}

	return true
}

// dfsDetectCycle DFS检测环
func dfsDetectCycle(graph [][]int, course int, state []int) bool {
	// 如果状态为1，说明在当前DFS路径中，存在环
	if state[course] == 1 {
		return false
	}

	// 如果状态为2，说明已经访问过且无环
	if state[course] == 2 {
		return true
	}

	// 标记为正在访问
	state[course] = 1

	// 递归访问所有后续课程
	for _, nextCourse := range graph[course] {
		if !dfsDetectCycle(graph, nextCourse, state) {
			return false
		}
	}

	// 标记为已完成访问
	state[course] = 2

	return true
}

// 示例说明：
// numCourses = 2, prerequisites = [[1,0]]
//
// 构建图：
// graph[0] = [1] (课程0的后续课程是课程1)
// graph[1] = [] (课程1没有后续课程)
//
// 计算入度：
// inDegree[0] = 0 (课程0没有前置课程)
// inDegree[1] = 1 (课程1有1门前置课程)
//
// 初始化队列：
// queue = [0] (入度为0的课程)
//
// 拓扑排序过程：
// 取出课程0，processedCourses = 1
// 课程0的后续课程是课程1，将课程1的入度减1
// inDegree[1] = 0，将课程1加入队列
// queue = [1]
//
// 取出课程1，processedCourses = 2
// 课程1没有后续课程
// queue = []
//
// processedCourses = 2 = numCourses，返回true
