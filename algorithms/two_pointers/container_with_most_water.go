package two_pointers

/*
Container With Most Water

问题描述：
给定一个长度为 n 的整数数组 height 。有 n 条垂线，第 i 条线的两个端点是 (i, 0) 和 (i, height[i]) 。
找出其中的两条线，使得它们与 x 轴共同构成的容器可以容纳最多的水。

算法思路：
使用双指针（左右指针）+ 贪心策略：
1. 初始化左指针指向数组开始，右指针指向数组末尾
2. 计算当前容器的面积：min(height[left], height[right]) * (right - left)
3. 移动较短边的指针，因为这样可能找到更高的边从而增加面积
4. 重复步骤2-3直到两指针相遇

为什么移动较短边的指针是正确的？
- 容器的面积由较短边决定
- 如果移动较长边，新的面积只会更小（宽度减小，高度不会增加）
- 只有移动较短边才有可能找到更大的面积

时间复杂度：
O(N)，其中N是数组长度，两个指针最多各移动N次。

空间复杂度：
O(1)，只使用了常数额外空间。
*/

// MaxArea 计算容器能装下的最多水量
func MaxArea(height []int) int {
	left := 0                // 左指针
	right := len(height) - 1 // 右指针
	maxWater := 0            // 最大水量

	// 双指针向中间移动
	for left < right {
		// 计算当前容器的水量
		// 水量由较短边决定
		currentWater := min(height[left], height[right]) * (right - left)

		// 更新最大水量
		if currentWater > maxWater {
			maxWater = currentWater
		}

		// 移动较短边的指针
		if height[left] < height[right] {
			left++
		} else {
			right--
		}
	}

	return maxWater
}

// MaxAreaVerbose 带有详细注释的版本
func MaxAreaVerbose(height []int) int {
	left := 0                // 左指针，初始指向数组开始
	right := len(height) - 1 // 右指针，初始指向数组末尾
	maxWater := 0            // 记录最大水量

	// 当左指针小于右指针时继续循环
	for left < right {
		// 计算当前容器的水量
		width := right - left                           // 容器宽度
		heightValue := min(height[left], height[right]) // 容器高度（由较短边决定）
		currentWater := width * heightValue             // 当前水量 = 宽度 × 高度

		// 如果当前水量大于记录的最大水量，则更新最大水量
		if currentWater > maxWater {
			maxWater = currentWater
		}

		// 关键决策：移动哪个指针？
		// 移动较短边的指针，因为：
		// 1. 水量由较短边决定
		// 2. 移动较长边只会让水量减少（宽度减小，高度不变或减小）
		// 3. 只有移动较短边才有可能找到更高的边从而增加水量
		if height[left] < height[right] {
			left++ // 移动左指针
		} else {
			right-- // 移动右指针
		}
	}

	return maxWater
}

// min 返回两个整数中的较小值
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
