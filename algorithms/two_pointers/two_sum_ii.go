package two_pointers

/*
Two Sum II - Input Array Is Sorted

问题描述：
给定一个下标从1开始的整数数组 numbers，该数组已按非递减顺序排列。
请你从数组中找出满足相加之和等于目标数 target 的两个数。
返回这两个数的下标 [index1, index2]，其中 1 <= index1 < index2 <= numbers.length。

算法思路：
使用双指针技术：
1. 由于数组已排序，可以使用双指针技术
2. 初始化左指针指向数组开始，右指针指向数组末尾
3. 计算两指针指向元素的和：
   - 如果和等于target，找到答案
   - 如果和小于target，左指针右移（增大和）
   - 如果和大于target，右指针左移（减小和）
4. 由于题目保证有唯一解，所以一定会找到答案

时间复杂度：
O(N)，其中N是数组长度，最坏情况下两个指针总共移动N次。

空间复杂度：
O(1)，只使用了常数额外空间。
*/

// TwoSum 返回两个数的下标（从1开始），使得它们的和等于目标值
func TwoSum(numbers []int, target int) []int {
	left := 0                 // 左指针，指向数组开始
	right := len(numbers) - 1 // 右指针，指向数组末尾

	// 双指针向中间移动
	for left < right {
		sum := numbers[left] + numbers[right]

		if sum == target {
			// 找到答案，注意题目要求下标从1开始
			return []int{left + 1, right + 1}
		} else if sum < target {
			// 和小于目标值，需要增大和，移动左指针
			left++
		} else {
			// 和大于目标值，需要减小和，移动右指针
			right--
		}
	}

	// 题目保证有解，这里只是为了编译通过
	return []int{-1, -1}
}

// TwoSumVerbose 带有详细注释的版本
func TwoSumVerbose(numbers []int, target int) []int {
	left := 0                 // 左指针，初始指向数组的第一个元素
	right := len(numbers) - 1 // 右指针，初始指向数组的最后一个元素

	// 当左指针小于右指针时继续循环
	for left < right {
		// 计算当前两个指针指向元素的和
		currentSum := numbers[left] + numbers[right]

		// 比较当前和与目标值
		if currentSum == target {
			// 找到答案
			// 注意：题目要求下标从1开始，而数组索引从0开始，所以需要加1
			return []int{left + 1, right + 1}
		} else if currentSum < target {
			// 当前和小于目标值
			// 由于数组已排序，numbers[left]是最小的可能值
			// 要增大和，需要增大numbers[left]，即将左指针右移
			left++
		} else {
			// 当前和大于目标值
			// 由于数组已排序，numbers[right]是最大的可能值
			// 要减小和，需要减小numbers[right]，即将右指针左移
			right--
		}
	}

	// 根据题目描述，保证存在唯一解，所以这里不会执行到
	// 但为了编译通过，仍需返回一个值
	return []int{-1, -1}
}

// 示例说明：
// numbers = [2,7,11,15], target = 9
// 初始: left=0(num=2), right=3(num=15), sum=17 > 9, right--
// 第1次: left=0(num=2), right=2(num=11), sum=13 > 9, right--
// 第2次: left=0(num=2), right=1(num=7), sum=9 == 9, 返回[1,2]
//
// numbers = [2,3,4], target = 6
// 初始: left=0(num=2), right=2(num=4), sum=6 == 6, 返回[1,3]
