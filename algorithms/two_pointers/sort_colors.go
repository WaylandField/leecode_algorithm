package two_pointers

/*
Sort Colors

问题描述：
给定一个包含红色、白色和蓝色、共 n 个元素的数组 nums，原地对它们进行排序，
使得相同颜色的元素相邻，并按照红色、白色、蓝色顺序排列。
我们使用整数 0、1 和 2 分别表示红色、白色和蓝色。
必须在不使用库内置的sort函数的情况下解决这个问题。

算法思路：
使用三指针技术（荷兰国旗问题）：
1. 使用三个指针：left、right和current
2. left指针左边都是0（红色），right指针右边都是2（蓝色）
3. current指针用于遍历数组
4. 遍历过程中：
   - 如果遇到0，将其与left指针位置的元素交换，left和current都向右移动
   - 如果遇到1，保持不动，current向右移动
   - 如果遇到2，将其与right指针位置的元素交换，right向左移动，current不动
5. 当current超过right时结束

时间复杂度：
O(N)，其中N是数组长度，只需要遍历数组一次。

空间复杂度：
O(1)，只使用了常数额外空间。
*/

// SortColors 对颜色数组进行排序（荷兰国旗问题）
func SortColors(nums []int) {
	left := 0              // left左边都是0
	right := len(nums) - 1 // right右边都是2
	current := 0           // 当前遍历位置

	// 当current不超过right时继续遍历
	for current <= right {
		switch nums[current] {
		case 0:
			// 遇到0，与left位置交换，left和current都向右移动
			nums[left], nums[current] = nums[current], nums[left]
			left++
			current++
		case 1:
			// 遇到1，保持不动，current向右移动
			current++
		case 2:
			// 遇到2，与right位置交换，right向左移动，current不动
			nums[right], nums[current] = nums[current], nums[right]
			right--
			// 注意：这里current不自增，因为从right换来的元素还未处理
		}
	}
}

// SortColorsVerbose 带有详细注释的版本
func SortColorsVerbose(nums []int) {
	left := 0              // left指针：指向下一个0应该放置的位置
	right := len(nums) - 1 // right指针：指向下一个2应该放置的位置
	current := 0           // current指针：当前正在处理的元素

	// 遍历数组直到current超过right
	for current <= right {
		// 检查当前元素的值
		if nums[current] == 0 {
			// 当前元素是0（红色）
			// 将其与left位置的元素交换
			// 由于left左边都是已经处理过的0，所以left位置的元素只能是0或1
			nums[left], nums[current] = nums[current], nums[left]
			// 交换后，left位置变成了0，left指针右移
			left++
			// current指针也右移，因为我们知道交换过来的元素已经被处理过了
			current++
		} else if nums[current] == 1 {
			// 当前元素是1（白色）
			// 白色元素应该留在中间，不需要交换
			// 直接移动current指针
			current++
		} else {
			// 当前元素是2（蓝色）
			// 将其与right位置的元素交换
			// right位置的元素可能是0、1或2，都需要进一步处理
			nums[right], nums[current] = nums[current], nums[right]
			// 交换后，right位置变成了2，right指针左移
			right--
			// 注意：current指针不自增
			// 因为我们从right换来的元素还没有被处理过，需要在下一轮继续处理
		}
	}
}

// 示例说明：
// 数组: [2,0,2,1,1,0]
// 初始: left=0, right=5, current=0
// nums[0]=2: 与nums[5]交换 -> [0,0,2,1,1,2], right=4, current=0 (不变)
// nums[0]=0: 与nums[0]交换 -> [0,0,2,1,1,2], left=1, current=1
// nums[1]=0: 与nums[1]交换 -> [0,0,2,1,1,2], left=2, current=2
// nums[2]=2: 与nums[4]交换 -> [0,0,1,1,2,2], right=3, current=2 (不变)
// nums[2]=1: 不交换 -> [0,0,1,1,2,2], current=3
// nums[3]=1: 不交换 -> [0,0,1,1,2,2], current=4
// current(4) > right(3)，结束
// 结果: [0,0,1,1,2,2]
