package graphs

/*
Rotting Oranges

问题描述：
在给定的 m x n 网格 grid 中，每个单元格可以有以下三个值之一：
- 值 0 代表空单元格；
- 值 1 代表新鲜橘子；
- 值 2 代表腐烂的橘子。
每分钟，腐烂的橘子周围 4 个方向上相邻的新鲜橘子都会腐烂。
返回直到单元格中没有新鲜橘子为止所必须经过的最小分钟数。
如果不可能，返回 -1。

算法思路：
BFS：
1. 遍历网格，将所有腐烂的橘子加入队列，统计新鲜橘子数量
2. 使用BFS模拟腐烂过程
3. 每一轮BFS处理队列中的所有腐烂橘子，将它们相邻的新鲜橘子腐烂
4. 记录轮数，即为经过的分钟数
5. 最后检查是否还有新鲜橘子

时间复杂度：
O(M × N)，其中M和N分别是网格的行数和列数。

空间复杂度：
O(M × N)，队列的空间。
*/

// orangesRotting 计算腐烂所有橘子所需的最短时间
func OrangesRotting(grid [][]int) int {
	// 边界检查
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}

	// 创建队列存储腐烂橘子的位置
	queue := [][]int{}

	// 统计新鲜橘子数量
	freshCount := 0

	// 遍历网格，初始化队列和新鲜橘子计数
	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[0]); j++ {
			if grid[i][j] == 2 {
				// 将腐烂橘子加入队列
				queue = append(queue, []int{i, j})
			} else if grid[i][j] == 1 {
				// 统计新鲜橘子数量
				freshCount++
			}
		}
	}

	// 如果没有新鲜橘子，直接返回0
	if freshCount == 0 {
		return 0
	}

	// 四个方向：上、下、左、右
	directions := [][]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	// 分钟数计数器
	minutes := 0

	// BFS腐烂过程
	for len(queue) > 0 && freshCount > 0 {
		// 当前轮次的腐烂橘子数量
		currentRoundSize := len(queue)

		// 处理当前轮次的所有腐烂橘子
		for i := 0; i < currentRoundSize; i++ {
			// 取出队列头部的腐烂橘子
			pos := queue[0]
			queue = queue[1:]

			row, col := pos[0], pos[1]

			// 检查四个方向的相邻位置
			for _, dir := range directions {
				newRow, newCol := row+dir[0], col+dir[1]

				// 检查新位置是否有效且为新鲜橘子
				if newRow >= 0 && newRow < len(grid) && newCol >= 0 && newCol < len(grid[0]) &&
					grid[newRow][newCol] == 1 {
					// 将新鲜橘子腐烂
					grid[newRow][newCol] = 2
					// 新鲜橘子数量减1
					freshCount--
					// 将新腐烂的橘子加入队列
					queue = append(queue, []int{newRow, newCol})
				}
			}
		}

		// 分钟数加1
		minutes++
	}

	// 如果还有新鲜橘子，返回-1；否则返回分钟数
	if freshCount > 0 {
		return -1
	}
	return minutes
}

// OrangesRottingVerbose 带有详细注释的版本
func OrangesRottingVerbose(grid [][]int) int {
	// 边界检查
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}

	// 创建队列存储腐烂橘子的位置
	// 队列中存储的是腐烂橘子的坐标[row, col]
	queue := [][]int{}

	// 统计新鲜橘子数量
	freshCount := 0

	// 遍历网格，初始化队列和新鲜橘子计数
	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[0]); j++ {
			if grid[i][j] == 2 {
				// 将腐烂橘子的坐标加入队列
				queue = append(queue, []int{i, j})
			} else if grid[i][j] == 1 {
				// 统计新鲜橘子数量
				freshCount++
			}
		}
	}

	// 如果没有新鲜橘子，说明初始状态就已经没有新鲜橘子了，直接返回0
	if freshCount == 0 {
		return 0
	}

	// 四个方向：上、下、左、右
	// 用于检查当前橘子四个方向相邻的位置
	directions := [][]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	// 分钟数计数器
	// 记录腐烂所有橘子所需的最短时间
	minutes := 0

	// BFS腐烂过程
	// 当队列不为空且还有新鲜橘子时继续腐烂过程
	for len(queue) > 0 && freshCount > 0 {
		// 当前轮次的腐烂橘子数量
		// 这一轮的所有腐烂橘子会同时感染相邻的新鲜橘子
		currentRoundSize := len(queue)

		// 处理当前轮次的所有腐烂橘子
		for i := 0; i < currentRoundSize; i++ {
			// 取出队列头部的腐烂橘子
			pos := queue[0]
			queue = queue[1:]

			// 获取腐烂橘子的坐标
			row, col := pos[0], pos[1]

			// 检查四个方向的相邻位置
			for _, dir := range directions {
				// 计算相邻位置的坐标
				newRow, newCol := row+dir[0], col+dir[1]

				// 检查新位置是否有效且为新鲜橘子
				if newRow >= 0 && newRow < len(grid) && newCol >= 0 && newCol < len(grid[0]) &&
					grid[newRow][newCol] == 1 {
					// 将新鲜橘子腐烂
					grid[newRow][newCol] = 2
					// 新鲜橘子数量减1
					freshCount--
					// 将新腐烂的橘子加入队列，等待下一轮感染其他橘子
					queue = append(queue, []int{newRow, newCol})
				}
			}
		}

		// 完成一轮感染，分钟数加1
		minutes++
	}

	// 如果还有新鲜橘子，说明无法腐烂所有橘子，返回-1
	// 否则返回腐烂所有橘子所需的分钟数
	if freshCount > 0 {
		return -1
	}
	return minutes
}

// 示例说明：
// grid = [[2,1,1],[1,1,0],[0,1,1]]
//
// 初始状态：
// 腐烂橘子：(0,0)
// 新鲜橘子数量：6
// queue = [[0,0]]
//
// 第1分钟：
// 处理腐烂橘子(0,0)
// 感染相邻的新鲜橘子(0,1)和(1,0)
// queue = [[0,1], [1,0]]
// 新鲜橘子数量：4
//
// 第2分钟：
// 处理腐烂橘子(0,1)和(1,0)
// 感染相邻的新鲜橘子(0,2)和(1,1)
// queue = [[0,2], [1,1]]
// 新鲜橘子数量：2
//
// 第3分钟：
// 处理腐烂橘子(0,2)和(1,1)
// 感染相邻的新鲜橘子(2,1)
// queue = [[2,1]]
// 新鲜橘子数量：1
//
// 第4分钟：
// 处理腐烂橘子(2,1)
// 感染相邻的新鲜橘子(2,2)
// queue = [[2,2]]
// 新鲜橘子数量：0
//
// 所有橘子都已腐烂，返回4
