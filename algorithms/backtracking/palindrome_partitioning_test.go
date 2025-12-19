package backtracking

import (
	"reflect"
	"sort"
	"testing"
)

func TestPartition(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected [][]string
	}{
		{
			name:  "Example 1",
			input: "aab",
			expected: [][]string{
				{"a", "a", "b"}, {"aa", "b"},
			},
		},
		{
			name:  "Example 2",
			input: "a",
			expected: [][]string{
				{"a"},
			},
		},
		{
			name:  "Palindrome string",
			input: "aba",
			expected: [][]string{
				{"a", "b", "a"}, {"aba"},
			},
		},
		{
			name:  "All same characters",
			input: "aaa",
			expected: [][]string{
				{"a", "a", "a"}, {"a", "aa"}, {"aa", "a"}, {"aaa"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Partition(tt.input)

			// Sort both expected and result for comparison
			sortSliceOfSlicesString(result)
			sortSliceOfSlicesString(tt.expected)

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Partition(%s) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestPartitionVerbose(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected [][]string
	}{
		{
			name:  "Example 1",
			input: "aab",
			expected: [][]string{
				{"a", "a", "b"}, {"aa", "b"},
			},
		},
		{
			name:  "Single character",
			input: "b",
			expected: [][]string{
				{"b"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := PartitionVerbose(tt.input)

			// Sort both expected and result for comparison
			sortSliceOfSlicesString(result)
			sortSliceOfSlicesString(tt.expected)

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("PartitionVerbose(%s) = %v, expected %v", tt.input, result, tt.expected)
			}
		})
	}
}

// Helper function to sort slices of strings for comparison
func sortSliceOfSlicesString(slices [][]string) {
	// Sort each individual slice
	for _, slice := range slices {
		sort.Strings(slice)
	}

	// Sort the slice of slices by length and then lexicographically
	sort.Slice(slices, func(i, j int) bool {
		if len(slices[i]) != len(slices[j]) {
			return len(slices[i]) < len(slices[j])
		}
		for k := range slices[i] {
			if slices[i][k] != slices[j][k] {
				return slices[i][k] < slices[j][k]
			}
		}
		return false
	})
}
