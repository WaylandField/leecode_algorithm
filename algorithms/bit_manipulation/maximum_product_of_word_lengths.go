package bitmanipulation

/*
Problem: Maximum Product of Word Lengths
Link: https://leetcode.com/problems/maximum-product-of-word-lengths/

Given a string array words, return the maximum value of length(word[i]) * length(word[j]) where the two words do not share common letters. If no such two words exist, return 0.

Approach:
We use bit manipulation to efficiently check if two words share common letters:
1. For each word, create a bitmask representing which letters it contains
2. For each pair of words, check if their bitmasks have no overlapping bits (bitwise AND equals 0)
3. If they don't overlap, calculate the product of their lengths and update the maximum

To create a bitmask for a word:
- For each character, set the corresponding bit in an integer
- For example, 'a' corresponds to bit 0, 'b' to bit 1, etc.

Time Complexity: O(n^2 + n*m) where n is the number of words and m is the average length of words
- O(n*m) to create bitmasks for all words
- O(n^2) to check all pairs of words

Space Complexity: O(n) for storing bitmasks
*/

func MaxProduct(words []string) int {
	n := len(words)
	// Create bitmasks for each word
	bitmasks := make([]int, n)

	// Generate bitmask for each word
	for i, word := range words {
		mask := 0
		for _, char := range word {
			// Set the bit corresponding to the character
			mask |= 1 << (char - 'a')
		}
		bitmasks[i] = mask
	}

	maxProduct := 0

	// Check all pairs of words
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			// If bitmasks have no common bits, words don't share letters
			if bitmasks[i]&bitmasks[j] == 0 {
				product := len(words[i]) * len(words[j])
				if product > maxProduct {
					maxProduct = product
				}
			}
		}
	}

	return maxProduct
}

/*
Example walkthrough:
Input: words = ["abcw","baz","foo","bar","xtfn","abcdef"]

Bitmasks:
"abcw" -> 11100000000000000000000001 (bits 0,1,2,22 set)
"baz"  -> 10000000000000000000000011 (bits 0,1,25 set)
"foo"  -> 00000000000000000000000101 (bits 0,14 set)
"bar"  -> 10000000000000000000000101 (bits 0,17,25 set)
"xtfn" -> 00001000000000000000010001 (bits 0,5,14,23 set)
"abcdef" -> 00000000000000000000000111 (bits 0,1,2,3,4,5 set)

Checking pairs:
- "abcw" & "baz" = ...01 & ...11 = ...01 ≠ 0 (share 'a','b')
- "abcw" & "foo" = ...01 & ...01 = ...01 ≠ 0 (share 'a')
- "abcw" & "bar" = ...01 & ...01 = ...01 ≠ 0 (share 'a')
- "abcw" & "xtfn" = ...01 & ...01 = ...01 ≠ 0 (share 'a')
- "abcw" & "abcdef" = ...01 & ...11 = ...01 ≠ 0 (share 'a','b')
- "baz" & "foo" = ...11 & ...01 = ...01 ≠ 0 (share 'a')
- "baz" & "bar" = ...11 & ...01 = ...01 ≠ 0 (share 'a','z')
- "baz" & "xtfn" = ...11 & ...01 = ...01 ≠ 0 (share 'a')
- "baz" & "abcdef" = ...11 & ...11 = ...11 ≠ 0 (share 'a','b')
- "foo" & "bar" = ...01 & ...01 = ...01 ≠ 0 (share 'a')
- "foo" & "xtfn" = ...01 & ...01 = ...01 ≠ 0 (share 'f','o')
- "foo" & "abcdef" = ...01 & ...11 = ...01 ≠ 0 (share 'a')
- "bar" & "xtfn" = ...01 & ...01 = ...01 ≠ 0 (share 'a')
- "bar" & "abcdef" = ...01 & ...11 = ...01 ≠ 0 (share 'a','b')
- "xtfn" & "abcdef" = ...01 & ...11 = ...01 ≠ 0 (share 'f')

Actually, let's recheck "abcw" and "xtfn":
"abcw" -> bits for a,b,c,w (0,1,2,22)
"xtfn" -> bits for x,t,f,n (23,19,5,13)
These don't overlap!

So product = len("abcw") * len("xtfn") = 4 * 4 = 16

Let's check "abcw" and "abcdef":
"abcw" -> bits for a,b,c,w (0,1,2,22)
"abcdef" -> bits for a,b,c,d,e,f (0,1,2,3,4,5)
These overlap on a,b,c!

Let's check "xtfn" and "abcdef":
"xtfn" -> bits for x,t,f,n (23,19,5,13)
"abcdef" -> bits for a,b,c,d,e,f (0,1,2,3,4,5)
These overlap on f (bit 5)!

Let's check other combinations more carefully...

Actually, "abcw" (a,b,c,w) and "xtfn" (x,t,f,n) don't share any letters, so their product is 4*4=16.

Optimization:
If we have duplicate words or words with the same set of characters, we only need to keep the longest one.

func MaxProduct(words []string) int {
	// Optimization: map from bitmask to maximum length of word with that bitmask
	bitmaskToMaxLength := make(map[int]int)

	// Generate bitmask for each word and keep only the longest word for each unique bitmask
	for _, word := range words {
		mask := 0
		for _, char := range word {
			mask |= 1 << (char - 'a')
		}
		// Keep the maximum length for this bitmask
		if len(word) > bitmaskToMaxLength[mask] {
			bitmaskToMaxLength[mask] = len(word)
		}
	}

	maxProduct := 0

	// Check all pairs of unique bitmasks
	masks := make([]int, 0, len(bitmaskToMaxLength))
	for mask := range bitmaskToMaxLength {
		masks = append(masks, mask)
	}

	for i := 0; i < len(masks); i++ {
		for j := i + 1; j < len(masks); j++ {
			// If bitmasks have no common bits, words don't share letters
			if masks[i]&masks[j] == 0 {
				product := bitmaskToMaxLength[masks[i]] * bitmaskToMaxLength[masks[j]]
				if product > maxProduct {
					maxProduct = product
				}
			}
		}
	}

	return maxProduct
}
*/
