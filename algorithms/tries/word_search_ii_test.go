package tries

import (
	"reflect"
	"sort"
	"testing"
)

func TestFindWords(t *testing.T) {
	// Test Case 1: Example from problem description
	{
		board := [][]byte{
			{'o', 'a', 'a', 'n'},
			{'e', 't', 'a', 'e'},
			{'i', 'h', 'k', 'r'},
			{'i', 'f', 'l', 'v'},
		}
		words := []string{"oath", "pea", "eat", "rain"}
		expected := []string{"oath", "eat"}
		result := FindWords(board, words)

		// Sort both slices for comparison
		sort.Strings(expected)
		sort.Strings(result)

		if !reflect.DeepEqual(result, expected) {
			t.Errorf("FindWords(board, %v) = %v, expected %v", words, result, expected)
		}
	}

	// Test Case 2: Empty board
	{
		board := [][]byte{}
		words := []string{"test"}
		expected := []string{}
		result := FindWords(board, words)
		if !reflect.DeepEqual(result, expected) {
			t.Errorf("FindWords(board, %v) = %v, expected %v", words, result, expected)
		}
	}

	// Test Case 3: Empty words list
	{
		board := [][]byte{
			{'a', 'b'},
			{'c', 'd'},
		}
		words := []string{}
		expected := []string{}
		result := FindWords(board, words)
		if !reflect.DeepEqual(result, expected) {
			t.Errorf("FindWords(board, %v) = %v, expected %v", words, result, expected)
		}
	}

	// Test Case 4: No words found
	{
		board := [][]byte{
			{'a', 'b'},
			{'c', 'd'},
		}
		words := []string{"test", "xyz"}
		expected := []string{}
		result := FindWords(board, words)
		if !reflect.DeepEqual(result, expected) {
			t.Errorf("FindWords(board, %v) = %v, expected %v", words, result, expected)
		}
	}

	// Test Case 5: Single character words
	{
		board := [][]byte{
			{'a', 'b'},
			{'a', 'd'},
		}
		words := []string{"a", "b", "c"}
		expected := []string{"a", "b"}
		result := FindWords(board, words)

		// Sort both slices for comparison
		sort.Strings(expected)
		sort.Strings(result)

		if !reflect.DeepEqual(result, expected) {
			t.Errorf("FindWords(board, %v) = %v, expected %v", words, result, expected)
		}
	}

	// Test Case 6: Words sharing prefixes
	{
		board := [][]byte{
			{'a', 'p', 'p'},
			{'l', 'e', 'x'},
			{'e', 'y', 'z'},
		}
		words := []string{"app", "apple", "ap", "apply"}
		expected := []string{"ap", "app"}
		result := FindWords(board, words)

		// Sort both slices for comparison
		sort.Strings(expected)
		sort.Strings(result)

		if !reflect.DeepEqual(result, expected) {
			t.Errorf("FindWords(board, %v) = %v, expected %v", words, result, expected)
		}
	}

	// Test Case 7: Verbose version
	{
		board := [][]byte{
			{'o', 'a', 'a', 'n'},
			{'e', 't', 'a', 'e'},
			{'i', 'h', 'k', 'r'},
			{'i', 'f', 'l', 'v'},
		}
		words := []string{"oath", "pea", "eat", "rain"}
		expected := []string{"oath", "eat"}
		result := FindWordsVerbose(board, words)

		// Sort both slices for comparison
		sort.Strings(expected)
		sort.Strings(result)

		if !reflect.DeepEqual(result, expected) {
			t.Errorf("FindWordsVerbose(board, %v) = %v, expected %v", words, result, expected)
		}
	}
}
