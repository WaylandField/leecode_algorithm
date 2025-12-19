package graphs

/*
Number of Islands

问题描述：
给你一个由 '1'（陆地）和 '0'（水）组成的的二维网格，请你计算其中岛屿的数量。
岛屿总是被水包围，并且每座岛屿只能由水平方向和/或竖直方向上相邻的陆地连接形成。
此外，你可以假设该网格的四条边均被水包围。

算法思路：
DFS/BFS：
1. 遍历网格中的每个位置
2. 如果遇到陆地('1')，岛屿数量加1，并使用DFS/BFS将相连的陆地标记为已访问
3. 继续遍历直到处理完所有位置

时间复杂度：
O(M × N)，其中M和N分别是网格的行数和列数。

空间复杂度：
O(M × N)，DFS递归调用栈的深度。
*/

// numIslands 计算岛屿数量
func NumIslands(grid [][]byte) int {
	// 边界检查
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}

	// 岛屿数量
	count := 0

	// 遍历网格中的每个位置
	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[0]); j++ {
			// 如果遇到陆地，岛屿数量加1，并使用DFS标记相连的陆地
			if grid[i][j] == '1' {
				count++
				dfsIslands(grid, i, j)
			}
		}
	}

	return count
}

// dfsIslands DFS标记相连的陆地
func dfsIslands(grid [][]byte, row, col int) {
	// 边界检查和陆地检查
	if row < 0 || row >= len(grid) || col < 0 || col >= len(grid[0]) || grid[row][col] != '1' {
		return
	}

	// 标记当前位置为已访问（将陆地标记为水）
	grid[row][col] = '0'

	// 向四个方向继续DFS
	dfsIslands(grid, row-1, col) // 上
	dfsIslands(grid, row+1, col) // 下
	dfsIslands(grid, row, col-1) // 左
	dfsIslands(grid, row, col+1) // 右
}

// NumIslandsVerbose 带有详细注释的版本
func NumIslandsVerbose(grid [][]byte) int {
	// 边界检查
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}

	// 岛屿数量计数器
	count := 0

	// 遍历网格中的每个位置
	// 外层循环遍历行
	for i := 0; i < len(grid); i++ {
		// 内层循环遍历列
		for j := 0; j < len(grid[0]); j++ {
			// 如果当前位置是陆地('1')
			if grid[i][j] == '1' {
				// 岛屿数量加1
				count++
				// 使用DFS将与当前位置相连的所有陆地标记为已访问
				// 这样可以确保同一座岛屿不会被重复计算
				dfsIslandsVerbose(grid, i, j)
			}
		}
	}

	// 返回岛屿数量
	return count
}

// dfsIslandsVerbose 带有详细注释的版本
func dfsIslandsVerbose(grid [][]byte, row, col int) {
	// 边界检查和陆地检查
	// 如果当前位置越界或者不是陆地('1')，直接返回
	if row < 0 || row >= len(grid) || col < 0 || col >= len(grid[0]) || grid[row][col] != '1' {
		return
	}

	// 标记当前位置为已访问
	// 将陆地('1')标记为水('0')，防止重复访问
	grid[row][col] = '0'

	// 向四个方向继续DFS搜索
	// 上
	dfsIslandsVerbose(grid, row-1, col)
	// 下
	dfsIslandsVerbose(grid, row+1, col)
	// 左
	dfsIslandsVerbose(grid, row, col-1)
	// 右
	dfsIslandsVerbose(grid, row, col+1)
}

// BFS实现版本
func NumIslandsBFS(grid [][]byte) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}

	count := 0

	// 遍历网格中的每个位置
	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[0]); j++ {
			if grid[i][j] == '1' {
				count++
				bfsIslands(grid, i, j)
			}
		}
	}

	return count
}

// bfsIslands BFS标记相连的陆地
func bfsIslands(grid [][]byte, row, col int) {
	// 创建队列存储待访问的位置
	queue := [][]int{{row, col}}

	// 标记起始位置为已访问
	grid[row][col] = '0'

	// BFS遍历
	for len(queue) > 0 {
		// 取出队列头部位置
		pos := queue[0]
		queue = queue[1:]

		r, c := pos[0], pos[1]

		// 检查四个方向的相邻位置
		directions := [][]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} // 上、下、左、右
		for _, dir := range directions {
			newRow, newCol := r+dir[0], c+dir[1]

			// 检查新位置是否有效且为陆地
			if newRow >= 0 && newRow < len(grid) && newCol >= 0 && newCol < len(grid[0]) &&
				grid[newRow][newCol] == '1' {
				// 标记为已访问
				grid[newRow][newCol] = '0'
				// 加入队列
				queue = append(queue, []int{newRow, newCol})
			}
		}
	}
}

// 示例说明：
// grid = [
//     ['1','1','1','1','0'],
//     ['1','1','0','1','0'],
//     ['1','1','0','0','0'],
//     ['0','0','0','0','0']
// ]
//
// 遍历过程：
// 位置(0,0)：遇到陆地'1'，岛屿数加1，count=1
// 使用DFS标记与(0,0)相连的所有陆地：
// (0,0)->(0,1)->(0,2)->(0,3)->(1,0)->(1,1)->(1,3)->(2,0)->(2,1)
// 将这些位置都标记为'0'
//
// 继续遍历...
// 位置(2,3)：遇到陆地'1'，岛屿数加1，count=2
// 使用DFS标记与(2,3)相连的陆地：(2,3)
//
// 遍历完成，最终岛屿数为2
