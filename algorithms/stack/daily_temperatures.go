package stack

/*
Daily Temperatures

问题描述：
给定一个整数数组 temperatures ，表示每天的温度，返回一个数组 answer ，
其中 answer[i] 是指对于第 i 天，下一个更高温度出现在几天后。
如果气温在这之后都不会升高，请在该位置用 0 来代替。

算法思路：
使用单调栈（单调递减栈）：
1. 维护一个单调递减的栈，栈中存储数组下标
2. 遍历温度数组：
   - 如果当前温度大于栈顶下标对应的温度，说明找到了栈顶位置的下一个更高温度
   - 弹出栈顶元素，计算天数差并更新结果数组
   - 重复上述过程直到栈为空或当前温度不大于栈顶温度
   - 将当前下标压入栈中
3. 遍历结束后，栈中剩余元素对应的位置结果都为0（没有更高温度）

时间复杂度：
O(N)，其中N是数组长度。每个元素最多入栈和出栈各一次。

空间复杂度：
O(N)，栈的空间最多为N。
*/

// DailyTemperatures 计算每天到下一个更高温度的天数
func DailyTemperatures(temperatures []int) []int {
	n := len(temperatures)
	result := make([]int, n) // 结果数组，初始化为0
	stack := make([]int, 0)  // 单调栈，存储数组下标

	// 遍历温度数组
	for i, temp := range temperatures {
		// 当栈不为空且当前温度大于栈顶下标对应的温度时
		for len(stack) > 0 && temp > temperatures[stack[len(stack)-1]] {
			// 弹出栈顶元素
			prevIndex := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			// 计算天数差并更新结果数组
			result[prevIndex] = i - prevIndex
		}

		// 将当前下标压入栈中
		stack = append(stack, i)
	}

	// 栈中剩余元素对应的位置结果已经是0，无需额外处理

	return result
}

// DailyTemperaturesVerbose 带有详细注释的版本
func DailyTemperaturesVerbose(temperatures []int) []int {
	n := len(temperatures)
	// 初始化结果数组，所有位置默认为0
	// 0表示之后没有更高温度
	result := make([]int, n)

	// 创建单调栈，存储数组下标而不是温度值
	// 这样可以方便地计算天数差
	stack := make([]int, 0)

	// 遍历每一天的温度
	for i, currentTemp := range temperatures {
		// 维护单调递减栈的性质
		// 当栈不为空且当前温度大于栈顶下标对应的温度时
		// 说明找到了栈顶位置的下一个更高温度
		for len(stack) > 0 && currentTemp > temperatures[stack[len(stack)-1]] {
			// 弹出栈顶元素（前一天的下标）
			previousDayIndex := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			// 计算天数差：当前天数 - 前一天天数
			daysDifference := i - previousDayIndex

			// 更新结果数组
			result[previousDayIndex] = daysDifference
		}

		// 将当前天的下标压入栈中
		stack = append(stack, i)
	}

	// 遍历结束后，栈中剩余的元素表示这些天之后没有更高温度
	// 它们在结果数组中的值保持为0

	return result
}

// 示例说明：
// temperatures = [73,74,75,71,69,72,76,73]
// i=0, temp=73: stack=[], stack=[0]
// i=1, temp=74: 74>73, pop 0, result[0]=1-0=1, stack=[1]
// i=2, temp=75: 75>74, pop 1, result[1]=2-1=1, stack=[2]
// i=3, temp=71: 71<75, stack=[2,3]
// i=4, temp=69: 69<71, stack=[2,3,4]
// i=5, temp=72: 72>69, pop 4, result[4]=5-4=1
//               72>71, pop 3, result[3]=5-3=2, stack=[2,5]
// i=6, temp=76: 76>72, pop 5, result[5]=6-5=1
//               76>75, pop 2, result[2]=6-2=4, stack=[6]
// i=7, temp=73: 73<76, stack=[6,7]
// 结果: [1,1,4,2,1,1,0,0]
