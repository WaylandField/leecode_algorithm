package sliding_window

/*
Longest Repeating Character Replacement

问题描述：
给你一个字符串 s 和一个整数 k 。你可以至多将 k 个字符替换成任何其他大写英文字符。
返回执行上述操作后包含相同字母的最长子串的长度。

算法思路：
使用滑动窗口（频次统计）：
1. 使用左右指针维护滑动窗口
2. 统计窗口中每个字符的出现频次
3. 记录窗口中出现频次最高的字符的数量
4. 如果窗口大小减去最高频次字符的数量大于k，说明需要替换的字符太多，收缩窗口
5. 否则扩展窗口
6. 记录过程中的最大窗口长度

时间复杂度：
O(N)，其中N是字符串长度，每个字符最多被访问两次。

空间复杂度：
O(1)，字符集大小固定为26。
*/

// CharacterReplacement 计算替换k个字符后最长相同字符子串的长度
func CharacterReplacement(s string, k int) int {
	// 统计窗口中每个字符的出现频次
	charCount := make(map[byte]int)
	
	left := 0              // 左指针
	maxFreq := 0           // 窗口中出现频次最高的字符的数量
	maxLength := 0         // 最长子串长度
	
	// 右指针不断向右扩展窗口
	for right := 0; right < len(s); right++ {
		// 更新右指针指向字符的频次
		charCount[s[right]]++
		
		// 更新最大频次
		if charCount[s[right]] > maxFreq {
			maxFreq = charCount[s[right]]
		}
		
		// 如果需要替换的字符数超过k，收缩窗口
		// 需要替换的字符数 = 窗口大小 - 最高频次字符的数量
		for (right-left+1) - maxFreq > k {
			charCount[s[left]]--
			left++
			
			// 重新计算最大频次（简化处理，实际可以优化）
			maxFreq = 0
			for _, count := range charCount {
				if count > maxFreq {
					maxFreq = count
				}
			}
		}
		
		// 更新最大长度
		if right-left+1 > maxLength {
			maxLength = right - left + 1
		}
	}
	
	return maxLength
}

// CharacterReplacementOptimized 优化版本
func CharacterReplacementOptimized(s string, k int) int {
	charCount := make(map[byte]int)
	
	left := 0
	maxFreq := 0
	maxLength := 0
	
	for right := 0; right < len(s); right++ {
		charCount[s[right]]++
		
		// 更新最大频次
		if charCount[s[right]] > maxFreq {
			maxFreq = charCount[s[right]]
		}
		
		// 如果需要替换的字符数超过k，收缩窗口
		for (right-left+1) - maxFreq > k {
			charCount[s[left]]--
			left++
			// 注意：这里没有更新maxFreq，这是一个重要的优化
			// 因为我们只关心最大可能的窗口长度，如果maxFreq变小了，
			// 窗口长度也会变小，不会影响最终结果
		}
		
		// 更新最大长度
		if right-left+1 > maxLength {
			maxLength = right - left + 1
		}
	}
	
	return maxLength
}

// CharacterReplacementVerbose 带有详细注释的版本
func CharacterReplacementVerbose(s string, k int) int {
	// 使用map统计窗口中每个字符的出现频次
	charCount := make(map[byte]int)
	
	left := 0              // 滑动窗口左指针
	maxFreq := 0           // 记录窗口中出现频次最高的字符的数量
	maxLength := 0         // 记录最长子串长度
	
	// 滑动窗口右指针不断向右扩展
	for right := 0; right < len(s); right++ {
		// 将右指针指向的字符加入窗口统计
		charCount[s[right]]++
		
		// 更新窗口中出现频次最高的字符的数量
		if charCount[s[right]] > maxFreq {
			maxFreq = charCount[s[right]]
		}
		
		// 判断当前窗口是否合法
		// 需要替换的字符数 = 窗口大小 - 最高频次字符的数量
		// 如果需要替换的字符数超过k，说明当前窗口不合法，需要收缩
		for (right-left+1) - maxFreq > k {
			// 从窗口中移除左指针指向的字符
			charCount[s[left]]--
			// 左指针右移
			left++
			
			// 重新计算窗口中出现频次最高的字符的数量
			maxFreq = 0
			for _, count := range charCount {
				if count > maxFreq {
					maxFreq = count
				}
			}
		}
		
		// 计算当前窗口长度并更新最大长度
		currentLength := right - left + 1
		if currentLength > maxLength {
			maxLength = currentLength
		}
	}
	
	return maxLength
}

// 示例说明：
// s = "ABAB", k = 2
// right=0, s[0]='A': charCount={A:1}, maxFreq=1, window=1<=1+2, maxLength=1
// right=1, s[1]='B': charCount={A:1,B:1}, maxFreq=1, window=2<=1+2, maxLength=2
// right=2, s[2]='A': charCount={A:2,B:1}, maxFreq=2, window=3<=2+2, maxLength=3
// right=3, s[3]='B': charCount={A:2,B:2}, maxFreq=2, window=4<=2+2, maxLength=4
// 结果: 4