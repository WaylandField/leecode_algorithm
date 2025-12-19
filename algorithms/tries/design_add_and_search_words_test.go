package tries

import "testing"

func TestDesignAddAndSearchWords(t *testing.T) {
	// Test Case 1: Basic operations with wildcards
	{
		wordDict := ConstructorWD()
		wordDict.AddWord("bad")
		wordDict.AddWord("dad")
		wordDict.AddWord("mad")
		if wordDict.Search("pad") {
			t.Error("Expected false for Search('pad')")
		}
		if !wordDict.Search("bad") {
			t.Error("Expected true for Search('bad')")
		}
		if !wordDict.Search(".ad") {
			t.Error("Expected true for Search('.ad')")
		}
		if !wordDict.Search("b..") {
			t.Error("Expected true for Search('b..')")
		}
	}

	// Test Case 2: Empty string
	{
		wordDict := ConstructorWD()
		wordDict.AddWord("")
		if !wordDict.Search("") {
			t.Error("Expected true for Search('')")
		}
	}

	// Test Case 3: Multiple wildcards
	{
		wordDict := ConstructorWD()
		wordDict.AddWord("abc")
		wordDict.AddWord("abd")
		wordDict.AddWord("acd")
		if !wordDict.Search("a.c") {
			t.Error("Expected true for Search('a.c')")
		}
		if !wordDict.Search(".b.") {
			t.Error("Expected true for Search('.b.')")
		}
		if !wordDict.Search("...") {
			t.Error("Expected true for Search('...')")
		}
		if wordDict.Search(".e.") {
			t.Error("Expected false for Search('.e.')")
		}
	}

	// Test Case 4: Verbose version
	{
		wordDict := ConstructorWDVerbose()
		wordDict.AddWordVerbose("hello")
		wordDict.AddWordVerbose("world")
		if !wordDict.SearchVerbose("hello") {
			t.Error("Expected true for SearchVerbose('hello')")
		}
		if !wordDict.SearchVerbose("wor..") {
			t.Error("Expected true for SearchVerbose('wor..')")
		}
	}
}
