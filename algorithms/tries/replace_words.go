package tries

import "strings"

/*
Replace Words

问题描述：
在英语中，我们有一个叫做词根(root)的概念，可以词根后面添加其他一些词组成另一个较长的单词——我们称这个词为继承词(successor)。
例如，词根 an，跟随着单词 other(其他)，可以形成新的单词 another(另一个)。
现在，给定一个由许多词根组成的词典 dictionary 和一个用空格分隔单词形成的句子 sentence。
你需要将句子中的所有继承词用词根替换掉。如果继承词有许多可以形成它的词根，则用最短的词根替换它。
你需要输出替换之后的句子。

算法思路：
Trie：
1. 将词典中的所有词根构建成Trie树
2. 对句子中的每个单词，在Trie树中查找最短的词根前缀
3. 如果找到词根前缀，用词根替换原单词；否则保留原单词
4. 将替换后的单词重新组合成句子

时间复杂度：
O(d × w + n × m)，其中d是词典中词根数量，w是词根平均长度，n是句子中单词数量，m是单词平均长度。

空间复杂度：
O(d × w + n × m)，其中d是词典中词根数量，w是词根平均长度，n是句子中单词数量，m是单词平均长度。
*/

// replaceWords 使用词根替换继承词
func ReplaceWords(dictionary []string, sentence string) string {
	// 构建Trie树
	trie := Constructor()
	for _, root := range dictionary {
		trie.Insert(root)
	}
	
	// 分割句子为单词数组
	words := strings.Split(sentence, " ")
	
	// 对每个单词查找最短词根前缀并替换
	for i, word := range words {
		// 查找最短词根前缀
		root := findShortestRoot(trie.root, word)
		if root != "" {
			// 如果找到词根，替换原单词
			words[i] = root
		}
	}
	
	// 重新组合成句子
	return strings.Join(words, " ")
}

// findShortestRoot 查找单词的最短词根前缀
func findShortestRoot(root *TrieNode, word string) string {
	// 从Trie树根节点开始
	current := root
	
	// 遍历单词的每个字符
	for i, char := range word {
		// 计算字符在数组中的索引
		index := char - 'a'
		
		// 如果子节点不存在，说明没有匹配的词根
		if current.children[index] == nil {
			return ""
		}
		
		// 移动到子节点
		current = current.children[index]
		
		// 如果当前节点是词根结尾，返回当前前缀
		if current.isEndOfWord {
			return word[:i+1]
		}
	}
	
	// 没有找到匹配的词根
	return ""
}

// ReplaceWordsVerbose 带有详细注释的版本
func ReplaceWordsVerbose(dictionary []string, sentence string) string {
	// 第一步：构建Trie树
	// 将词典中的所有词根插入到Trie树中
	trie := Constructor()
	for _, root := range dictionary {
		// 将每个词根插入Trie树
		trie.Insert(root)
	}
	
	// 第二步：分割句子为单词数组
	// 使用空格作为分隔符将句子分割成单词
	words := strings.Split(sentence, " ")
	
	// 第三步：对每个单词查找最短词根前缀并替换
	// 遍历句子中的每个单词
	for i, word := range words {
		// 查找当前单词的最短词根前缀
		root := findShortestRootVerbose(trie.root, word)
		
		// 如果找到了匹配的词根
		if root != "" {
			// 用词根替换原单词
			words[i] = root
		}
		// 如果没有找到匹配的词根，保留原单词不变
	}
	
	// 第四步：重新组合成句子
	// 使用空格将替换后的单词重新组合成句子
	return strings.Join(words, " ")
}

// findShortestRootVerbose 带有详细注释的版本
func findShortestRootVerbose(root *TrieNode, word string) string {
	// 从Trie树的根节点开始匹配
	current := root
	
	// 逐个字符匹配单词
	for i, char := range word {
		// 计算字符在Trie树子节点数组中的索引（0-25对应a-z）
		index := char - 'a'
		
		// 检查当前节点的子节点中是否存在对应字符
		if current.children[index] == nil {
			// 如果不存在，说明没有匹配的词根
			return ""
		}
		
		// 移动到对应的子节点
		current = current.children[index]
		
		// 检查当前节点是否为词根结尾
		if current.isEndOfWord {
			// 如果是词根结尾，返回当前前缀（最短词根）
			// i+1因为切片的结束索引是排他的
			return word[:i+1]
		}
	}
	
	// 遍历完整个单词都没有找到匹配的词根
	return ""
}

// 示例说明：
// dictionary = ["cat","bat","rat"]
// sentence = "the cattle was rattled by the battery"
//
// 构建Trie树：
// c -> a -> t
// b -> a -> t
// r -> a -> t
//
// 单词替换过程：
// "the"：没有匹配的词根，保留原单词
// "cattle"：匹配到词根"cat"，替换为"cat"
// "was"：没有匹配的词根，保留原单词
// "rattled"：匹配到词根"rat"，替换为"rat"
// "by"：没有匹配的词根，保留原单词
// "the"：没有匹配的词根，保留原单词
// "battery"：匹配到词根"bat"，替换为"bat"
//
// 结果："the cat was rat by the bat"