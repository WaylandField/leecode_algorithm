package intervals

import "sort"

/*
Problem: Merge Intervals
Link: https://leetcode.com/problems/merge-intervals/

Given an array of intervals where intervals[i] = [start_i, end_i], merge all overlapping intervals, and return an array of the non-overlapping intervals that cover all the intervals in the input.

Approach:
1. Sort intervals by their start times
2. Iterate through sorted intervals and merge overlapping ones
3. Two intervals overlap if the start of the second is <= end of the first
4. When merging, the merged interval has start = min(start1, start2) and end = max(end1, end2)

Time Complexity: O(n log n) where n is the number of intervals
- Sorting takes O(n log n)
- Iterating through intervals takes O(n)

Space Complexity: O(1) excluding the output array
*/

func Merge(intervals [][]int) [][]int {
	if len(intervals) <= 1 {
		return intervals
	}

	// Sort intervals by start time
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	// Initialize result with the first interval
	merged := [][]int{intervals[0]}

	// Process remaining intervals
	for i := 1; i < len(intervals); i++ {
		lastMerged := merged[len(merged)-1]
		current := intervals[i]

		// If current interval overlaps with the last merged interval
		if current[0] <= lastMerged[1] {
			// Merge intervals by updating the end time of the last merged interval
			if current[1] > lastMerged[1] {
				lastMerged[1] = current[1]
			}
		} else {
			// No overlap, add current interval to merged list
			merged = append(merged, current)
		}
	}

	return merged
}

/*
Example walkthrough:
Input: intervals = [[1,3],[2,6],[8,10],[15,18]]

1. Sort by start time: [[1,3],[2,6],[8,10],[15,18]] (already sorted)

2. Initialize merged = [[1,3]]

3. Process [2,6]:
   lastMerged = [1,3], current = [2,6]
   2 <= 3 (overlap), so merge: [1, max(3,6)] = [1,6]
   merged = [[1,6]]

4. Process [8,10]:
   lastMerged = [1,6], current = [8,10]
   8 > 6 (no overlap), so add to merged
   merged = [[1,6],[8,10]]

5. Process [15,18]:
   lastMerged = [8,10], current = [15,18]
   15 > 10 (no overlap), so add to merged
   merged = [[1,6],[8,10],[15,18]]

Return [[1,6],[8,10],[15,18]]

Alternative approach without modifying input:
func Merge(intervals [][]int) [][]int {
	if len(intervals) <= 1 {
		return intervals
	}

	// Sort intervals by start time
	sortedIntervals := make([][]int, len(intervals))
	copy(sortedIntervals, intervals)

	sort.Slice(sortedIntervals, func(i, j int) bool {
		return sortedIntervals[i][0] < sortedIntervals[j][0]
	})

	result := [][]int{}

	for i := 0; i < len(sortedIntervals); i++ {
		// If result is empty or current interval doesn't overlap with the last one in result
		if len(result) == 0 || sortedIntervals[i][0] > result[len(result)-1][1] {
			result = append(result, sortedIntervals[i])
		} else {
			// Merge with the last interval in result
			result[len(result)-1][1] = max(result[len(result)-1][1], sortedIntervals[i][1])
		}
	}

	return result
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
*/
