package heap_priority_queue

import (
	"reflect"
	"testing"
)

func TestTopKFrequent(t *testing.T) {
	tests := []struct {
		name     string
		words    []string
		k        int
		expected []string
	}{
		{
			name:     "Example 1",
			words:    []string{"i", "love", "leetcode", "i", "love", "coding"},
			k:        2,
			expected: []string{"i", "love"},
		},
		{
			name:     "Example 2",
			words:    []string{"the", "day", "is", "sunny", "the", "the", "the", "sunny", "is", "is"},
			k:        4,
			expected: []string{"the", "is", "sunny", "day"},
		},
		{
			name:     "Single word",
			words:    []string{"word"},
			k:        1,
			expected: []string{"word"},
		},
		{
			name:     "All same words",
			words:    []string{"a", "a", "a", "a"},
			k:        1,
			expected: []string{"a"},
		},
		{
			name:     "Lexicographical order",
			words:    []string{"a", "aa", "aaa", "a", "aa", "a"},
			k:        3,
			expected: []string{"a", "aa", "aaa"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := TopKFrequent(tt.words, tt.k)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("TopKFrequent(%v, %d) = %v, expected %v", tt.words, tt.k, result, tt.expected)
			}
		})
	}
}

func TestTopKFrequentVerbose(t *testing.T) {
	t.Run("Simple case", func(t *testing.T) {
		words := []string{"i", "love", "leetcode", "i", "love", "coding"}
		k := 2
		result := TopKFrequentVerbose(words, k)
		expected := []string{"i", "love"}

		if !reflect.DeepEqual(result, expected) {
			t.Errorf("TopKFrequentVerbose() = %v, expected %v", result, expected)
		}
	})
}
