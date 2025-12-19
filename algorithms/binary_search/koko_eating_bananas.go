package binarysearch

import "math"

/*
Koko Eating Bananas

问题描述：
狒狒喜欢吃香蕉。这里有 N 堆香蕉，第 i 堆中有 piles[i] 根香蕉。
警卫已经离开了，将在 H 小时后回来。狒狒可以决定她吃香蕉的速度 K（单位：根/小时）。
每个小时，她将会选择一堆香蕉，从中吃掉 K 根。如果这堆香蕉少于 K 根，
她将吃掉这堆的所有香蕉，然后这一小时内不会再吃更多的香蕉，
下一个小时才会开始吃另一堆的香蕉。
狒狒喜欢慢慢吃，但仍然想在警卫回来前吃掉所有的香蕉。
返回她可以在 H 小时内吃掉所有香蕉的最小速度 K（K 为整数）。

算法思路：
二分答案：
1. 确定K的搜索范围：
   - 最小值：1（每小时至少吃一根）
   - 最大值：max(piles)（最大堆的香蕉数，这样每堆都能在一小时内吃完）
2. 使用二分查找在范围内搜索最小的可行速度K
3. 对于每个候选速度，计算吃完所有香蕉所需的时间
4. 如果时间小于等于H，说明速度可以更慢，向左搜索；否则需要更快，向右搜索

时间复杂度：
O(N * log M)，其中N是香蕉堆数，M是最大堆的香蕉数。

空间复杂度：
O(1)，只使用了常数额外空间。
*/

// MinEatingSpeed 计算狒狒在H小时内吃掉所有香蕉的最小速度
func MinEatingSpeed(piles []int, h int) int {
	// 确定二分查找的范围
	left := 1
	right := getMaxPiles(piles)

	// 二分查找最小速度
	for left < right {
		mid := left + (right-left)/2

		// 计算以速度mid吃掉所有香蕉需要的时间
		time := calculateTime(piles, mid)

		if time <= h {
			// 时间足够，可以尝试更慢的速度
			right = mid
		} else {
			// 时间不够，需要更快的速度
			left = mid + 1
		}
	}

	return left
}

// calculateTime 计算以给定速度吃掉所有香蕉需要的时间
func calculateTime(piles []int, speed int) int {
	time := 0
	for _, pile := range piles {
		// 向上取整计算吃完这堆香蕉需要的时间
		time += int(math.Ceil(float64(pile) / float64(speed)))
	}
	return time
}

// getMaxPiles 获取数组中的最大值
func getMaxPiles(piles []int) int {
	max := piles[0]
	for _, pile := range piles {
		if pile > max {
			max = pile
		}
	}
	return max
}

// MinEatingSpeedVerbose 带有详细注释的版本
func MinEatingSpeedVerbose(piles []int, h int) int {
	// 确定二分查找的范围
	// 最小速度：1根/小时
	left := 1
	// 最大速度：最大堆的香蕉数，这样每堆都能在一小时内吃完
	right := getMaxPiles(piles)

	// 二分查找循环
	for left < right {
		// 中间速度
		mid := left + (right-left)/2

		// 计算以速度mid吃掉所有香蕉需要的时间
		time := calculateTime(piles, mid)

		// 判断当前速度是否可行
		if time <= h {
			// 时间足够，说明当前速度可以满足要求
			// 我们要找的是最小速度，所以尝试更小的速度
			right = mid
		} else {
			// 时间不够，说明当前速度太慢了
			// 需要提高速度
			left = mid + 1
		}
	}

	// 循环结束时left == right，就是最小的可行速度
	return left
}

// calculateTimeVerbose 计算以给定速度吃掉所有香蕉需要的时间（详细版）
func calculateTimeVerbose(piles []int, speed int) int {
	totalTime := 0

	// 遍历每一堆香蕉
	for _, pile := range piles {
		// 计算吃完这堆香蕉需要的时间
		// 使用向上取整：如果pile不能被speed整除，需要多花一小时
		hours := int(math.Ceil(float64(pile) / float64(speed)))
		totalTime += hours
	}

	return totalTime
}

// getMaxPilesVerbose 获取数组中的最大值（详细版）
func getMaxPilesVerbose(piles []int) int {
	maxValue := piles[0]

	// 遍历数组找到最大值
	for _, pile := range piles {
		if pile > maxValue {
			maxValue = pile
		}
	}

	return maxValue
}

// 示例说明：
// piles = [3,6,7,11], h = 8
// left=1, right=11
// mid=6, time=6(1)+6(1)+7(2)+11(2)=6小时 <= 8，right=6
// mid=3, time=3(1)+6(2)+7(3)+11(4)=10小时 > 8，left=4
// mid=5, time=3(1)+6(2)+7(2)+11(3)=8小时 <= 8，right=5
// mid=4, time=3(1)+6(2)+7(2)+11(3)=9小时 > 8，left=5
// left==right==5，返回5
