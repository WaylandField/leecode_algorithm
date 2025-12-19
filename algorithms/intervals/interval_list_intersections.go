package intervals

/*
Problem: Interval List Intersections
Link: https://leetcode.com/problems/interval-list-intersections/

You are given two lists of closed intervals, firstList and secondList, where firstList[i] = [start_i, end_i] and secondList[j] = [start_j, end_j]. Each list of intervals is pairwise disjoint and in sorted order.

Return the intersection of these two interval lists.

A closed interval [a, b] (with a <= b) denotes the set of real numbers x with a <= x <= b.

The intersection of two closed intervals is a set of real numbers that are either empty or represented as a closed interval.

Approach:
We use a two-pointer technique to find intersections between intervals.

For two intervals [a1, b1] and [a2, b2], their intersection is:
[max(a1, a2), min(b1, b2)] if max(a1, a2) <= min(b1, b2), otherwise no intersection.

Algorithm:
1. Use two pointers, one for each list
2. For each pair of intervals, compute their intersection
3. Move the pointer of the interval that ends earlier (because it can't intersect with any more intervals from the other list)

Time Complexity: O(m + n) where m and n are the lengths of the two lists
Space Complexity: O(1) excluding the output array
*/

func IntervalIntersection(firstList [][]int, secondList [][]int) [][]int {
	result := [][]int{}
	i, j := 0, 0

	// Process intervals using two pointers
	for i < len(firstList) && j < len(secondList) {
		// Get current intervals
		first := firstList[i]
		second := secondList[j]

		// Calculate intersection
		start := max(first[0], second[0])
		end := min(first[1], second[1])

		// If there's an intersection, add it to result
		if start <= end {
			result = append(result, []int{start, end})
		}

		// Move the pointer of the interval that ends earlier
		if first[1] < second[1] {
			i++
		} else {
			j++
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

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

/*
Example walkthrough:
Input: firstList = [[0,2],[5,10],[13,23],[24,25]], secondList = [[1,5],[8,12],[15,24],[25,26]]

1. i=0, j=0: first=[0,2], second=[1,5]
   start = max(0,1) = 1
   end = min(2,5) = 2
   1 <= 2, so add [1,2] to result
   first[1]=2 < second[1]=5, so i++
   result = [[1,2]]

2. i=1, j=0: first=[5,10], second=[1,5]
   start = max(5,1) = 5
   end = min(10,5) = 5
   5 <= 5, so add [5,5] to result
   first[1]=10 > second[1]=5, so j++
   result = [[1,2],[5,5]]

3. i=1, j=1: first=[5,10], second=[8,12]
   start = max(5,8) = 8
   end = min(10,12) = 10
   8 <= 10, so add [8,10] to result
   first[1]=10 < second[1]=12, so i++
   result = [[1,2],[5,5],[8,10]]

4. i=2, j=1: first=[13,23], second=[8,12]
   start = max(13,8) = 13
   end = min(23,12) = 12
   13 > 12, no intersection
   first[1]=23 > second[1]=12, so j++
   result = [[1,2],[5,5],[8,10]]

5. i=2, j=2: first=[13,23], second=[15,24]
   start = max(13,15) = 15
   end = min(23,24) = 23
   15 <= 23, so add [15,23] to result
   first[1]=23 < second[1]=24, so i++
   result = [[1,2],[5,5],[8,10],[15,23]]

6. i=3, j=2: first=[24,25], second=[15,24]
   start = max(24,15) = 24
   end = min(25,24) = 24
   24 <= 24, so add [24,24] to result
   first[1]=25 > second[1]=24, so j++
   result = [[1,2],[5,5],[8,10],[15,23],[24,24]]

7. i=3, j=3: first=[24,25], second=[25,26]
   start = max(24,25) = 25
   end = min(25,26) = 25
   25 <= 25, so add [25,25] to result
   first[1]=25 < second[1]=26, so i++
   result = [[1,2],[5,5],[8,10],[15,23],[24,24],[25,25]]

8. i=4, j=3: i >= len(firstList), stop

Return [[1,2],[5,5],[8,10],[15,23],[24,24],[25,25]]

Visualization:
firstList:  |-----|     |-----|        |----------|  |-----|
           [0,2]       [5,10]          [13,23]     [24,25]

secondList:   |-----|        |------|        |---------|  |-----|
             [1,5]          [8,12]          [15,24]      [25,26]

Intersections: ***     *   ***   **         ****      **   *
              [1,2]  [5,5] [8,10] [15,23]  [24,24]  [25,25]
*/
