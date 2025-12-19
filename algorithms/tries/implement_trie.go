package tries

/*
Implement Trie (Prefix Tree)

问题描述：
Trie（发音类似 "try"）或者说前缀树是一种树形数据结构，用于高效地存储和检索字符串数据集中的键。
这一数据结构有相当多的应用情景，例如自动补完和拼写检查。
请你实现 Trie 类：
- Trie() 初始化前缀树对象。
- void insert(String word) 向前缀树中插入字符串 word 。
- boolean search(String word) 如果字符串 word 在前缀树中，返回 true（即，在检索之前已经插入）；否则，返回 false 。
- boolean startsWith(String prefix) 如果之前已经插入的字符串 word 的前缀之一为 prefix ，返回 true ；否则，返回 false 。

算法思路：
Trie结构：
1. Trie树是一棵多叉树，每个节点包含：
   - 一个布尔值标记是否为单词结尾
   - 一个子节点数组（通常大小为26，对应26个小写字母）
2. 插入操作：
   - 从根节点开始，对单词的每个字符逐层向下创建节点
   - 最后一个字符对应的节点标记为单词结尾
3. 搜索操作：
   - 从根节点开始，对单词的每个字符逐层向下查找
   - 如果所有字符都找到且最后一个字符对应的节点是单词结尾，返回true
4. 前缀搜索操作：
   - 从根节点开始，对前缀的每个字符逐层向下查找
   - 如果所有字符都找到，返回true

时间复杂度：
- 插入操作：O(m)，其中m是插入字符串的长度
- 搜索操作：O(m)，其中m是搜索字符串的长度
- 前缀搜索操作：O(m)，其中m是前缀字符串的长度

空间复杂度：
O(ALPHABET_SIZE × N × M)，其中N是插入的字符串数量，M是字符串的平均长度。
*/

// TrieNode Trie树节点
type TrieNode struct {
	// children 子节点数组，每个元素对应一个字母
	children [26]*TrieNode

	// isEndOfWord 标记该节点是否为某个单词的结尾
	isEndOfWord bool
}

// Trie Trie树结构
type Trie struct {
	// root Trie树的根节点
	root *TrieNode
}

// Constructor 初始化Trie树
func Constructor() Trie {
	return Trie{
		root: &TrieNode{},
	}
}

// Insert 向Trie树中插入单词
func (this *Trie) Insert(word string) {
	// 从根节点开始
	current := this.root

	// 遍历单词的每个字符
	for _, char := range word {
		// 计算字符在数组中的索引（假设只有小写字母）
		index := char - 'a'

		// 如果子节点不存在，创建新节点
		if current.children[index] == nil {
			current.children[index] = &TrieNode{}
		}

		// 移动到子节点
		current = current.children[index]
	}

	// 标记单词结尾
	current.isEndOfWord = true
}

// Search 搜索Trie树中是否存在完整的单词
func (this *Trie) Search(word string) bool {
	// 查找单词对应的节点
	node := this.searchNode(word)

	// 如果节点存在且为单词结尾，返回true
	return node != nil && node.isEndOfWord
}

// StartsWith 搜索Trie树中是否存在以prefix为前缀的单词
func (this *Trie) StartsWith(prefix string) bool {
	// 查找前缀对应的节点
	node := this.searchNode(prefix)

	// 如果节点存在，返回true
	return node != nil
}

// searchNode 查找字符串对应的节点
func (this *Trie) searchNode(str string) *TrieNode {
	// 从根节点开始
	current := this.root

	// 遍历字符串的每个字符
	for _, char := range str {
		// 计算字符在数组中的索引
		index := char - 'a'

		// 如果子节点不存在，返回nil
		if current.children[index] == nil {
			return nil
		}

		// 移动到子节点
		current = current.children[index]
	}

	// 返回找到的节点
	return current
}

// ConstructorVerbose 带有详细注释的版本
func ConstructorVerbose() Trie {
	// 初始化Trie树，创建根节点
	// 根节点不存储任何字符，是所有单词的起点
	return Trie{
		root: &TrieNode{},
	}
}

// InsertVerbose 带有详细注释的版本
func (this *Trie) InsertVerbose(word string) {
	// 从Trie树的根节点开始遍历
	current := this.root

	// 逐个处理单词中的每个字符
	for _, char := range word {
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

	// 当处理完单词的所有字符后，将当前节点标记为单词结尾
	// 这样可以区分前缀和完整单词
	current.isEndOfWord = true
}

// SearchVerbose 带有详细注释的版本
func (this *Trie) SearchVerbose(word string) bool {
	// 调用辅助函数查找单词对应的节点
	node := this.searchNodeVerbose(word)

	// 如果节点存在且标记为单词结尾，说明单词存在于Trie树中
	return node != nil && node.isEndOfWord
}

// StartsWithVerbose 带有详细注释的版本
func (this *Trie) StartsWithVerbose(prefix string) bool {
	// 调用辅助函数查找前缀对应的节点
	node := this.searchNodeVerbose(prefix)

	// 如果节点存在，说明Trie树中存在以该前缀开头的单词
	return node != nil
}

// searchNodeVerbose 带有详细注释的版本
func (this *Trie) searchNodeVerbose(str string) *TrieNode {
	// 从Trie树的根节点开始遍历
	current := this.root

	// 逐个处理字符串中的每个字符
	for _, char := range str {
		// 将字符转换为数组索引（0-25对应a-z）
		index := char - 'a'

		// 检查当前节点的子节点中是否已存在对应字符的节点
		if current.children[index] == nil {
			// 如果不存在，说明字符串不在Trie树中
			return nil
		}

		// 移动到对应的子节点，继续处理下一个字符
		current = current.children[index]
	}

	// 成功遍历完所有字符，返回最后一个字符对应的节点
	return current
}

// 示例说明：
// Trie trie = new Trie();
//
// 插入"apple"：
// a -> p -> p -> l -> e (标记e节点为单词结尾)
//
// 搜索"apple"：
// 逐个查找a,p,p,l,e节点，e节点为单词结尾，返回true
//
// 搜索"app"：
// 逐个查找a,p,p节点，p节点不是单词结尾，返回false
//
// 前缀搜索"app"：
// 逐个查找a,p,p节点，所有节点都存在，返回true
