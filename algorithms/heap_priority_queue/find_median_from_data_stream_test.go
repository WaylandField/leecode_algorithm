package heap_priority_queue
package heap_priority_queue

import (
	"testing"
)

func TestMedianFinder(t *testing.T) {
	t.Run("Basic operations", func(t *testing.T) {
		mf := ConstructorMF()
		
		// Test with empty stream
		// Note: Behavior with empty stream is undefined, so we add some numbers first
		
		mf.AddNum(1)
		result1 := mf.FindMedian()
		expected1 := 1.0
		if result1 != expected1 {
			t.Errorf("After adding 1, FindMedian() = %f, expected %f", result1, expected1)
		}
		
		mf.AddNum(2)
		result2 := mf.FindMedian()
		expected2 := 1.5
		if result2 != expected2 {
			t.Errorf("After adding 1,2, FindMedian() = %f, expected %f", result2, expected2)
		}
		
		mf.AddNum(3)
		result3 := mf.FindMedian()
		expected3 := 2.0
		if result3 != expected3 {
			t.Errorf("After adding 1,2,3, FindMedian() = %f, expected %f", result3, expected3)
		}
	})
}

func TestMedianFinderVerbose(t *testing.T) {
	t.Run("Basic operations", func(t *testing.T) {
		mf := ConstructorMFVerbose()
		
		mf.AddNumVerbose(1)
		result := mf.FindMedianVerbose()
		expected := 1.0
		if result != expected {
			t.Errorf("FindMedianVerbose() = %f, expected %f", result, expected)
		}
	})
}

// Test cases with more numbers
func TestMedianFinderComprehensive(t *testing.T) {
	mf := ConstructorMF()
	
	numbers := []int{6, 10, 2, 6, 5, 0}
	expectedMedians := []float64{6, 8, 6, 6, 6, 5.5}
	
	for i, num := range numbers {
		mf.AddNum(num)
		result := mf.FindMedian()
		if result != expectedMedians[i] {
			t.Errorf("After adding %d numbers, FindMedian() = %f, expected %f", i+1, result, expectedMedians[i])
		}
	}
}