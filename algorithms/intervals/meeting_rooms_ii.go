package intervals

import (
	"container/heap"
	"sort"
)

/*
Problem: Meeting Rooms II
Link: https://leetcode.com/problems/meeting-rooms-ii/

Given an array of meeting time intervals intervals where intervals[i] = [start_i, end_i], return the minimum number of conference rooms required.

Approach:
We can solve this problem using a min-heap to track the end times of meetings in each room.

Algorithm:
1. Sort intervals by start time
2. Use a min-heap to keep track of end times of meetings in rooms
3. For each interval:
   - If the earliest ending meeting (top of heap) ends before or at the same time as the current meeting starts, we can reuse that room
   - Otherwise, we need a new room
   - Add the current meeting's end time to the heap
4. The size of the heap at the end is the minimum number of rooms needed

Time Complexity: O(n log n) where n is the number of intervals
- Sorting takes O(n log n)
- Each heap operation takes O(log n), and we do n operations

Space Complexity: O(n) for the heap
*/

func MinMeetingRooms(intervals [][]int) int {
	if len(intervals) == 0 {
		return 0
	}

	// Sort intervals by start time
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	// Min-heap to track end times of meetings in rooms
	endTimes := &IntHeap{}
	heap.Init(endTimes)

	// Process each interval
	for _, interval := range intervals {
		start, end := interval[0], interval[1]

		// If there's a room available (earliest ending meeting ends before current starts)
		if endTimes.Len() > 0 && (*endTimes)[0] <= start {
			// Reuse the room by removing the earliest ending meeting
			heap.Pop(endTimes)
		}

		// Assign current meeting to a room (either new or reused)
		heap.Push(endTimes, end)
	}

	// The number of rooms needed is the size of the heap
	return endTimes.Len()
}

// IntHeap is a min-heap of ints
type IntHeap []int

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *IntHeap) Push(x interface{}) {
	*h = append(*h, x.(int))
}

func (h *IntHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

/*
Example walkthrough:
Input: intervals = [[0,30],[5,10],[15,20]]

1. Sort by start time: [[0,30],[5,10],[15,20]] (already sorted)

2. Process intervals:
   - [0,30]: heap is empty, need new room
     heap = [30]

   - [5,10]: earliest end time (30) > start time (5), need new room
     heap = [30,10]

   - [15,20]: earliest end time (10) <= start time (15), can reuse room
     pop 10, push 20
     heap = [20,30]

3. Return heap size = 2

Alternative approach using chronological ordering:
func MinMeetingRooms(intervals [][]int) int {
	if len(intervals) == 0 {
		return 0
	}

	// Separate start and end times
	starts := make([]int, len(intervals))
	ends := make([]int, len(intervals))

	for i, interval := range intervals {
		starts[i] = interval[0]
		ends[i] = interval[1]
	}

	// Sort both arrays
	sort.Ints(starts)
	sort.Ints(ends)

	rooms := 0
	endPointer := 0

	// Process each start time
	for i := 0; i < len(intervals); i++ {
		// If a meeting has ended, free up a room
		if starts[i] >= ends[endPointer] {
			rooms--
			endPointer++
		}
		// Need a room for current meeting
		rooms++
	}

	return rooms
}
*/
