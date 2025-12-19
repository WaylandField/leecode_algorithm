package arrays_hashing

import (
	"sort"
	"strings"
)

/*
Group Anagrams

问题描述：
给定一个字符串数组，将字母异位词组合在一起。可以按任意顺序返回结果。

算法思路：
方法1：使用字符频次作为哈希键
- 对于每个字符串，统计其中每个字符出现的次数
- 将字符频次数组转换为字符串作为哈希键
- 具有相同哈希键的字符串属于同一组字母异位词

方法2：使用排序后的字符串作为哈希键
- 对每个字符串的字符进行排序
- 排序后的字符串作为哈希键
- 具有相同哈希键的字符串属于同一组字母异位词

时间复杂度：
- 方法1：O(N * K)，其中N是字符串数量，K是字符串的最大长度
- 方法2：O(N * K * logK)，其中N是字符串数量，K是字符串的最大长度

空间复杂度：
- O(N * K)，用于存储结果和哈希表
*/

// GroupAnagrams 使用排序方法对字母异位词分组
func GroupAnagrams(strs []string) [][]string {
	anagramMap := make(map[string][]string)

	for _, str := range strs {
		// 将字符串转换为字符切片并排序
		sortedStr := sortString(str)
		// 将字符串添加到对应的组中
		anagramMap[sortedStr] = append(anagramMap[sortedStr], str)
	}

	// 构建结果
	result := make([][]string, 0, len(anagramMap))
	for _, group := range anagramMap {
		result = append(result, group)
	}

	return result
}

// sortString 对字符串中的字符进行排序
func sortString(s string) string {
	chars := strings.Split(s, "")
	sort.Strings(chars)
	return strings.Join(chars, "")
}

// GroupAnagramsByFrequency 使用字符频次方法对字母异位词分组
func GroupAnagramsByFrequency(strs []string) [][]string {
	anagramMap := make(map[[26]int][]string)

	for _, str := range strs {
		// 统计字符频次
		var freq [26]int
		for _, char := range str {
			freq[char-'a']++
		}
		// 将字符串添加到对应的组中
		anagramMap[freq] = append(anagramMap[freq], str)
	}

	// 构建结果
	result := make([][]string, 0, len(anagramMap))
	for _, group := range anagramMap {
		result = append(result, group)
	}

	return result
}
