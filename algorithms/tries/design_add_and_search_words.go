package tries

/*
Design Add and Search Words Data Structure

问题描述：
请你设计一个数据结构，支持添加新单词和查找字符串是否与任何先前添加的字符串匹配。
实现词典类 WordDictionary：
- WordDictionary() 初始化词典对象
- void addWord(word) 将 word 添加到数据结构中，之后可以对它进行匹配
- bool search(word) 如果数据结构中存在字符串与 word 匹配，则返回 true；否则，返回 false。
word 中可能包含一些 '.'，每个 '.' 都可以表示任何一个字母。

算法思路：
Trie + DFS：
1. 使用Trie树存储添加的单词
2. 添加单词时，按常规Trie树插入操作执行
3. 搜索单词时，需要处理通配符'.'
4. 遇到'.'时，需要递归搜索所有子节点
5. 使用DFS处理通配符匹配

时间复杂度：
- 添加单词：O(m)，其中m是单词长度
- 搜索单词：O(n × 26^m)，其中n是Trie树中节点数，m是单词长度

空间复杂度：
O(n × m)，其中n是添加的单词数量，m是单词平均长度。
*/

// WordDictionary 单词词典结构
type WordDictionary struct {
	// root Trie树的根节点
	root *TrieNode
}

// Constructor 初始化单词词典
func ConstructorWD() WordDictionary {
	return WordDictionary{
		root: &TrieNode{},
	}
}

// AddWord 添加单词到词典中
func (this *WordDictionary) AddWord(word string) {
	// 从根节点开始
	current := this.root
	
	// 遍历单词的每个字符
	for _, char := range word {
		// 处理普通字符
		if char != '.' {
			// 计算字符在数组中的索引
			index := char - 'a'
			
			// 如果子节点不存在，创建新节点
			if current.children[index] == nil {
				current.children[index] = &TrieNode{}
			}
			
			// 移动到子节点
			current = current.children[index]
		}
	}
	
	// 标记单词结尾
	current.isEndOfWord = true
}

// Search 搜索词典中是否存在匹配的单词
func (this *WordDictionary) Search(word string) bool {
	// 调用辅助函数进行搜索
	return searchHelper(this.root, word, 0)
}

// searchHelper 搜索辅助函数
func searchHelper(node *TrieNode, word string, index int) bool {
	// 基本情况：如果已经处理完所有字符
	if index == len(word) {
		// 检查当前节点是否为单词结尾
		return node.isEndOfWord
	}
	
	// 获取当前字符
	char := word[index]
	
	// 处理通配符'.'
	if char == '.' {
		// 遍历所有子节点
		for i := 0; i < 26; i++ {
			// 如果子节点存在，递归搜索
			if node.children[i] != nil && searchHelper(node.children[i], word, index+1) {
				return true
			}
		}
		// 所有子节点都不匹配
		return false
	} else {
		// 处理普通字符
		// 计算字符在数组中的索引
		charIndex := char - 'a'
		
		// 检查子节点是否存在
		if node.children[charIndex] == nil {
			return false
		}
		
		// 递归搜索子节点
		return searchHelper(node.children[charIndex], word, index+1)
	}
}

// ConstructorWDVerbose 带有详细注释的版本
func ConstructorWDVerbose() WordDictionary {
	// 初始化单词词典，创建Trie树的根节点
	// 根节点不存储任何字符，是所有单词的起点
	return WordDictionary{
		root: &TrieNode{},
	}
}

// AddWordVerbose 带有详细注释的版本
func (this *WordDictionary) AddWordVerbose(word string) {
	// 从Trie树的根节点开始遍历
	current := this.root
	
	// 逐个处理单词中的每个字符
	for _, char := range word {
		// 处理普通字符（非通配符）
		if char != '.' {
			// 将字符转换为数组索引（0-25对应a-z）
			index := char - 'a'
			
			// 检查当前节点的子节点中是否已存在对应字符的节点
			if current.children[index] == nil {
				// 如果不存在，创建一个新的TrieNode节点
				current.children[index] = &TrieNode{}
			}
			
			// 移动到对应的子节点，继续处理下一个字符
			current = current.children[index]
		}
		// 注意：添加单词时不处理'.'字符，因为'.'只在搜索时作为通配符使用
	}
	
	// 当处理完单词的所有字符后，将当前节点标记为单词结尾
	// 这样可以区分前缀和完整单词
	current.isEndOfWord = true
}

// SearchVerbose 带有详细注释的版本
func (this *WordDictionary) SearchVerbose(word string) bool {
	// 调用辅助函数进行搜索，从根节点开始，索引为0
	return searchHelperVerbose(this.root, word, 0)
}

// searchHelperVerbose 带有详细注释的版本
func searchHelperVerbose(node *TrieNode, word string, index int) bool {
	// 基本情况：如果已经处理完所有字符
	if index == len(word) {
		// 检查当前节点是否为单词结尾
		// 如果是单词结尾，说明找到了匹配的单词
		return node.isEndOfWord
	}
	
	// 获取当前要处理的字符
	char := word[index]
	
	// 处理通配符'.'
	if char == '.' {
		// 遇到通配符'.'，需要匹配任意一个字母
		// 遍历当前节点的所有子节点（对应a-z）
		for i := 0; i < 26; i++ {
			// 如果子节点存在
			if node.children[i] != nil {
				// 递归搜索子节点，处理下一个字符
				// 如果在子树中找到了匹配，直接返回true
				if searchHelperVerbose(node.children[i], word, index+1) {
					return true
				}
			}
		}
		// 所有子节点都不匹配，返回false
		return false
	} else {
		// 处理普通字符
		// 将字符转换为数组索引（0-25对应a-z）
		charIndex := char - 'a'
		
		// 检查对应字符的子节点是否存在
		if node.children[charIndex] == nil {
			// 如果子节点不存在，说明无法匹配
			return false
		}
		
		// 递归搜索对应的子节点，处理下一个字符
		return searchHelperVerbose(node.children[charIndex], word, index+1)
	}
}

// 示例说明：
// WordDictionary wordDictionary = new WordDictionary();
//
// 添加单词"bad"：
// b -> a -> d (标记d节点为单词结尾)
//
// 添加单词"dad"：
// d -> a -> d (标记d节点为单词结尾)
//
// 添加单词"mad"：
// m -> a -> d (标记d节点为单词结尾)
//
// 搜索"pad"：
// 查找路径p->a->d，p节点不存在，返回false
//
// 搜索"bad"：
// 查找路径b->a->d，所有节点都存在且d节点为单词结尾，返回true
//
// 搜索".ad"：
// 通配符'.'匹配任意字符，查找路径b->a->d、d->a->d、m->a->d
// 所有路径都存在且结尾节点为单词结尾，返回true
//
// 搜索"b.."：
// 查找路径b->a->d，所有节点都存在且d节点为单词结尾，返回true