package dp

/*
Problem: Longest Increasing Subsequence
Link: https://leetcode.com/problems/longest-increasing-subsequence/

Given an integer array nums, return the length of the longest strictly increasing subsequence.

Approach:
We use dynamic programming with binary search optimization to solve this problem efficiently.

Method 1 - Dynamic Programming (O(n²)):
We define dp[i] as the length of the longest increasing subsequence ending at index i.
For each element, we look at all previous elements that are smaller than the current element and extend their LIS.

Method 2 - Binary Search Optimization (O(n log n)):
We maintain an array 'tails' where tails[i] is the smallest ending element of all increasing subsequences of length i+1.
For each element in nums:
1. If it's larger than tails[lastIndex], append it to tails (extending the longest subsequence)
2. Otherwise, find the first element in tails that is >= current element and replace it with current element

This maintains the invariant that tails is sorted, allowing us to use binary search.

Time Complexity: O(n log n)
Space Complexity: O(n)
*/

func LengthOfLIS(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	// tails[i] stores the smallest ending element of all increasing subsequences of length i+1
	tails := make([]int, len(nums))
	size := 0

	for _, num := range nums {
		// Binary search for the position where num should be inserted
		left, right := 0, size

		// Find the first position where tails[pos] >= num
		for left < right {
			mid := left + (right-left)/2
			if tails[mid] < num {
				left = mid + 1
			} else {
				right = mid
			}
		}

		// Place num at the found position
		tails[left] = num

		// If we're placing at the end, increase the size
		if left == size {
			size++
		}
	}

	return size
}

/*
Example walkthrough:
Input: nums = [10,9,2,5,3,7,101,18]

i = 0, num = 10:
  tails = [10, 0, 0, 0, 0, 0, 0, 0], size = 1

i = 1, num = 9:
  Binary search in tails[0..1]: 9 < 10, so left = 0
  tails = [9, 0, 0, 0, 0, 0, 0, 0], size = 1

i = 2, num = 2:
  Binary search in tails[0..1]: 2 < 9, so left = 0
  tails = [2, 0, 0, 0, 0, 0, 0, 0], size = 1

i = 3, num = 5:
  Binary search in tails[0..1]: 5 > 2, so left = 1
  tails = [2, 5, 0, 0, 0, 0, 0, 0], size = 2

i = 4, num = 3:
  Binary search in tails[0..2]: 3 > 2 and 3 < 5, so left = 1
  tails = [2, 3, 0, 0, 0, 0, 0, 0], size = 2

i = 5, num = 7:
  Binary search in tails[0..2]: 7 > 3, so left = 2
  tails = [2, 3, 7, 0, 0, 0, 0, 0], size = 3

i = 6, num = 101:
  Binary search in tails[0..3]: 101 > 7, so left = 3
  tails = [2, 3, 7, 101, 0, 0, 0, 0], size = 4

i = 7, num = 18:
  Binary search in tails[0..4]: 18 > 7 and 18 < 101, so left = 3
  tails = [2, 3, 7, 18, 0, 0, 0, 0], size = 4

Return size = 4

Alternative O(n²) DP approach:
func LengthOfLIS(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	n := len(nums)
	// dp[i] represents the length of LIS ending at index i
	dp := make([]int, n)

	// Every element forms a subsequence of length 1
	for i := 0; i < n; i++ {
		dp[i] = 1
	}

	maxLength := 1

	// For each element
	for i := 1; i < n; i++ {
		// Check all previous elements
		for j := 0; j < i; j++ {
			// If current element is greater, we can extend the subsequence
			if nums[i] > nums[j] {
				dp[i] = max(dp[i], dp[j]+1)
			}
		}
		maxLength = max(maxLength, dp[i])
	}

	return maxLength
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
*/
