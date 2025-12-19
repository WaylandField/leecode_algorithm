package stack

/*
Min Stack

问题描述：
设计一个支持 push ，pop ，top 操作，并能在常数时间内检索到最小元素的栈。
实现 MinStack 类:
- MinStack() 初始化堆栈对象。
- void push(int val) 将元素val推入堆栈。
- void pop() 删除堆栈顶部的元素。
- int top() 获取堆栈顶部的元素。
- int getMin() 获取堆栈中的最小元素。

算法思路：
使用辅助栈方法：
1. 创建两个栈：一个数据栈存储所有元素，一个辅助栈存储每一步的最小值
2. push操作：
   - 数据栈正常入栈
   - 辅助栈入栈当前最小值（与栈顶元素比较后取较小值）
3. pop操作：
   - 两个栈同时出栈
4. top操作：
   - 返回数据栈栈顶元素
5. getMin操作：
   - 返回辅助栈栈顶元素

时间复杂度：
所有操作都是O(1)。

空间复杂度：
O(N)，需要额外的辅助栈空间。
*/

// MinStack 支持获取最小值的栈
type MinStack struct {
	dataStack []int // 数据栈
	minStack  []int // 辅助栈，存储每一步的最小值
}

// Constructor 初始化MinStack
func Constructor() MinStack {
	return MinStack{
		dataStack: make([]int, 0),
		minStack:  make([]int, 0),
	}
}

// Push 将元素推入栈中
func (this *MinStack) Push(val int) {
	// 数据栈正常入栈
	this.dataStack = append(this.dataStack, val)

	// 辅助栈入栈当前最小值
	if len(this.minStack) == 0 {
		// 如果辅助栈为空，直接入栈
		this.minStack = append(this.minStack, val)
	} else {
		// 否则与栈顶元素比较，取较小值入栈
		minVal := this.minStack[len(this.minStack)-1]
		if val < minVal {
			this.minStack = append(this.minStack, val)
		} else {
			this.minStack = append(this.minStack, minVal)
		}
	}
}

// Pop 删除栈顶元素
func (this *MinStack) Pop() {
	if len(this.dataStack) > 0 {
		// 两个栈同时出栈
		this.dataStack = this.dataStack[:len(this.dataStack)-1]
		this.minStack = this.minStack[:len(this.minStack)-1]
	}
}

// Top 获取栈顶元素
func (this *MinStack) Top() int {
	if len(this.dataStack) > 0 {
		return this.dataStack[len(this.dataStack)-1]
	}
	return 0 // 题目保证操作有效，这里仅为编译通过
}

// GetMin 获取栈中最小元素
func (this *MinStack) GetMin() int {
	if len(this.minStack) > 0 {
		return this.minStack[len(this.minStack)-1]
	}
	return 0 // 题目保证操作有效，这里仅为编译通过
}

// MinStackVerbose 带有详细注释的版本
type MinStackVerbose struct {
	dataStack []int // 主数据栈，存储所有入栈的元素
	minStack  []int // 辅助栈，存储每一步操作后的最小值
}

// ConstructorVerbose 初始化MinStack
func ConstructorVerbose() MinStackVerbose {
	return MinStackVerbose{
		dataStack: make([]int, 0),
		minStack:  make([]int, 0),
	}
}

// PushVerbose 将元素推入栈中
func (this *MinStackVerbose) PushVerbose(val int) {
	// 将元素压入数据栈
	this.dataStack = append(this.dataStack, val)

	// 维护辅助栈：存储当前状态下的最小值
	if len(this.minStack) == 0 {
		// 如果辅助栈为空，说明这是第一个元素
		// 直接将该元素作为最小值入栈
		this.minStack = append(this.minStack, val)
	} else {
		// 如果辅助栈不为空，需要比较当前元素与当前最小值
		currentMin := this.minStack[len(this.minStack)-1]
		if val < currentMin {
			// 如果新元素更小，则将其作为新的最小值入栈
			this.minStack = append(this.minStack, val)
		} else {
			// 如果新元素不更小，则重复当前最小值入栈
			// 这样可以保证两个栈的元素个数始终一致
			this.minStack = append(this.minStack, currentMin)
		}
	}
}

// PopVerbose 删除栈顶元素
func (this *MinStackVerbose) PopVerbose() {
	if len(this.dataStack) > 0 {
		// 同时从两个栈中移除栈顶元素
		// 这样可以保证辅助栈栈顶始终存储着当前状态的最小值
		this.dataStack = this.dataStack[:len(this.dataStack)-1]
		this.minStack = this.minStack[:len(this.minStack)-1]
	}
}

// TopVerbose 获取栈顶元素
func (this *MinStackVerbose) TopVerbose() int {
	if len(this.dataStack) > 0 {
		// 返回数据栈的栈顶元素
		return this.dataStack[len(this.dataStack)-1]
	}
	// 题目保证所有操作都是有效的，这里仅为编译通过
	return 0
}

// GetMinVerbose 获取栈中最小元素
func (this *MinStackVerbose) GetMinVerbose() int {
	if len(this.minStack) > 0 {
		// 返回辅助栈的栈顶元素，即当前栈中的最小值
		return this.minStack[len(this.minStack)-1]
	}
	// 题目保证所有操作都是有效的，这里仅为编译通过
	return 0
}

// 示例说明：
// 操作序列: push(-2), push(0), push(-3), getMin(), pop(), top(), getMin()
// 1. push(-2): dataStack=[-2], minStack=[-2]
// 2. push(0):  dataStack=[-2,0], minStack=[-2,-2]
// 3. push(-3): dataStack=[-2,0,-3], minStack=[-2,-2,-3]
// 4. getMin(): 返回-3
// 5. pop():    dataStack=[-2,0], minStack=[-2,-2]
// 6. top():    返回0
// 7. getMin(): 返回-2
