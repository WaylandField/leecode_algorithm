package sliding_window

/*
Max Consecutive Ones III

问题描述：
给定一个二进制数组 nums 和一个整数 k，如果可以翻转最多 k 个 0，
则返回数组中连续 1 的最大个数。

算法思路：
使用滑动窗口（窗口计数）：
1. 使用左右指针维护滑动窗口
2. 右指针不断向右扩展窗口
3. 统计窗口中0的个数
4. 如果0的个数超过k，左指针右移直到0的个数不超过k
5. 记录过程中的最大窗口长度

时间复杂度：
O(N)，其中N是数组长度，每个元素最多被访问两次。

空间复杂度：
O(1)，只使用了常数额外空间。
*/

// LongestOnes 计算翻转最多k个0后连续1的最大个数
func LongestOnes(nums []int, k int) int {
	left := 0        // 左指针
	zeros := 0       // 窗口中0的个数
	maxLength := 0   // 最大连续1的个数
	
	// 右指针不断向右扩展窗口
	for right := 0; right < len(nums); right++ {
		// 如果右指针指向0，增加zeros计数
		if nums[right] == 0 {
			zeros++
		}
		
		// 如果窗口中0的个数超过k，收缩窗口
		for zeros > k {
			if nums[left] == 0 {
				zeros--
			}
			left++
		}
		
		// 更新最大长度
		if right-left+1 > maxLength {
			maxLength = right - left + 1
		}
	}
	
	return maxLength
}

// LongestOnesVerbose 带有详细注释的版本
func LongestOnesVerbose(nums []int, k int) int {
	left := 0          // 滑动窗口左指针
	zeros := 0         // 记录当前窗口中0的个数
	maxLength := 0     // 记录最大连续1的个数（允许翻转k个0）
	
	// 滑动窗口右指针不断向右扩展
	for right := 0; right < len(nums); right++ {
		// 将右指针指向的元素加入窗口
		if nums[right] == 0 {
			// 如果是0，增加zeros计数
			zeros++
		}
		
		// 如果窗口中0的个数超过了k，说明需要翻转的0太多了
		// 需要收缩窗口，直到0的个数不超过k
		for zeros > k {
			// 将左指针指向的元素移出窗口
			if nums[left] == 0 {
				// 如果是0，减少zeros计数
				zeros--
			}
			// 左指针右移
			left++
		}
		
		// 计算当前窗口长度并更新最大长度
		currentLength := right - left + 1
		if currentLength > maxLength {
			maxLength = currentLength
		}
	}
	
	return maxLength
}

// 示例说明：
// nums = [1,1,1,0,0,0,1,1,1,1,0], k = 2
// right=0, nums[0]=1: zeros=0, left=0, maxLength=1
// right=1, nums[1]=1: zeros=0, left=0, maxLength=2
// right=2, nums[2]=1: zeros=0, left=0, maxLength=3
// right=3, nums[3]=0: zeros=1, left=0, maxLength=4
// right=4, nums[4]=0: zeros=2, left=0, maxLength=5
// right=5, nums[5]=0: zeros=3 > k=2，需要收缩窗口
//   left=0, nums[0]=1: zeros=3, left=1
//   left=1, nums[1]=1: zeros=3, left=2
//   left=2, nums[2]=1: zeros=3, left=3
//   left=3, nums[3]=0: zeros=2, left=4
// right=6, nums[6]=1: zeros=2, left=4, maxLength=3
// ...
// 最终结果: 6