package intervals

/*
Problem: Insert Interval
Link: https://leetcode.com/problems/insert-interval/

You are given an array of non-overlapping intervals intervals where intervals[i] = [start_i, end_i] represent the start and the end of the ith interval and intervals is sorted in ascending order by start_i. You are also given an interval newInterval = [start, end] that represents the start and end of another interval.

Insert newInterval into intervals such that intervals is still sorted in ascending order by start_i and intervals still does not have any overlapping intervals (merge overlapping intervals if necessary).

Return intervals after the insertion.

Approach:
1. Add all intervals that end before newInterval starts to the result (no overlap)
2. Merge all intervals that overlap with newInterval
3. Add all remaining intervals to the result

To merge overlapping intervals with newInterval:
- The start of merged interval is min(newInterval.start, first overlapping interval.start)
- The end of merged interval is max(newInterval.end, last overlapping interval.end)

Time Complexity: O(n) where n is the number of intervals
Space Complexity: O(1) excluding the output array
*/

func Insert(intervals [][]int, newInterval []int) [][]int {
	result := [][]int{}
	i := 0
	n := len(intervals)

	// Add all intervals that end before newInterval starts
	for i < n && intervals[i][1] < newInterval[0] {
		result = append(result, intervals[i])
		i++
	}

	// Merge all overlapping intervals with newInterval
	for i < n && intervals[i][0] <= newInterval[1] {
		newInterval[0] = min(newInterval[0], intervals[i][0])
		newInterval[1] = max(newInterval[1], intervals[i][1])
		i++
	}

	// Add the merged interval
	result = append(result, newInterval)

	// Add all remaining intervals
	for i < n {
		result = append(result, intervals[i])
		i++
	}

	return result
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

/*
Example walkthrough:
Input: intervals = [[1,2],[3,5],[6,7],[8,10],[12,16]], newInterval = [4,8]

1. Add intervals that end before newInterval starts (end < 4):
   [1,2] ends at 2 < 4, so add to result
   result = [[1,2]]

2. Merge overlapping intervals with newInterval [4,8]:
   Check [3,5]: 3 <= 8 (overlap)
   newInterval = [min(4,3), max(8,5)] = [3,8]

   Check [6,7]: 6 <= 8 (overlap)
   newInterval = [min(3,6), max(8,7)] = [3,8]

   Check [8,10]: 8 <= 8 (overlap)
   newInterval = [min(3,8), max(8,10)] = [3,10]

   Check [12,16]: 12 > 10 (no overlap), stop merging

3. Add merged interval:
   result = [[1,2],[3,10]]

4. Add remaining intervals:
   Add [12,16]
   result = [[1,2],[3,10],[12,16]]

Return [[1,2],[3,10],[12,16]]

Alternative approach using the merge intervals solution:
func Insert(intervals [][]int, newInterval []int) [][]int {
	// Add newInterval to intervals
	intervals = append(intervals, newInterval)

	// Sort by start time
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	// Apply merge intervals algorithm
	return Merge(intervals)
}

However, this approach has O(n log n) time complexity due to sorting, while our solution has O(n) time complexity.
*/
