package tries

import "testing"

func TestReplaceWords(t *testing.T) {
	// Test Case 1: Example from problem description
	{
		dictionary := []string{"cat", "bat", "rat"}
		sentence := "the cattle was rattled by the battery"
		expected := "the cat was rat by the bat"
		result := ReplaceWords(dictionary, sentence)
		if result != expected {
			t.Errorf("ReplaceWords(%v, %q) = %q, expected %q", dictionary, sentence, result, expected)
		}
	}

	// Test Case 2: No roots found
	{
		dictionary := []string{"a", "b", "c"}
		sentence := "def ghi jkl"
		expected := "def ghi jkl"
		result := ReplaceWords(dictionary, sentence)
		if result != expected {
			t.Errorf("ReplaceWords(%v, %q) = %q, expected %q", dictionary, sentence, result, expected)
		}
	}

	// Test Case 3: Multiple roots with different lengths
	{
		dictionary := []string{"a", "ab", "abc", "abcd"}
		sentence := "abcde abcdf abc dg"
		expected := "a a a dg"
		result := ReplaceWords(dictionary, sentence)
		if result != expected {
			t.Errorf("ReplaceWords(%v, %q) = %q, expected %q", dictionary, sentence, result, expected)
		}
	}

	// Test Case 4: Empty dictionary
	{
		dictionary := []string{}
		sentence := "hello world"
		expected := "hello world"
		result := ReplaceWords(dictionary, sentence)
		if result != expected {
			t.Errorf("ReplaceWords(%v, %q) = %q, expected %q", dictionary, sentence, result, expected)
		}
	}

	// Test Case 5: Empty sentence
	{
		dictionary := []string{"a", "b"}
		sentence := ""
		expected := ""
		result := ReplaceWords(dictionary, sentence)
		if result != expected {
			t.Errorf("ReplaceWords(%v, %q) = %q, expected %q", dictionary, sentence, result, expected)
		}
	}

	// Test Case 6: Verbose version
	{
		dictionary := []string{"cat", "bat", "rat"}
		sentence := "the cattle was rattled by the battery"
		expected := "the cat was rat by the bat"
		result := ReplaceWordsVerbose(dictionary, sentence)
		if result != expected {
			t.Errorf("ReplaceWordsVerbose(%v, %q) = %q, expected %q", dictionary, sentence, result, expected)
		}
	}
}
