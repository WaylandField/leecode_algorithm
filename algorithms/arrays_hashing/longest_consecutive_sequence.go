package arrays_hashing

/*
Longest Consecutive Sequence

https://leetcode.com/problems/longest-consecutive-sequence/

问题描述：
给定一个未排序的整数数组 nums，找出数字连续的最长序列（不要求序列元素在原数组中连续）的长度。
要求设计并实现时间复杂度为 O(n) 的算法解决此问题。

算法思路：
使用HashSet（在Go中使用map）来实现O(1)的查找：
1. 将所有数字存入HashSet中
2. 遍历数组中的每个数字，检查它是否是某个连续序列的起点（即num-1不在集合中）
3. 如果是起点，则从该数字开始向后查找连续的数字，统计连续序列的长度
4. 记录所有连续序列中最长的长度

时间复杂度：
O(N)，虽然有嵌套循环，但每个数字最多被访问两次（一次在外层循环，一次在内层while循环），
所以整体时间复杂度仍然是O(N)。

空间复杂度：
O(N)，用于存储HashSet。

1. interate throught the array and find the longest consecutive sequence
2. the key to find the longest consecutive sequence is to find the start of the sequence the first place
3. then from the start of the sequence, we can keep looking for the next number in the sequence till we reach the end of the sequence, then we get the length of the sequence
4. we record the longest sequence length and return it

to implement this:
1. we need to use a map to store the numbers for O(1) lookup
2. we need to iterate through the array and check if the current number is the start of a sequence
3. if the current number is the start of a sequence, means it's the smallest one(no previous number in the set), so we can start counting from there
3. we need to use a map to store the numbers for O(1) lookup, so we can check if the previous number exists 

*/

// LongestConsecutive 找出最长连续序列的长度
func LongestConsecutive(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	// 使用map模拟HashSet，存储所有数字
	numSet := make(map[int]bool)
	for _, num := range nums {
		numSet[num] = true
	}

	longestStreak := 0

	// 遍历数组中的每个数字
	for num := range numSet {
		// 检查是否是连续序列的起点（num-1不在集合中）
		if !numSet[num-1] {
			currentNum := num
			currentStreak := 1

			// 从起点开始向后查找连续的数字
			for numSet[currentNum+1] {
				currentNum++
				currentStreak++
			}

			// 更新最长序列长度
			if currentStreak > longestStreak {
				longestStreak = currentStreak
			}
		}
	}

	return longestStreak
}

// LongestConsecutiveVerbose 带有详细注释的版本
func LongestConsecutiveVerbose(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	// 步骤1：将所有数字存入HashSet中，实现O(1)查找
	numSet := make(map[int]bool)
	for _, num := range nums {
		numSet[num] = true
	}

	longestStreak := 0

	// 步骤2：遍历数组中的每个数字
	for num := range numSet {
		// 步骤3：检查是否是连续序列的起点
		// 如果num-1不在集合中，说明num是一个序列的起点
		if !numSet[num-1] {
			currentNum := num
			currentStreak := 1

			// 步骤4：从起点开始向后查找连续的数字
			// 只要currentNum+1在集合中，就继续向后查找
			for numSet[currentNum+1] {
				currentNum++
				currentStreak++
			}

			// 步骤5：更新最长序列长度
			if currentStreak > longestStreak {
				longestStreak = currentStreak
			}
		}
	}

	return longestStreak
}
