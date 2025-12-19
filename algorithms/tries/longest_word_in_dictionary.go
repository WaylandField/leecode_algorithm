package tries

import "sort"

/*
Longest Word in Dictionary

问题描述：
给出一个字符串数组 words 组成的一本英语词典。返回 words 中最长的一个单词，
该单词是由 words 词典中其他单词逐步添加一个字母组成。
若其中有多个可行的答案，则返回答案中字典序最小的单词。若无答案，则返回空字符串。

算法思路：
Trie + BFS/DFS：
1. 将所有单词构建成Trie树
2. 使用BFS或DFS遍历Trie树，查找满足条件的最长单词
3. 满足条件：从根节点到当前节点的路径上每个节点都必须是单词结尾
4. 为了满足字典序最小的要求，可以在构建Trie树时按字典序排序

时间复杂度：
O(∑w_i)，其中w_i是words[i]的长度，需要遍历所有单词的所有字符。

空间复杂度：
O(∑w_i)，Trie树的空间。
*/

// longestWord 寻找词典中最长的单词
func LongestWord(words []string) string {
	// 构建Trie树
	trie := Constructor()

	// 先对单词按字典序排序，确保相同长度的单词按字典序处理
	sort.Strings(words)

	// 将所有单词插入Trie树
	for _, word := range words {
		trie.Insert(word)
	}

	// BFS查找满足条件的最长单词
	return bfs(trie.root, words)
}

// bfs 使用广度优先搜索查找满足条件的最长单词
func bfs(root *TrieNode, words []string) string {
	// 最长单词
	longest := ""

	// BFS队列
	queue := []*TrieNode{root}

	// 当前层级的单词（从根节点到当前节点的路径）
	wordQueue := []string{""}

	// BFS遍历
	for len(queue) > 0 {
		// 取出队列头部节点
		node := queue[0]
		queue = queue[1:]

		// 取出对应的单词
		currentWord := wordQueue[0]
		wordQueue = wordQueue[1:]

		// 遍历当前节点的所有子节点
		for i := 0; i < 26; i++ {
			child := node.children[i]

			// 如果子节点存在且是单词结尾
			if child != nil && child.isEndOfWord {
				// 构造新的单词
				newWord := currentWord + string('a'+rune(i))

				// 更新最长单词
				if len(newWord) > len(longest) {
					longest = newWord
				}

				// 将子节点和对应单词加入队列
				queue = append(queue, child)
				wordQueue = append(wordQueue, newWord)
			}
		}
	}

	return longest
}

// LongestWordVerbose 带有详细注释的版本
func LongestWordVerbose(words []string) string {
	// 第一步：构建Trie树
	// 创建一个新的Trie树实例
	trie := Constructor()

	// 先对单词按字典序排序
	// 这样可以确保在相同长度的情况下，优先处理字典序较小的单词
	sort.Strings(words)

	// 将所有单词插入到Trie树中
	for _, word := range words {
		// 将每个单词插入Trie树
		trie.Insert(word)
	}

	// 第二步：使用BFS查找满足条件的最长单词
	// 调用BFS函数进行搜索
	return bfsVerbose(trie.root, words)
}

// bfsVerbose 带有详细注释的版本
func bfsVerbose(root *TrieNode, words []string) string {
	// 初始化最长单词为空字符串
	longest := ""

	// BFS队列，存储待访问的Trie树节点
	queue := []*TrieNode{root}

	// 单词队列，存储从根节点到当前节点的路径构成的单词
	wordQueue := []string{""}

	// BFS遍历Trie树
	for len(queue) > 0 {
		// 从队列头部取出一个节点
		node := queue[0]
		queue = queue[1:]

		// 从单词队列头部取出对应的单词
		currentWord := wordQueue[0]
		wordQueue = wordQueue[1:]

		// 遍历当前节点的所有子节点（对应a-z）
		for i := 0; i < 26; i++ {
			// 获取当前子节点
			child := node.children[i]

			// 检查子节点是否存在且是单词结尾
			// 这是关键条件：从根节点到当前节点的路径上每个节点都必须是单词结尾
			if child != nil && child.isEndOfWord {
				// 构造新的单词：在当前单词后添加对应字符
				newWord := currentWord + string('a'+rune(i))

				// 更新最长单词
				// 如果新单词比当前最长单词更长，则更新
				if len(newWord) > len(longest) {
					longest = newWord
				}

				// 将满足条件的子节点和对应单词加入队列
				// 继续BFS搜索更长的单词
				queue = append(queue, child)
				wordQueue = append(wordQueue, newWord)
			}
		}
	}

	// 返回找到的最长单词
	return longest
}

// 另一种实现方式：DFS
func LongestWordDFS(words []string) string {
	// 构建Trie树
	trie := Constructor()

	// 将所有单词插入Trie树
	for _, word := range words {
		trie.Insert(word)
	}

	// DFS查找满足条件的最长单词
	longest := ""
	dfsSearch(trie.root, "", &longest)

	return longest
}

// dfsSearch 使用深度优先搜索查找满足条件的最长单词
func dfsSearch(node *TrieNode, currentWord string, longest *string) {
	// 遍历当前节点的所有子节点
	for i := 0; i < 26; i++ {
		child := node.children[i]

		// 如果子节点存在且是单词结尾
		if child != nil && child.isEndOfWord {
			// 构造新的单词
			newWord := currentWord + string('a'+rune(i))

			// 更新最长单词
			if len(newWord) > len(*longest) {
				*longest = newWord
			}

			// 递归搜索子树
			dfsSearch(child, newWord, longest)
		}
	}
}

// 示例说明：
// words = ["w","wo","wor","worl","world"]
//
// 构建Trie树：
// w (标记为单词结尾)
// |
// o (标记为单词结尾)
// |
// r (标记为单词结尾)
// |
// l (标记为单词结尾)
// |
// d (标记为单词结尾)
//
// BFS搜索过程：
// 初始：queue=[root], wordQueue=[""]
//
// 第1层：处理root节点
// 子节点w存在且是单词结尾
// newWord="w"，longest="w"
// queue=[w节点], wordQueue=["w"]
//
// 第2层：处理w节点
// 子节点o存在且是单词结尾
// newWord="wo"，longest="wo"
// queue=[o节点], wordQueue=["wo"]
//
// 第3层：处理o节点
// 子节点r存在且是单词结尾
// newWord="wor"，longest="wor"
// queue=[r节点], wordQueue=["wor"]
//
// 第4层：处理r节点
// 子节点l存在且是单词结尾
// newWord="worl"，longest="worl"
// queue=[l节点], wordQueue=["worl"]
//
// 第5层：处理l节点
// 子节点d存在且是单词结尾
// newWord="world"，longest="world"
// queue=[d节点], wordQueue=["world"]
//
// 第6层：处理d节点
// 没有子节点，搜索结束
//
// 结果："world"
