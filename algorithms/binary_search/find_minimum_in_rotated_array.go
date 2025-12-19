package binarysearch

/*
Find Minimum in Rotated Sorted Array

问题描述：
已知一个长度为 n 的数组，预先按照升序排列，经由 1 到 n 次旋转后，得到输入数组。
数组中的值互不相同。要求找出并返回数组中的最小元素。
要求设计一个时间复杂度为 O(log n) 的算法解决此问题。

算法思路：
使用二分查找寻找最小元素：
1. 在旋转排序数组中，最小元素是两个有序部分的分界点
2. 比较nums[mid]与nums[right]：
   - 如果nums[mid] < nums[right]，说明右半部分是有序的，最小元素在左半部分（包括mid）
   - 如果nums[mid] > nums[right]，说明左半部分是有序的，最小元素在右半部分（不包括mid）
3. 特别注意：不能与nums[left]比较，因为在某些情况下无法正确判断最小元素在哪一部分

时间复杂度：
O(log N)，其中N是数组长度，每次都能排除一半的元素。

空间复杂度：
O(1)，只使用了常数额外空间。
*/

// FindMin 寻找旋转排序数组中的最小值
func FindMin(nums []int) int {
	left := 0
	right := len(nums) - 1

	// 当left < right时继续循环
	for left < right {
		mid := left + (right-left)/2

		// 关键比较：nums[mid]与nums[right]
		if nums[mid] < nums[right] {
			// 右半部分是有序的，最小元素在左半部分（包括mid）
			right = mid
		} else {
			// 左半部分是有序的，最小元素在右半部分（不包括mid）
			left = mid + 1
		}
	}

	// 循环结束时left == right，指向最小元素
	return nums[left]
}

// FindMinVerbose 带有详细注释的版本
func FindMinVerbose(nums []int) int {
	left := 0
	right := len(nums) - 1

	// 二分查找循环，注意这里是left < right而不是left <= right
	// 因为我们希望最终left和right指向同一个元素（最小元素）
	for left < right {
		// 计算中点，避免溢出
		mid := left + (right-left)/2

		// 关键决策：比较nums[mid]与nums[right]
		// 为什么是与right比较而不是left？
		// 因为无论怎么旋转，nums[right]总是大于等于右半部分的最小值
		if nums[mid] < nums[right] {
			// nums[mid] < nums[right]说明[mid, right]区间是有序的
			// 最小元素一定在左半部分，包括mid位置
			// 所以缩小搜索范围到[left, mid]
			right = mid
		} else {
			// nums[mid] > nums[right]说明[mid, right]区间包含了旋转点
			// 最小元素一定在右半部分，不包括mid位置
			// 所以缩小搜索范围到[mid+1, right]
			left = mid + 1
		}
	}

	// 循环结束时left == right，都指向最小元素
	return nums[left]
}

// 示例说明：
// nums = [3,4,5,1,2]
// left=0, right=4, mid=2, nums[2]=5, nums[4]=2
// nums[2] > nums[4]，最小元素在右半部分，left=3
//
// left=3, right=4, mid=3, nums[3]=1, nums[4]=2
// nums[3] < nums[4]，最小元素在左半部分，right=3
//
// left=3, right=3，循环结束，返回nums[3]=1
//
// nums = [4,5,6,7,0,1,2]
// left=0, right=6, mid=3, nums[3]=7, nums[6]=2
// nums[3] > nums[6]，最小元素在右半部分，left=4
//
// left=4, right=6, mid=5, nums[5]=1, nums[6]=2
// nums[5] < nums[6]，最小元素在左半部分，right=5
//
// left=4, right=5, mid=4, nums[4]=0, nums[5]=1
// nums[4] < nums[5]，最小元素在左半部分，right=4
//
// left=4, right=4，循环结束，返回nums[4]=0
