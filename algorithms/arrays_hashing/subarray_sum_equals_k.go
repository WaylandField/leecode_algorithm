package arrays_hashing

/*
Subarray Sum Equals K

问题描述：
给你一个整数数组 nums 和一个整数 k，请你统计并返回该数组中和为 k 的子数组的个数。
子数组是数组中元素的连续非空序列。

算法思路：
使用前缀和与HashMap的方法：
1. 遍历数组，计算当前位置的前缀和
2. 对于当前位置的前缀和prefixSum，我们需要找到有多少个之前的前缀和等于prefixSum-k
3. 因为如果存在这样的前缀和，那么这两个位置之间的子数组和就等于k
4. 使用HashMap记录每个前缀和出现的次数
5. 在遍历过程中更新结果并维护HashMap

时间复杂度：
O(N)，只需要遍历数组一次。

空间复杂度：
O(N)，最坏情况下HashMap需要存储N个不同的前缀和。
*/

// SubarraySum 计算和为k的子数组个数
func SubarraySum(nums []int, k int) int {
	// HashMap存储前缀和及其出现次数
	prefixSumCount := make(map[int]int)
	// 初始化，前缀和为0出现1次（表示空数组）
	prefixSumCount[0] = 1

	prefixSum := 0 // 当前前缀和
	count := 0     // 结果计数

	// 遍历数组
	for _, num := range nums {
		// 更新前缀和
		prefixSum += num

		// 查找是否存在前缀和为(prefixSum - k)的历史记录
		// 如果存在，说明有子数组的和等于k
		if cnt, exists := prefixSumCount[prefixSum-k]; exists {
			count += cnt
		}

		// 更新当前前缀和的出现次数
		prefixSumCount[prefixSum]++
	}

	return count
}

// SubarraySumVerbose 带有详细注释的版本
func SubarraySumVerbose(nums []int, k int) int {
	// HashMap存储前缀和及其出现次数
	// key: 前缀和, value: 该前缀和出现的次数
	prefixSumCount := make(map[int]int)

	// 初始化很重要：前缀和为0出现1次
	// 这对应于空数组的情况，处理从索引0开始的子数组和等于k的情况
	prefixSumCount[0] = 1

	prefixSum := 0 // 当前前缀和
	count := 0     // 和为k的子数组个数

	// 遍历数组中的每个元素
	for _, num := range nums {
		// 更新前缀和
		prefixSum += num

		// 核心思想：
		// 如果当前前缀和是prefixSum，我们想找到有多少个历史前缀和等于(prefixSum - k)
		// 因为如果存在这样的历史前缀和，那么从那个位置到当前位置的子数组和就等于k
		// 即：prefixSum - previousPrefixSum = k => previousPrefixSum = prefixSum - k

		// 查找是否存在前缀和为(prefixSum - k)的历史记录
		if cnt, exists := prefixSumCount[prefixSum-k]; exists {
			// 如果存在，将对应的次数加到结果中
			count += cnt
		}

		// 更新当前前缀和的出现次数
		prefixSumCount[prefixSum]++

		// 示例说明：
		// 数组: [1, 2, 3], k=3
		// i=0: num=1, prefixSum=1, 查找prefixSum-k=1-3=-2, 不存在, count=0, prefixSumCount[1]=1
		// i=1: num=2, prefixSum=3, 查找prefixSum-k=3-3=0, 存在1次, count=1, prefixSumCount[3]=1
		// i=2: num=3, prefixSum=6, 查找prefixSum-k=6-3=3, 存在1次, count=2, prefixSumCount[6]=1
		// 结果：count=2 ([1,2]和[3])
	}

	return count
}
