package binarysearch

/*
Search in Rotated Sorted Array

问题描述：
整数数组 nums 按升序排列，数组中的值互不相同。
在传递给函数之前，nums 在某个未知的下标 k 上进行了旋转，使数组变为:
[nums[k], nums[k+1], ..., nums[n-1], nums[0], nums[1], ..., nums[k-1]]
给你旋转后的数组 nums 和一个整数 target，如果 nums 中存在这个目标值 target，则返回它的下标，否则返回 -1。
要求设计一个时间复杂度为 O(log n) 的算法解决此问题。

算法思路：
改造二分查找：
1. 旋转排序数组可以分为两个有序部分
2. 在每次二分时，判断mid是在左半部分还是右半部分
3. 确定target在哪一部分，然后决定移动left还是right指针
4. 关键在于判断哪一半是有序的，以及target是否在有序的那一半中

时间复杂度：
O(log N)，其中N是数组长度，每次都能排除一半的元素。

空间复杂度：
O(1)，只使用了常数额外空间。
*/

// Search 在旋转排序数组中搜索目标值
func Search(nums []int, target int) int {
	left := 0
	right := len(nums) - 1

	for left <= right {
		mid := left + (right-left)/2

		if nums[mid] == target {
			return mid
		}

		// 判断左半部分是否有序
		if nums[left] <= nums[mid] {
			// 左半部分有序
			if nums[left] <= target && target < nums[mid] {
				// target在左半部分
				right = mid - 1
			} else {
				// target在右半部分
				left = mid + 1
			}
		} else {
			// 右半部分有序
			if nums[mid] < target && target <= nums[right] {
				// target在右半部分
				left = mid + 1
			} else {
				// target在左半部分
				right = mid - 1
			}
		}
	}

	return -1
}

// SearchVerbose 带有详细注释的版本
func SearchVerbose(nums []int, target int) int {
	left := 0
	right := len(nums) - 1

	// 二分查找循环
	for left <= right {
		// 计算中点，避免溢出
		mid := left + (right-left)/2

		// 如果中点元素就是目标值，直接返回下标
		if nums[mid] == target {
			return mid
		}

		// 判断哪一半是有序的
		// 在旋转排序数组中，至少有一半是有序的
		if nums[left] <= nums[mid] {
			// 左半部分[left, mid]是有序的
			if nums[left] <= target && target < nums[mid] {
				// target在左半部分的有序区间内
				// 缩小搜索范围到左半部分
				right = mid - 1
			} else {
				// target不在左半部分的有序区间内
				// 缩小搜索范围到右半部分
				left = mid + 1
			}
		} else {
			// 右半部分[mid, right]是有序的
			if nums[mid] < target && target <= nums[right] {
				// target在右半部分的有序区间内
				// 缩小搜索范围到右半部分
				left = mid + 1
			} else {
				// target不在右半部分的有序区间内
				// 缩小搜索范围到左半部分
				right = mid - 1
			}
		}
	}

	// 未找到目标值
	return -1
}

// 示例说明：
// nums = [4,5,6,7,0,1,2], target = 0
// left=0, right=6, mid=3, nums[3]=7
// nums[0]=4 <= nums[3]=7，左半部分有序
// target=0 不在[4,7)范围内，left=4
//
// left=4, right=6, mid=5, nums[5]=1
// nums[4]=0 <= nums[5]=1，左半部分有序
// target=0 在[0,1)范围内，right=4
//
// left=4, right=4, mid=4, nums[4]=0
// nums[4]=0 == target=0，返回4
//
// nums = [4,5,6,7,0,1,2], target = 3
// 搜索过程类似，最终left>right，返回-1
