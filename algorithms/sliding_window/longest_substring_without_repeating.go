package sliding_window

/*
Longest Substring Without Repeating Characters

问题描述：
给定一个字符串 s，请你找出其中不含有重复字符的最长子串的长度。

算法思路：
使用滑动窗口（HashSet）：
1. 使用左右指针维护一个滑动窗口
2. 使用HashSet记录窗口中出现的字符
3. 右指针不断向右扩展窗口
4. 如果遇到重复字符，左指针向右收缩窗口直到没有重复字符
5. 记录过程中的最大窗口长度

时间复杂度：
O(N)，其中N是字符串长度，每个字符最多被访问两次。

空间复杂度：
O(min(M,N))，其中M是字符集大小，N是字符串长度。
*/

// LengthOfLongestSubstring 计算不含重复字符的最长子串长度
func LengthOfLongestSubstring(s string) int {
	// 使用map模拟HashSet，记录窗口中出现的字符
	charSet := make(map[byte]bool)
	
	left := 0      // 左指针
	maxLength := 0 // 最长子串长度
	
	// 右指针不断向右扩展
	for right := 0; right < len(s); right++ {
		// 如果遇到重复字符，收缩窗口
		for charSet[s[right]] {
			delete(charSet, s[left])
			left++
		}
		
		// 将当前字符加入窗口
		charSet[s[right]] = true
		
		// 更新最大长度
		if right-left+1 > maxLength {
			maxLength = right - left + 1
		}
	}
	
	return maxLength
}

// LengthOfLongestSubstringVerbose 带有详细注释的版本
func LengthOfLongestSubstringVerbose(s string) int {
	// 使用map模拟HashSet，记录窗口中出现的字符
	// key: 字符, value: 字符是否在当前窗口中出现
	charSet := make(map[byte]bool)
	
	left := 0          // 滑动窗口左指针
	maxLength := 0     // 记录最长子串长度
	
	// 滑动窗口右指针不断向右扩展
	for right := 0; right < len(s); right++ {
		// 如果右指针指向的字符已经在窗口中出现过
		// 需要收缩窗口，直到该字符不再重复
		for charSet[s[right]] {
			// 从窗口中移除左指针指向的字符
			delete(charSet, s[left])
			// 左指针右移
			left++
		}
		
		// 将右指针指向的字符加入窗口
		charSet[s[right]] = true
		
		// 计算当前窗口长度并更新最大长度
		currentLength := right - left + 1
		if currentLength > maxLength {
			maxLength = currentLength
		}
	}
	
	return maxLength
}

// 示例说明：
// s = "abcabcbb"
// right=0, s[0]='a': charSet={a}, left=0, maxLength=1
// right=1, s[1]='b': charSet={a,b}, left=0, maxLength=2
// right=2, s[2]='c': charSet={a,b,c}, left=0, maxLength=3
// right=3, s[3]='a': 'a'已存在，收缩窗口
//   删除s[0]='a', left=1, charSet={b,c}
//   s[3]='a'仍不存在，加入窗口，charSet={b,c,a}, maxLength=3
// right=4, s[4]='b': 'b'已存在，收缩窗口
//   删除s[1]='b', left=2, charSet={c,a}
//   s[4]='b'仍不存在，加入窗口，charSet={c,a,b}, maxLength=3
// ...
// 结果: 3