package backtracking

/*
Palindrome Partitioning

问题描述：
给你一个字符串 s，请你将 s 分割成一些子串，使每个子串都是回文串。
返回符合要求的最少分割次数。

算法思路：
回溯 + 剪枝：
1. 使用回溯算法生成所有可能的分割方案
2. 维护一个路径数组记录当前分割方案
3. 对于每个位置，尝试不同的分割点
4. 检查分割后的子串是否为回文串
5. 使用剪枝优化，提前终止无效的分割方案

时间复杂度：
O(N × 2^N)，其中N是字符串长度。

空间复杂度：
O(N)，递归调用栈的深度。
*/

// partition 将字符串分割成回文子串
func Partition(s string) [][]string {
	// 结果数组
	result := [][]string{}

	// 当前路径
	path := []string{}

	// 回溯生成分割方案
	backtrackPartition(s, 0, path, &result)

	return result
}

// backtrackPartition 回溯生成分割方案
func backtrackPartition(s string, start int, path []string, result *[][]string) {
	// 基本情况：如果已处理完所有字符，找到一个有效分割方案
	if start == len(s) {
		// 将当前路径加入结果数组
		temp := make([]string, len(path))
		copy(temp, path)
		*result = append(*result, temp)
		return
	}

	// 递归处理剩余字符
	for i := start; i < len(s); i++ {
		// 检查子串s[start:i+1]是否为回文串
		if isPalindrome(s, start, i) {
			// 选择：将回文子串加入路径
			path = append(path, s[start:i+1])

			// 递归：继续分割剩余部分
			backtrackPartition(s, i+1, path, result)

			// 撤销选择：将子串从路径中移除
			path = path[:len(path)-1]
		}
	}
}

// isPalindrome 检查子串是否为回文串
func isPalindrome(s string, left, right int) bool {
	for left < right {
		if s[left] != s[right] {
			return false
		}
		left++
		right--
	}
	return true
}

// PartitionVerbose 带有详细注释的版本
func PartitionVerbose(s string) [][]string {
	// 结果数组，存储所有有效的分割方案
	result := [][]string{}

	// 当前路径，记录正在构建的分割方案
	path := []string{}

	// 调用回溯函数生成所有分割方案
	// 从索引0开始处理
	backtrackPartitionVerbose(s, 0, path, &result)

	// 返回结果数组
	return result
}

// backtrackPartitionVerbose 带有详细注释的版本
func backtrackPartitionVerbose(s string, start int, path []string, result *[][]string) {
	// 基本情况：如果已处理完所有字符，说明找到了一个有效分割方案
	if start == len(s) {
		// 创建当前路径的副本并加入结果数组
		temp := make([]string, len(path))
		copy(temp, path)
		*result = append(*result, temp)
		return
	}

	// 递归处理剩余字符
	// 尝试从start位置开始的不同分割点
	for i := start; i < len(s); i++ {
		// 检查子串s[start:i+1]是否为回文串
		// 只有回文子串才能作为分割的一部分
		if isPalindromeVerbose(s, start, i) {
			// 做选择：将回文子串加入路径
			path = append(path, s[start:i+1])

			// 进入下一层递归
			// 从下一个位置开始处理剩余部分
			backtrackPartitionVerbose(s, i+1, path, result)

			// 撤销选择：将回文子串从路径中移除
			// 回溯到上一层状态，尝试其他分割方案
			path = path[:len(path)-1]
		}
	}
}

// isPalindromeVerbose 检查子串是否为回文串（详细版）
func isPalindromeVerbose(s string, left, right int) bool {
	// 使用双指针法检查子串是否为回文串
	for left < right {
		// 如果左右指针对应的字符不相等，不是回文串
		if s[left] != s[right] {
			return false
		}
		// 移动指针
		left++
		right--
	}
	// 所有字符都匹配，是回文串
	return true
}

// 示例说明：
// s = "aab"
//
// 回溯过程：
// 初始状态：path=[], start=0
//
// 检查子串"a"(索引0-0)：是回文串
// 选择"a"：path=["a"], start=1
//   检查子串"a"(索引1-1)：是回文串
//   选择"a"：path=["a","a"], start=2
//     检查子串"b"(索引2-2)：是回文串
//     选择"b"：path=["a","a","b"], start=3
//       已处理完所有字符，找到分割方案["a","a","b"]
//     撤销选择"b"：path=["a","a"], start=2
//   撤销选择"a"：path=["a"], start=1
//   检查子串"ab"(索引1-2)：不是回文串，跳过
// 撤销选择"a"：path=[], start=0
//
// 检查子串"aa"(索引0-1)：是回文串
// 选择"aa"：path=["aa"], start=2
//   检查子串"b"(索引2-2)：是回文串
//   选择"b"：path=["aa","b"], start=3
//     已处理完所有字符，找到分割方案["aa","b"]
//   撤销选择"b"：path=["aa"], start=2
// 撤销选择"aa"：path=[], start=0
//
// 检查子串"aab"(索引0-2)：不是回文串，跳过
//
// 最终结果：[["a","a","b"],["aa","b"]]
