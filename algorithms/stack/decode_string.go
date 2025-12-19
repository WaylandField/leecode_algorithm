package stack

import (
	"strings"
)

/*
Decode String

问题描述：
给定一个经过编码的字符串，返回它解码后的字符串。
编码规则为: k[encoded_string]，表示其中方括号内部的 encoded_string 正好重复 k 次。
注意 k 保证为正整数。
你可以认为输入字符串总是有效的；输入字符串中没有额外的空格，
且输入的方括号总是符合格式要求的。
此外，你可以认为原始数据不包含数字，所有的数字只表示重复的次数 k 。

算法思路：
使用双栈分别存储数字和字符串：
1. 创建两个栈：一个存储重复次数，一个存储字符串
2. 遍历字符串：
   - 遇到数字：解析完整数字后压入数字栈
   - 遇到'['：将当前字符串压入字符串栈，重置当前字符串
   - 遇到']'：从数字栈弹出重复次数，从字符串栈弹出之前的字符串，
             将当前字符串重复相应次数后与之前字符串拼接
   - 遇到字母：直接添加到当前字符串末尾
3. 返回最终的当前字符串

时间复杂度：
O(N)，其中N是字符串长度，需要遍历一次字符串。

空间复杂度：
O(N)，两个栈的空间总共最多为N。
*/

// DecodeString 解码字符串
func DecodeString(s string) string {
	// 数字栈，存储重复次数
	numStack := make([]int, 0)
	// 字符串栈，存储之前的字符串
	strStack := make([]string, 0)

	// 当前重复次数
	currentNum := 0
	// 当前构建的字符串
	currentStr := ""

	// 遍历字符串中的每个字符
	for _, char := range s {
		if char >= '0' && char <= '9' {
			// 遇到数字，更新当前重复次数
			// 注意：数字可能是多位数
			currentNum = currentNum*10 + int(char-'0')
		} else if char == '[' {
			// 遇到左方括号
			// 将当前重复次数压入数字栈
			numStack = append(numStack, currentNum)
			// 将当前字符串压入字符串栈
			strStack = append(strStack, currentStr)
			// 重置当前重复次数和字符串
			currentNum = 0
			currentStr = ""
		} else if char == ']' {
			// 遇到右方括号
			// 从数字栈弹出重复次数
			repeatTimes := numStack[len(numStack)-1]
			numStack = numStack[:len(numStack)-1]

			// 从字符串栈弹出之前的字符串
			prevStr := strStack[len(strStack)-1]
			strStack = strStack[:len(strStack)-1]

			// 将当前字符串重复相应次数
			repeatedStr := strings.Repeat(currentStr, repeatTimes)

			// 与之前的字符串拼接
			currentStr = prevStr + repeatedStr
		} else {
			// 遇到字母，直接添加到当前字符串末尾
			currentStr += string(char)
		}
	}

	return currentStr
}

// DecodeStringVerbose 带有详细注释的版本
func DecodeStringVerbose(s string) string {
	// 创建数字栈，用于存储重复次数
	numStack := make([]int, 0)

	// 创建字符串栈，用于存储之前的字符串状态
	strStack := make([]string, 0)

	// 当前正在解析的重复次数
	currentNum := 0

	// 当前正在构建的字符串
	currentStr := ""

	// 遍历输入字符串中的每个字符
	for _, char := range s {
		if char >= '0' && char <= '9' {
			// 遇到数字字符
			// 由于数字可能是多位数，需要累加计算
			// 例如："12[a]"中的1和2
			currentNum = currentNum*10 + int(char-'0')
		} else if char == '[' {
			// 遇到左方括号
			// 这表示一个新的编码段开始

			// 将当前解析出的重复次数压入数字栈
			numStack = append(numStack, currentNum)

			// 将当前构建的字符串压入字符串栈
			// 这样可以在处理完当前编码段后恢复之前的字符串状态
			strStack = append(strStack, currentStr)

			// 重置状态，准备解析新的编码段
			currentNum = 0
			currentStr = ""
		} else if char == ']' {
			// 遇到右方括号
			// 这表示当前编码段结束，需要进行解码操作

			// 从数字栈中弹出重复次数
			// 这是与最近一个左方括号匹配的重复次数
			repeatTimes := numStack[len(numStack)-1]
			numStack = numStack[:len(numStack)-1]

			// 从字符串栈中弹出之前的字符串
			// 这是遇到最近一个左方括号之前的状态
			prevStr := strStack[len(strStack)-1]
			strStack = strStack[:len(strStack)-1]

			// 将当前字符串重复指定次数
			repeatedStr := strings.Repeat(currentStr, repeatTimes)

			// 将重复后的字符串与之前的状态拼接
			currentStr = prevStr + repeatedStr
		} else {
			// 遇到字母字符
			// 直接添加到当前字符串末尾
			currentStr += string(char)
		}
	}

	// 返回最终解码后的字符串
	return currentStr
}

// 示例说明：
// s = "3[a]2[bc]"
// char='3': currentNum=3
// char='[': numStack=[3], strStack=[""], currentNum=0, currentStr=""
// char='a': currentStr="a"
// char=']': repeatTimes=3, prevStr="", repeatedStr="aaa", currentStr="aaa"
// char='2': currentNum=2
// char='[': numStack=[2], strStack=["aaa"], currentNum=0, currentStr=""
// char='b': currentStr="b"
// char='c': currentStr="bc"
// char=']': repeatTimes=2, prevStr="aaa", repeatedStr="bcbc", currentStr="aaabcbc"
// 结果: "aaabcbc"
