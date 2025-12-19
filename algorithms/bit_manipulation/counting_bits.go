package bitmanipulation

/*
Problem: Counting Bits
Link: https://leetcode.com/problems/counting-bits/

Given an integer n, return an array ans of length n + 1 such that for each i (0 <= i <= n), ans[i] is the number of 1's in the binary representation of i.

Approach:
We use dynamic programming with bit manipulation to solve this problem efficiently in O(n) time.

The key insight is based on the observation:
- For even numbers: countBits(i) = countBits(i/2)
  Because shifting right by one position (i/2) doesn't change the number of 1s
- For odd numbers: countBits(i) = countBits(i/2) + 1
  Because the least significant bit is 1

Alternatively, we can use the bit manipulation trick:
countBits(i) = countBits(i & (i-1)) + 1
Where i & (i-1) removes the lowest set bit from i

Time Complexity: O(n)
Space Complexity: O(1) excluding the output array
*/

func CountBits(n int) []int {
	result := make([]int, n+1)

	// Dynamic programming approach
	for i := 1; i <= n; i++ {
		// i & (i-1) removes the lowest set bit
		// So countBits(i) = countBits(i with lowest set bit removed) + 1
		result[i] = result[i&(i-1)] + 1
	}

	return result
}

/*
Example walkthrough:
Input: n = 5
Output: [0,1,1,2,1,2]

i = 0: 000 -> 0 ones
i = 1: 001 -> 1 one
  1 & (1-1) = 1 & 0 = 0, so result[1] = result[0] + 1 = 0 + 1 = 1
i = 2: 010 -> 1 one
  2 & (2-1) = 2 & 1 = 0, so result[2] = result[0] + 1 = 0 + 1 = 1
i = 3: 011 -> 2 ones
  3 & (3-1) = 3 & 2 = 2, so result[3] = result[2] + 1 = 1 + 1 = 2
i = 4: 100 -> 1 one
  4 & (4-1) = 4 & 3 = 0, so result[4] = result[0] + 1 = 0 + 1 = 1
i = 5: 101 -> 2 ones
  5 & (5-1) = 5 & 4 = 4, so result[5] = result[4] + 1 = 1 + 1 = 2

Alternative approach using the even/odd property:
func CountBits(n int) []int {
	result := make([]int, n+1)

	for i := 1; i <= n; i++ {
		if i%2 == 0 {
			// Even number: count same as i/2
			result[i] = result[i/2]
		} else {
			// Odd number: count is one more than i/2
			result[i] = result[i/2] + 1
		}
	}

	return result
}

Brute force approach (less efficient):
func CountBits(n int) []int {
	result := make([]int, n+1)

	for i := 0; i <= n; i++ {
		count := 0
		num := i
		// Count set bits in num
		for num > 0 {
			count += num & 1
			num >>= 1
		}
		result[i] = count
	}

	return result
}
*/
