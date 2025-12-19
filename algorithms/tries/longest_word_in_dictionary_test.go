package tries

import "testing"

func TestLongestWordInDictionary(t *testing.T) {
	// Test Case 1: Example from problem description
	{
		words := []string{"w", "wo", "wor", "worl", "world"}
		expected := "world"
		result := LongestWord(words)
		if result != expected {
			t.Errorf("LongestWord(%v) = %s, expected %s", words, result, expected)
		}
	}

	// Test Case 2: Multiple words with same length but different dictionary order
	{
		words := []string{"a", "banana", "app", "appl", "ap", "apply", "apple"}
		expected := "apple"
		result := LongestWord(words)
		if result != expected {
			t.Errorf("LongestWord(%v) = %s, expected %s", words, result, expected)
		}
	}

	// Test Case 3: Empty dictionary
	{
		words := []string{}
		expected := ""
		result := LongestWord(words)
		if result != expected {
			t.Errorf("LongestWord(%v) = %s, expected %s", words, result, expected)
		}
	}

	// Test Case 4: Single word
	{
		words := []string{"test"}
		expected := ""
		result := LongestWord(words)
		if result != expected {
			t.Errorf("LongestWord(%v) = %s, expected %s", words, result, expected)
		}
	}

	// Test Case 5: Words that don't form a sequence
	{
		words := []string{"a", "b", "c", "d"}
		expected := "a"
		result := LongestWord(words)
		if result != expected {
			t.Errorf("LongestWord(%v) = %s, expected %s", words, result, expected)
		}
	}

	// Test Case 6: Verbose version
	{
		words := []string{"w", "wo", "wor", "worl", "world"}
		expected := "world"
		result := LongestWordVerbose(words)
		if result != expected {
			t.Errorf("LongestWordVerbose(%v) = %s, expected %s", words, result, expected)
		}
	}

	// Test Case 7: DFS version
	{
		words := []string{"w", "wo", "wor", "worl", "world"}
		expected := "world"
		result := LongestWordDFS(words)
		if result != expected {
			t.Errorf("LongestWordDFS(%v) = %s, expected %s", words, result, expected)
		}
	}
}
