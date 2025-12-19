package bitmanipulation

/*
Problem: Subsets
Link: https://leetcode.com/problems/subsets/

Given an integer array nums of unique elements, return all possible subsets (the power set).
The solution set must not contain duplicate subsets. Return the solution in any order.

Approach:
We use bit manipulation to generate all possible subsets. Since there are 2^n subsets for an array of size n, we can represent each subset with a binary number from 0 to 2^n - 1.

For each number from 0 to 2^n - 1:
1. Check each bit position
2. If the bit at position j is set, include nums[j] in the current subset
3. Add the constructed subset to the result

Time Complexity: O(n * 2^n) where n is the length of the array
- We generate 2^n subsets
- For each subset, we spend O(n) time to construct it

Space Complexity: O(n * 2^n) for the output array
- We store 2^n subsets, each of which can have up to n elements
*/

func Subsets(nums []int) [][]int {
	n := len(nums)
	totalSubsets := 1 << n // 2^n
	result := make([][]int, 0, totalSubsets)

	// Generate all possible subsets using bit manipulation
	for mask := 0; mask < totalSubsets; mask++ {
		subset := []int{}

		// Check each bit position
		for j := 0; j < n; j++ {
			// If j-th bit is set in mask, include nums[j] in subset
			if mask&(1<<j) != 0 {
				subset = append(subset, nums[j])
			}
		}

		result = append(result, subset)
	}

	return result
}

/*
Example walkthrough:
Input: nums = [1,2,3]
n = 3, totalSubsets = 2^3 = 8

Binary representations from 0 to 7:
0 -> 000 -> []
1 -> 001 -> [1]
2 -> 010 -> [2]
3 -> 011 -> [1,2]
4 -> 100 -> [3]
5 -> 101 -> [1,3]
6 -> 110 -> [2,3]
7 -> 111 -> [1,2,3]

Result: [[],[1],[2],[1,2],[3],[1,3],[2,3],[1,2,3]]

Alternative approach using recursion/backtracking:
func Subsets(nums []int) [][]int {
	result := [][]int{}
	current := []int{}

	var backtrack func(start int)
	backtrack = func(start int) {
		// Make a copy of current subset
		temp := make([]int, len(current))
		copy(temp, current)
		result = append(result, temp)

		// Try adding each remaining element
		for i := start; i < len(nums); i++ {
			current = append(current, nums[i])
			backtrack(i + 1)
			current = current[:len(current)-1] // backtrack
		}
	}

	backtrack(0)
	return result
}
*/
