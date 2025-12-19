package tries

/*
Word Search II

问题描述：
给定一个 m x n 二维字符网格 board 和一个单词（字符串）列表 words，
返回所有二维网格上的单词。
单词必须按照字母顺序，通过相邻的单元格内的字母构成，其中"相邻"单元格是那些水平相邻或垂直相邻的单元格。
同一个单元格内的字母在一个单词中不允许被重复使用。

算法思路：
Trie + DFS：
1. 将所有待搜索的单词构建成Trie树
2. 对二维网格中的每个位置进行DFS搜索
3. 在DFS过程中，同时在Trie树中进行匹配
4. 如果匹配到单词结尾，将单词加入结果集
5. 使用回溯避免重复使用单元格

时间复杂度：
O(M × N × 4^L)，其中M和N分别是网格的行数和列数，L是最长单词的长度。

空间复杂度：
O(K × L)，其中K是单词数量，L是最长单词的长度，用于存储Trie树。
*/

// findWords 在二维网格中查找所有存在的单词
func FindWords(board [][]byte, words []string) []string {
	// 构建Trie树
	trie := Constructor()
	for _, word := range words {
		trie.Insert(word)
	}
	
	// 结果集
	result := []string{}
	
	// 访问标记数组
	visited := make([][]bool, len(board))
	for i := range visited {
		visited[i] = make([]bool, len(board[0]))
	}
	
	// 对每个位置进行DFS搜索
	for i := 0; i < len(board); i++ {
		for j := 0; j < len(board[0]); j++ {
			dfs(board, i, j, trie.root, "", &result, visited)
		}
	}
	
	return result
}

// dfs 深度优先搜索
func dfs(board [][]byte, row, col int, node *TrieNode, currentWord string, result *[]string, visited [][]bool) {
	// 边界检查
	if row < 0 || row >= len(board) || col < 0 || col >= len(board[0]) {
		return
	}
	
	// 检查是否已访问
	if visited[row][col] {
		return
	}
	
	// 计算字符在Trie树中的索引
	char := board[row][col]
	index := char - 'a'
	
	// 检查Trie树中是否存在对应字符
	if node.children[index] == nil {
		return
	}
	
	// 标记为已访问
	visited[row][col] = true
	
	// 更新当前单词和节点
	currentWord += string(char)
	node = node.children[index]
	
	// 如果当前节点是单词结尾，将单词加入结果集
	if node.isEndOfWord {
		*result = append(*result, currentWord)
		// 避免重复添加同一个单词
		node.isEndOfWord = false
	}
	
	// 继续DFS搜索四个方向
	dfs(board, row-1, col, node, currentWord, result, visited) // 上
	dfs(board, row+1, col, node, currentWord, result, visited) // 下
	dfs(board, row, col-1, node, currentWord, result, visited) // 左
	dfs(board, row, col+1, node, currentWord, result, visited) // 右
	
	// 回溯：标记为未访问
	visited[row][col] = false
}

// FindWordsVerbose 带有详细注释的版本
func FindWordsVerbose(board [][]byte, words []string) []string {
	// 第一步：构建Trie树
	// 将所有待搜索的单词插入到Trie树中，便于快速匹配
	trie := Constructor()
	for _, word := range words {
		trie.Insert(word)
	}
	
	// 结果集，存储所有在网格中找到的单词
	result := []string{}
	
	// 创建访问标记数组，用于DFS过程中的回溯
	// visited[i][j]表示网格位置(i,j)是否已在当前DFS路径中访问过
	visited := make([][]bool, len(board))
	for i := range visited {
		visited[i] = make([]bool, len(board[0]))
	}
	
	// 第二步：对二维网格中的每个位置进行DFS搜索
	// 遍历网格的每个位置作为搜索起点
	for i := 0; i < len(board); i++ {
		for j := 0; j < len(board[0]); j++ {
			// 从位置(i,j)开始DFS搜索
			// 参数说明：
			// board: 二维网格
			// i, j: 当前位置坐标
			// trie.root: Trie树根节点
			// "": 当前构建的单词
			// &result: 结果集指针
			// visited: 访问标记数组
			dfsVerbose(board, i, j, trie.root, "", &result, visited)
		}
	}
	
	// 返回找到的所有单词
	return result
}

// dfsVerbose 带有详细注释的版本
func dfsVerbose(board [][]byte, row, col int, node *TrieNode, currentWord string, result *[]string, visited [][]bool) {
	// 边界检查：确保当前位置在网格范围内
	if row < 0 || row >= len(board) || col < 0 || col >= len(board[0]) {
		return
	}
	
	// 检查是否已访问：避免在同一条DFS路径中重复使用同一个单元格
	if visited[row][col] {
		return
	}
	
	// 获取当前位置的字符
	char := board[row][col]
	
	// 计算字符在Trie树子节点数组中的索引（0-25对应a-z）
	index := char - 'a'
	
	// 检查Trie树中是否存在对应字符的子节点
	// 如果不存在，说明当前路径无法匹配任何单词，直接返回
	if node.children[index] == nil {
		return
	}
	
	// 标记当前位置为已访问
	visited[row][col] = true
	
	// 更新当前构建的单词和Trie树节点
	currentWord += string(char)
	node = node.children[index]
	
	// 检查当前节点是否为单词结尾
	// 如果是，说明找到了一个完整单词
	if node.isEndOfWord {
		// 将找到的单词加入结果集
		*result = append(*result, currentWord)
		// 避免重复添加同一个单词
		node.isEndOfWord = false
	}
	
	// 继续DFS搜索四个方向的相邻单元格
	// 上
	dfsVerbose(board, row-1, col, node, currentWord, result, visited)
	// 下
	dfsVerbose(board, row+1, col, node, currentWord, result, visited)
	// 左
	dfsVerbose(board, row, col-1, node, currentWord, result, visited)
	// 右
	dfsVerbose(board, row, col+1, node, currentWord, result, visited)
	
	// 回溯：在返回父节点之前，将当前位置标记为未访问
	// 这样其他DFS路径可以再次访问这个位置
	visited[row][col] = false
}

// 示例说明：
// board = [
//     ['o','a','a','n'],
//     ['e','t','a','e'],
//     ['i','h','k','r'],
//     ['i','f','l','v']
// ]
// words = ["oath","pea","eat","rain"]
//
// 构建Trie树：
// o -> a -> t -> h
// p -> e -> a
// e -> a -> t
// r -> a -> i -> n
//
// DFS搜索过程：
// 从位置(0,0) 'o'开始搜索，匹配Trie树中的'o'节点
// 继续搜索相邻位置，找到路径o->a->t->h，匹配单词"oath"
// 从位置(1,1) 't'开始搜索，匹配Trie树中的't'节点
// 继续搜索相邻位置，找到路径e->a->t，匹配单词"eat"
//
// 结果：["oath","eat"]