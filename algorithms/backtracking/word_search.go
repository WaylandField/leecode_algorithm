package backtracking

/*
Word Search

问题描述：
给定一个 m x n 二维字符网格 board 和一个字符串单词 word。
如果 word 存在于网格中，返回 true；否则，返回 false。
单词必须按照字母顺序，通过相邻的单元格内的字母构成，其中"相邻"单元格是那些水平相邻或垂直相邻的单元格。
同一个单元格内的字母不允许被重复使用。

算法思路：
DFS：
1. 遍历网格中的每个位置作为起点
2. 从每个起点开始进行深度优先搜索
3. 维护一个访问标记数组避免重复使用单元格
4. 在DFS过程中匹配单词的每个字符
5. 如果匹配成功，返回true；否则继续搜索

时间复杂度：
O(M × N × 4^L)，其中M和N分别是网格的行数和列数，L是单词长度。

空间复杂度：
O(M × N)，访问标记数组的空间。
*/

// exist 在二维网格中查找单词
func Exist(board [][]byte, word string) bool {
	// 边界检查
	if len(board) == 0 || len(board[0]) == 0 || len(word) == 0 {
		return false
	}

	// 创建访问标记数组
	visited := make([][]bool, len(board))
	for i := range visited {
		visited[i] = make([]bool, len(board[0]))
	}

	// 遍历网格中的每个位置作为起点
	for i := 0; i < len(board); i++ {
		for j := 0; j < len(board[0]); j++ {
			// 从当前位置开始DFS搜索
			if dfsWord(board, word, i, j, 0, visited) {
				return true
			}
		}
	}

	return false
}

// dfsWord DFS搜索单词
func dfsWord(board [][]byte, word string, row, col, index int, visited [][]bool) bool {
	// 基本情况：如果已匹配所有字符，返回true
	if index == len(word) {
		return true
	}

	// 边界检查和字符匹配检查
	if row < 0 || row >= len(board) || col < 0 || col >= len(board[0]) ||
		visited[row][col] || board[row][col] != word[index] {
		return false
	}

	// 标记当前位置为已访问
	visited[row][col] = true

	// 向四个方向继续搜索
	found := dfsWord(board, word, row-1, col, index+1, visited) || // 上
		dfsWord(board, word, row+1, col, index+1, visited) || // 下
		dfsWord(board, word, row, col-1, index+1, visited) || // 左
		dfsWord(board, word, row, col+1, index+1, visited) // 右

	// 回溯：标记当前位置为未访问
	visited[row][col] = false

	return found
}

// ExistVerbose 带有详细注释的版本
func ExistVerbose(board [][]byte, word string) bool {
	// 边界检查
	if len(board) == 0 || len(board[0]) == 0 || len(word) == 0 {
		return false
	}

	// 创建访问标记数组，用于DFS过程中的回溯
	// visited[i][j]表示网格位置(i,j)是否已在当前DFS路径中访问过
	visited := make([][]bool, len(board))
	for i := range visited {
		visited[i] = make([]bool, len(board[0]))
	}

	// 遍历网格中的每个位置作为搜索起点
	// 尝试从每个位置开始是否能匹配单词
	for i := 0; i < len(board); i++ {
		for j := 0; j < len(board[0]); j++ {
			// 从位置(i,j)开始DFS搜索
			// 参数说明：
			// board: 二维网格
			// word: 目标单词
			// i, j: 当前位置坐标
			// 0: 当前匹配的字符索引
			// visited: 访问标记数组
			if dfsWordVerbose(board, word, i, j, 0, visited) {
				return true
			}
		}
	}

	// 遍历完所有位置都没找到匹配，返回false
	return false
}

// dfsWordVerbose 带有详细注释的版本
func dfsWordVerbose(board [][]byte, word string, row, col, index int, visited [][]bool) bool {
	// 基本情况：如果已匹配所有字符，说明找到了完整匹配
	if index == len(word) {
		return true
	}

	// 边界检查和字符匹配检查
	// 如果当前位置越界、已访问或字符不匹配，返回false
	if row < 0 || row >= len(board) || col < 0 || col >= len(board[0]) ||
		visited[row][col] || board[row][col] != word[index] {
		return false
	}

	// 标记当前位置为已访问
	// 防止在同一条DFS路径中重复使用同一个单元格
	visited[row][col] = true

	// 向四个方向继续搜索
	// 只要有一个方向能找到匹配，就返回true
	found := dfsWordVerbose(board, word, row-1, col, index+1, visited) || // 上
		dfsWordVerbose(board, word, row+1, col, index+1, visited) || // 下
		dfsWordVerbose(board, word, row, col-1, index+1, visited) || // 左
		dfsWordVerbose(board, word, row, col+1, index+1, visited) // 右

	// 回溯：在返回父节点之前，将当前位置标记为未访问
	// 这样其他DFS路径可以再次访问这个位置
	visited[row][col] = false

	return found
}

// 示例说明：
// board = [
//     ['A','B','C','E'],
//     ['S','F','C','S'],
//     ['A','D','E','E']
// ]
// word = "ABCCED"
//
// 搜索过程：
// 从位置(0,0) 'A'开始搜索
// 匹配字符'A'，标记(0,0)为已访问
// 向右搜索位置(0,1) 'B'
// 匹配字符'B'，标记(0,1)为已访问
// 向右搜索位置(0,2) 'C'
// 匹配字符'C'，标记(0,2)为已访问
// 向下搜索位置(1,2) 'C'
// 匹配字符'C'，标记(1,2)为已访问
// 向下搜索位置(2,2) 'E'
// 匹配字符'E'，标记(2,2)为已访问
// 向左搜索位置(2,1) 'D'
// 匹配字符'D'，标记(2,1)为已访问
//
// 已匹配所有字符"ABCCED"，返回true
