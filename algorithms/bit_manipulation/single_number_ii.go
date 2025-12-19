package bitmanipulation

/*
Problem: Single Number II
Link: https://leetcode.com/problems/single-number-ii/

Given an integer array nums where every element appears three times except for one, which appears exactly once. Find the single element and return it.

Approach:
We use bit manipulation to solve this problem. The key insight is to count the number of 1s at each bit position across all numbers. Since all numbers except one appear exactly three times, the count of 1s at each bit position should be divisible by 3, except for the bits of the unique number.

We maintain three variables:
- ones: tracks bits that have appeared once
- twos: tracks bits that have appeared twice
- threes: tracks bits that have appeared three times (used to reset ones and twos)

When a bit appears for the third time, we clear it from both ones and twos.

Time Complexity: O(n) where n is the length of the array
Space Complexity: O(1)
*/

func SingleNumberII(nums []int) int {
	ones, twos := 0, 0

	for _, num := range nums {
		// Update twos with bits that appeared in both ones and num
		twos |= ones & num

		// Update ones with bits that appeared in num
		ones ^= num

		// Calculate bits that appeared three times
		threes := ones & twos

		// Clear bits that appeared three times from ones and twos
		ones &= ^threes
		twos &= ^threes
	}

	return ones
}

/*
Example walkthrough:
Input: nums = [2,2,3,2]
Binary representations:
2 -> 010
2 -> 010
3 -> 011
2 -> 010

Bit positions:
Position 0 (rightmost): 0,0,1,0 -> count = 1 (not divisible by 3) -> part of result
Position 1: 1,1,1,1 -> count = 4 (4%3 = 1) -> part of result
Position 2: 0,0,0,0 -> count = 0 -> not part of result

Result: 011 = 3

Alternative approach using bit counting:
For each bit position from 0 to 31:
1. Count how many numbers have that bit set
2. If count % 3 != 0, set that bit in result

func SingleNumberII(nums []int) int {
	result := 0

	for i := 0; i < 32; i++ {
		count := 0
		bitMask := 1 << i

		// Count how many numbers have the i-th bit set
		for _, num := range nums {
			if num & bitMask != 0 {
				count++
			}
		}

		// If count is not divisible by 3, set the bit in result
		if count % 3 != 0 {
			result |= bitMask
		}
	}

	// Handle negative numbers (if the 32nd bit is set)
	if result >= 1<<31 {
		result -= 1 << 32
	}

	return result
}
*/
