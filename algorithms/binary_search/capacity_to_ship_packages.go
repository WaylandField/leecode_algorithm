package binarysearch

/*
Capacity To Ship Packages Within D Days

问题描述：
传送带上的包裹必须在 D 天内从一个港口运送到另一个港口。
传送带上的第 i 个包裹的重量为 weights[i]。每一天，我们都会按给出重量的顺序往传送带上装载包裹。
我们装载的重量不会超过船的最大运载重量。
返回能在 D 天内将传送带上的所有包裹送达的船的最低运载能力。

算法思路：
二分答案：
1. 确定运载能力的搜索范围：
   - 最小值：max(weights)（至少要能运输最重的包裹）
   - 最大值：sum(weights)（一天内运输完所有包裹）
2. 使用二分查找在范围内搜索最小的可行运载能力
3. 对于每个候选运载能力，计算运输完所有包裹所需的天数
4. 如果天数小于等于D，说明运载能力可以更小，向左搜索；否则需要更大，向右搜索

时间复杂度：
O(N * log S)，其中N是包裹数量，S是总重量。

空间复杂度：
O(1)，只使用了常数额外空间。
*/

// ShipWithinDays 计算能在D天内运送完所有包裹的最低运载能力
func ShipWithinDays(weights []int, days int) int {
	// 确定二分查找的范围
	left := getMaxWeight(weights) // 最小运载能力：至少能运输最重的包裹
	right := getSum(weights)      // 最大运载能力：一天运输完所有包裹

	// 二分查找最小运载能力
	for left < right {
		mid := left + (right-left)/2

		// 计算以运载能力mid运输完所有包裹需要的天数
		requiredDays := calculateDays(weights, mid)

		if requiredDays <= days {
			// 天数足够，可以尝试更小的运载能力
			right = mid
		} else {
			// 天数不够，需要更大的运载能力
			left = mid + 1
		}
	}

	return left
}

// calculateDays 计算以给定运载能力运输完所有包裹需要的天数
func calculateDays(weights []int, capacity int) int {
	days := 1          // 至少需要一天
	currentWeight := 0 // 当天已装载的重量

	for _, weight := range weights {
		// 如果加上当前包裹会超重，则需要新的一天
		if currentWeight+weight > capacity {
			days++
			currentWeight = 0
		}
		// 装载当前包裹
		currentWeight += weight
	}

	return days
}

// getMaxWeight 获取数组中的最大值
func getMaxWeight(weights []int) int {
	max := weights[0]
	for _, weight := range weights {
		if weight > max {
			max = weight
		}
	}
	return max
}

// getSum 计算数组元素之和
func getSum(weights []int) int {
	sum := 0
	for _, weight := range weights {
		sum += weight
	}
	return sum
}

// ShipWithinDaysVerbose 带有详细注释的版本
func ShipWithinDaysVerbose(weights []int, days int) int {
	// 确定二分查找的范围
	// 最小运载能力：至少要能运输最重的包裹
	left := getMaxWeight(weights)
	// 最大运载能力：一天就能运输完所有包裹
	right := getSum(weights)

	// 二分查找循环
	for left < right {
		// 中间的运载能力
		mid := left + (right-left)/2

		// 计算以运载能力mid运输完所有包裹需要的天数
		requiredDays := calculateDays(weights, mid)

		// 判断当前运载能力是否可行
		if requiredDays <= days {
			// 天数足够，说明当前运载能力可以满足要求
			// 我们要找的是最低运载能力，所以尝试更小的运载能力
			right = mid
		} else {
			// 天数不够，说明当前运载能力太小了
			// 需要提高运载能力
			left = mid + 1
		}
	}

	// 循环结束时left == right，就是最低的可行运载能力
	return left
}

// calculateDaysVerbose 计算以给定运载能力运输完所有包裹需要的天数（详细版）
func calculateDaysVerbose(weights []int, capacity int) int {
	// 至少需要一天来运输
	requiredDays := 1

	// 当天已装载的重量
	currentWeight := 0

	// 遍历每一个包裹
	for _, weight := range weights {
		// 如果加上当前包裹会超过运载能力
		if currentWeight+weight > capacity {
			// 需要增加一天
			requiredDays++
			// 新的一天，已装载重量清零
			currentWeight = 0
		}
		// 装载当前包裹
		currentWeight += weight
	}

	return requiredDays
}

// getMaxWeightVerbose 获取数组中的最大值（详细版）
func getMaxWeightVerbose(weights []int) int {
	maxWeight := weights[0]

	// 遍历数组找到最大值
	for _, weight := range weights {
		if weight > maxWeight {
			maxWeight = weight
		}
	}

	return maxWeight
}

// getSumVerbose 计算数组元素之和（详细版）
func getSumVerbose(weights []int) int {
	totalWeight := 0

	// 累加所有元素
	for _, weight := range weights {
		totalWeight += weight
	}

	return totalWeight
}

// 示例说明：
// weights = [1,2,3,4,5,6,7,8,9,10], days = 5
// left=10, right=55
// mid=32, days=2 <= 5，right=32
// mid=21, days=3 <= 5，right=21
// mid=15, days=5 <= 5，right=15
// mid=12, days=7 > 5，left=13
// mid=14, days=6 > 5，left=15
// left==right==15，返回15
