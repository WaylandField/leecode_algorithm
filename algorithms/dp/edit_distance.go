package dp

/*
Problem: Edit Distance
Link: https://leetcode.com/problems/edit-distance/

Given two strings word1 and word2, return the minimum number of operations required to convert word1 to word2.

You have the following three operations permitted on a word:
1. Insert a character
2. Delete a character
3. Replace a character

Approach:
We use 2D dynamic programming to solve this problem.

We define dp[i][j] as the minimum number of operations required to convert word1[0...i-1] to word2[0...j-1].

Recurrence relation:
If word1[i-1] == word2[j-1]:
  dp[i][j] = dp[i-1][j-1] (no operation needed)
Else:
  dp[i][j] = 1 + min(
    dp[i-1][j]     // Delete from word1
    dp[i][j-1]     // Insert into word1
    dp[i-1][j-1]   // Replace in word1
  )

Base cases:
dp[0][j] = j (insert j characters)
dp[i][0] = i (delete i characters)

Time Complexity: O(m * n) where m and n are lengths of the two strings
Space Complexity: O(m * n) for the 2D approach, O(min(m,n)) for the optimized approach
*/

func MinDistance(word1 string, word2 string) int {
	m, n := len(word1), len(word2)

	// dp[i][j] represents min operations to convert word1[0..i-1] to word2[0..j-1]
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}

	// Base cases
	for i := 0; i <= m; i++ {
		dp[i][0] = i // Delete i characters
	}
	for j := 0; j <= n; j++ {
		dp[0][j] = j // Insert j characters
	}

	// Fill the dp table
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if word1[i-1] == word2[j-1] {
				// Characters match, no operation needed
				dp[i][j] = dp[i-1][j-1]
			} else {
				// Take minimum of three operations + 1
				dp[i][j] = 1 + min(dp[i-1][j], min(dp[i][j-1], dp[i-1][j-1]))
			}
		}
	}

	return dp[m][n]
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

/*
Example walkthrough:
Input: word1 = "horse", word2 = "ros"

Initialization:
dp = [
  [0, 1, 2, 3],  // "" -> "", "r", "ro", "ros"
  [1, 0, 0, 0],  // "h" -> ""
  [2, 0, 0, 0],  // "ho" -> ""
  [3, 0, 0, 0],  // "hor" -> ""
  [4, 0, 0, 0],  // "hors" -> ""
  [5, 0, 0, 0]   // "horse" -> ""
]

Fill base cases:
dp = [
  [0, 1, 2, 3],
  [1, 0, 0, 0],
  [2, 0, 0, 0],
  [3, 0, 0, 0],
  [4, 0, 0, 0],
  [5, 0, 0, 0]
]

i = 1, j = 1: word1[0]='h', word2[0]='r' -> no match
  dp[1][1] = 1 + min(dp[0][1], dp[1][0], dp[0][0]) = 1 + min(1, 1, 0) = 1

i = 1, j = 2: word1[0]='h', word2[1]='o' -> no match
  dp[1][2] = 1 + min(dp[0][2], dp[1][1], dp[0][1]) = 1 + min(2, 1, 1) = 2

i = 1, j = 3: word1[0]='h', word2[2]='s' -> no match
  dp[1][3] = 1 + min(dp[0][3], dp[1][2], dp[0][2]) = 1 + min(3, 2, 2) = 3

i = 2, j = 1: word1[1]='o', word2[0]='r' -> no match
  dp[2][1] = 1 + min(dp[1][1], dp[2][0], dp[1][0]) = 1 + min(1, 2, 1) = 2

i = 2, j = 2: word1[1]='o', word2[1]='o' -> match
  dp[2][2] = dp[1][1] = 1

i = 2, j = 3: word1[1]='o', word2[2]='s' -> no match
  dp[2][3] = 1 + min(dp[1][3], dp[2][2], dp[1][2]) = 1 + min(3, 1, 2) = 2

Continue filling the table...

Final dp table:
[
  [0, 1, 2, 3],
  [1, 1, 2, 3],
  [2, 2, 1, 2],
  [3, 2, 2, 2],
  [4, 3, 3, 2],
  [5, 4, 4, 3]
]

Return dp[5][3] = 3

Operations: horse -> rorse (replace h with r)
           rorse -> rose (remove r)
           rose -> ros (remove e)

Space-optimized version:
func MinDistance(word1 string, word2 string) int {
	// Make sure word2 is the shorter string to optimize space
	if len(word1) < len(word2) {
		word1, word2 = word2, word1
	}

	m, n := len(word1), len(word2)

	// Only keep track of the previous row
	prev := make([]int, n+1)

	// Initialize first row
	for j := 0; j <= n; j++ {
		prev[j] = j
	}

	for i := 1; i <= m; i++ {
		curr := make([]int, n+1)
		curr[0] = i // Delete i characters

		for j := 1; j <= n; j++ {
			if word1[i-1] == word2[j-1] {
				curr[j] = prev[j-1]
			} else {
				curr[j] = 1 + min(prev[j], min(curr[j-1], prev[j-1]))
			}
		}
		prev = curr
	}

	return prev[n]
}
*/
