package greedy

/*
Jump Game

问题描述：
给定一个非负整数数组 nums，你最初位于数组的第一个下标。
数组中的每个元素代表你在该位置可以跳跃的最大长度。
判断你是否能够到达最后一个下标。

算法思路：
贪心：
1. 维护一个变量记录当前能够到达的最远位置
2. 遍历数组，对于每个位置：
   - 如果当前位置超过了能够到达的最远位置，返回false
   - 更新能够到达的最远位置
3. 如果遍历完成，返回true

时间复杂度：
O(N)，其中N是数组长度。

空间复杂度：
O(1)，只使用了常数额外空间。
*/

// canJump 判断是否能够到达最后一个下标
func CanJump(nums []int) bool {
	// 记录当前能够到达的最远位置
	maxReach := 0

	// 遍历数组
	for i := 0; i < len(nums); i++ {
		// 如果当前位置超过了能够到达的最远位置，无法继续前进
		if i > maxReach {
			return false
		}

		// 更新能够到达的最远位置
		// 从位置i出发，最远可以到达i + nums[i]
		if i+nums[i] > maxReach {
			maxReach = i + nums[i]
		}

		// 如果已经能够到达最后一个下标，提前返回true
		if maxReach >= len(nums)-1 {
			return true
		}
	}

	return true
}

// CanJumpVerbose 带有详细注释的版本
func CanJumpVerbose(nums []int) bool {
	// 记录当前能够到达的最远位置
	// 初始时在位置0，最远可以到达0 + nums[0]
	maxReach := 0

	// 遍历数组中的每个位置
	for i := 0; i < len(nums); i++ {
		// 如果当前位置超过了能够到达的最远位置，说明无法到达当前位置
		// 因此也无法到达最后的位置，返回false
		if i > maxReach {
			return false
		}

		// 更新能够到达的最远位置
		// 从位置i出发，可以跳跃的最大长度是nums[i]
		// 因此最远可以到达i + nums[i]
		currentMaxReach := i + nums[i]
		if currentMaxReach > maxReach {
			maxReach = currentMaxReach
		}

		// 优化：如果已经能够到达最后一个下标，提前返回true
		// 最后一个下标的索引是len(nums)-1
		if maxReach >= len(nums)-1 {
			return true
		}
	}

	// 遍历完成，说明可以到达最后一个下标
	return true
}

// Jump Game II - 返回到达最后一个下标所需的最少跳跃次数
func Jump(nums []int) int {
	// 边界检查
	if len(nums) <= 1 {
		return 0
	}

	// 记录跳跃次数
	jumps := 0

	// 记录当前能够到达的最远位置
	currentEnd := 0

	// 记录下一步能够到达的最远位置
	farthest := 0

	// 遍历数组（不需要处理最后一个元素）
	for i := 0; i < len(nums)-1; i++ {
		// 更新下一步能够到达的最远位置
		if i+nums[i] > farthest {
			farthest = i + nums[i]
		}

		// 如果到达了当前跳跃能够到达的最远位置
		if i == currentEnd {
			// 必须进行下一次跳跃
			jumps++
			currentEnd = farthest

			// 如果已经能够到达最后一个下标，提前结束
			if currentEnd >= len(nums)-1 {
				break
			}
		}
	}

	return jumps
}

// 示例说明：
// nums = [2,3,1,1,4]
//
// 贪心过程：
// 初始状态：maxReach = 0
//
// i=0: nums[0]=2
// 当前位置0 <= maxReach=0，可以到达
// 从位置0最远可以到达0+2=2，更新maxReach=2
//
// i=1: nums[1]=3
// 当前位置1 <= maxReach=2，可以到达
// 从位置1最远可以到达1+3=4，更新maxReach=4
// maxReach=4 >= len(nums)-1=4，可以到达最后位置，返回true
//
// nums = [3,2,1,0,4]
//
// i=0: nums[0]=3, maxReach=3
// i=1: nums[1]=2, maxReach=max(3,1+2)=3
// i=2: nums[2]=1, maxReach=max(3,2+1)=3
// i=3: nums[3]=0, maxReach=max(3,3+0)=3
// i=4: 当前位置4 > maxReach=3，无法到达，返回false
