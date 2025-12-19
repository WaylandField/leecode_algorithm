package arrays_hashing

/*
Product of Array Except Self

问题描述：
给你一个整数数组 nums，返回数组 answer，其中 answer[i] 等于 nums 中除 nums[i] 之外其余各元素的乘积。
要求不能使用除法，且时间复杂度为 O(n)。

算法思路：
使用前缀积和后缀积的方法：
- 第一次遍历计算每个位置左侧所有元素的乘积（前缀积）
- 第二次遍历从右向左计算每个位置右侧所有元素的乘积（后缀积），并与前缀积相乘得到最终结果
- 可以优化空间复杂度，直接在结果数组中存储前缀积，然后用一个变量记录后缀积

时间复杂度：
O(N)，其中N是数组长度，需要遍历数组两次。

空间复杂度：
O(1)，不考虑输出数组的空间。
*/

// ProductExceptSelf 计算除自身以外数组的乘积
func ProductExceptSelf(nums []int) []int {
	n := len(nums)

	// 初始化结果数组，用来存储前缀积
	result := make([]int, n)
	result[0] = 1

	// 第一次遍历：计算前缀积
	// result[i] 表示索引 i 左侧所有元素的乘积
	for i := 1; i < n; i++ {
		result[i] = result[i-1] * nums[i-1]
	}

	// 第二次遍历：计算后缀积并与前缀积相乘
	// rightProduct 表示索引 i 右侧所有元素的乘积
	rightProduct := 1
	for i := n - 1; i >= 0; i-- {
		// result[i] 当前存储的是前缀积，乘以后缀积即为最终结果
		result[i] *= rightProduct
		// 更新右侧乘积
		rightProduct *= nums[i]
	}

	return result
}

// ProductExceptSelfVerbose 是带有详细注释的版本，便于理解
func ProductExceptSelfVerbose(nums []int) []int {
	n := len(nums)

	// 创建前缀积数组
	// prefixProducts[i] 表示索引 i 左侧所有元素的乘积
	prefixProducts := make([]int, n)
	prefixProducts[0] = 1
	for i := 1; i < n; i++ {
		prefixProducts[i] = prefixProducts[i-1] * nums[i-1]
	}

	// 创建后缀积数组
	// suffixProducts[i] 表示索引 i 右侧所有元素的乘积
	suffixProducts := make([]int, n)
	suffixProducts[n-1] = 1
	for i := n - 2; i >= 0; i-- {
		suffixProducts[i] = suffixProducts[i+1] * nums[i+1]
	}

	// 计算结果：前缀积 * 后缀积
	result := make([]int, n)
	for i := 0; i < n; i++ {
		result[i] = prefixProducts[i] * suffixProducts[i]
	}

	return result
}
