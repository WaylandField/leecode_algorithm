package stack

import "strconv"

/*
Evaluate Reverse Polish Notation

问题描述：
给你一个字符串数组 tokens ，表示一个根据逆波兰表示法表示的算术表达式。
请你计算该表达式并返回一个表示表达式值的整数。

算法思路：
使用栈模拟计算过程：
1. 遍历tokens数组
2. 如果遇到数字，将其压入栈中
3. 如果遇到运算符，从栈中弹出两个数字进行运算
   - 注意：第一个弹出的是右操作数，第二个弹出的是左操作数
   - 计算结果后将结果压入栈中
4. 遍历结束后，栈中只剩一个元素，即为最终结果

时间复杂度：
O(N)，其中N是tokens数组的长度，需要遍历一次数组。

空间复杂度：
O(N)，栈的空间最多为N/2（在平衡的RPN表达式中）。
*/

// EvalRPN 计算逆波兰表达式的值
func EvalRPN(tokens []string) int {
	stack := make([]int, 0)

	for _, token := range tokens {
		switch token {
		case "+":
			// 加法运算
			b := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			a := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			stack = append(stack, a+b)
		case "-":
			// 减法运算
			b := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			a := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			stack = append(stack, a-b)
		case "*":
			// 乘法运算
			b := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			a := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			stack = append(stack, a*b)
		case "/":
			// 除法运算
			b := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			a := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			stack = append(stack, a/b)
		default:
			// 数字，转换后压入栈中
			num, _ := strconv.Atoi(token)
			stack = append(stack, num)
		}
	}

	// 返回栈中唯一的元素
	return stack[0]
}

// EvalRPNVerbose 带有详细注释的版本
func EvalRPNVerbose(tokens []string) int {
	// 创建栈用于存储操作数
	stack := make([]int, 0)

	// 遍历每一个token
	for _, token := range tokens {
		// 根据token的类型进行不同处理
		switch token {
		case "+":
			// 加法运算符
			// 从栈中弹出两个操作数（注意顺序）
			// 第一个弹出的是右操作数
			rightOperand := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			// 第二个弹出的是左操作数
			leftOperand := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			// 执行加法运算并将结果压入栈中
			result := leftOperand + rightOperand
			stack = append(stack, result)

		case "-":
			// 减法运算符
			rightOperand := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			leftOperand := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			// 执行减法运算并将结果压入栈中
			result := leftOperand - rightOperand
			stack = append(stack, result)

		case "*":
			// 乘法运算符
			rightOperand := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			leftOperand := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			// 执行乘法运算并将结果压入栈中
			result := leftOperand * rightOperand
			stack = append(stack, result)

		case "/":
			// 除法运算符
			rightOperand := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			leftOperand := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			// 执行除法运算并将结果压入栈中
			// 题目保证不会除以零
			result := leftOperand / rightOperand
			stack = append(stack, result)

		default:
			// 数字字符串
			// 将字符串转换为整数并压入栈中
			number, err := strconv.Atoi(token)
			if err != nil {
				// 错误处理，实际题目中不会出现
				continue
			}
			stack = append(stack, number)
		}
	}

	// 遍历结束后，栈中应该只剩一个元素，即为最终结果
	return stack[0]
}

// 示例说明：
// tokens = ["2","1","+","3","*"]
// token="2": stack=[2]
// token="1": stack=[2,1]
// token="+": pop 1,2, compute 2+1=3, stack=[3]
// token="3": stack=[3,3]
// token="*": pop 3,3, compute 3*3=9, stack=[9]
// 结果: 9
//
// tokens = ["4","13","5","/","+"]
// token="4": stack=[4]
// token="13": stack=[4,13]
// token="5": stack=[4,13,5]
// token="/": pop 5,13, compute 13/5=2, stack=[4,2]
// token="+": pop 2,4, compute 4+2=6, stack=[6]
// 结果: 6
