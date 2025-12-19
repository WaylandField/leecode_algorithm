package sliding_window

import "math"

/*
Minimum Window Substring

问题描述：
给你一个字符串 s 和一个字符串 t 。返回 s 中涵盖 t 所有字符的最小子串。
如果 s 中不存在涵盖 t 所有字符的子串，则返回空字符串 ""。
注意：
- 对于 t 中重复字符，我们寻找的子字符串中该字符数量必须不少于 t 中该字符数量。
- 如果 s 中存在这样的子串，我们保证它是唯一的答案。

算法思路：
使用可变窗口的滑动窗口：
1. 使用左右指针维护滑动窗口
2. 使用两个哈希表分别记录t中字符频次和窗口中字符频次
3. 右指针不断扩展窗口直到包含t中所有字符
4. 当窗口满足条件时，左指针尝试收缩窗口以找到最小覆盖子串
5. 记录过程中的最小窗口

时间复杂度：
O(|s| + |t|)，其中|s|和|t|分别是字符串s和t的长度。

空间复杂度：
O(|s| + |t|)，哈希表的空间。
*/

// MinWindow 寻找最小覆盖子串
func MinWindow(s string, t string) string {
	if len(s) == 0 || len(t) == 0 || len(s) < len(t) {
		return ""
	}
	
	// 统计t中每个字符的频次
	tCount := make(map[byte]int)
	for i := 0; i < len(t); i++ {
		tCount[t[i]]++
	}
	
	// 需要匹配的字符种类数
	required := len(tCount)
	
	// 滑动窗口相关变量
	left, right := 0, 0
	formed := 0 // 窗口中满足频次要求的字符种类数
	
	// 统计窗口中每个字符的频次
	windowCount := make(map[byte]int)
	
	// 记录最小覆盖子串的信息
	minLen := math.MaxInt32
	minLeft := 0
	minRight := 0
	
	// 滑动窗口主循环
	for right < len(s) {
		// 将右指针指向的字符加入窗口
		char := s[right]
		windowCount[char]++
		
		// 如果当前字符的频次满足t中的要求，增加formed计数
		if count, exists := tCount[char]; exists && windowCount[char] == count {
			formed++
		}
		
		// 尝试收缩窗口直到不满足条件
		for left <= right && formed == required {
			char = s[left]
			
			// 更新最小覆盖子串
			if right-left+1 < minLen {
				minLen = right - left + 1
				minLeft = left
				minRight = right
			}
			
			// 将左指针指向的字符移出窗口
			windowCount[char]--
			if count, exists := tCount[char]; exists && windowCount[char] < count {
				formed--
			}
			
			left++
		}
		
		right++
	}
	
	// 如果没有找到有效的覆盖子串，返回空字符串
	if minLen == math.MaxInt32 {
		return ""
	}
	
	return s[minLeft : minRight+1]
}

// MinWindowVerbose 带有详细注释的版本
func MinWindowVerbose(s string, t string) string {
	// 边界条件检查
	if len(s) == 0 || len(t) == 0 || len(s) < len(t) {
		return ""
	}
	
	// 统计字符串t中每个字符的频次
	tCount := make(map[byte]int)
	for i := 0; i < len(t); i++ {
		tCount[t[i]]++
	}
	
	// 需要匹配的字符种类数
	required := len(tCount)
	
	// 滑动窗口的左右指针
	left, right := 0, 0
	
	// formed表示窗口中满足频次要求的字符种类数
	formed := 0
	
	// 统计当前窗口中每个字符的频次
	windowCount := make(map[byte]int)
	
	// 记录最小覆盖子串的信息
	minLen := math.MaxInt32 // 最小长度
	minLeft := 0            // 最小覆盖子串的左边界
	minRight := 0           // 最小覆盖子串的右边界
	
	// 滑动窗口主循环：右指针不断向右扩展
	for right < len(s) {
		// 将右指针指向的字符加入窗口统计
		char := s[right]
		windowCount[char]++
		
		// 如果当前字符在t中存在，且窗口中该字符的频次刚好等于t中该字符的频次
		// 说明我们满足了一个字符的频次要求
		if count, exists := tCount[char]; exists && windowCount[char] == count {
			formed++
		}
		
		// 当窗口满足所有字符的频次要求时，尝试收缩窗口
		for left <= right && formed == required {
			char = s[left]
			
			// 更新最小覆盖子串信息
			if right-left+1 < minLen {
				minLen = right - left + 1
				minLeft = left
				minRight = right
			}
			
			// 将左指针指向的字符移出窗口统计
			windowCount[char]--
			
			// 如果当前字符在t中存在，且移出后窗口中该字符的频次小于t中该字符的频次
			// 说明窗口不再满足该字符的频次要求，减少formed计数
			if count, exists := tCount[char]; exists && windowCount[char] < count {
				formed--
			}
			
			// 左指针右移
			left++
		}
		
		// 右指针右移
		right++
	}
	
	// 如果没有找到有效的覆盖子串，返回空字符串
	if minLen == math.MaxInt32 {
		return ""
	}
	
	// 返回最小覆盖子串
	return s[minLeft : minRight+1]
}

// 示例说明：
// s = "ADOBECODEBANC", t = "ABC"
// tCount = {A:1, B:1, C:1}, required = 3
//
// right=0, s[0]='A': windowCount={A:1}, formed=1
// right=1, s[1]='D': windowCount={A:1,D:1}, formed=1
// right=2, s[2]='O': windowCount={A:1,D:1,O:1}, formed=1
// right=3, s[3]='B': windowCount={A:1,D:1,O:1,B:1}, formed=2
// right=4, s[4]='E': windowCount={A:1,D:1,O:1,B:1,E:1}, formed=2
// right=5, s[5]='C': windowCount={A:1,D:1,O:1,B:1,E:1,C:1}, formed=3
//
// formed==required，开始收缩窗口：
// left=0, s[0]='A': 更新最小窗口(0,5)，windowCount={A:0,D:1,O:1,B:1,E:1,C:1}, formed=2, left=1
//
// formed<required，继续扩展窗口：
// right=6, s[6]='O': windowCount={A:0,D:1,O:2,B:1,E:1,C:1}, formed=2
// ...
// 最终结果: "BANC"