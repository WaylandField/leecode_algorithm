package tries

import "testing"

func TestImplementTrie(t *testing.T) {
	// Test Case 1: Basic operations
	{
		trie := Constructor()
		trie.Insert("apple")
		if !trie.Search("apple") {
			t.Error("Expected true for Search('apple')")
		}
		if trie.Search("app") {
			t.Error("Expected false for Search('app')")
		}
		if !trie.StartsWith("app") {
			t.Error("Expected true for StartsWith('app')")
		}
		trie.Insert("app")
		if !trie.Search("app") {
			t.Error("Expected true for Search('app')")
		}
	}

	// Test Case 2: Empty operations
	{
		trie := Constructor()
		if trie.Search("") {
			t.Error("Expected false for Search('')")
		}
		if !trie.StartsWith("") {
			t.Error("Expected true for StartsWith('')")
		}
	}

	// Test Case 3: Multiple words
	{
		trie := Constructor()
		words := []string{"hello", "world", "hell", "help", "he"}
		for _, word := range words {
			trie.Insert(word)
		}

		// Test Search
		if !trie.Search("hello") {
			t.Error("Expected true for Search('hello')")
		}
		if !trie.Search("world") {
			t.Error("Expected true for Search('world')")
		}
		if trie.Search("heaven") {
			t.Error("Expected false for Search('heaven')")
		}

		// Test StartsWith
		if !trie.StartsWith("h") {
			t.Error("Expected true for StartsWith('h')")
		}
		if !trie.StartsWith("hel") {
			t.Error("Expected true for StartsWith('hel')")
		}
		if trie.StartsWith("helx") {
			t.Error("Expected false for StartsWith('helx')")
		}
	}

	// Test Case 4: Verbose version
	{
		trie := ConstructorVerbose()
		trie.InsertVerbose("test")
		if !trie.SearchVerbose("test") {
			t.Error("Expected true for SearchVerbose('test')")
		}
		if !trie.StartsWithVerbose("tes") {
			t.Error("Expected true for StartsWithVerbose('tes')")
		}
	}
}
