package dp

/*
Problem: House Robber
Link: https://leetcode.com/problems/house-robber/

You are a professional robber planning to rob houses along a street. Each house has a certain amount of money stashed, the only constraint stopping you from robbing each of them is that adjacent houses have security systems connected and it will automatically contact the police if two adjacent houses were broken into on the same night.

Given an integer array nums representing the amount of money of each house, return the maximum amount of money you can rob tonight without alerting the police.

Approach:
We use dynamic programming to solve this problem. For each house, we have two choices:
1. Rob the current house and add its value to the maximum amount from houses ending at i-2
2. Skip the current house and take the maximum amount from houses ending at i-1

We define dp[i] as the maximum amount that can be robbed from houses 0 to i.
The recurrence relation is:
dp[i] = max(dp[i-1], dp[i-2] + nums[i])

Base cases:
dp[0] = nums[0]
dp[1] = max(nums[0], nums[1])

We can optimize space complexity to O(1) by only keeping track of the last two values.

Time Complexity: O(n) where n is the length of the array
Space Complexity: O(1)
*/

func Rob(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return nums[0]
	}

	// prev2 represents dp[i-2], prev1 represents dp[i-1]
	prev2 := nums[0]
	prev1 := max(nums[0], nums[1])

	// For each house from index 2 onwards
	for i := 2; i < n; i++ {
		// Current max is either:
		// 1. Previous max (skip current house)
		// 2. Current house value + max from two houses ago (rob current house)
		current := max(prev1, prev2+nums[i])

		// Update for next iteration
		prev2 = prev1
		prev1 = current
	}

	return prev1
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

/*
Example walkthrough:
Input: nums = [2,7,9,3,1]

i = 0: prev2 = 2
i = 1: prev1 = max(2, 7) = 7
i = 2: current = max(7, 2+9) = max(7, 11) = 11
       prev2 = 7, prev1 = 11
i = 3: current = max(11, 7+3) = max(11, 10) = 11
       prev2 = 11, prev1 = 11
i = 4: current = max(11, 11+1) = max(11, 12) = 12
       prev2 = 11, prev1 = 12

Return 12

Alternative approach using full DP array:
func Rob(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return nums[0]
	}

	dp := make([]int, n)
	dp[0] = nums[0]
	dp[1] = max(nums[0], nums[1])

	for i := 2; i < n; i++ {
		dp[i] = max(dp[i-1], dp[i-2]+nums[i])
	}

	return dp[n-1]
}

Recursive approach with memoization:
func Rob(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}

	memo := make([]int, n)
	for i := range memo {
		memo[i] = -1
	}

	return robHelper(nums, n-1, memo)
}

func robHelper(nums []int, i int, memo []int) int {
	if i < 0 {
		return 0
	}
	if i == 0 {
		return nums[0]
	}

	if memo[i] != -1 {
		return memo[i]
	}

	// Either rob house i and add max from houses up to i-2
	// Or skip house i and take max from houses up to i-1
	memo[i] = max(robHelper(nums, i-2, memo)+nums[i], robHelper(nums, i-1, memo))
	return memo[i]
}
*/
