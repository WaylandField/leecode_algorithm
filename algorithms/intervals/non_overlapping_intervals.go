package intervals

import "sort"

/*
Problem: Non-overlapping Intervals
Link: https://leetcode.com/problems/non-overlapping-intervals/

Given an array of intervals intervals where intervals[i] = [start_i, end_i], return the minimum number of intervals you need to remove to make the rest of the intervals non-overlapping.

Approach:
This is a classic greedy algorithm problem. We want to minimize the number of intervals to remove, which is equivalent to maximizing the number of intervals we keep.

Greedy Strategy:
1. Sort intervals by their end times (earliest end first)
2. Iterate through sorted intervals and count non-overlapping intervals
3. When we find overlapping intervals, we keep the one with earlier end time

Why sort by end time?
- Intervals with earlier end times leave more room for future intervals
- This maximizes the number of intervals we can keep

Time Complexity: O(n log n) where n is the number of intervals
- Sorting takes O(n log n)
- Iterating through intervals takes O(n)

Space Complexity: O(1) excluding the sorting space
*/

func EraseOverlapIntervals(intervals [][]int) int {
	if len(intervals) <= 1 {
		return 0
	}

	// Sort intervals by end time
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][1] < intervals[j][1]
	})

	count := 0 // Count of intervals to keep
	prevEnd := intervals[0][1]

	// Iterate through intervals starting from the second one
	for i := 1; i < len(intervals); i++ {
		// If current interval doesn't overlap with the previous selected interval
		if intervals[i][0] >= prevEnd {
			count++
			prevEnd = intervals[i][1]
		}
		// If there's overlap, we skip current interval (implicitly remove it)
	}

	// Return number of intervals to remove
	return len(intervals) - (count + 1) // +1 because we counted first interval implicitly
}

/*
Example walkthrough:
Input: intervals = [[1,2],[2,3],[3,4],[1,3]]

1. Sort by end time: [[1,2],[2,3],[3,4],[1,3]] -> [[1,2],[2,3],[3,4],[1,3]]
   (Note: [1,2],[2,3],[3,4] are already sorted by end time, [1,3] stays at the end)

2. Actually sort correctly: [[1,2],[2,3],[3,4],[1,3]] -> [[1,2],[2,3],[3,4],[1,3]]
   Wait, let's sort by end time:
   [1,2] (end=2), [2,3] (end=3), [3,4] (end=4), [1,3] (end=3)
   Sorted: [1,2], [2,3], [1,3], [3,4]

3. Process intervals:
   - Select [1,2], prevEnd = 2, count = 0
   - Check [2,3]: 2 >= 2 (no overlap), select it, prevEnd = 3, count = 1
   - Check [1,3]: 1 < 3 (overlap), skip it
   - Check [3,4]: 3 >= 3 (no overlap), select it, prevEnd = 4, count = 2

4. Total intervals kept = count + 1 = 2 + 1 = 3
   Intervals to remove = 4 - 3 = 1

Return 1

Alternative approach - sort by start time:
func EraseOverlapIntervals(intervals [][]int) int {
	if len(intervals) <= 1 {
		return 0
	}

	// Sort intervals by start time
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	count := 0
	prevEnd := intervals[0][1]

	for i := 1; i < len(intervals); i++ {
		// If current interval overlaps with previous
		if intervals[i][0] < prevEnd {
			count++
			// Remove the interval with later end time
			prevEnd = min(prevEnd, intervals[i][1])
		} else {
			// No overlap
			prevEnd = intervals[i][1]
		}
	}

	return count
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
*/
