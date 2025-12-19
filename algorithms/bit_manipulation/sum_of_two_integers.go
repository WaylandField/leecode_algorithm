package bitmanipulation

/*
Problem: Sum of Two Integers
Link: https://leetcode.com/problems/sum-of-two-integers/

Given two integers a and b, return the sum of the two integers without using the operators + and -.

Approach:
We use bit manipulation to simulate addition:
1. XOR (^) gives us the sum of two bits without considering carry
2. AND (&) followed by left shift (<<) gives us the carry
3. We repeat this process until there is no carry

For example: a = 2 (010), b = 3 (011)
- Sum without carry: 010 ^ 011 = 001
- Carry: (010 & 011) << 1 = 010 << 1 = 100
- Repeat with a = 001, b = 100
- Sum without carry: 001 ^ 100 = 101
- Carry: (001 & 100) << 1 = 000 << 1 = 000
- No more carry, result is 101 (5)

Time Complexity: O(1) - At most 32 iterations for 32-bit integers
Space Complexity: O(1)
*/

func GetSum(a int, b int) int {
	// Continue until there is no carry
	for b != 0 {
		// Calculate sum without carry
		sumWithoutCarry := a ^ b

		// Calculate carry
		carry := (a & b) << 1

		// Update a and b for next iteration
		a = sumWithoutCarry
		b = carry
	}

	return a
}

/*
Example walkthrough:
Input: a = 2, b = 3

Iteration 1:
a = 2 (010), b = 3 (011)
sumWithoutCarry = 010 ^ 011 = 001 (1)
carry = (010 & 011) << 1 = 010 << 1 = 100 (4)
a = 1, b = 4

Iteration 2:
a = 1 (001), b = 4 (100)
sumWithoutCarry = 001 ^ 100 = 101 (5)
carry = (001 & 100) << 1 = 000 << 1 = 000 (0)
a = 5, b = 0

b == 0, so we return a = 5

Alternative implementation using recursion:
func GetSum(a int, b int) int {
	if b == 0 {
		return a
	}
	return GetSum(a^b, (a&b)<<1)
}

Handling negative numbers:
In Go, integers use two's complement representation. The algorithm works correctly with negative numbers as well because:
1. XOR correctly computes sum without carry for negative numbers
2. AND correctly computes carry for negative numbers
3. Left shift works correctly with two's complement
*/
