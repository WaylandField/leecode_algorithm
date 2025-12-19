package graphs

/*
Pacific Atlantic Water Flow

问题描述：
给定一个 m x n 的整数矩阵 heights，heights[r][c] 表示坐标 (r, c) 上单元格高于海平面的高度。
岛上雨水较多，如果相邻单元格的高度小于或等于当前单元格的高度，雨水可以直接向北、南、东、西流向相邻单元格。
水可以从海洋附近的任何单元格流入海洋。
返回网格坐标 result 的 2D 列表，其中 result[i] = [ri, ci] 表示雨水从单元格 (ri, ci) 流动既可流向太平洋也可流向大西洋。

算法思路：
反向DFS：
1. 从太平洋和大西洋的边界开始反向搜索
2. 使用DFS标记能够流向太平洋和大西洋的单元格
3. 找到同时能够流向两个大洋的单元格

时间复杂度：
O(M × N)，其中M和N分别是矩阵的行数和列数。

空间复杂度：
O(M × N)，DFS递归调用栈的深度。
*/

// pacificAtlantic 找到能够同时流向太平洋和大西洋的单元格
func PacificAtlantic(heights [][]int) [][]int {
	// 边界检查
	if len(heights) == 0 || len(heights[0]) == 0 {
		return [][]int{}
	}

	m, n := len(heights), len(heights[0])

	// 创建两个布尔矩阵，分别标记能够流向太平洋和大西洋的单元格
	pacific := make([][]bool, m)
	atlantic := make([][]bool, m)
	for i := range pacific {
		pacific[i] = make([]bool, n)
		atlantic[i] = make([]bool, n)
	}

	// 从太平洋边界开始DFS
	// 上边界（太平洋）
	for j := 0; j < n; j++ {
		dfsFlow(heights, 0, j, pacific, -1)
	}
	// 左边界（太平洋）
	for i := 0; i < m; i++ {
		dfsFlow(heights, i, 0, pacific, -1)
	}

	// 从大西洋边界开始DFS
	// 下边界（大西洋）
	for j := 0; j < n; j++ {
		dfsFlow(heights, m-1, j, atlantic, -1)
	}
	// 右边界（大西洋）
	for i := 0; i < m; i++ {
		dfsFlow(heights, i, n-1, atlantic, -1)
	}

	// 找到同时能够流向两个大洋的单元格
	result := [][]int{}
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if pacific[i][j] && atlantic[i][j] {
				result = append(result, []int{i, j})
			}
		}
	}

	return result
}

// dfsFlow DFS标记能够流向指定大洋的单元格
func dfsFlow(heights [][]int, row, col int, ocean [][]bool, prevHeight int) {
	// 边界检查和访问检查
	if row < 0 || row >= len(heights) || col < 0 || col >= len(heights[0]) ||
		ocean[row][col] || heights[row][col] < prevHeight {
		return
	}

	// 标记当前单元格能够流向指定大洋
	ocean[row][col] = true

	// 向四个方向继续DFS
	dfsFlow(heights, row-1, col, ocean, heights[row][col]) // 上
	dfsFlow(heights, row+1, col, ocean, heights[row][col]) // 下
	dfsFlow(heights, row, col-1, ocean, heights[row][col]) // 左
	dfsFlow(heights, row, col+1, ocean, heights[row][col]) // 右
}

// PacificAtlanticVerbose 带有详细注释的版本
func PacificAtlanticVerbose(heights [][]int) [][]int {
	// 边界检查
	if len(heights) == 0 || len(heights[0]) == 0 {
		return [][]int{}
	}

	// 获取矩阵的行数和列数
	m, n := len(heights), len(heights[0])

	// 创建两个布尔矩阵，分别标记能够流向太平洋和大西洋的单元格
	// pacific[i][j]为true表示单元格(i,j)能够流向太平洋
	pacific := make([][]bool, m)
	// atlantic[i][j]为true表示单元格(i,j)能够流向大西洋
	atlantic := make([][]bool, m)
	for i := range pacific {
		pacific[i] = make([]bool, n)
		atlantic[i] = make([]bool, n)
	}

	// 从太平洋边界开始反向DFS搜索
	// 上边界（太平洋）
	for j := 0; j < n; j++ {
		// 从(0,j)开始DFS，初始前一个高度为-1（比任何实际高度都小）
		dfsFlowVerbose(heights, 0, j, pacific, -1)
	}
	// 左边界（太平洋）
	for i := 0; i < m; i++ {
		// 从(i,0)开始DFS，初始前一个高度为-1
		dfsFlowVerbose(heights, i, 0, pacific, -1)
	}

	// 从大西洋边界开始反向DFS搜索
	// 下边界（大西洋）
	for j := 0; j < n; j++ {
		// 从(m-1,j)开始DFS，初始前一个高度为-1
		dfsFlowVerbose(heights, m-1, j, atlantic, -1)
	}
	// 右边界（大西洋）
	for i := 0; i < m; i++ {
		// 从(i,n-1)开始DFS，初始前一个高度为-1
		dfsFlowVerbose(heights, i, n-1, atlantic, -1)
	}

	// 找到同时能够流向太平洋和大西洋的单元格
	result := [][]int{}
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			// 如果单元格(i,j)既能流向太平洋又能流向大西洋，加入结果
			if pacific[i][j] && atlantic[i][j] {
				result = append(result, []int{i, j})
			}
		}
	}

	// 返回结果
	return result
}

