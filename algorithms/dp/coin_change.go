package dp

/*
Problem: Coin Change
Link: https://leetcode.com/problems/coin-change/

You are given an integer array coins representing coins of different denominations and an integer amount representing a total amount of money.
Return the fewest number of coins that you need to make up that amount. If that amount of money cannot be made up by any combination of the coins, return -1.
You may assume that you have an infinite number of each kind of coin.

Approach:
We use dynamic programming to solve this problem. This is a classic "unbounded knapsack" problem.

We define dp[i] as the minimum number of coins needed to make amount i.
The recurrence relation is:
dp[i] = min(dp[i], dp[i-coin] + 1) for each coin in coins where coin <= i

Base cases:
dp[0] = 0 (0 coins needed to make amount 0)

We initialize dp array with a large value (amount + 1) to represent infinity, since the maximum number of coins needed is at most amount (using all 1-value coins).

Time Complexity: O(amount * len(coins))
Space Complexity: O(amount)
*/

func CoinChange(coins []int, amount int) int {
	if amount == 0 {
		return 0
	}

	// dp[i] represents the minimum number of coins needed to make amount i
	dp := make([]int, amount+1)

	// Initialize with a value larger than possible answer
	// The maximum coins needed is amount (all 1s)
	for i := 1; i <= amount; i++ {
		dp[i] = amount + 1
	}

	// Base case
	dp[0] = 0

	// For each amount from 1 to amount
	for i := 1; i <= amount; i++ {
		// Try each coin
		for _, coin := range coins {
			// If coin value is not greater than current amount
			if coin <= i {
				// Update with minimum coins needed
				dp[i] = min(dp[i], dp[i-coin]+1)
			}
		}
	}

	// If dp[amount] is still the initial large value, it means it's impossible
	if dp[amount] > amount {
		return -1
	}

	return dp[amount]
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

/*
Example walkthrough:
Input: coins = [1,3,4], amount = 6

Initial: dp = [0, 7, 7, 7, 7, 7, 7] (7 = amount + 1)

i = 1:
  coin = 1: dp[1] = min(7, dp[0]+1) = min(7, 1) = 1
  coins 3,4 > 1, skip
  dp = [0, 1, 7, 7, 7, 7, 7]

i = 2:
  coin = 1: dp[2] = min(7, dp[1]+1) = min(7, 2) = 2
  coins 3,4 > 2, skip
  dp = [0, 1, 2, 7, 7, 7, 7]

i = 3:
  coin = 1: dp[3] = min(7, dp[2]+1) = min(7, 3) = 3
  coin = 3: dp[3] = min(3, dp[0]+1) = min(3, 1) = 1
  coin = 4 > 3, skip
  dp = [0, 1, 2, 1, 7, 7, 7]

i = 4:
  coin = 1: dp[4] = min(7, dp[3]+1) = min(7, 2) = 2
  coin = 3: dp[4] = min(2, dp[1]+1) = min(2, 2) = 2
  coin = 4: dp[4] = min(2, dp[0]+1) = min(2, 1) = 1
  dp = [0, 1, 2, 1, 1, 7, 7]

i = 5:
  coin = 1: dp[5] = min(7, dp[4]+1) = min(7, 2) = 2
  coin = 3: dp[5] = min(2, dp[2]+1) = min(2, 3) = 2
  coin = 4: dp[5] = min(2, dp[1]+1) = min(2, 2) = 2
  dp = [0, 1, 2, 1, 1, 2, 7]

i = 6:
  coin = 1: dp[6] = min(7, dp[5]+1) = min(7, 3) = 3
  coin = 3: dp[6] = min(3, dp[3]+1) = min(3, 2) = 2
  coin = 4: dp[6] = min(2, dp[2]+1) = min(2, 3) = 2
  dp = [0, 1, 2, 1, 1, 2, 2]

Return dp[6] = 2

Alternative recursive approach with memoization:
func CoinChange(coins []int, amount int) int {
	memo := make([]int, amount+1)
	for i := range memo {
		memo[i] = -1
	}

	result := coinChangeHelper(coins, amount, memo)

	if result > amount {
		return -1
	}
	return result
}

func coinChangeHelper(coins []int, amount int, memo []int) int {
	if amount == 0 {
		return 0
	}

	if amount < 0 {
		return 10001 // A value larger than possible answer
	}

	if memo[amount] != -1 {
		return memo[amount]
	}

	minCoins := 10001
	for _, coin := range coins {
		result := coinChangeHelper(coins, amount-coin, memo)
		if result != 10001 {
			minCoins = min(minCoins, result+1)
		}
	}

	memo[amount] = minCoins
	return minCoins
}
*/
