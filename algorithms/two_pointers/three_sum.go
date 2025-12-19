package two_pointers

import "sort"

/*
3Sum

问题描述：
给你一个整数数组 nums，判断是否存在三元组 [nums[i], nums[j], nums[k]] 满足：
- i != j、i != k 且 j != k
- nums[i] + nums[j] + nums[k] == 0
返回所有和为 0 且不重复的三元组。

算法思路：
使用排序 + 双指针的方法：
1. 首先对数组进行排序
2. 遍历数组，固定第一个数nums[i]
3. 在剩余数组中使用双指针寻找两个数，使得三个数之和为0
4. 左指针指向i+1，右指针指向数组末尾
5. 根据三数之和与0的关系移动指针
6. 注意去重处理，避免重复的三元组

时间复杂度：
O(N^2)，其中N是数组长度。排序需要O(N log N)，外层循环O(N)，内层双指针O(N)。

空间复杂度：
O(1)，不考虑结果数组的空间。
*/

// ThreeSum 寻找所有和为0的不重复三元组
func ThreeSum(nums []int) [][]int {
	// 先对数组进行排序
	sort.Ints(nums)

	result := make([][]int, 0)
	n := len(nums)

	// 遍历数组，固定第一个数
	for i := 0; i < n-2; i++ {
		// 如果当前数字大于0，由于数组已排序，后面的数字都大于0，不可能有和为0的三元组
		if nums[i] > 0 {
			break
		}

		// 跳过重复元素，避免重复的三元组
		if i > 0 && nums[i] == nums[i-1] {
			continue
		}

		// 使用双指针在剩余数组中寻找另外两个数
		left := i + 1
		right := n - 1

		for left < right {
			sum := nums[i] + nums[left] + nums[right]

			if sum == 0 {
				// 找到一个和为0的三元组
				result = append(result, []int{nums[i], nums[left], nums[right]})

				// 跳过重复元素
				for left < right && nums[left] == nums[left+1] {
					left++
				}
				for left < right && nums[right] == nums[right-1] {
					right--
				}

				// 移动双指针
				left++
				right--
			} else if sum < 0 {
				// 和小于0，需要增大和，移动左指针
				left++
			} else {
				// 和大于0，需要减小和，移动右指针
				right--
			}
		}
	}

	return result
}

// ThreeSumVerbose 带有详细注释的版本
func ThreeSumVerbose(nums []int) [][]int {
	// 步骤1：对数组进行排序，这是使用双指针的前提
	sort.Ints(nums)

	// 存储结果的二维数组
	result := make([][]int, 0)
	n := len(nums)

	// 步骤2：遍历数组，固定第一个数nums[i]
	for i := 0; i < n-2; i++ {
		// 优化：如果当前数字大于0，由于数组已排序，后面的数字都大于等于当前数字，都不可能有和为0的三元组
		if nums[i] > 0 {
			break
		}

		// 步骤3：跳过重复元素，避免产生重复的三元组
		// 例如：[-1, -1, 2]和[-1, -1, 2]是同一个三元组，需要去重
		if i > 0 && nums[i] == nums[i-1] {
			continue
		}

		// 步骤4：在剩余数组中使用双指针寻找另外两个数
		left := i + 1  // 左指针指向i+1
		right := n - 1 // 右指针指向数组末尾

		// 双指针向中间移动
		for left < right {
			// 计算三数之和
			sum := nums[i] + nums[left] + nums[right]

			if sum == 0 {
				// 找到一个和为0的三元组
				result = append(result, []int{nums[i], nums[left], nums[right]})

				// 跳过重复元素
				// 例如：[-2, 0, 0, 2, 2]中，需要跳过重复的0和2
				for left < right && nums[left] == nums[left+1] {
					left++
				}
				for left < right && nums[right] == nums[right-1] {
					right--
				}

				// 移动双指针，继续寻找下一组解
				left++
				right--
			} else if sum < 0 {
				// 三数之和小于0，说明需要增大和，移动左指针（因为数组已排序，左指针右移会使和增大）
				left++
			} else {
				// 三数之和大于0，说明需要减小和，移动右指针（因为数组已排序，右指针左移会使和减小）
				right--
			}
		}
	}

	return result
}
