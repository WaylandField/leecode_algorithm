package binarysearch

/*
Find Peak Element

问题描述：
峰值元素是指其值严格大于左右相邻值的元素。
给你一个整数数组 nums，找到峰值元素并返回其索引。
数组可能包含多个峰值，在这种情况下，返回任何一个峰值所在位置即可。
你可以假设 nums[-1] = nums[n] = -∞ 。
要求使用时间复杂度为 O(log n) 的算法来解决此问题。

算法思路：
局部单调性二分：
1. 利用数组边界条件（nums[-1] = nums[n] = -∞）保证一定存在峰值
2. 使用二分查找，比较nums[mid]与nums[mid+1]：
   - 如果nums[mid] < nums[mid+1]，说明右侧上升，峰值在右半部分
   - 如果nums[mid] > nums[mid+1]，说明左侧上升，峰值在左半部分（包括mid）
3. 通过这种方式，每次都能确定峰值所在的那一半

时间复杂度：
O(log N)，其中N是数组长度，每次都能排除一半的元素。

空间复杂度：
O(1)，只使用了常数额外空间。
*/

// FindPeakElement 寻找峰值元素
func FindPeakElement(nums []int) int {
	left := 0
	right := len(nums) - 1

	// 二分查找循环
	for left < right {
		mid := left + (right-left)/2

		// 比较nums[mid]与nums[mid+1]
		if nums[mid] < nums[mid+1] {
			// 右侧上升，峰值在右半部分
			left = mid + 1
		} else {
			// 左侧上升或相等，峰值在左半部分（包括mid）
			right = mid
		}
	}

	// 循环结束时left == right，指向峰值元素
	return left
}

// FindPeakElementVerbose 带有详细注释的版本
func FindPeakElementVerbose(nums []int) int {
	left := 0
	right := len(nums) - 1

	// 二分查找循环
	for left < right {
		// 计算中点，避免溢出
		mid := left + (right-left)/2

		// 关键决策：比较nums[mid]与nums[mid+1]
		// 利用题目条件：nums[-1] = nums[n] = -∞
		// 这保证了数组两端都是负无穷，一定存在峰值
		if nums[mid] < nums[mid+1] {
			// nums[mid] < nums[mid+1]说明右侧是上升的
			// 由于nums[n] = -∞，右侧一定存在峰值
			// 所以缩小搜索范围到右半部分[mid+1, right]
			left = mid + 1
		} else {
			// nums[mid] >= nums[mid+1]说明左侧是上升的（或相等）
			// 由于nums[-1] = -∞，左侧一定存在峰值
			// 所以缩小搜索范围到左半部分[left, mid]
			right = mid
		}
	}

	// 循环结束时left == right，都指向峰值元素
	return left
}

// 示例说明：
// nums = [1,2,3,1]
// left=0, right=3, mid=1, nums[1]=2, nums[2]=3
// nums[1] < nums[2]，峰值在右半部分，left=2
//
// left=2, right=3, mid=2, nums[2]=3, nums[3]=1
// nums[2] > nums[3]，峰值在左半部分，right=2
//
// left=2, right=2，循环结束，返回2
//
// nums = [1,2,1,3,5,6,4]
// left=0, right=6, mid=3, nums[3]=3, nums[4]=5
// nums[3] < nums[4]，峰值在右半部分，left=4
//
// left=4, right=6, mid=5, nums[5]=6, nums[6]=4
// nums[5] > nums[6]，峰值在左半部分，right=5
//
// left=4, right=5, mid=4, nums[4]=5, nums[5]=6
// nums[4] < nums[5]，峰值在右半部分，left=5
//
// left=5, right=5，循环结束，返回5
