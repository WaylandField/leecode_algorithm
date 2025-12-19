package sliding_window

/*
Permutation in String

问题描述：
给你两个字符串 s1 和 s2，写一个函数来判断 s2 是否包含 s1 的排列。
如果是，返回 true；否则，返回 false。
换句话说，s1 的排列之一是 s2 的子串。

算法思路：
使用固定窗口的滑动窗口：
1. 窗口大小固定为s1的长度
2. 统计s1中每个字符的频次
3. 在s2上维护一个固定大小的滑动窗口
4. 统计窗口中每个字符的频次
5. 比较两个频次数组是否相等
6. 如果相等，说明找到了s1的一个排列

时间复杂度：
O(N)，其中N是s2的长度。

空间复杂度：
O(1)，字符集大小固定为26。
*/

// CheckInclusion 检查s2是否包含s1的排列
func CheckInclusion(s1 string, s2 string) bool {
	if len(s1) > len(s2) {
		return false
	}
	
	// 统计s1中每个字符的频次
	s1Count := make([]int, 26)
	for _, char := range s1 {
		s1Count[char-'a']++
	}
	
	windowSize := len(s1)
	
	// 统计s2中初始窗口内每个字符的频次
	windowCount := make([]int, 26)
	for i := 0; i < windowSize; i++ {
		windowCount[s2[i]-'a']++
	}
	
	// 检查初始窗口是否匹配
	if matches(s1Count, windowCount) {
		return true
	}
	
	// 滑动窗口
	for i := windowSize; i < len(s2); i++ {
		// 添加新字符到窗口右侧
		windowCount[s2[i]-'a']++
		
		// 从窗口左侧移除字符
		windowCount[s2[i-windowSize]-'a']--
		
		// 检查当前窗口是否匹配
		if matches(s1Count, windowCount) {
			return true
		}
	}
	
	return false
}

// matches 比较两个字符频次数组是否相等
func matches(count1, count2 []int) bool {
	for i := 0; i < 26; i++ {
		if count1[i] != count2[i] {
			return false
		}
	}
	return true
}

// CheckInclusionVerbose 带有详细注释的版本
func CheckInclusionVerbose(s1 string, s2 string) bool {
	// 如果s1比s2长，s2不可能包含s1的排列
	if len(s1) > len(s2) {
		return false
	}
	
	// 统计s1中每个字符的频次
	s1Count := make([]int, 26)
	for _, char := range s1 {
		s1Count[char-'a']++
	}
	
	// 窗口大小等于s1的长度
	windowSize := len(s1)
	
	// 统计s2中初始窗口内每个字符的频次
	windowCount := make([]int, 26)
	for i := 0; i < windowSize; i++ {
		windowCount[s2[i]-'a']++
	}
	
	// 检查初始窗口是否与s1的字符频次匹配
	if matches(s1Count, windowCount) {
		return true
	}
	
	// 开始滑动窗口
	// i表示窗口右侧的新位置
	for i := windowSize; i < len(s2); i++ {
		// 将新字符添加到窗口右侧
		windowCount[s2[i]-'a']++
		
		// 从窗口左侧移除字符
		windowCount[s2[i-windowSize]-'a']--
		
		// 检查当前窗口是否与s1的字符频次匹配
		if matches(s1Count, windowCount) {
			return true
		}
	}
	
	// 遍历完所有可能的窗口都没找到匹配
	return false
}

// 示例说明：
// s1 = "ab", s2 = "eidbaooo"
// s1Count = [1,1,0,0,...] (a:1, b:1)
// windowSize = 2
//
// 初始窗口 i=0,1: s2[0]='e', s2[1]='i'
// windowCount = [0,0,0,0,1,0,0,0,1,0,0,...] (e:1, i:1)
// 不匹配
//
// 窗口右移 i=2: 添加s2[2]='d', 移除s2[0]='e'
// windowCount = [0,0,0,1,0,0,0,0,1,0,0,...] (d:1, i:1)
// 不匹配
//
// 窗口右移 i=3: 添加s2[3]='b', 移除s2[1]='i'
// windowCount = [0,1,0,1,0,0,0,0,0,0,0,...] (b:1, d:1)
// 不匹配
//
// 窗口右移 i=4: 添加s2[4]='a', 移除s2[2]='d'
// windowCount = [1,1,0,0,0,0,0,0,0,0,0,...] (a:1, b:1)
// 匹配，返回true