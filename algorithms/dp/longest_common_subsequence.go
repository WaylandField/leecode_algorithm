package dp

/*
Problem: Longest Common Subsequence
Link: https://leetcode.com/problems/longest-common-subsequence/

Given two strings text1 and text2, return the length of their longest common subsequence. If there is no common subsequence, return 0.

A subsequence of a string is a new string generated from the original string with some characters (can be none) deleted without changing the relative order of the remaining characters.

Approach:
We use 2D dynamic programming to solve this problem.

We define dp[i][j] as the length of the longest common subsequence between text1[0...i-1] and text2[0...j-1].

Recurrence relation:
If text1[i-1] == text2[j-1]:
  dp[i][j] = dp[i-1][j-1] + 1
Else:
  dp[i][j] = max(dp[i-1][j], dp[i][j-1])

Base cases:
dp[0][j] = 0 for all j (empty string has no common subsequence)
dp[i][0] = 0 for all i (empty string has no common subsequence)

We can optimize space complexity to O(min(len(text1), len(text2))) by only keeping track of the previous row.

Time Complexity: O(m * n) where m and n are lengths of the two strings
Space Complexity: O(m * n) for the 2D approach, O(min(m,n)) for the optimized approach
*/

func LongestCommonSubsequence(text1 string, text2 string) int {
	m, n := len(text1), len(text2)

	// dp[i][j] represents LCS length for text1[0..i-1] and text2[0..j-1]
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	// Fill the dp table
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if text1[i-1] == text2[j-1] {
				// Characters match, extend the LCS
				dp[i][j] = dp[i-1][j-1] + 1
			} else {
				// Characters don't match, take the maximum from either direction
				dp[i][j] = max(dp[i-1][j], dp[i][j-1])
			}
		}
	}

	return dp[m][n]
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

/*
Example walkthrough:
Input: text1 = "abcde", text2 = "ace"

Initialization:
dp = [
  [0, 0, 0, 0],
  [0, 0, 0, 0],
  [0, 0, 0, 0],
  [0, 0, 0, 0],
  [0, 0, 0, 0],
  [0, 0, 0, 0]
]

i = 1, j = 1: text1[0]='a', text2[0]='a' -> match
  dp[1][1] = dp[0][0] + 1 = 1

i = 1, j = 2: text1[0]='a', text2[1]='c' -> no match
  dp[1][2] = max(dp[0][2], dp[1][1]) = max(0, 1) = 1

i = 1, j = 3: text1[0]='a', text2[2]='e' -> no match
  dp[1][3] = max(dp[0][3], dp[1][2]) = max(0, 1) = 1

i = 2, j = 1: text1[1]='b', text2[0]='a' -> no match
  dp[2][1] = max(dp[1][1], dp[2][0]) = max(1, 0) = 1

i = 2, j = 2: text1[1]='b', text2[1]='c' -> no match
  dp[2][2] = max(dp[1][2], dp[2][1]) = max(1, 1) = 1

i = 2, j = 3: text1[1]='b', text2[2]='e' -> no match
  dp[2][3] = max(dp[1][3], dp[2][2]) = max(1, 1) = 1

i = 3, j = 1: text1[2]='c', text2[0]='a' -> no match
  dp[3][1] = max(dp[2][1], dp[3][0]) = max(1, 0) = 1

i = 3, j = 2: text1[2]='c', text2[1]='c' -> match
  dp[3][2] = dp[2][1] + 1 = 1 + 1 = 2

i = 3, j = 3: text1[2]='c', text2[2]='e' -> no match
  dp[3][3] = max(dp[2][3], dp[3][2]) = max(1, 2) = 2

i = 4, j = 1: text1[3]='d', text2[0]='a' -> no match
  dp[4][1] = max(dp[3][1], dp[4][0]) = max(1, 0) = 1

i = 4, j = 2: text1[3]='d', text2[1]='c' -> no match
  dp[4][2] = max(dp[3][2], dp[4][1]) = max(2, 1) = 2

i = 4, j = 3: text1[3]='d', text2[2]='e' -> no match
  dp[4][3] = max(dp[3][3], dp[4][2]) = max(2, 2) = 2

i = 5, j = 1: text1[4]='e', text2[0]='a' -> no match
  dp[5][1] = max(dp[4][1], dp[5][0]) = max(1, 0) = 1

i = 5, j = 2: text1[4]='e', text2[1]='c' -> no match
  dp[5][2] = max(dp[4][2], dp[5][1]) = max(2, 1) = 2

i = 5, j = 3: text1[4]='e', text2[2]='e' -> match
  dp[5][3] = dp[4][2] + 1 = 2 + 1 = 3

Final dp table:
[
  [0, 0, 0, 0],
  [0, 1, 1, 1],
  [0, 1, 1, 1],
  [0, 1, 2, 2],
  [0, 1, 2, 2],
  [0, 1, 2, 3]
]

Return dp[5][3] = 3

Space-optimized version:
func LongestCommonSubsequence(text1 string, text2 string) int {
	// Make sure text2 is the shorter string to optimize space
	if len(text1) < len(text2) {
		text1, text2 = text2, text1
	}

	m, n := len(text1), len(text2)

	// Only keep track of the previous row
	prev := make([]int, n+1)
	curr := make([]int, n+1)

	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if text1[i-1] == text2[j-1] {
				curr[j] = prev[j-1] + 1
			} else {
				curr[j] = max(prev[j], curr[j-1])
			}
		}
		// Swap prev and curr for next iteration
		prev, curr = curr, prev
	}

	return prev[n]
}
*/
