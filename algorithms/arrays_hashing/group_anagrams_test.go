package arrays_hashing

import (
	"reflect"
	"testing"
)

func TestGroupAnagrams(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected [][]string
	}{
		{
			name:  "Example 1",
			input: []string{"eat", "tea", "tan", "ate", "nat", "bat"},
			expected: [][]string{
				{"eat", "tea", "ate"},
				{"tan", "nat"},
				{"bat"},
			},
		},
		{
			name:     "Empty input",
			input:    []string{},
			expected: [][]string{},
		},
		{
			name:  "Single string",
			input: []string{""},
			expected: [][]string{
				{""},
			},
		},
		{
			name:  "All anagrams",
			input: []string{"abc", "bca", "cab"},
			expected: [][]string{
				{"abc", "bca", "cab"},
			},
		},
		{
			name:  "No anagrams",
			input: []string{"abc", "def", "ghi"},
			expected: [][]string{
				{"abc"},
				{"def"},
				{"ghi"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GroupAnagrams(tt.input)

			// Sort each group for comparison
			for i := range result {
				sortStringSlice(result[i])
			}
			for i := range tt.expected {
				sortStringSlice(tt.expected[i])
			}

			// Sort groups for comparison
			sort2DSlice(result)
			sort2DSlice(tt.expected)

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("GroupAnagrams(%v) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestGroupAnagramsByFrequency(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected [][]string
	}{
		{
			name:  "Example 1",
			input: []string{"eat", "tea", "tan", "ate", "nat", "bat"},
			expected: [][]string{
				{"eat", "tea", "ate"},
				{"tan", "nat"},
				{"bat"},
			},
		},
		{
			name:     "Empty input",
			input:    []string{},
			expected: [][]string{},
		},
		{
			name:  "Single string",
			input: []string{""},
			expected: [][]string{
				{""},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GroupAnagramsByFrequency(tt.input)

			// Sort each group for comparison
			for i := range result {
				sortStringSlice(result[i])
			}
			for i := range tt.expected {
				sortStringSlice(tt.expected[i])
			}

			// Sort groups for comparison
			sort2DSlice(result)
			sort2DSlice(tt.expected)

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("GroupAnagramsByFrequency(%v) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

// Helper functions for sorting in tests
func sortStringSlice(slice []string) {
	// Simple bubble sort for strings
	for i := 0; i < len(slice)-1; i++ {
		for j := i + 1; j < len(slice); j++ {
			if slice[i] > slice[j] {
				slice[i], slice[j] = slice[j], slice[i]
			}
		}
	}
}

func sort2DSlice(slice [][]string) {
	// Simple bubble sort for 2D slice based on first element
	for i := 0; i < len(slice)-1; i++ {
		for j := i + 1; j < len(slice); j++ {
			firstI, firstJ := "", ""
			if len(slice[i]) > 0 {
				firstI = slice[i][0]
			}
			if len(slice[j]) > 0 {
				firstJ = slice[j][0]
			}
			if firstI > firstJ {
				slice[i], slice[j] = slice[j], slice[i]
			}
		}
	}
}