// dfsFlowVerbose 带有详细注释的版本
func dfsFlowVerbose(heights [][]int, row, col int, ocean [][]bool, prevHeight int) {
	// 边界检查和访问检查
	// 如果当前位置越界、已访问过，或者当前高度小于前一个高度（水无法流动），直接返回
	if row < 0 || row >= len(heights) || col < 0 || col >= len(heights[0]) ||
		ocean[row][col] || heights[row][col] < prevHeight {
		return
	}

	// 标记当前单元格能够流向指定大洋
	ocean[row][col] = true

	// 向四个方向继续DFS搜索
	// 上
	dfsFlowVerbose(heights, row-1, col, ocean, heights[row][col])
	// 下
	dfsFlowVerbose(heights, row+1, col, ocean, heights[row][col])
	// 左
	dfsFlowVerbose(heights, row, col-1, ocean, heights[row][col])
	// 右
	dfsFlowVerbose(heights, row, col+1, ocean, heights[row][col])
}

// BFS实现版本
func PacificAtlanticBFS(heights [][]int) [][]int {
	if len(heights) == 0 || len(heights[0]) == 0 {
		return [][]int{}
	}

	m, n := len(heights), len(heights[0])

	// 创建两个布尔矩阵
	pacific := make([][]bool, m)
	atlantic := make([][]bool, m)
	for i := range pacific {
		pacific[i] = make([]bool, n)
		atlantic[i] = make([]bool, n)
	}

	// 创建两个队列
	pacificQueue := [][]int{}
	atlanticQueue := [][]int{}

	// 初始化队列
	// 太平洋边界
	for j := 0; j < n; j++ {
		pacificQueue = append(pacificQueue, []int{0, j})
		pacific[0][j] = true
	}
	for i := 0; i < m; i++ {
		pacificQueue = append(pacificQueue, []int{i, 0})
		pacific[i][0] = true
	}

	// 大西洋边界
	for j := 0; j < n; j++ {
		atlanticQueue = append(atlanticQueue, []int{m - 1, j})
		atlantic[m-1][j] = true
	}
	for i := 0; i < m; i++ {
		atlanticQueue = append(atlanticQueue, []int{i, n - 1})
		atlantic[i][n-1] = true
	}

	// BFS搜索
	bfsFlow(heights, pacificQueue, pacific)
	bfsFlow(heights, atlanticQueue, atlantic)

	// 找到结果
	result := [][]int{}
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if pacific[i][j] && atlantic[i][j] {
				result = append(result, []int{i, j})
			}
		}
	}

	return result
}

// bfsFlow BFS标记能够流向指定大洋的单元格
func bfsFlow(heights [][]int, queue [][]int, ocean [][]bool) {
	directions := [][]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	for len(queue) > 0 {
		pos := queue[0]
		queue = queue[1:]

		row, col := pos[0], pos[1]

		for _, dir := range directions {
			newRow, newCol := row+dir[0], col+dir[1]

			if newRow >= 0 && newRow < len(heights) && newCol >= 0 && newCol < len(heights[0]) &&
				!ocean[newRow][newCol] && heights[newRow][newCol] >= heights[row][col] {
				ocean[newRow][newCol] = true
				queue = append(queue, []int{newRow, newCol})
			}
		}
	}
}

// 示例说明：
// heights = [
//     [1,2,2,3,5],
//     [3,2,3,4,4],
//     [2,4,5,3,1],
//     [6,7,1,4,5],
//     [5,1,1,2,4]
// ]
//
// 从太平洋边界开始DFS：
// 上边界：(0,0)到(0,4)都能流向太平洋
// 左边界：(0,0)到(4,0)都能流向太平洋
//
// 从大西洋边界开始DFS：
// 下边界：(4,0)到(4,4)都能流向大西洋
// 右边界：(0,4)到(4,4)都能流向大西洋
//
// 通过DFS传播，标记所有能够流向对应大洋的单元格
//
// 最终找到同时能够流向两个大洋的单元格：
// [[0,4],[1,3],[1,4],[2,2],[3,0],[3,1],[4,0]]
